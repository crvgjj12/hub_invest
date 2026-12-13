package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// contaFalsa é o dublê do serviço de contas: devolve o que o teste manda.
type contaFalsa struct {
	contas     []app.Conta
	erro       error
	recebido   app.ContaEntrada
	edicao     app.ContaEdicao
	ultimoUser string
	excluiu    bool
	pagina     app.Pagina
	proximo    *app.ProximoCursor
	filtros    app.FiltrosConta
	mes        *app.BillMonth
	paidOn     time.Time
	encargos   *int64
	agendado   *time.Time
	lateFee    int
	interest   int
}

func (c *contaFalsa) Mes(ctx context.Context, userID, competencia string) (*app.BillMonth, error) {
	c.ultimoUser = userID
	if c.erro != nil {
		return nil, c.erro
	}
	if c.mes != nil {
		return c.mes, nil
	}
	return &app.BillMonth{Competencia: competencia}, nil
}

func (c *contaFalsa) Pagar(ctx context.Context, userID string, id uuid.UUID, paidOn time.Time, encargos *int64) (*app.Transacao, error) {
	c.ultimoUser = userID
	c.paidOn = paidOn
	c.encargos = encargos
	if c.erro != nil {
		return nil, c.erro
	}
	return &app.Transacao{ID: id, Tipo: "expense", Status: "posted", Valor: 1000, Competencia: "2026-03"}, nil
}

func (c *contaFalsa) Agendar(ctx context.Context, userID string, id uuid.UUID, scheduledFor time.Time) error {
	c.ultimoUser = userID
	c.agendado = &scheduledFor
	return c.erro
}

func (c *contaFalsa) Desagendar(ctx context.Context, userID string, id uuid.UUID) error {
	c.ultimoUser = userID
	return c.erro
}

func (c *contaFalsa) DefinirEncargos(ctx context.Context, userID string, id uuid.UUID, lateFeeBp, interestMonthBp int) error {
	c.ultimoUser = userID
	c.lateFee = lateFeeBp
	c.interest = interestMonthBp
	return c.erro
}

func (c *contaFalsa) ListarContas(ctx context.Context, userID string, pagina app.Pagina, filtros app.FiltrosConta) ([]app.Conta, *app.ProximoCursor, error) {
	c.ultimoUser = userID
	c.pagina = pagina
	c.filtros = filtros
	return c.contas, c.proximo, c.erro
}

func (c *contaFalsa) ObterConta(ctx context.Context, userID string, id uuid.UUID) (*app.Conta, error) {
	c.ultimoUser = userID
	if c.erro != nil {
		return nil, c.erro
	}
	for _, conta := range c.contas {
		if conta.ID == id {
			v := conta
			return &v, nil
		}
	}
	return nil, app.ErrNaoEncontrado
}

func (c *contaFalsa) CriarConta(ctx context.Context, userID string, in app.ContaEntrada) (*app.Conta, error) {
	c.ultimoUser = userID
	c.recebido = in
	if c.erro != nil {
		return nil, c.erro
	}
	return &app.Conta{
		ID:           uuid.New(),
		Nome:         in.Nome,
		Tipo:         in.Tipo,
		CriadaEm:     time.Now(),
		AtualizadaEm: time.Now(),
	}, nil
}

func (c *contaFalsa) EditarConta(ctx context.Context, userID string, id uuid.UUID, in app.ContaEdicao) (*app.Conta, error) {
	c.ultimoUser = userID
	c.edicao = in
	if c.erro != nil {
		return nil, c.erro
	}
	nome := "editada"
	if in.Nome != nil {
		nome = *in.Nome
	}
	return &app.Conta{ID: id, Nome: nome, Tipo: "checking"}, nil
}

func (c *contaFalsa) ExcluirConta(ctx context.Context, userID string, id uuid.UUID) error {
	c.ultimoUser = userID
	c.excluiu = true
	return c.erro
}

// servidorComContas monta o handler já autenticado com o dublê.
func servidorComContas(t *testing.T, svc httpapi.ServicoDeContas, autenticado bool) (http.Handler, string) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)

	var token string
	if autenticado {
		token = amb.token(t, subA, "aal2", time.Now())
	}

	op := httpapi.Opcoes{Auth: amb.cfg(t, true)}
	h := httpapi.NewHandler(httpapi.NewComContas(svc), op)
	return h, token
}

