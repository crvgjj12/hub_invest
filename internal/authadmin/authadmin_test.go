package authadmin

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	idTitular = "11111111-1111-1111-1111-111111111111"
	chaveFake = "chave-service-role-de-teste-nao-real"
)

// servidorAdmin simula a Admin API e registra a última requisição recebida.
func servidorAdmin(t *testing.T, status int) (*httptest.Server, *http.Request) {
	t.Helper()
	var ultima http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ultima = *r
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	return srv, &ultima
}

func novoComLog(t *testing.T, base string) (*Cliente, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, nil))
	c, err := Novo(base, chaveFake, nil, log)
	if err != nil {
		t.Fatalf("Novo: %v", err)
	}
	return c, &buf
}

func TestApagarUsuarioChamaAdminAPIComChaveNoServidor(t *testing.T) {
	srv, ultima := servidorAdmin(t, http.StatusOK)
	c, _ := novoComLog(t, srv.URL)

	if err := c.ApagarUsuario(context.Background(), idTitular); err != nil {
		t.Fatalf("ApagarUsuario: %v", err)
	}
	if ultima.Method != http.MethodDelete {
		t.Errorf("método = %s, esperado DELETE", ultima.Method)
	}
	if ultima.URL.Path != "/auth/v1/admin/users/"+idTitular {
		t.Errorf("caminho = %s", ultima.URL.Path)
	}
	if got := ultima.Header.Get("Authorization"); got != "Bearer "+chaveFake {
		t.Errorf("Authorization ausente ou errado")
	}
}

func TestApagarUsuarioNaoLogaChaveNemIDBruto(t *testing.T) {
	srv, _ := servidorAdmin(t, http.StatusNoContent)
	c, buf := novoComLog(t, srv.URL)

	if err := c.ApagarUsuario(context.Background(), idTitular); err != nil {
		t.Fatalf("ApagarUsuario: %v", err)
	}
	saida := buf.String()
	if strings.Contains(saida, chaveFake) {
		t.Errorf("log vazou a chave service_role: %s", saida)
	}
	if strings.Contains(saida, idTitular) {
		t.Errorf("log vazou o id bruto do titular: %s", saida)
	}
	if !strings.Contains(saida, "evento=apagar_auth_user") {
		t.Errorf("auditoria ausente: %s", saida)
	}
}

func TestApagarUsuario404EIdempotente(t *testing.T) {
	srv, _ := servidorAdmin(t, http.StatusNotFound)
	c, _ := novoComLog(t, srv.URL)
	if err := c.ApagarUsuario(context.Background(), idTitular); err != nil {
		t.Fatalf("404 deveria ser já removido, veio erro: %v", err)
	}
}

func TestApagarUsuarioErroHTTPFalha(t *testing.T) {
	srv, _ := servidorAdmin(t, http.StatusInternalServerError)
	c, _ := novoComLog(t, srv.URL)
	if err := c.ApagarUsuario(context.Background(), idTitular); err == nil {
		t.Fatal("status 500 deveria devolver erro")
	}
}

func TestApagarUsuarioRecusaIDNaoUUID(t *testing.T) {
	srv, ultima := servidorAdmin(t, http.StatusOK)
	c, _ := novoComLog(t, srv.URL)
	err := c.ApagarUsuario(context.Background(), "../../admin")
	if err != ErrUUIDInvalido {
		t.Fatalf("esperado ErrUUIDInvalido, veio %v", err)
	}
	if ultima.Method != "" {
		t.Error("requisição saiu mesmo com id inválido")
	}
}

func TestNovoRecusaHTTPRemoto(t *testing.T) {
	if _, err := Novo("http://supabase.exemplo.com", chaveFake, nil, nil); err == nil {
		t.Fatal("http remoto deveria ser recusado")
	}
	if _, err := Novo("https://projeto.supabase.co", "", nil, nil); err == nil {
		t.Fatal("chave vazia deveria ser recusada")
	}
}
