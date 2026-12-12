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

// transacaoFalsa é o dublê do serviço de transações.
type transacaoFalsa struct {
	lista      []app.Transacao
	erro       error
	recebido   app.TransacaoEntrada
	edicao     app.TransacaoEdicao
	ultimoUser string
	excluiu    bool
	lote       *app.Lote
	pagina     app.Pagina
	filtros    app.FiltrosTransacao
	proximo    *app.ProximoCursor
}

func (t *transacaoFalsa) ListarTransacoes(ctx context.Context, userID string, pagina app.Pagina, filtros app.FiltrosTransacao) ([]app.Transacao, *app.ProximoCursor, error) {
	t.ultimoUser = userID
	t.pagina = pagina
	t.filtros = filtros
	return t.lista, t.proximo, t.erro
}

func (t *transacaoFalsa) ObterTransacao(ctx context.Context, userID string, id uuid.UUID) (*app.Transacao, error) {
	t.ultimoUser = userID
	if t.erro != nil {
		return nil, t.erro
	}
	for _, tx := range t.lista {
		if tx.ID == id {
			v := tx
			return &v, nil
		}
	}
	return nil, app.ErrNaoEncontrado
}

func (t *transacaoFalsa) CriarTransacao(ctx context.Context, userID string, in app.TransacaoEntrada) (*app.Transacao, error) {
	t.ultimoUser = userID
	t.recebido = in
	if t.erro != nil {
		return nil, t.erro
	}
	return &app.Transacao{
		ID: uuid.New(), Tipo: in.Tipo, Status: "posted", Valor: in.Valor,
		Data: time.Now(), Competencia: "2026-03", ContaID: in.ContaID,
	}, nil
}

func (t *transacaoFalsa) EditarTransacao(ctx context.Context, userID string, id uuid.UUID, in app.TransacaoEdicao) (*app.Transacao, error) {
	t.ultimoUser = userID
	t.edicao = in
	if t.erro != nil {
		return nil, t.erro
	}
	valor := int64(1000)
	if in.Valor != nil {
		valor = *in.Valor
	}
	return &app.Transacao{ID: id, Tipo: "expense", Status: "posted", Valor: valor, Competencia: "2026-03"}, nil
}

func (t *transacaoFalsa) ExcluirTransacao(ctx context.Context, userID string, id uuid.UUID) error {
	t.ultimoUser = userID
	t.excluiu = true
	return t.erro
}

func (t *transacaoFalsa) AlterarEmLote(ctx context.Context, userID string, lote app.Lote) error {
	t.ultimoUser = userID
	t.lote = &lote
	return t.erro
}

// servidorComTransacoes monta o handler com os três serviços.
func servidorComTransacoes(t *testing.T, tx httpapi.ServicoDeTransacoes, autenticado bool) (http.Handler, string) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)
	var token string
	if autenticado {
		token = amb.token(t, subA, "aal2", time.Now())
	}
	h := httpapi.NewHandler(
		httpapi.NewComTresServicos(&contaFalsa{}, &categoriaFalsa{}, tx),
		httpapi.Opcoes{Auth: amb.cfg(t, true)},
	)
	return h, token
}

func TestListarTransacoes(t *testing.T) {
	svc := &transacaoFalsa{lista: []app.Transacao{
		{ID: uuid.New(), Tipo: "expense", Status: "posted", Valor: 1000, Competencia: "2026-03"},
	}}
	h, token := servidorComTransacoes(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/transactions", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var page httpapi.TransactionPage
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if len(page.Items) != 1 {
		t.Fatalf("devolveu %d, quer 1", len(page.Items))
	}
	if svc.ultimoUser != subA {
		t.Fatalf("user_id = %q, quer %q", svc.ultimoUser, subA)
	}
}

// TestFiltrosChegamAoServico prova a tradução dos filtros da query.
func TestFiltrosChegamAoServico(t *testing.T) {
	svc := &transacaoFalsa{}
	h, token := servidorComTransacoes(t, svc, true)

	conta := uuid.New()
	caminho := "/api/v1/transactions?competencia=2026-03&accountId=" + conta.String() +
		"&status=posted&kind=expense&limit=5"
	rec := fazer(t, h, http.MethodGet, caminho, token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}

	if svc.filtros.Competencia == nil || *svc.filtros.Competencia != "2026-03" {
		t.Errorf("competência não chegou: %v", svc.filtros.Competencia)
	}
	if svc.filtros.ContaID == nil || *svc.filtros.ContaID != conta {
		t.Errorf("conta não chegou")
	}
	if svc.filtros.Status == nil || *svc.filtros.Status != "posted" {
		t.Errorf("status não chegou")
	}
	if svc.filtros.Tipo == nil || *svc.filtros.Tipo != "expense" {
		t.Errorf("tipo não chegou")
	}
	if svc.pagina.Limite != 5 {
		t.Errorf("limite = %d, quer 5", svc.pagina.Limite)
	}
}

func TestCriarTransacao(t *testing.T) {
	svc := &transacaoFalsa{}
	h, token := servidorComTransacoes(t, svc, true)

	conta := uuid.New()
	corpo := `{"kind":"expense","amount":15000,"date":"2026-03-10","accountId":"` + conta.String() + `"}`
	rec := fazer(t, h, http.MethodPost, "/api/v1/transactions", token, corpo)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if svc.recebido.Valor != 15000 {
		t.Errorf("valor = %d", svc.recebido.Valor)
	}
	if svc.recebido.Data != "2026-03-10" {
		t.Errorf("data = %q", svc.recebido.Data)
	}
	if svc.recebido.ContaID == nil || *svc.recebido.ContaID != conta {
		t.Errorf("conta não chegou")
	}
}

// TestCriarTransacaoRecusaCampoDesconhecido fecha mass assignment.
func TestCriarTransacaoRecusaCampoDesconhecido(t *testing.T) {
	svc := &transacaoFalsa{}
	h, token := servidorComTransacoes(t, svc, true)

	corpo := `{"kind":"expense","amount":1000,"date":"2026-03-10","userId":"` + subA + `"}`
	rec := fazer(t, h, http.MethodPost, "/api/v1/transactions", token, corpo)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("campo userId = %d, quer 400", rec.Code)
	}
}

