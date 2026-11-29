package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// categoriaFalsa é o dublê do serviço de categorias.
type categoriaFalsa struct {
	categorias []app.Categoria
	erro       error
	recebido   app.CategoriaEntrada
	edicao     app.CategoriaEdicao
	ultimoUser string
	excluiu    bool
	pagina     app.Pagina
	proximo    *app.ProximoCursor
}

func (c *categoriaFalsa) ListarCategorias(ctx context.Context, userID string, pagina app.Pagina, filtros app.FiltrosCategoria) ([]app.Categoria, *app.ProximoCursor, error) {
	c.ultimoUser = userID
	c.pagina = pagina
	return c.categorias, c.proximo, c.erro
}

func (c *categoriaFalsa) ObterCategoria(ctx context.Context, userID string, id uuid.UUID) (*app.Categoria, error) {
	c.ultimoUser = userID
	if c.erro != nil {
		return nil, c.erro
	}
	for _, cat := range c.categorias {
		if cat.ID == id {
			v := cat
			return &v, nil
		}
	}
	return nil, app.ErrNaoEncontrado
}

func (c *categoriaFalsa) CriarCategoria(ctx context.Context, userID string, in app.CategoriaEntrada) (*app.Categoria, error) {
	c.ultimoUser = userID
	c.recebido = in
	if c.erro != nil {
		return nil, c.erro
	}
	criada := app.Categoria{
		ID: uuid.New(), Nome: in.Nome, Tipo: in.Tipo, Natureza: in.Natureza,
		Cor: in.Cor, PaiID: in.PaiID,
	}
	return &criada, nil
}

func (c *categoriaFalsa) EditarCategoria(ctx context.Context, userID string, id uuid.UUID, in app.CategoriaEdicao) (*app.Categoria, error) {
	c.ultimoUser = userID
	c.edicao = in
	if c.erro != nil {
		return nil, c.erro
	}
	nome := "editada"
	if in.Nome != nil {
		nome = *in.Nome
	}
	return &app.Categoria{ID: id, Nome: nome, Tipo: "expense", Natureza: "variable"}, nil
}

func (c *categoriaFalsa) ExcluirCategoria(ctx context.Context, userID string, id uuid.UUID) error {
	c.ultimoUser = userID
	c.excluiu = true
	return c.erro
}

// servidorComTudo monta o handler com dublês de contas e categorias.
func servidorComTudo(t *testing.T, contas httpapi.ServicoDeContas, cats httpapi.ServicoDeCategorias, autenticado bool) (http.Handler, string) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)
	var token string
	if autenticado {
		token = amb.token(t, subA, "aal2", time.Now())
	}
	h := httpapi.NewHandler(httpapi.NewComServicos(contas, cats), httpapi.Opcoes{Auth: amb.cfg(t, true)})
	return h, token
}

func TestListarCategorias(t *testing.T) {
	svc := &categoriaFalsa{categorias: []app.Categoria{
		{ID: uuid.New(), Nome: "Mercado", Tipo: "expense", Natureza: "variable"},
		{ID: uuid.New(), Nome: "Salário", Tipo: "income", Natureza: "fixed"},
	}}
	h, token := servidorComTudo(t, &contaFalsa{}, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/categories", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	var page httpapi.CategoryPage
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if len(page.Items) != 2 {
		t.Fatalf("devolveu %d categorias, quer 2", len(page.Items))
	}
	if svc.ultimoUser != subA {
		t.Fatalf("user_id recebido = %q, quer %q", svc.ultimoUser, subA)
	}
}

// TestPaginacaoNaResposta prova que o cursor volta no contrato.
func TestPaginacaoNaResposta(t *testing.T) {
	cursor := "cursor-ficticio"
	svc := &categoriaFalsa{
		categorias: []app.Categoria{{ID: uuid.New(), Nome: "A", Tipo: "expense", Natureza: "variable"}},
		proximo:    &app.ProximoCursor{Cursor: cursor, TemMais: true},
	}
	h, token := servidorComTudo(t, &contaFalsa{}, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/categories?limit=1", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var page httpapi.CategoryPage
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if page.Page == nil || page.Page.NextCursor == nil || *page.Page.NextCursor != cursor {
		t.Fatalf("nextCursor não voltou: %+v", page.Page)
	}
	if page.Page.HasMore == nil || !*page.Page.HasMore {
		t.Fatalf("hasMore não voltou true")
	}
	// O limite chegou ao serviço.
	if svc.pagina.Limite != 1 {
		t.Errorf("limite recebido = %d, quer 1", svc.pagina.Limite)
	}
}

// TestLimiteAcimaDoTetoDa400 prova o teto na borda.
func TestLimiteAcimaDoTetoDa400(t *testing.T) {
	h, token := servidorComTudo(t, &contaFalsa{}, &categoriaFalsa{}, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/categories?limit=201", token, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400", rec.Code)
	}
}

func TestCriarCategoria(t *testing.T) {
	svc := &categoriaFalsa{}
	h, token := servidorComTudo(t, &contaFalsa{}, svc, true)

	corpo := `{"name":"Mercado","kind":"expense","nature":"variable","color":"#AABBCC"}`
	rec := fazer(t, h, http.MethodPost, "/api/v1/categories", token, corpo)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, quer 201: %s", rec.Code, rec.Body.String())
	}
	if svc.recebido.Nome != "Mercado" {
		t.Errorf("nome = %q", svc.recebido.Nome)
	}
	if svc.recebido.Cor == nil || *svc.recebido.Cor != "#AABBCC" {
		t.Errorf("cor = %v", svc.recebido.Cor)
	}
}

