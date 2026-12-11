package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

func do(t *testing.T, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, "http://127.0.0.1:3333"+path, strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{}).ServeHTTP(rec, req)
	return rec
}

// rotasDeDados lista toda rota /api/v1 publicada no contrato.
func rotasDeDados() [][2]string {
	return [][2]string{
		{http.MethodGet, "/api/v1/accounts"},
		{http.MethodPost, "/api/v1/accounts"},
		{http.MethodGet, "/api/v1/accounts/11111111-1111-1111-1111-111111111111"},
		{http.MethodPatch, "/api/v1/accounts/11111111-1111-1111-1111-111111111111"},
		{http.MethodDelete, "/api/v1/accounts/11111111-1111-1111-1111-111111111111"},
		{http.MethodGet, "/api/v1/categories"},
		{http.MethodPost, "/api/v1/categories"},
		{http.MethodGet, "/api/v1/categories/11111111-1111-1111-1111-111111111111"},
		{http.MethodPatch, "/api/v1/categories/11111111-1111-1111-1111-111111111111"},
		{http.MethodDelete, "/api/v1/categories/11111111-1111-1111-1111-111111111111"},
		{http.MethodGet, "/api/v1/transactions"},
		{http.MethodPost, "/api/v1/transactions"},
		{http.MethodGet, "/api/v1/transactions/11111111-1111-1111-1111-111111111111"},
		{http.MethodPatch, "/api/v1/transactions/11111111-1111-1111-1111-111111111111"},
		{http.MethodDelete, "/api/v1/transactions/11111111-1111-1111-1111-111111111111"},
		{http.MethodGet, "/api/v1/cards"},
		{http.MethodPost, "/api/v1/cards"},
		{http.MethodGet, "/api/v1/cards/11111111-1111-1111-1111-111111111111"},
		{http.MethodPatch, "/api/v1/cards/11111111-1111-1111-1111-111111111111"},
		{http.MethodDelete, "/api/v1/cards/11111111-1111-1111-1111-111111111111"},
		{http.MethodGet, "/api/v1/cards/11111111-1111-1111-1111-111111111111/best-purchase-day"},
		{http.MethodGet, "/api/v1/cards/11111111-1111-1111-1111-111111111111/invoices"},
		{http.MethodPost, "/api/v1/cards/11111111-1111-1111-1111-111111111111/invoices/2026-03/pay"},
		{http.MethodGet, "/api/v1/cards/closing-alerts"},
		{http.MethodPost, "/api/v1/cards/11111111-1111-1111-1111-111111111111/invoices/2026-03/simulate"},
		{http.MethodGet, "/api/v1/recurrences"},
		{http.MethodPost, "/api/v1/recurrences"},
		{http.MethodGet, "/api/v1/recurrences/11111111-1111-1111-1111-111111111111"},
		{http.MethodPatch, "/api/v1/recurrences/11111111-1111-1111-1111-111111111111"},
		{http.MethodDelete, "/api/v1/recurrences/11111111-1111-1111-1111-111111111111"},
		{http.MethodPost, "/api/v1/recurrences/11111111-1111-1111-1111-111111111111/confirm"},
		{http.MethodPost, "/api/v1/installments/preview"},
		{http.MethodPost, "/api/v1/installments"},
		{http.MethodDelete, "/api/v1/installments/11111111-1111-1111-1111-111111111111"},
		{http.MethodGet, "/api/v1/dashboard"},
		{http.MethodPost, "/api/v1/import/legacy"},
		{http.MethodPost, "/api/v1/import/legacy/commit"},
		{http.MethodGet, "/api/v1/privacy/export"},
		{http.MethodDelete, "/api/v1/privacy/account"},
		{http.MethodGet, "/api/v1/budgets?competencia=2026-03"},
		{http.MethodGet, "/api/v1/budgets/year?ano=2026"},
		{http.MethodPost, "/api/v1/budgets/fill"},
		{http.MethodGet, "/api/v1/budgets/2026-03/model-50-30-20"},
		{http.MethodPut, "/api/v1/budgets/2026-03/11111111-1111-1111-1111-111111111111"},
		{http.MethodDelete, "/api/v1/budgets/2026-03/11111111-1111-1111-1111-111111111111"},
		{http.MethodPost, "/api/v1/budgets/2026-03/11111111-1111-1111-1111-111111111111/ack"},
		{http.MethodGet, "/api/v1/seasonal-expenses"},
		{http.MethodPost, "/api/v1/seasonal-expenses"},
		{http.MethodPatch, "/api/v1/seasonal-expenses/11111111-1111-1111-1111-111111111111"},
		{http.MethodDelete, "/api/v1/seasonal-expenses/11111111-1111-1111-1111-111111111111"},
		{http.MethodGet, "/api/v1/bills?competencia=2026-03"},
		{http.MethodPost, "/api/v1/bills/11111111-1111-1111-1111-111111111111/pay"},
		{http.MethodPost, "/api/v1/bills/11111111-1111-1111-1111-111111111111/schedule"},
		{http.MethodDelete, "/api/v1/bills/11111111-1111-1111-1111-111111111111/schedule"},
		{http.MethodPut, "/api/v1/bills/11111111-1111-1111-1111-111111111111/charges"},
		{http.MethodPut, "/api/v1/recurrences/11111111-1111-1111-1111-111111111111/charges"},
		{http.MethodGet, "/api/v1/goals"},
		{http.MethodPost, "/api/v1/goals"},
		{http.MethodGet, "/api/v1/goals/emergency-fund"},
		{http.MethodPut, "/api/v1/goals/emergency-fund"},
		{http.MethodGet, "/api/v1/goals/suggestions?competencia=2026-03"},
		{http.MethodPatch, "/api/v1/goals/11111111-1111-1111-1111-111111111111"},
		{http.MethodDelete, "/api/v1/goals/11111111-1111-1111-1111-111111111111"},
		{http.MethodGet, "/api/v1/goals/11111111-1111-1111-1111-111111111111/contributions"},
		{http.MethodPost, "/api/v1/goals/11111111-1111-1111-1111-111111111111/contributions"},
		{http.MethodGet, "/api/v1/category-rules"},
		{http.MethodPost, "/api/v1/category-rules"},
		{http.MethodPatch, "/api/v1/category-rules/11111111-1111-1111-1111-111111111111"},
		{http.MethodDelete, "/api/v1/category-rules/11111111-1111-1111-1111-111111111111"},
		{http.MethodGet, "/api/v1/category-rules/suggestions"},
		{http.MethodPost, "/api/v1/category-rules/suggestions/dismiss"},
		{http.MethodPost, "/api/v1/transactions/duplicate-check"},
	}
}