// TestTransferenciaLevaDestino prova que transferAccountId chega.
func TestTransferenciaLevaDestino(t *testing.T) {
	svc := &transacaoFalsa{}
	h, token := servidorComTransacoes(t, svc, true)

	conta := uuid.New()
	destino := uuid.New()
	corpo := `{"kind":"transfer","amount":5000,"date":"2026-03-10",` +
		`"accountId":"` + conta.String() + `","transferAccountId":"` + destino.String() + `"}`
	rec := fazer(t, h, http.MethodPost, "/api/v1/transactions", token, corpo)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if svc.recebido.ContaDestinoID == nil || *svc.recebido.ContaDestinoID != destino {
		t.Errorf("destino não chegou")
	}
}

// TestRegraDeNegocioDa400 prova a tradução do erro de domínio.
func TestRegraDeNegocioDa400(t *testing.T) {
	svc := &transacaoFalsa{erro: app.ErrRegraDeNegocio}
	h, token := servidorComTransacoes(t, svc, true)

	corpo := `{"kind":"expense","amount":1000,"date":"2026-03-10"}`
	rec := fazer(t, h, http.MethodPost, "/api/v1/transactions", token, corpo)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400", rec.Code)
	}
}

func TestObterTransacaoInexistente404(t *testing.T) {
	h, token := servidorComTransacoes(t, &transacaoFalsa{}, true)
	rec := fazer(t, h, http.MethodGet, "/api/v1/transactions/"+uuid.NewString(), token, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, quer 404", rec.Code)
	}
}

func TestEditarTransacaoAplicaSoOEnviadoHandler(t *testing.T) {
	svc := &transacaoFalsa{}
	h, token := servidorComTransacoes(t, svc, true)

	rec := fazer(t, h, http.MethodPatch, "/api/v1/transactions/"+uuid.NewString(), token, `{"status":"planned"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if svc.edicao.Status == nil || *svc.edicao.Status != "planned" {
		t.Errorf("status não chegou")
	}
	if svc.edicao.Valor != nil {
		t.Errorf("edição mexeu em valor não enviado")
	}
}

func TestExcluirTransacao(t *testing.T) {
	svc := &transacaoFalsa{}
	h, token := servidorComTransacoes(t, svc, true)

	rec := fazer(t, h, http.MethodDelete, "/api/v1/transactions/"+uuid.NewString(), token, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, quer 204", rec.Code)
	}
	if !svc.excluiu {
		t.Error("serviço não recebeu exclusão")
	}
}

// TestCursorInvalidoEmTransacoesDa400 cobre o sentinela na rota nova.
func TestCursorInvalidoEmTransacoesDa400(t *testing.T) {
	svc := &transacaoFalsa{erro: app.ErrCursorInvalido}
	h, token := servidorComTransacoes(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/transactions?cursor=!!!", token, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
	var e httpapi.Error
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if e.Error.Code != "cursor_invalido" {
		t.Errorf("código = %q", e.Error.Code)
	}
}

// TestTransacoesSemAuthDa401 cobre a autenticação das rotas novas.
func TestTransacoesSemAuthDa401(t *testing.T) {
	svc := &transacaoFalsa{}
	h, _ := servidorComTransacoes(t, svc, false)

	casos := []struct{ method, caminho, corpo string }{
		{http.MethodGet, "/api/v1/transactions", ""},
		{http.MethodPost, "/api/v1/transactions", `{"kind":"expense","amount":1000,"date":"2026-03-10"}`},
		{http.MethodGet, "/api/v1/transactions/" + uuid.NewString(), ""},
		{http.MethodPatch, "/api/v1/transactions/" + uuid.NewString(), `{"status":"planned"}`},
		{http.MethodDelete, "/api/v1/transactions/" + uuid.NewString(), ""},
	}
	for _, c := range casos {
		rec := fazer(t, h, c.method, c.caminho, "", c.corpo)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sem token = %d, quer 401", c.method, c.caminho, rec.Code)
		}
	}
	if svc.ultimoUser != "" || svc.excluiu {
		t.Error("serviço de transações foi chamado sem autenticação")
	}
}

// TestTransacoesDesligadasDa501 confere o stub honesto.
func TestTransacoesDesligadasDa501(t *testing.T) {
	amb := novoAmbienteAuthLog(t)
	token := amb.token(t, subA, "aal2", time.Now())
	h := httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{Auth: amb.cfg(t, true)})

	rec := fazer(t, h, http.MethodGet, "/api/v1/transactions", token, "")
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, quer 501", rec.Code)
	}
}