// TestCriarSubcategoriaLevaPai prova que parentId chega ao serviço.
func TestCriarSubcategoriaLevaPai(t *testing.T) {
	svc := &categoriaFalsa{}
	h, token := servidorComTudo(t, &contaFalsa{}, svc, true)

	pai := uuid.New()
	corpo := `{"name":"Mercado","kind":"expense","nature":"variable","parentId":"` + pai.String() + `"}`
	rec := fazer(t, h, http.MethodPost, "/api/v1/categories", token, corpo)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if svc.recebido.PaiID == nil || *svc.recebido.PaiID != pai {
		t.Fatalf("pai = %v, quer %v", svc.recebido.PaiID, pai)
	}
}

func TestCriarCategoriaRecusaCampoDesconhecido(t *testing.T) {
	svc := &categoriaFalsa{}
	h, token := servidorComTudo(t, &contaFalsa{}, svc, true)

	corpo := `{"name":"X","kind":"expense","nature":"variable","userId":"` + subA + `"}`
	rec := fazer(t, h, http.MethodPost, "/api/v1/categories", token, corpo)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("campo userId = %d, quer 400", rec.Code)
	}
}

func TestObterCategoriaNaoEncontrada404(t *testing.T) {
	h, token := servidorComTudo(t, &contaFalsa{}, &categoriaFalsa{}, true)
	rec := fazer(t, h, http.MethodGet, "/api/v1/categories/"+uuid.NewString(), token, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, quer 404", rec.Code)
	}
}

func TestEditarCategoriaAplicaSoOEnviado(t *testing.T) {
	svc := &categoriaFalsa{}
	h, token := servidorComTudo(t, &contaFalsa{}, svc, true)

	rec := fazer(t, h, http.MethodPatch, "/api/v1/categories/"+uuid.NewString(), token, `{"name":"Nova"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if svc.edicao.Nome == nil || *svc.edicao.Nome != "Nova" {
		t.Errorf("nome não chegou")
	}
	if svc.edicao.Tipo != nil || svc.edicao.Natureza != nil {
		t.Errorf("edição mexeu em campo não enviado")
	}
}

func TestExcluirCategoria(t *testing.T) {
	svc := &categoriaFalsa{}
	h, token := servidorComTudo(t, &contaFalsa{}, svc, true)

	rec := fazer(t, h, http.MethodDelete, "/api/v1/categories/"+uuid.NewString(), token, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, quer 204", rec.Code)
	}
	if !svc.excluiu {
		t.Error("serviço não recebeu exclusão")
	}
}

// TestCategoriaComFilhaDa409 prova a tradução de conflito.
func TestCategoriaComFilhaDa409(t *testing.T) {
	svc := &categoriaFalsa{erro: app.ErrConflito}
	h, token := servidorComTudo(t, &contaFalsa{}, svc, true)

	rec := fazer(t, h, http.MethodDelete, "/api/v1/categories/"+uuid.NewString(), token, "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, quer 409", rec.Code)
	}
}

// TestCategoriasSemAuthDa401 cobre a autenticação das rotas novas.
func TestCategoriasSemAuthDa401(t *testing.T) {
	svc := &categoriaFalsa{}
	h, _ := servidorComTudo(t, &contaFalsa{}, svc, false)

	casos := []struct{ method, caminho, corpo string }{
		{http.MethodGet, "/api/v1/categories", ""},
		{http.MethodPost, "/api/v1/categories", `{"name":"X","kind":"expense","nature":"variable"}`},
		{http.MethodGet, "/api/v1/categories/" + uuid.NewString(), ""},
		{http.MethodPatch, "/api/v1/categories/" + uuid.NewString(), `{"name":"X"}`},
		{http.MethodDelete, "/api/v1/categories/" + uuid.NewString(), ""},
	}
	for _, c := range casos {
		rec := fazer(t, h, c.method, c.caminho, "", c.corpo)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sem token = %d, quer 401", c.method, c.caminho, rec.Code)
		}
	}
	if svc.ultimoUser != "" || svc.excluiu {
		t.Error("serviço de categorias foi chamado sem autenticação")
	}
}

// TestCategoriasDesligadasDa501 confere o stub honesto.
func TestCategoriasDesligadasDa501(t *testing.T) {
	h, token := servidorComTudo(t, &contaFalsa{}, nil, true)
	rec := fazer(t, h, http.MethodGet, "/api/v1/categories", token, "")
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, quer 501", rec.Code)
	}
}
