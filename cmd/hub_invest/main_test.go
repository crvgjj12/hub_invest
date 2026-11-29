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
