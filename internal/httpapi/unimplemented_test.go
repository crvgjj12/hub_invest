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

	casos := []struct {
		method string
		path   string
		temKey bool
	}{
		// Contas, categorias e transações já têm handler; as demais seguem stub.
		{http.MethodGet, "/api/v1/recurrences", false},
		{http.MethodGet, "/api/v1/dashboard?competencia=2026-03", false},
		{http.MethodPost, "/api/v1/installments/preview", false},
		{http.MethodGet, "/api/v1/cards", false},
		// Rotas com Idempotency-Key obrigatório: o gerador valida antes do
		// handler, então o header precisa vir para chegar ao 501.
		{http.MethodPost, "/api/v1/import/legacy", true},
		{http.MethodGet, "/api/v1/privacy/export", true},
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
