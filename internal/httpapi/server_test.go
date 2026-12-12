package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func do(t *testing.T, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	NewHandler(New(), Opcoes{}).ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	rec := do(t, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatalf("corpo inesperado: %s", rec.Body.String())
	}
}

func TestPublicConfigAusente(t *testing.T) {
	t.Setenv("SUPABASE_URL", "")
	t.Setenv("SUPABASE_ANON_KEY", "")

	rec := do(t, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/config/public", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, quer 503", rec.Code)
	}
}

func TestPublicConfigSoOPublico(t *testing.T) {
	t.Setenv("SUPABASE_URL", "https://exemplo.supabase.co")
	t.Setenv("SUPABASE_ANON_KEY", "chave-anon-ficticia")

	rec := do(t, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/config/public", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200", rec.Code)
	}
	body := rec.Body.String()
	for _, proibido := range []string{"service_role", "postgres://", "password"} {
		if strings.Contains(body, proibido) {
			t.Fatalf("corpo contém %q: %s", proibido, body)
		}
	}
}

func TestPublicConfigInformaRemocaoDeLogin(t *testing.T) {
	t.Setenv("SUPABASE_URL", "https://exemplo.supabase.co")
	t.Setenv("SUPABASE_ANON_KEY", "chave-anon-ficticia")

	for _, ativo := range []bool{true, false} {
		rec := httptest.NewRecorder()
		NewHandler(New().ComRemocaoDeLogin(ativo), Opcoes{}).ServeHTTP(rec,
			httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/config/public", nil))
		esperado := `"loginRemoval":false`
		if ativo {
			esperado = `"loginRemoval":true`
		}
		if !strings.Contains(rec.Body.String(), esperado) {
			t.Fatalf("loginRemoval=%v: corpo %s", ativo, rec.Body.String())
		}
	}
}

func TestHostEstranhoRecusado(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://evil.example/api/health", nil)
	req.Host = "evil.example"

	rec := do(t, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, quer 403", rec.Code)
	}
}

func TestOriginEstranhoRecusado(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/health", nil)
	req.Header.Set("Origin", "https://evil.example")

	rec := do(t, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, quer 403", rec.Code)
	}
}

func TestOriginLocalAceito(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/health", nil)
	req.Header.Set("Origin", "http://127.0.0.1:3333")

	rec := do(t, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200", rec.Code)
	}
}
