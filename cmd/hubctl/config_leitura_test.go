package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLerDSNPorVariavelDeAmbiente(t *testing.T) {
	t.Setenv("TEST_HUBCTL_DSN_OK", "postgres://u:s@h/db?sslmode=verify-full")
	got, err := lerDSN("TEST_HUBCTL_DSN_OK")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if got != "postgres://u:s@h/db?sslmode=verify-full" {
		t.Fatalf("dsn = %q", got)
	}
}

func TestLerDSNRecusaVariavelVazia(t *testing.T) {
	t.Setenv("TEST_HUBCTL_DSN_VAZIA", "")
	_, err := lerDSN("TEST_HUBCTL_DSN_VAZIA")
	if err == nil || !strings.Contains(err.Error(), "vazia") {
		t.Fatalf("erro = %v, quer mensagem de variavel vazia", err)
	}
	// a mensagem nomeia a variavel, nunca um valor
	if !strings.Contains(err.Error(), "TEST_HUBCTL_DSN_VAZIA") {
		t.Fatalf("erro deve nomear a variavel: %v", err)
	}
}

func TestLerDSNSemTerminalExigeDsnEnv(t *testing.T) {
	stdinSemTerminal(t)
	_, err := lerDSN("")
	if err == nil || !strings.Contains(err.Error(), "--dsn-env") {
		t.Fatalf("erro = %v, quer orientacao para --dsn-env", err)
	}
}

func TestLerCAPrecedenciaFlagSobreVariavel(t *testing.T) {
	dir := t.TempDir()
	daFlag := filepath.Join(dir, "flag.pem")
	daEnv := filepath.Join(dir, "env.pem")
	if err := os.WriteFile(daFlag, []byte("CA-FLAG"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(daEnv, []byte("CA-ENV"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HUB_DB_CA_FILE", daEnv)

	got, err := lerCA(daFlag)
	if err != nil || string(got) != "CA-FLAG" {
		t.Fatalf("com flag: got=%q err=%v, quer CA-FLAG", got, err)
	}
	got, err = lerCA("")
	if err != nil || string(got) != "CA-ENV" {
		t.Fatalf("sem flag: got=%q err=%v, quer CA-ENV (HUB_DB_CA_FILE)", got, err)
	}
}

func TestLerCAErros(t *testing.T) {
	t.Setenv("HUB_DB_CA_FILE", "")
	if _, err := lerCA(""); err == nil || !strings.Contains(err.Error(), "--ca-file") {
		t.Fatalf("sem caminho: erro = %v, quer orientacao para --ca-file", err)
	}
	inexistente := filepath.Join(t.TempDir(), "nao-existe.pem")
	_, err := lerCA(inexistente)
	if err == nil || !strings.Contains(err.Error(), "ler CA") {
		t.Fatalf("arquivo inexistente: erro = %v, quer 'ler CA'", err)
	}
}

func TestExigirSSLVerifyFullAceitaSoVerifyFull(t *testing.T) {
	aceitos := []string{
		"postgres://u:s@h/db?sslmode=verify-full",
		"postgres://u:s@h/db?sslmode=VERIFY-FULL",
		"host=h dbname=db sslmode='verify-full'",
	}
	for _, dsn := range aceitos {
		if err := exigirSSLVerifyFull(dsn); err != nil {
			t.Errorf("%q deveria passar: %v", dsn, err)
		}
	}
	if err := exigirSSLVerifyFull("postgres://u:s@h/db?sslmode=require"); err == nil {
		t.Error("require deveria ser recusado")
	}
}

func TestComandosFalhamAntesDeConectarSemDsnOuCA(t *testing.T) {
	t.Setenv("HUB_DB_CA_FILE", "")
	t.Setenv("TEST_HUBCTL_DSN_VF", "postgres://u:s@127.0.0.1:1/db?sslmode=verify-full")
	t.Setenv("TEST_HUBCTL_DSN_VAZIA2", "")

	comandos := map[string]func(context.Context, []string) error{
		"migrate": cmdMigrate, "status": cmdStatus, "check": cmdCheck,
	}
	for nome, fn := range comandos {
		t.Run(nome+"/dsn vazia", func(t *testing.T) {
			err := fn(context.Background(), []string{"--dsn-env", "TEST_HUBCTL_DSN_VAZIA2"})
			if err == nil || !strings.Contains(err.Error(), "vazia") {
				t.Fatalf("erro = %v, quer 'vazia'", err)
			}
		})
		t.Run(nome+"/sem CA", func(t *testing.T) {
			err := fn(context.Background(), []string{"--dsn-env", "TEST_HUBCTL_DSN_VF"})
			if err == nil || !strings.Contains(err.Error(), "--ca-file") {
				t.Fatalf("erro = %v, quer orientacao de --ca-file", err)
			}
		})
		t.Run(nome+"/flag invalida", func(t *testing.T) {
			if err := fn(context.Background(), []string{"--nao-existe"}); err == nil {
				t.Fatal("flag desconhecida deveria falhar")
			}
		})
	}
}

func TestCmdConfigSemTerminalRecusa(t *testing.T) {
	stdinSemTerminal(t)
	err := cmdConfig(context.Background(), nil)
	if err == nil || !strings.Contains(err.Error(), "terminal interativo") {
		t.Fatalf("erro = %v, quer recusa por falta de terminal", err)
	}
	if err := cmdConfig(context.Background(), []string{"--dsn", "x"}); err == nil {
		t.Fatal("config nao deve aceitar a DSN por argumento")
	}
}

func TestUsoDescreveComandosENuncaAceitaDsnPorArgumento(t *testing.T) {
	antigo := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	uso()
	w.Close()
	os.Stderr = antigo
	buf := make([]byte, 4096)
	n, _ := r.Read(buf)
	txt := string(buf[:n])
	for _, quer := range []string{"hubctl migrate", "hubctl status", "hubctl check", "hubctl config", "verify-full", "NÃO deve ir por argumento"} {
		if !strings.Contains(txt, quer) {
			t.Errorf("uso() sem %q", quer)
		}
	}
}

// stdinSemTerminal troca o stdin por um pipe (nunca um dispositivo de caractere),
// para o cenario "sem terminal interativo" ser deterministico em qualquer SO.
func stdinSemTerminal(t *testing.T) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	antigo := os.Stdin
	os.Stdin = r
	t.Cleanup(func() {
		os.Stdin = antigo
		r.Close()
		w.Close()
	})
	if isTerminal() {
		t.Fatal("pipe nao deveria contar como terminal")
	}
}