// TestTodaRotaDeDadosExigeAutenticacao prova que nenhuma rota vaza dado sem
// login: até a B02 existir, toda rota /api/v1 responde 401.
func TestTodaRotaDeDadosExigeAutenticacao(t *testing.T) {
	for _, rota := range rotasDeDados() {
		method, path := rota[0], rota[1]
		rec := do(t, method, path)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s = %d, quer 401", method, path, rec.Code)
			continue
		}
		// A resposta também tem que estar no formato único de erro.
		var e httpapi.Error
		if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
			t.Errorf("%s %s: corpo não é Error: %v", method, path, err)
			continue
		}
		if e.Error.Code == "" {
			t.Errorf("%s %s: erro sem código", method, path)
		}
	}
}

// TestContratoTemTodasAsRotas garante que o teste acima não fica devendo
// nenhuma rota publicada no contrato. 72 rotas /api/v1 (mais health e config).
func TestContratoTemTodasAsRotas(t *testing.T) {
	if n := len(rotasDeDados()); n != 72 {
		t.Fatalf("esperava 72 rotas de dados, achei %d", n)
	}
}

func TestRotasDeServicoSaoPublicas(t *testing.T) {
	// health e config não são versionadas e não pedem login.
	if rec := do(t, http.MethodGet, "/api/health"); rec.Code != http.StatusOK {
		t.Errorf("health = %d, quer 200", rec.Code)
	}
}

func TestErroTemFormatoUnico(t *testing.T) {
	rec := do(t, http.MethodGet, "/api/v1/accounts")
	body := rec.Body.String()
	for _, campo := range []string{`"error"`, `"code"`, `"message"`} {
		if !strings.Contains(body, campo) {
			t.Errorf("erro sem %s: %s", campo, body)
		}
	}
}
