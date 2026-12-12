package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

func (c *cartaoFalso) ListarAlertasFechamento(ctx context.Context, userID string, hoje time.Time) ([]app.AlertaFechamento, error) {
	c.ultimoUser = userID
	c.diaDosAlertas = hoje
	return c.alertas, c.erro
}

func (f *faturaFalsa) SimularFatura(ctx context.Context, userID string, cartaoID uuid.UUID, competencia string, in app.SimulacaoFatura) (*app.SimulacaoFaturaResultado, error) {
	f.ultimoUser = userID
	f.simulacao = in
	if f.erro != nil {
		return nil, f.erro
	}
	return &app.SimulacaoFaturaResultado{
		Parcelas:   []app.ParcelaSimulada{{Numero: 1, Valor: 5100, Juros: 100}},
		TotalPago:  5100,
		TotalJuros: 100,
	}, nil
}

// segredoNoErro simula um erro de serviço que carrega texto que não pode sair.
const segredoNoErro = "ECO-DA-ENTRADA"

func rotaSimular() string {
	return "/api/v1/cards/" + uuid.NewString() + "/invoices/2026-03/simulate"
}

func TestHX5AlertasDeFechamento(t *testing.T) {
	svc := &cartaoFalso{alertas: []app.AlertaFechamento{{
		CartaoID: uuid.New(), Nome: "Titular", DiasAteFechar: 2, TotalFaturaAtual: 1234,
		Fechamento: time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC),
		Vencimento: time.Date(2026, 3, 17, 0, 0, 0, 0, time.UTC),
	}}}
	h, token := servidorComCartoes(t, svc, true)

	// A rota fixa não pode cair em /cards/{id}.
	rec := fazer(t, h, http.MethodGet, "/api/v1/cards/closing-alerts?asOf=2026-03-08", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	var lista httpapi.ClosingAlertList
	if err := json.Unmarshal(rec.Body.Bytes(), &lista); err != nil {
		t.Fatal(err)
	}
	if len(lista.Items) != 1 || lista.Items[0].CurrentInvoiceTotal != 1234 || lista.AsOf.Format("2006-01-02") != "2026-03-08" {
		t.Fatalf("resposta inesperada: %s", rec.Body.String())
	}
	if svc.ultimoUser != subA || svc.diaDosAlertas.Format("2006-01-02") != "2026-03-08" {
		t.Fatalf("serviço recebeu user %q dia %v", svc.ultimoUser, svc.diaDosAlertas)
	}

	rec = fazer(t, h, http.MethodGet, "/api/v1/cards/closing-alerts?asOf="+segredoNoErro, token, "")
	if rec.Code != http.StatusBadRequest || strings.Contains(rec.Body.String(), segredoNoErro) {
		t.Fatalf("asOf inválido: %d %s", rec.Code, rec.Body.String())
	}
}

