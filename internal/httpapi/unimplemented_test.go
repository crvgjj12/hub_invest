package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// TestRotasSemImplementacaoRespondem501 prova o 501 do criterio de aceite,
// chamando o mux sem o middleware de autenticacao. Em producao o 401 vem
// antes, porque a autenticacao ainda nao existe (B02); este teste garante que
// o handler por baixo responde 501 e nao finge sucesso.
func TestRotasSemImplementacaoRespondem501(t *testing.T) {
	mux := http.NewServeMux()
	httpapi.HandlerFromMux(httpapi.New(), mux)
	const catID = "6f1c2d3e-4a5b-4c6d-8e7f-901a2b3c4d5e"

	casos := []struct {
		method string
		path   string
		temKey bool
	}{
		// Contas, categorias, transações, recorrências, privacidade e cartões já têm handler; as demais seguem stub.
		{http.MethodGet, "/api/v1/dashboard?competencia=2026-03", false},
		{http.MethodPost, "/api/v1/installments/preview", false},
		// HX3-00: orçamento e sazonais (contrato publicado, implementação nas HX3-01..08).
		// Mês e ack já têm handler (HX3-04); ano, preenchimento e modelo seguem stub.
		{http.MethodGet, "/api/v1/budgets/year?ano=2026", false},
		{http.MethodPost, "/api/v1/budgets/fill", false},
		{http.MethodGet, "/api/v1/budgets/2026-03/model-50-30-20", false},
		{http.MethodGet, "/api/v1/seasonal-expenses", false},
		{http.MethodPost, "/api/v1/seasonal-expenses", false},
		{http.MethodPatch, "/api/v1/seasonal-expenses/" + catID, false},
		{http.MethodDelete, "/api/v1/seasonal-expenses/" + catID, false},
		// HX4-00: contas a pagar e receber (contrato publicado, implementação nas HX4-01..09).
		{http.MethodGet, "/api/v1/bills?competencia=2026-03", false},
		{http.MethodPost, "/api/v1/bills/" + catID + "/pay", false},
		{http.MethodPost, "/api/v1/bills/" + catID + "/schedule", false},
		{http.MethodDelete, "/api/v1/bills/" + catID + "/schedule", false},
		{http.MethodPut, "/api/v1/bills/" + catID + "/charges", false},
		{http.MethodPut, "/api/v1/recurrences/" + catID + "/charges", false},
		// HX6-00: metas e reserva de emergência (contrato publicado, implementação nas HX6-01..08).
		{http.MethodGet, "/api/v1/goals", false},
		{http.MethodPost, "/api/v1/goals", false},
		{http.MethodGet, "/api/v1/goals/emergency-fund", false},
		{http.MethodPut, "/api/v1/goals/emergency-fund", false},
		{http.MethodGet, "/api/v1/goals/suggestions?competencia=2026-03", false},
		{http.MethodPatch, "/api/v1/goals/" + catID, false},
		{http.MethodDelete, "/api/v1/goals/" + catID, false},
		{http.MethodGet, "/api/v1/goals/" + catID + "/contributions", false},
		{http.MethodPost, "/api/v1/goals/" + catID + "/contributions", false},
		// HX12-00: extratos OFX/CSV e histórico (contrato publicado, implementação nas HX12-01..09).
		{http.MethodGet, "/api/v1/imports/profiles", false},
		{http.MethodPost, "/api/v1/imports/profiles", false},
		{http.MethodPatch, "/api/v1/imports/profiles/" + catID, false},
		{http.MethodDelete, "/api/v1/imports/profiles/" + catID, false},
		{http.MethodPost, "/api/v1/imports/preview", false},
		{http.MethodPost, "/api/v1/imports/confirm", false},
		{http.MethodGet, "/api/v1/imports/batches", false},
		{http.MethodPost, "/api/v1/imports/batches/" + catID + "/undo", false},
		{http.MethodGet, "/api/v1/history/months?from=2026-01&to=2026-03", false},
		{http.MethodGet, "/api/v1/history/months/2026-03/summary", false},
		// HX2-00: regras de categorização e duplicados (contrato publicado,
		// implementação nas HX2-01..04).
		{http.MethodGet, "/api/v1/category-rules", false},
		{http.MethodPost, "/api/v1/category-rules", false},
		{http.MethodGet, "/api/v1/category-rules/suggestions", false},
		{http.MethodPost, "/api/v1/category-rules/suggestions/dismiss", false},
		{http.MethodPatch, "/api/v1/category-rules/" + catID, false},
		{http.MethodDelete, "/api/v1/category-rules/" + catID, false},
		{http.MethodPost, "/api/v1/transactions/duplicate-check", false},
		// HX1-00: lançamentos+, centros de custo, tags e anexos (contrato
		// publicado, implementação nas HX1-01..06).
		{http.MethodGet, "/api/v1/cost-centers", false},
		{http.MethodPost, "/api/v1/cost-centers", false},
		{http.MethodPatch, "/api/v1/cost-centers/" + catID, false},
		{http.MethodDelete, "/api/v1/cost-centers/" + catID, false},
		{http.MethodGet, "/api/v1/tags", false},
		{http.MethodPost, "/api/v1/transactions/batch", false},
		{http.MethodGet, "/api/v1/transactions/" + catID + "/attachments", false},
		{http.MethodPost, "/api/v1/transactions/" + catID + "/attachments", false},
		{http.MethodGet, "/api/v1/transactions/" + catID + "/attachments/" + catID, false},
		{http.MethodDelete, "/api/v1/transactions/" + catID + "/attachments/" + catID, false},
		// Rotas com Idempotency-Key obrigatório: o gerador valida antes do
		// handler, então o header precisa vir para chegar ao 501.
		{http.MethodPost, "/api/v1/import/legacy", true},
	}
	for _, c := range casos {
		method, path := c.method, c.path
		req := httptest.NewRequest(method, "http://127.0.0.1:3333"+path, strings.NewReader("{}"))
		if c.temKey {
			req.Header.Set("Idempotency-Key", "chave-de-teste-1234567890")
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotImplemented {
			t.Errorf("%s %s = %d, quer 501", method, path, rec.Code)
			continue
		}
		if !strings.Contains(rec.Body.String(), "nao_implementado") {
			t.Errorf("%s %s: corpo sem codigo nao_implementado: %s", method, path, rec.Body.String())
		}
	}
}

// TestBudgetsYearNaoCaiNaRotaDeCompetencia (armadilha da HX3-00): /budgets/year
// e' a rota anual, nao uma competencia. Sem `ano` o wrapper dela responde 400
// (parametro obrigatorio), o que so' acontece se o mux escolheu GetBudgetYear.
func TestBudgetsYearNaoCaiNaRotaDeCompetencia(t *testing.T) {
	mux := http.NewServeMux()
	httpapi.HandlerFromMux(httpapi.New(), mux)

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/v1/budgets/year", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("GET /budgets/year sem ano = %d, quer 400 (corpo %s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "ano") {
		t.Errorf("400 sem citar o parametro ano: %s", rec.Body.String())
	}
}

// gravadorDeRotas anota qual metodo do contrato o mux chamou. Os stubs sao
// identicos (501), entao so o roteamento distingue pay de schedule.
type gravadorDeRotas struct {
	httpapi.ServerInterface
	chamou string
}

func (g *gravadorDeRotas) PayBill(w http.ResponseWriter, r *http.Request, id httpapi.Id) {
	g.chamou = "PayBill"
	w.WriteHeader(http.StatusNoContent)
}

func (g *gravadorDeRotas) ScheduleBill(w http.ResponseWriter, r *http.Request, id httpapi.Id) {
	g.chamou = "ScheduleBill"
	w.WriteHeader(http.StatusNoContent)
}

// TestBillsPayEScheduleComMesmoIDCaemEmHandlersDistintos (armadilha da HX4-00,
// secao 5): POST /bills/{id}/pay e POST /bills/{id}/schedule com o mesmo id nao
// podem cair no mesmo handler. Como os dois respondem 501, a prova e um
// servidor de teste que grava o metodo escolhido pelo mux.
func TestBillsPayEScheduleComMesmoIDCaemEmHandlersDistintos(t *testing.T) {
	const id = "6f1c2d3e-4a5b-4c6d-8e7f-901a2b3c4d5e"
	g := &gravadorDeRotas{}
	mux := http.NewServeMux()
	httpapi.HandlerFromMux(g, mux)

	for _, c := range []struct{ path, quer string }{
		{"/api/v1/bills/" + id + "/pay", "PayBill"},
		{"/api/v1/bills/" + id + "/schedule", "ScheduleBill"},
	} {
		g.chamou = ""
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3333"+c.path, strings.NewReader("{}"))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if g.chamou != c.quer {
			t.Errorf("POST %s caiu em %q, quer %q", c.path, g.chamou, c.quer)
		}
	}
}

