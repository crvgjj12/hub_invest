package main

import (
	"errors"
	"testing"
)

func TestDefaultAddrSempreLoopback(t *testing.T) {
	t.Setenv("HUB_PORT", "")
	if got := defaultAddr(); got != "127.0.0.1:3333" {
		t.Fatalf("padrao = %q, quer 127.0.0.1:3333", got)
	}
	t.Setenv("HUB_PORT", "4444")
	if got := defaultAddr(); got != "127.0.0.1:4444" {
		t.Fatalf("com HUB_PORT = %q, quer 127.0.0.1:4444", got)
	}
}

func TestRunRecusaEscutaForaDeLoopback(t *testing.T) {
	for _, addr := range []string{"0.0.0.0:3333", "192.168.0.10:3333", "example.com:80"} {
		if err := run(addr); !errors.Is(err, errNotLoopback) {
			t.Errorf("run(%q) = %v, quer errNotLoopback", addr, err)
		}
	}
	if err := run("sem-porta"); err == nil || errors.Is(err, errNotLoopback) {
		t.Errorf("endereco malformado deve dar erro de parse, veio %v", err)
	}
}

func TestSemDatabaseURLNaoAbreBanco(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if pool := abrirBancoSeConfigurado(); pool != nil {
		pool.Close()
		t.Fatal("sem DATABASE_URL o pool deve ser nil")
	}
}

func TestDatabaseURLInvalidaNaoAbreBanco(t *testing.T) {
	t.Setenv("DATABASE_URL", "isto-nao-e-uma-url-de-postgres://%%")
	if pool := abrirBancoSeConfigurado(); pool != nil {
		pool.Close()
		t.Fatal("URL invalida deve resultar em pool nil, sem panico")
	}
}

func TestConfigurarAuthSemSupabaseURLNaoCriaVerificador(t *testing.T) {
	t.Setenv("SUPABASE_URL", "")
	cfg := configurarAuth()
	if cfg.Verifier != nil {
		t.Fatal("sem SUPABASE_URL o verificador deve ser nil (rotas respondem 401)")
	}
	if cfg.Limiter == nil {
		t.Fatal("o limitador de tentativas deve existir mesmo sem auth")
	}
}

func TestConfigurarAuthComSupabaseURLCriaVerificador(t *testing.T) {
	t.Setenv("SUPABASE_URL", "https://exemplo.supabase.test/")
	cfg := configurarAuth()
	if cfg.Verifier == nil || cfg.Limiter == nil {
		t.Fatal("com SUPABASE_URL deve haver verificador e limitador")
	}
}

func TestLerAuthConfigMFAeAudiencia(t *testing.T) {
	t.Setenv("SUPABASE_URL", "https://exemplo.supabase.test/")
	t.Setenv("SUPABASE_AUDIENCE", "")
	t.Setenv("SUPABASE_EXIGIR_MFA", "")
	t.Setenv("HUB_ENV", "")

	cfg, ok := lerAuthConfig()
	if !ok || cfg.Issuer != "https://exemplo.supabase.test/auth/v1" || cfg.Audience != "authenticated" || !cfg.RequireAAL2 {
		t.Fatalf("padrao inesperado: ok=%v cfg=%+v", ok, cfg)
	}

	// MFA=false fora de dev e' ignorado: nunca afrouxa em producao.
	t.Setenv("SUPABASE_EXIGIR_MFA", "false")
	if cfg, _ := lerAuthConfig(); !cfg.RequireAAL2 {
		t.Fatal("SUPABASE_EXIGIR_MFA=false fora de dev nao pode desligar aal2")
	}

	t.Setenv("HUB_ENV", " DEV ")
	if cfg, _ := lerAuthConfig(); cfg.RequireAAL2 {
		t.Fatal("em dev, MFA=false deve desligar aal2")
	}

	t.Setenv("SUPABASE_AUDIENCE", "minha-aud")
	if cfg, _ := lerAuthConfig(); cfg.Audience != "minha-aud" {
		t.Fatalf("audiencia = %q", cfg.Audience)
	}
}
