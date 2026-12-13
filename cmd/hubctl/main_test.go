package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

func TestHubctlAceitarPoolerValidacoes(t *testing.T) {
	caPath := filepath.Join(t.TempDir(), "ca.pem")
	// CA ficticia valida em formato PEM para passar da leitura/parse antes de conectar.
	caPEM := gerarCertParaTeste(t)
	if err := os.WriteFile(caPath, caPEM, 0o600); err != nil {
		t.Fatal(err)
	}

	comandos := []struct {
		nome string
		fn   func(context.Context, []string) error
	}{
		{"migrate", cmdMigrate},
		{"status", cmdStatus},
		{"check", cmdCheck},
	}

	t.Run("recusa host comum", func(t *testing.T) {
		dsn := "postgres://user_secret:pass_secret@db.comum.local:5432/hub?sslmode=verify-full"
		for _, cmd := range comandos {
			t.Setenv("TEST_HUBCTL_DSN", dsn)
			err := cmd.fn(context.Background(), []string{"--dsn-env", "TEST_HUBCTL_DSN", "--ca-file", caPath, "--aceitar-pooler"})
			if err == nil {
				t.Fatalf("%s: aceitou host comum com --aceitar-pooler", cmd.nome)
			}
			msg := err.Error()
			if !strings.Contains(msg, ".pooler.supabase.com") {
				t.Fatalf("%s: erro inesperado %q", cmd.nome, msg)
			}
			if strings.Contains(msg, "db.comum.local") || strings.Contains(msg, "user_secret") || strings.Contains(msg, "pass_secret") {
				t.Fatalf("%s: erro vazou dados sensiveis: %q", cmd.nome, msg)
			}
		}
	})

	t.Run("recusa sslmode diferente de verify-full", func(t *testing.T) {
		dsn := "postgres://u:s@aws-0-sa-east-1.pooler.supabase.com:5432/hub?sslmode=verify-ca"
		for _, cmd := range comandos {
			t.Setenv("TEST_HUBCTL_DSN", dsn)
			err := cmd.fn(context.Background(), []string{"--dsn-env", "TEST_HUBCTL_DSN", "--ca-file", caPath, "--aceitar-pooler"})
			if !errors.Is(err, store.ErrTLSRequired) {
				t.Fatalf("%s: erro = %v, quer ErrTLSRequired", cmd.nome, err)
			}
		}
	})

	t.Run("recusa porta 6543 para migration", func(t *testing.T) {
		dsn := "postgres://u:s@aws-0-sa-east-1.pooler.supabase.com:6543/hub?sslmode=verify-full"
		for _, cmd := range comandos[:2] { // migrate e status
			t.Setenv("TEST_HUBCTL_DSN", dsn)
			err := cmd.fn(context.Background(), []string{"--dsn-env", "TEST_HUBCTL_DSN", "--ca-file", caPath, "--aceitar-pooler"})
			if err == nil {
				t.Fatalf("%s: aceitou porta 6543", cmd.nome)
			}
			if !strings.Contains(err.Error(), "6543") {
				t.Fatalf("%s: erro inesperado %q", cmd.nome, err.Error())
			}
		}
	})
}

func gerarCertParaTeste(t *testing.T) []byte {
	t.Helper()
	chave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test-ca"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		IsCA:         true,
		KeyUsage:     x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &chave.PublicKey, chave)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}
