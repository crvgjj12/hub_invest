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

// regrasFalsa é o dublê do serviço de regras de categorização.
type regrasFalsa struct {
	regras     []app.RegraCategoria
	sugestoes  []app.SugestaoRegra
	duplicadas []app.Transacao
	erro       error
	recebido   app.RegraEntrada
	edicao     app.RegraEdicao
	candidato  app.CandidatoDuplicado
	ultimoUser string
	dispensou  bool
	apagou     bool
}

func (r *regrasFalsa) Listar(ctx context.Context, userID string) ([]app.RegraCategoria, error) {
	r.ultimoUser = userID
	return r.regras, r.erro
}

func (r *regrasFalsa) Criar(ctx context.Context, userID string, in app.RegraEntrada) (*app.RegraCategoria, error) {
	r.ultimoUser, r.recebido = userID, in
	if r.erro != nil {
		return nil, r.erro
	}
	criada := app.RegraCategoria{ID: uuid.New(), Padrao: in.Padrao, CategoriaID: in.CategoriaID, CriadaEm: time.Now()}
	return &criada, nil
}

func (r *regrasFalsa) Editar(ctx context.Context, userID string, id uuid.UUID, in app.RegraEdicao) (*app.RegraCategoria, error) {
	r.ultimoUser, r.edicao = userID, in
	if r.erro != nil {
		return nil, r.erro
	}
	return &app.RegraCategoria{ID: id, Padrao: "editada", CategoriaID: uuid.New()}, nil
}

func (r *regrasFalsa) Apagar(ctx context.Context, userID string, id uuid.UUID) error {
	r.ultimoUser, r.apagou = userID, true
	return r.erro
}

func (r *regrasFalsa) Sugestoes(ctx context.Context, userID string) ([]app.SugestaoRegra, error) {
	r.ultimoUser = userID
	return r.sugestoes, r.erro
}

func (r *regrasFalsa) Dispensar(ctx context.Context, userID, padrao string, categoriaID uuid.UUID) error {
	r.ultimoUser, r.dispensou = userID, true
	return r.erro
}

func (r *regrasFalsa) VerificarDuplicadas(ctx context.Context, userID string, cand app.CandidatoDuplicado) ([]app.Transacao, error) {
	r.ultimoUser, r.candidato = userID, cand
	return r.duplicadas, r.erro
}

func servidorComRegras(t *testing.T, regras httpapi.ServicoDeRegrasCategoria, autenticado bool) (http.Handler, string) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)
	var token string
	if autenticado {
		token = amb.token(t, subA, "aal2", time.Now())
	}
	srv := httpapi.NewComServicos(&contaFalsa{}, &categoriaFalsa{}).ComRegrasCategoria(regras)
	return httpapi.NewHandler(srv, httpapi.Opcoes{Auth: amb.cfg(t, true)}), token
}

func TestRegrasSemTokenDa401(t *testing.T) {
	h, _ := servidorComRegras(t, &regrasFalsa{}, false)
	rec := fazer(t, h, http.MethodGet, "/api/v1/category-rules", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401", rec.Code)
	}
}