// TestBillsSemCompetenciaNaoCaiNaLista (armadilha da HX4-00): GET /bills sem
// `competencia` responde 400 citando o parametro, o que so' acontece se o mux
// escolheu ListBills (o wrapper valida a query antes do handler).
func TestBillsSemCompetenciaNaoCaiNaLista(t *testing.T) {
	mux := http.NewServeMux()
	httpapi.HandlerFromMux(httpapi.New(), mux)

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/v1/bills", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("GET /bills sem competencia = %d, quer 400 (corpo %s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "competencia") {
		t.Errorf("400 sem citar o parametro competencia: %s", rec.Body.String())
	}
}

func (g *gravadorDeRotas) GetEmergencyFund(w http.ResponseWriter, r *http.Request) {
	g.chamou = "GetEmergencyFund"
	w.WriteHeader(http.StatusNoContent)
}

func (g *gravadorDeRotas) UpdateGoal(w http.ResponseWriter, r *http.Request, id httpapi.Id) {
	g.chamou = "UpdateGoal"
	w.WriteHeader(http.StatusNoContent)
}

// TestGoalsRotasLiteraisNaoCaemEmId (armadilha da HX6-00, secao 5):
// /goals/emergency-fund e /goals/suggestions nao podem cair em /goals/{id}.
func TestGoalsRotasLiteraisNaoCaemEmId(t *testing.T) {
	g := &gravadorDeRotas{}
	mux := http.NewServeMux()
	httpapi.HandlerFromMux(g, mux)

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/v1/goals/emergency-fund", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if g.chamou != "GetEmergencyFund" {
		t.Errorf("GET /goals/emergency-fund caiu em %q, quer GetEmergencyFund", g.chamou)
	}

	muxReal := http.NewServeMux()
	httpapi.HandlerFromMux(httpapi.New(), muxReal)
	reqSug := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/v1/goals/suggestions", nil)
	recSug := httptest.NewRecorder()
	muxReal.ServeHTTP(recSug, reqSug)
	if recSug.Code != http.StatusBadRequest {
		t.Fatalf("GET /goals/suggestions sem competencia = %d, quer 400 (corpo %s)", recSug.Code, recSug.Body.String())
	}
	if !strings.Contains(recSug.Body.String(), "competencia") {
		t.Errorf("400 sem citar o parametro competencia: %s", recSug.Body.String())
	}
}
