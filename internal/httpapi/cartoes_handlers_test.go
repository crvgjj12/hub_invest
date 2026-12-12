package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// cartaoFalso é o dublê do serviço de cartões: devolve o que o teste manda e
// guarda o que recebeu.
type cartaoFalso struct {
	alertas       []app.AlertaFechamento
	diaDosAlertas time.Time
	cartoes       []app.Cartao
	erro          error
	criado        app.CartaoEntrada
	edicao        app.CartaoEdicao
	ultimoUser    string
	excluiu       bool
	hoje          domain.Calendar
	melhor        app.MelhorDia
}

func (c *cartaoFalso) ListarCartoes(ctx context.Context, userID string, pagina app.Pagina) ([]app.Cartao, *app.ProximoCursor, error) {
	c.ultimoUser = userID
	return c.cartoes, nil, c.erro
}

func (c *cartaoFalso) ObterCartao(ctx context.Context, userID string, id uuid.UUID) (*app.Cartao, error) {
	c.ultimoUser = userID
	if c.erro != nil {
		return nil, c.erro
	}
	for _, cartao := range c.cartoes {
		if cartao.ID == id {
			v := cartao
			return &v, nil
		}
	}
	return nil, app.ErrNaoEncontrado
}

func (c *cartaoFalso) CriarCartao(ctx context.Context, userID string, in app.CartaoEntrada) (*app.Cartao, error) {
	c.ultimoUser = userID
	c.criado = in
	if c.erro != nil {
		return nil, c.erro
	}
	return &app.Cartao{ID: uuid.New(), Nome: in.Nome, LimiteCredito: in.LimiteCredito,
		DiaFechamento: in.DiaFechamento, DiaVencimento: in.DiaVencimento,
		CriadoEm: time.Now(), AtualizadoEm: time.Now(),
		ParentCardID: in.ParentCardID, HolderName: in.HolderName, ClosingAlertDays: in.ClosingAlertDays}, nil
}

func (c *cartaoFalso) EditarCartao(ctx context.Context, userID string, id uuid.UUID, in app.CartaoEdicao) (*app.Cartao, error) {
	c.ultimoUser = userID
	c.edicao = in
	if c.erro != nil {
		return nil, c.erro
	}
	return &app.Cartao{ID: id, Nome: "editado", CriadoEm: time.Now(), AtualizadoEm: time.Now()}, nil
}

func (c *cartaoFalso) ExcluirCartao(ctx context.Context, userID string, id uuid.UUID) error {
	c.ultimoUser = userID
	c.excluiu = true
	return c.erro
}

func (c *cartaoFalso) MelhorDiaDeCompra(ctx context.Context, userID string, id uuid.UUID, hoje domain.Calendar) (app.MelhorDia, error) {
	c.ultimoUser = userID
	c.hoje = hoje
	if c.erro != nil {
		return app.MelhorDia{}, c.erro
	}
	return c.melhor, nil
}

// servidorComCartoes monta o handler com o dublê de cartões.
func servidorComCartoes(t *testing.T, svc httpapi.ServicoDeCartoes, autenticado bool) (http.Handler, string) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)

	var token string
	if autenticado {
		token = amb.token(t, subA, "aal2", time.Now())
	}
	op := httpapi.Opcoes{Auth: amb.cfg(t, true)}
	return httpapi.NewHandler(httpapi.New().ComCartoes(svc), op), token
}

func TestListarCartoes(t *testing.T) {
	svc := &cartaoFalso{cartoes: []app.Cartao{
		{ID: uuid.New(), Nome: "Nubank"},
		{ID: uuid.New(), Nome: "Inter"},
	}}
	h, token := servidorComCartoes(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/cards", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	var pagina httpapi.CardPage
	if err := json.Unmarshal(rec.Body.Bytes(), &pagina); err != nil {
		t.Fatalf("corpo não é CardPage: %v", err)
	}
	if len(pagina.Items) != 2 {
		t.Fatalf("devolveu %d cartões, quer 2", len(pagina.Items))
	}
	if svc.ultimoUser != subA {
		t.Fatalf("serviço recebeu user_id %q, quer %q", svc.ultimoUser, subA)
	}
}

func TestCriarCartao(t *testing.T) {
	svc := &cartaoFalso{}
	h, token := servidorComCartoes(t, svc, true)

	corpo := `{"name":"Nubank","limit":500000,"closingDay":5,"dueDay":15}`
	rec := fazer(t, h, http.MethodPost, "/api/v1/cards", token, corpo)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, quer 201: %s", rec.Code, rec.Body.String())
	}
	if svc.criado.Nome != "Nubank" || svc.criado.LimiteCredito != 500000 {
		t.Errorf("serviço recebeu %+v", svc.criado)
	}
	if svc.criado.DiaFechamento != 5 || svc.criado.DiaVencimento != 15 {
		t.Errorf("dias = %d/%d, quer 5/15", svc.criado.DiaFechamento, svc.criado.DiaVencimento)
	}
}

func TestCriarCartaoRecusaCampoDesconhecido(t *testing.T) {
	svc := &cartaoFalso{}
	h, token := servidorComCartoes(t, svc, true)

	corpo := `{"name":"X","limit":1,"closingDay":5,"dueDay":15,"userId":"outro"}`
	rec := fazer(t, h, http.MethodPost, "/api/v1/cards", token, corpo)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400", rec.Code)
	}
	if svc.ultimoUser != "" {
		t.Error("serviço foi chamado com corpo inválido")
	}
}