func fazer(t *testing.T, h http.Handler, method, caminho, token, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if corpo == "" {
		r = httptest.NewRequest(method, "http://127.0.0.1:3333"+caminho, nil)
	} else {
		r = httptest.NewRequest(method, "http://127.0.0.1:3333"+caminho, strings.NewReader(corpo))
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestListarContas(t *testing.T) {
	saldo := int64(12300)
	svc := &contaFalsa{contas: []app.Conta{
		{ID: uuid.New(), Nome: "Conta A", Tipo: "checking", Saldo: &saldo},
		{ID: uuid.New(), Nome: "Conta B", Tipo: "savings"},
	}}
	h, token := servidorComContas(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/accounts", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}

	var page httpapi.AccountPage
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("corpo não é AccountPage: %v", err)
	}
	if len(page.Items) != 2 {
		t.Fatalf("devolveu %d contas, quer 2", len(page.Items))
	}
	// O saldo calculado chega ao contrato; a conta sem saldo continua omitindo.
	if page.Items[0].Balance == nil || int64(*page.Items[0].Balance) != 12300 {
		t.Fatalf("balance = %v, quer 12300", page.Items[0].Balance)
	}
	if page.Items[1].Balance != nil {
		t.Fatalf("balance sem saldo = %v, quer ausente", page.Items[1].Balance)
	}
	// O user_id que chegou ao serviço é o do token, não outro.
	if svc.ultimoUser != subA {
		t.Fatalf("serviço recebeu user_id %q, quer %q", svc.ultimoUser, subA)
	}
}

func TestCriarConta(t *testing.T) {
	svc := &contaFalsa{}
	h, token := servidorComContas(t, svc, true)

	corpo := `{"name":"Nova conta","kind":"checking","openingBalance":150000}`
	rec := fazer(t, h, http.MethodPost, "/api/v1/accounts", token, corpo)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, quer 201: %s", rec.Code, rec.Body.String())
	}
	if svc.recebido.Nome != "Nova conta" {
		t.Errorf("nome = %q", svc.recebido.Nome)
	}
	if svc.recebido.SaldoInicial != 150000 {
		t.Errorf("saldo = %d, quer 150000", svc.recebido.SaldoInicial)
	}
}

// TestCriarContaRecusaCampoDesconhecido é a defesa contra mass assignment:
// mandar `userId` ou `id` no corpo não pode passar.
func TestCriarContaRecusaCampoDesconhecido(t *testing.T) {
	svc := &contaFalsa{}
	h, token := servidorComContas(t, svc, true)

	for _, campo := range []string{`"userId":"22222222-2222-2222-2222-222222222222"`,
		`"id":"22222222-2222-2222-2222-222222222222"`,
		`"deletedAt":null`} {
		corpo := `{"name":"X","kind":"checking",` + campo + `}`
		rec := fazer(t, h, http.MethodPost, "/api/v1/accounts", token, corpo)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("campo %s = %d, quer 400", campo, rec.Code)
		}
	}
}

func TestCriarContaNomeVazio400(t *testing.T) {
	svc := &contaFalsa{erro: app.ErrCampoInvalido}
	h, token := servidorComContas(t, svc, true)

	rec := fazer(t, h, http.MethodPost, "/api/v1/accounts", token, `{"name":"","kind":"checking"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400", rec.Code)
	}
}

func TestObterContaNaoEncontrada404(t *testing.T) {
	svc := &contaFalsa{}
	h, token := servidorComContas(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/accounts/"+uuid.NewString(), token, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, quer 404", rec.Code)
	}
}

func TestObterContaIdInvalido400(t *testing.T) {
	svc := &contaFalsa{}
	h, token := servidorComContas(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/accounts/nao-e-uuid", token, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400", rec.Code)
	}
}

func TestEditarContaAplicaSoOEnviado(t *testing.T) {
	svc := &contaFalsa{}
	h, token := servidorComContas(t, svc, true)

	id := uuid.NewString()
	rec := fazer(t, h, http.MethodPatch, "/api/v1/accounts/"+id, token, `{"name":"Renomeada"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	if svc.edicao.Nome == nil || *svc.edicao.Nome != "Renomeada" {
		t.Errorf("nome não chegou")
	}
	// Campos não enviados ficam nil (não mexer).
	if svc.edicao.Tipo != nil || svc.edicao.SaldoInicial != nil {
		t.Errorf("edição mexeu em campo não enviado: %+v", svc.edicao)
	}
}

func TestExcluirConta(t *testing.T) {
	svc := &contaFalsa{}
	h, token := servidorComContas(t, svc, true)

	rec := fazer(t, h, http.MethodDelete, "/api/v1/accounts/"+uuid.NewString(), token, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, quer 204: %s", rec.Code, rec.Body.String())
	}
	if !svc.excluiu {
		t.Error("serviço não recebeu exclusão")
	}
}

// TestContasSemAuthDa401 garante que nenhum handler novo furou a autenticação.
func TestContasSemAuthDa401(t *testing.T) {
	svc := &contaFalsa{}
	h, _ := servidorComContas(t, svc, false)

	casos := []struct{ method, caminho, corpo string }{
		{http.MethodGet, "/api/v1/accounts", ""},
		{http.MethodPost, "/api/v1/accounts", `{"name":"X","kind":"checking"}`},
		{http.MethodGet, "/api/v1/accounts/" + uuid.NewString(), ""},
		{http.MethodPatch, "/api/v1/accounts/" + uuid.NewString(), `{"name":"X"}`},
		{http.MethodDelete, "/api/v1/accounts/" + uuid.NewString(), ""},
	}
	for _, c := range casos {
		rec := fazer(t, h, c.method, c.caminho, "", c.corpo)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sem token = %d, quer 401", c.method, c.caminho, rec.Code)
		}
	}
	if svc.ultimoUser != "" || svc.excluiu {
		t.Error("serviço foi chamado sem autenticação")
	}
}

// TestServicoDesligadoDa501 garante que sem serviço a rota não finge sucesso.
func TestServicoDesligadoDa501(t *testing.T) {
	amb := novoAmbienteAuthLog(t)
	token := amb.token(t, subA, "aal2", time.Now())
	h := httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{Auth: amb.cfg(t, true)})

	rec := fazer(t, h, http.MethodGet, "/api/v1/accounts", token, "")
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, quer 501", rec.Code)
	}
}

var _ = errors.Is
var _ = context.Background