func TestHX5CriarAdicionalRepassaCampos(t *testing.T) {
	svc := &cartaoFalso{}
	h, token := servidorComCartoes(t, svc, true)
	pai := uuid.New()
	rec := fazer(t, h, http.MethodPost, "/api/v1/cards", token,
		`{"name":"Ad","limit":100,"closingDay":5,"dueDay":12,"parentCardId":"`+pai.String()+`","holderName":"Ana","closingAlertDays":0}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	in := svc.criado
	if in.ParentCardID == nil || *in.ParentCardID != pai || in.HolderName == nil || *in.HolderName != "Ana" ||
		in.ClosingAlertDays == nil || *in.ClosingAlertDays != 0 {
		t.Fatalf("campos não repassados: %+v", in)
	}
}

func TestHX5ErrosDeCartaoFixosSemEco(t *testing.T) {
	casos := []struct {
		erro   error
		status int
		codigo string
	}{
		{app.ErrCartaoPossuiAdicionais, http.StatusConflict, "cartao_possui_adicionais"},
		{app.ErrProfundidadeAdicional, http.StatusUnprocessableEntity, "profundidade_adicional_invalida"},
		{app.ErrSublimiteExcedido, http.StatusUnprocessableEntity, "sublimite_maior_que_titular"},
		{app.ErrNaoEncontrado, http.StatusNotFound, "nao_encontrado"},
		{errors.New("falha"), http.StatusInternalServerError, "erro_interno"},
	}
	for _, c := range casos {
		svc := &cartaoFalso{erro: fmt.Errorf("%w: %s", c.erro, segredoNoErro)}
		h, token := servidorComCartoes(t, svc, true)
		rec := fazer(t, h, http.MethodDelete, "/api/v1/cards/"+uuid.NewString(), token, "")
		corpo := rec.Body.String()
		if rec.Code != c.status || !strings.Contains(corpo, c.codigo) || strings.Contains(corpo, segredoNoErro) {
			t.Fatalf("%s: status %d corpo %s", c.codigo, rec.Code, corpo)
		}
	}
}

func TestHX5SimularFatura(t *testing.T) {
	svc := &faturaFalsa{}
	h, token := servidorComFaturas(t, svc, true)
	rec := fazer(t, h, http.MethodPost, rotaSimular(), token, `{"paidNow":500,"months":3}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var out httpapi.InvoiceSimulateResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.TotalPaid != 5100 || len(out.Schedule) != 1 || out.Notice == "" {
		t.Fatalf("resposta inesperada: %s", rec.Body.String())
	}
	if svc.ultimoUser != subA || svc.simulacao.PagamentoAgora == nil || *svc.simulacao.PagamentoAgora != 500 ||
		svc.simulacao.Meses == nil || *svc.simulacao.Meses != 3 || svc.simulacao.TotalFatura != nil {
		t.Fatalf("serviço recebeu %q %+v", svc.ultimoUser, svc.simulacao)
	}

	rec = fazer(t, h, http.MethodPost, rotaSimular(), token, `{"`+segredoNoErro+`":1}`)
	if rec.Code != http.StatusBadRequest || strings.Contains(rec.Body.String(), segredoNoErro) {
		t.Fatalf("campo desconhecido: %d %s", rec.Code, rec.Body.String())
	}

	h, _ = servidorComFaturas(t, svc, false)
	if rec = fazer(t, h, http.MethodPost, rotaSimular(), "", `{}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem auth: %d", rec.Code)
	}

	h, token = servidorComFaturas(t, &faturaFalsa{erro: app.ErrCartaoAdicionalSemFatura}, true)
	rec = fazer(t, h, http.MethodPost, rotaSimular(), token, `{}`)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "cartao_adicional_sem_fatura_propria") {
		t.Fatalf("adicional: %d %s", rec.Code, rec.Body.String())
	}
}

// exigirCamposNoJSON confere o corpo cru: o campo some da resposta, o teste falha.
func exigirCamposNoJSON(t *testing.T, corpo string, trechos ...string) {
	t.Helper()
	for _, trecho := range trechos {
		if !strings.Contains(corpo, trecho) {
			t.Fatalf("resposta sem %s: %s", trecho, corpo)
		}
	}
}

func TestHX5RespostaDeCartaoTrazCamposNovos(t *testing.T) {
	pai, id := uuid.New(), uuid.New()
	portador, dias := "Ana", 3
	svc := &cartaoFalso{cartoes: []app.Cartao{{
		ID: id, Nome: "Ad", ParentCardID: &pai, HolderName: &portador, ClosingAlertDays: &dias,
	}}}
	h, token := servidorComCartoes(t, svc, true)
	campos := []string{`"parentCardId":"` + pai.String() + `"`, `"holderName":"Ana"`, `"closingAlertDays":3`}

	for _, rota := range []string{"/api/v1/cards", "/api/v1/cards/" + id.String()} {
		rec := fazer(t, h, http.MethodGet, rota, token, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: %d %s", rota, rec.Code, rec.Body.String())
		}
		exigirCamposNoJSON(t, rec.Body.String(), campos...)
	}

	rec := fazer(t, h, http.MethodPost, "/api/v1/cards", token,
		`{"name":"Ad","limit":100,"closingDay":5,"dueDay":12,"parentCardId":"`+pai.String()+`","holderName":"Ana","closingAlertDays":3}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST: %d %s", rec.Code, rec.Body.String())
	}
	exigirCamposNoJSON(t, rec.Body.String(), campos...)
}

func TestHX5RespostaDeFaturaTrazTotalDosAdicionais(t *testing.T) {
	svc := &faturaFalsa{faturas: []app.Fatura{{
		ID: uuid.New(), CartaoID: uuid.New(), Competencia: "2026-03", Status: "open",
		Total: 10000, TotalAdicionais: 2500,
	}}}
	h, token := servidorComFaturas(t, svc, true)
	rec := fazer(t, h, http.MethodGet, "/api/v1/cards/"+uuid.NewString()+"/invoices", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	exigirCamposNoJSON(t, rec.Body.String(), `"additionalCardsTotal":2500`)
}
