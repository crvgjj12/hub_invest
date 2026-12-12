package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const chaveFicticia = "chave-service-role-ficticia"

func novoRemovedorTeste(t *testing.T, url string) RemovedorDeLogin {
	t.Helper()
	r, err := NovoRemovedorDeLogin(url, chaveFicticia, nil)
	if err != nil {
		t.Fatalf("novo removedor: %v", err)
	}
	return r
}

func TestRemoverLoginStatus(t *testing.T) {
	casos := []struct {
		nome    string
		status  int
		querErr bool
	}{
		{"204 removido", http.StatusNoContent, false},
		{"404 ja removido", http.StatusNotFound, false},
		{"500 falha", http.StatusInternalServerError, true},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodDelete {
					t.Errorf("método = %s", r.Method)
				}
				if got := r.Header.Get("apikey"); got != chaveFicticia {
					t.Errorf("apikey ausente ou errada")
				}
				w.WriteHeader(tc.status)
			}))
			defer srv.Close()

			err := novoRemovedorTeste(t, srv.URL).RemoverLogin(context.Background(),
				"11111111-1111-1111-1111-111111111111")
			if tc.querErr != (err != nil) {
				t.Fatalf("err = %v, querErr = %v", err, tc.querErr)
			}
			if err != nil && strings.Contains(err.Error(), chaveFicticia) {
				t.Fatal("erro vazou a chave")
			}
		})
	}
}

func TestRemoverLoginNaoSegueRedirecionamento(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, r.URL.Path+"/outro", http.StatusTemporaryRedirect)
	}))
	defer srv.Close()

	err := novoRemovedorTeste(t, srv.URL).RemoverLogin(context.Background(),
		"11111111-1111-1111-1111-111111111111")
	if err == nil {
		t.Fatal("3xx deveria falhar sem seguir o redirecionamento")
	}
}

func TestRemoverLoginPrazoEstourado(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	err := novoRemovedorTeste(t, srv.URL).RemoverLogin(ctx,
		"11111111-1111-1111-1111-111111111111")
	if err == nil {
		t.Fatal("prazo estourado deveria devolver erro")
	}
}

func TestNovoRemovedorExigeHTTPSForaDeLoopback(t *testing.T) {
	if _, err := NovoRemovedorDeLogin("http://exemplo.supabase.co", chaveFicticia, nil); err == nil {
		t.Fatal("http remoto deveria ser recusado")
	}
}
