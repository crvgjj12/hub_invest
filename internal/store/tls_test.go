package store_test

import (
	"context"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/store"
)

// TestTLSVerifyFullAceitaCertificadoValido prova que a CA certa conecta.
func TestTLSVerifyFullAceitaCertificadoValido(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	pool, err := store.NewPool(ctx, store.Config{
		ConnectionString: amb.dsnComPapel(t, "hub_app", senhaApp),
		RootCertPEM:      amb.rootPEM,
		MaxConns:         2,
	})
	if err != nil {
		t.Fatalf("conexão verify-full com CA correta falhou: %v", err)
	}
	defer pool.Close()

	var ok string
	if err := pool.QueryRow(ctx, "select current_user").Scan(&ok); err != nil {
		t.Fatalf("query: %v", err)
	}
	if ok != "hub_app" {
		t.Fatalf("current_user = %q, quer hub_app", ok)
	}
}

// TestTLSSemRootCertRecusa prova que sem CA não há conexão: não existe caminho
// "confia em qualquer certificado".
func TestTLSSemRootCertRecusa(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)

	_, err := store.NewPool(ctx, store.Config{
		ConnectionString: amb.dsnComPapel(t, "hub_app", senhaApp),
		RootCertPEM:      nil,
	})
	if err == nil {
		t.Fatal("conectou sem CA: deveria recusar")
	}
	if !isErr(err, store.ErrNoRootCert) {
		t.Fatalf("erro inesperado: %v (esperava ErrNoRootCert)", err)
	}
}

// TestTLSCARecusadaCertifica prova que a CA errada é recusada pelo servidor.
func TestTLSCARecusadaCertifica(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)

	// Outra CA qualquer, válida em formato, mas não a do servidor.
	outraCA := gerarCAFicticia(t)

	_, err := store.NewPool(ctx, store.Config{
		ConnectionString: amb.dsnComPapel(t, "hub_app", senhaApp),
		RootCertPEM:      outraCA,
	})
	if err == nil {
		t.Fatal("conectou com CA de outro servidor: deveria recusar")
	}
}

// TestTLSCARecusaFormatoInvalido prova que CA malformada nem tenta conectar.
func TestTLSCARecusaFormatoInvalido(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)

	_, err := store.NewPool(ctx, store.Config{
		ConnectionString: amb.dsnComPapel(t, "hub_app", senhaApp),
		RootCertPEM:      []byte("isto nao e um certificado"),
	})
	if err == nil {
		t.Fatal("aceitou CA malformada")
	}
	if !isErr(err, store.ErrBadRootCert) {
		t.Fatalf("erro inesperado: %v (esperava ErrBadRootCert)", err)
	}
}

// TestTLSSemSSLModeRecusa prova que a connection string sem sslmode é recusada
// antes de qualquer conexão.
func TestTLSSemSSLModeRecusa(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)

	dsnSemTLS := "postgres://hub_app:senha@127.0.0.1:1/hub_test?sslmode=disable"
	_, err := store.NewPool(ctx, store.Config{
		ConnectionString: dsnSemTLS,
		RootCertPEM:      amb.rootPEM,
	})
	if err == nil {
		t.Fatal("aceitou sslmode=disable")
	}
	if !isErr(err, store.ErrTLSRequired) {
		t.Fatalf("erro inesperado: %v (esperava ErrTLSRequired)", err)
	}
}

// TestErroNaoVazaConnectionString é o critério de segurança: a mensagem de
// falha não pode conter usuário, senha, host ou o texto da DSN.
func TestErroNaoVazaConnectionString(t *testing.T) {
	ctx := context.Background()

	// DSN com senha reconhecível e host inexistente.
	dsn := "postgres://usuario_segredo:senha_super_segredo@127.0.0.1:1/hub_test?sslmode=verify-full&connect_timeout=1"

	_, err := store.NewPool(ctx, store.Config{
		ConnectionString: dsn,
		RootCertPEM:      certDeTeste(t),
	})
	if err == nil {
		t.Fatal("conectou em endereço inexistente")
	}

	msg := err.Error()
	for _, proibido := range []string{"senha_super_segredo", "usuario_segredo", "127.0.0.1:1"} {
		if containsStr(msg, proibido) {
			t.Errorf("mensagem de erro vazou %q: %s", proibido, msg)
		}
	}
}

func isErr(err error, alvo error) bool {
	for err != nil {
		if err == alvo {
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

func containsStr(h, n string) bool {
	for i := 0; i+len(n) <= len(h); i++ {
		if h[i:i+len(n)] == n {
			return true
		}
	}
	return false
}