// TestCriarCartaoReferenciaInvalidaDa400 prova que conta de pagamento de outro
// usuário (ou inexistente) vira 400 campo_invalido, sem dizer qual.
func TestCriarCartaoReferenciaInvalidaDa400(t *testing.T) {
	svc := &cartaoFalso{erro: &app.ErroDeReferencia{Campo: "paymentAccountId"}}
	h, token := servidorComCartoes(t, svc, true)

	corpo := `{"name":"X","limit":1,"closingDay":5,"dueDay":15,"paymentAccountId":"` + uuid.NewString() + `"}`
	rec := fazer(t, h, http.MethodPost, "/api/v1/cards", token, corpo)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "campo_invalido") {
		t.Errorf("corpo sem código campo_invalido: %s", rec.Body.String())
	}
}

func TestObterCartaoNaoEncontrada404(t *testing.T) {
	svc := &cartaoFalso{}
	h, token := servidorComCartoes(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/cards/"+uuid.NewString(), token, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, quer 404", rec.Code)
	}
}

// TestEditarCartaoAplicaSoOEnviado: só o dia de fechamento chega ao serviço.
func TestEditarCartaoAplicaSoOEnviado(t *testing.T) {
	svc := &cartaoFalso{}
	h, token := servidorComCartoes(t, svc, true)

	rec := fazer(t, h, http.MethodPatch, "/api/v1/cards/"+uuid.NewString(), token, `{"closingDay":10}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	if svc.edicao.DiaFechamento == nil || *svc.edicao.DiaFechamento != 10 {
		t.Errorf("dia de fechamento não chegou: %+v", svc.edicao.DiaFechamento)
	}
	if svc.edicao.Nome != nil || svc.edicao.LimparContaPagamento {
		t.Errorf("campos não enviados foram tocados: %+v", svc.edicao)
	}
}

// TestEditarCartaoPaymentAccountNullDesvincula: null explícito limpa a conta;
// ausente não mexe nela.
func TestEditarCartaoPaymentAccountNullDesvincula(t *testing.T) {
	svc := &cartaoFalso{}
	h, token := servidorComCartoes(t, svc, true)

	rec := fazer(t, h, http.MethodPatch, "/api/v1/cards/"+uuid.NewString(), token, `{"paymentAccountId":null}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	if !svc.edicao.LimparContaPagamento {
		t.Error("null não virou LimparContaPagamento")
	}
	if svc.edicao.ContaPagamentoID != nil {
		t.Error("com null não deveria haver id de conta")
	}

	rec = fazer(t, h, http.MethodPatch, "/api/v1/cards/"+uuid.NewString(), token, `{"name":"Novo"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200", rec.Code)
	}
	if svc.edicao.LimparContaPagamento {
		t.Error("corpo sem paymentAccountId não pode limpar a conta")
	}
}

func TestExcluirCartao(t *testing.T) {
	svc := &cartaoFalso{}
	h, token := servidorComCartoes(t, svc, true)

	rec := fazer(t, h, http.MethodDelete, "/api/v1/cards/"+uuid.NewString(), token, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, quer 204", rec.Code)
	}
	if !svc.excluiu {
		t.Error("serviço não foi chamado para excluir")
	}
}

// TestMelhorDiaDeCompraUsaOMesAtual: o mês de referência é o do servidor.
func TestMelhorDiaDeCompraUsaOMesAtual(t *testing.T) {
	svc := &cartaoFalso{melhor: app.MelhorDia{Dia: 5, Competencia: domain.Calendar{Year: 2027, Month: 4}}}
	h, token := servidorComCartoes(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/cards/"+uuid.NewString()+"/best-purchase-day", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	var corpo httpapi.BestPurchaseDay
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("corpo inválido: %v", err)
	}
	if corpo.Day != 5 || corpo.NextInvoiceCompetencia != "2027-04" {
		t.Errorf("corpo = %+v, quer dia 5 e 2027-04", corpo)
	}
	agora := time.Now()
	if svc.hoje.Year != agora.Year() || svc.hoje.Month != agora.Month() {
		t.Errorf("mês de referência = %s, quer o atual", svc.hoje)
	}
}

func TestCartoesSemAuthDa401(t *testing.T) {
	svc := &cartaoFalso{}
	h, _ := servidorComCartoes(t, svc, false)

	casos := []struct{ method, caminho, corpo string }{
		{http.MethodGet, "/api/v1/cards", ""},
		{http.MethodPost, "/api/v1/cards", `{"name":"X","limit":1,"closingDay":5,"dueDay":15}`},
		{http.MethodGet, "/api/v1/cards/" + uuid.NewString(), ""},
		{http.MethodPatch, "/api/v1/cards/" + uuid.NewString(), `{"name":"X"}`},
		{http.MethodDelete, "/api/v1/cards/" + uuid.NewString(), ""},
		{http.MethodGet, "/api/v1/cards/" + uuid.NewString() + "/best-purchase-day", ""},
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

// TestServicoDeCartoesDesligadoDa501: sem serviço, a rota não finge sucesso.
func TestServicoDeCartoesDesligadoDa501(t *testing.T) {
	amb := novoAmbienteAuthLog(t)
	token := amb.token(t, subA, "aal2", time.Now())
	h := httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{Auth: amb.cfg(t, true)})

	rec := fazer(t, h, http.MethodGet, "/api/v1/cards", token, "")
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, quer 501", rec.Code)
	}
}
