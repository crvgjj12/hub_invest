package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// TestDefesasDeBordaNaApiENaSpa garante que o mux inteiro (API e SPA) sai
// com CSP e anti-clickjacking, não só as rotas /api/.
func TestDefesasDeBordaNaApiENaSpa(t *testing.T) {
	spa := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<!doctype html><div id=root></div>"))
	})

	mux := http.NewServeMux()
	mux.Handle("/api/", httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{}))
	mux.Handle("/", spa)
	h := httpapi.WithSecurityHeaders(false, mux)

	for _, caminho := range []string{"/", "/api/health"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333"+caminho, nil))

		for _, header := range []string{
			"Content-Security-Policy",
			"X-Frame-Options",
			"X-Content-Type-Options",
			"Referrer-Policy",
		} {
			if v := rec.Header().Get(header); v == "" {
				t.Errorf("%s: %s veio vazio", caminho, header)
			}
		}
		if v := rec.Header().Get("Content-Security-Policy"); !strings.Contains(v, "frame-ancestors 'none'") {
			t.Errorf("%s: CSP sem frame-ancestors 'none': %q", caminho, v)
		}
		if v := rec.Header().Get("X-Frame-Options"); v != "DENY" {
			t.Errorf("%s: X-Frame-Options = %q, quer DENY", caminho, v)
		}
	}
}