func TestListarRegras(t *testing.T) {
	svc := &regrasFalsa{regras: []app.RegraCategoria{
		{ID: uuid.New(), Padrao: "mercado", CategoriaID: uuid.New()},
	}}
	h, token := servidorComRegras(t, svc, true)
	rec := fazer(t, h, http.MethodGet, "/api/v1/category-rules", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var lista httpapi.CategoryRuleList
	if err := json.Unmarshal(rec.Body.Bytes(), &lista); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if len(lista.Itens) != 1 || lista.Itens[0].Pattern != "mercado" {
		t.Fatalf("lista = %+v", lista.Itens)
	}
	if svc.ultimoUser != subA {
		t.Fatalf("user_id = %q, quer %q", svc.ultimoUser, subA)
	}
}

func TestCriarRegra(t *testing.T) {
	svc := &regrasFalsa{}
	h, token := servidorComRegras(t, svc, true)
	cat := uuid.New()
	rec := fazer(t, h, http.MethodPost, "/api/v1/category-rules", token,
		`{"pattern":"Padaria","categoryId":"`+cat.String()+`"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if svc.recebido.Padrao != "Padaria" || svc.recebido.CategoriaID != cat {
		t.Fatalf("entrada = %+v", svc.recebido)
	}
}

// Padrão repetido: 409 com o código que o contrato e o front esperam.
func TestRegraDuplicadaDa409(t *testing.T) {
	svc := &regrasFalsa{erro: app.ErrConflito}
	h, token := servidorComRegras(t, svc, true)
	rec := fazer(t, h, http.MethodPost, "/api/v1/category-rules", token,
		`{"pattern":"mercado","categoryId":"`+uuid.New().String()+`"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, quer 409: %s", rec.Code, rec.Body.String())
	}
	var e httpapi.Error
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if e.Error.Code != "regra_duplicada" {
		t.Fatalf("code = %q, quer regra_duplicada", e.Error.Code)
	}
}

// Regra de outro usuário não existe: 404, sem dizer de quem é.
func TestRegraDeOutroUsuarioDa404(t *testing.T) {
	svc := &regrasFalsa{erro: app.ErrNaoEncontrado}
	h, token := servidorComRegras(t, svc, true)
	rec := fazer(t, h, http.MethodPatch, "/api/v1/category-rules/"+uuid.New().String(), token,
		`{"pattern":"mercado"}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, quer 404: %s", rec.Code, rec.Body.String())
	}
}

func TestEditarRegraVaziaDa400(t *testing.T) {
	svc := &regrasFalsa{erro: app.ErrCampoInvalido}
	h, token := servidorComRegras(t, svc, true)
	rec := fazer(t, h, http.MethodPatch, "/api/v1/category-rules/"+uuid.New().String(), token, `{}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
}

func TestApagarRegra(t *testing.T) {
	svc := &regrasFalsa{}
	h, token := servidorComRegras(t, svc, true)
	rec := fazer(t, h, http.MethodDelete, "/api/v1/category-rules/"+uuid.New().String(), token, "")
	if rec.Code != http.StatusNoContent || !svc.apagou {
		t.Fatalf("status = %d, apagou = %v", rec.Code, svc.apagou)
	}
}

func TestSugestoesEDispensa(t *testing.T) {
	svc := &regrasFalsa{sugestoes: []app.SugestaoRegra{
		{Padrao: "padaria", CategoriaID: uuid.New(), Correcoes: 3},
	}}
	h, token := servidorComRegras(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/category-rules/suggestions", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("sugestões = %d: %s", rec.Code, rec.Body.String())
	}
	var lista httpapi.CategoryRuleSuggestionList
	if err := json.Unmarshal(rec.Body.Bytes(), &lista); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if len(lista.Itens) != 1 || lista.Itens[0].Corrections != 3 {
		t.Fatalf("sugestões = %+v", lista.Itens)
	}

	rec = fazer(t, h, http.MethodPost, "/api/v1/category-rules/suggestions/dismiss", token,
		`{"pattern":"padaria","categoryId":"`+uuid.New().String()+`"}`)
	if rec.Code != http.StatusNoContent || !svc.dispensou {
		t.Fatalf("dispensa = %d, dispensou = %v", rec.Code, svc.dispensou)
	}
}

// Duplicada é aviso: 200 com lista vazia quando não há candidata.
func TestDuplicateCheckSempre200(t *testing.T) {
	svc := &regrasFalsa{}
	h, token := servidorComRegras(t, svc, true)
	corpo := `{"kind":"expense","amount":1200,"date":"2026-03-10","accountId":"` + uuid.New().String() + `","description":"Mercado"}`
	rec := fazer(t, h, http.MethodPost, "/api/v1/transactions/duplicate-check", token, corpo)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var out httpapi.TransactionDuplicateCandidates
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if out.Candidates == nil || len(out.Candidates) != 0 {
		t.Fatalf("candidatas = %v, quer lista vazia não nula", out.Candidates)
	}
	if svc.candidato.Valor != 1200 || svc.candidato.Data != "2026-03-10" || svc.candidato.Tipo != "expense" {
		t.Fatalf("candidato = %+v", svc.candidato)
	}
}
