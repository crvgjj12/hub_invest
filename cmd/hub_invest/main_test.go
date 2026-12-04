package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

func TestEnderecoNaoLoopbackRecusado(t *testing.T) {
	for _, addr := range []string{"0.0.0.0:3333", ":3333", "192.168.0.10:3333"} {
		if err := run(addr); err == nil {
			t.Fatalf("%s deveria ser recusado", addr)
		}
	}
}

func TestRotasRespondem(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/health", nil)
	httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{}).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200", rec.Code)
	}
}

func TestMFASoDesligaEmDev(t *testing.T) {
	casos := []struct {
		nome      string
		hubEnv    string
		exigirMFA string
		querAAL2  bool
	}{
		{nome: "padrao sem env exige aal2", hubEnv: "", exigirMFA: "", querAAL2: true},
		{nome: "false sem HUB_ENV exige aal2", hubEnv: "", exigirMFA: "false", querAAL2: true},
		{nome: "false em prod exige aal2", hubEnv: "prod", exigirMFA: "false", querAAL2: true},
		{nome: "false em staging exige aal2", hubEnv: "staging", exigirMFA: "false", querAAL2: true},
		{nome: "false em dev desliga aal2", hubEnv: "dev", exigirMFA: "false", querAAL2: false},
		{nome: "true em dev exige aal2", hubEnv: "dev", exigirMFA: "true", querAAL2: true},
	}

	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			t.Setenv("SUPABASE_URL", "https://exemplo.supabase.co")
			t.Setenv("HUB_ENV", tc.hubEnv)
			t.Setenv("SUPABASE_EXIGIR_MFA", tc.exigirMFA)

			cfg, ok := lerAuthConfig()
			if !ok {
				t.Fatal("esperava configuracao ativa")
			}
			if cfg.RequireAAL2 != tc.querAAL2 {
				t.Fatalf("RequireAAL2 = %v, quer %v", cfg.RequireAAL2, tc.querAAL2)
			}
		})
	}
}
