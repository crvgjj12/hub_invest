package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/store"
)

func TestHubctlRecusaSSLModeDiferenteDeVerifyFull(t *testing.T) {
	caPath := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(caPath, []byte("nao-usado-antes-da-validacao"), 0o600); err != nil {
		t.Fatal(err)
	}

	dsns := []struct {
		nome string
		dsn  string
	}{
		{"sem sslmode", "postgres://u:s@127.0.0.1:5432/hub"},
		{"disable", "postgres://u:s@127.0.0.1:5432/hub?sslmode=disable"},
		{"allow", "postgres://u:s@127.0.0.1:5432/hub?sslmode=allow"},
		{"prefer", "postgres://u:s@127.0.0.1:5432/hub?sslmode=prefer"},
		{"require", "postgres://u:s@127.0.0.1:5432/hub?sslmode=require"},
		{"verify-ca", "postgres://u:s@127.0.0.1:5432/hub?sslmode=verify-ca"},
		{"kv disable", "host=127.0.0.1 port=5432 dbname=hub user=u password=s sslmode=disable"},
	}

	comandos := []struct {
		nome string
		fn   func(context.Context, []string) error
	}{
		{"migrate", cmdMigrate},
		{"status", cmdStatus},
		{"check", cmdCheck},
	}

	for _, cmd := range comandos {
		for _, tc := range dsns {
			t.Run(cmd.nome+"/"+tc.nome, func(t *testing.T) {
				t.Setenv("TEST_HUBCTL_DSN", tc.dsn)
				err := cmd.fn(context.Background(), []string{"--dsn-env", "TEST_HUBCTL_DSN", "--ca-file", caPath})
				if !errors.Is(err, store.ErrTLSRequired) {
					t.Fatalf("%s (%s): erro = %v, quer ErrTLSRequired", cmd.nome, tc.nome, err)
				}
			})
		}
	}
}
