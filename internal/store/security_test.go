package store_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestNenhumaSenhaNoRepositorio é o critério de Cyber: nenhum arquivo
// versionado pode conter senha de papel, connection string ou chave.
func TestNenhumaSenhaNoRepositorio(t *testing.T) {
	raiz, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("raiz: %v", err)
	}

	proibidos := []*regexp.Regexp{
		regexp.MustCompile(`postgres(ql)?://[^"\s]*:[^"\s]*@`),
		regexp.MustCompile(`(?i)password\s*[:=]\s*["'][^"']+["']`),
		regexp.MustCompile(`(?i)create role \w+ .*password`),
	}

	var achados []string
	err = filepath.Walk(raiz, func(caminho string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			nome := info.Name()
			if nome == ".git" || nome == "node_modules" || nome == "bin" || nome == "graphify-out" {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(caminho))
		if ext != ".go" && ext != ".sql" && ext != ".yaml" && ext != ".yml" && ext != ".md" {
			return nil
		}
		if strings.HasSuffix(caminho, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(caminho)
		if err != nil {
			return nil
		}
		texto := string(b)
		for _, p := range proibidos {
			if p.MatchString(texto) {
				rel, _ := filepath.Rel(raiz, caminho)
				achados = append(achados, rel+" casa "+p.String())
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("varrer repositório: %v", err)
	}
	for _, a := range achados {
		t.Errorf("possível segredo versionado: %s", a)
	}
}

// TestScriptDePapeisNaoTemSenha confere que o SQL de papéis não cria senha.
func TestScriptDePapeisNaoTemSenha(t *testing.T) {
	caminho := filepath.Join("migrations", "00001_base.sql")
	b, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatalf("ler %s: %v", caminho, err)
	}
	texto := strings.ToLower(string(b))
	for _, linha := range strings.Split(texto, "\n") {
		limpa := strings.TrimSpace(linha)
		if strings.HasPrefix(limpa, "--") {
			continue
		}
		if strings.Contains(limpa, "password") {
			t.Errorf("migration de papéis contém senha: %s", limpa)
		}
	}
}

// TestPapelCriadoSemSenhaNoBanco confere que a migration não define senha.
func TestPapelCriadoSemSenhaNoBanco(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	var temSenha bool
	err := amb.pool.QueryRow(ctx,
		`select coalesce(rolpassword, '') <> '' from pg_authid where rolname = 'hub_app'`).Scan(&temSenha)
	if err != nil {
		t.Fatalf("consultar pg_authid: %v", err)
	}
	if temSenha {
		t.Error("hub_app foi criado com senha no banco")
	}
}

// TestHubctlMigrateExigeTLS executa o binário e prova que, sem CA, ele
// recusa — o furo apontado na revisão: antes, `migrate` abria database/sql
// sem verificar TLS.
func TestHubctlMigrateExigeTLS(t *testing.T) {
	if testing.Short() {
		t.Skip("teste de integração")
	}
	ctx := context.Background()
	amb := subirPostgres(t, ctx)

	dirBin := t.TempDir()
	bin := filepath.Join(dirBin, "hubctl.exe")
	build := exec.Command("go", "build", "-o", bin, "../../cmd/hubctl")
	build.Env = os.Environ()
	if saida, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build hubctl: %v\n%s", err, saida)
	}

	// Sem --dsn-env e sem terminal: recusa em vez de travar.
	semEnv := exec.Command(bin, "migrate")
	saida, err := semEnv.CombinedOutput()
	if err == nil {
		t.Fatalf("migrate sem DSN deveria falhar; saída: %s", saida)
	}

	// Com DSN mas sem CA: recusa por falta de CA, não tenta conexão insegura.
	semCA := exec.Command(bin, "migrate", "--dsn-env", "HUB_TEST_DSN")
	semCA.Env = append(os.Environ(), "HUB_TEST_DSN="+amb.dsn)
	saidaSemCA, err := semCA.CombinedOutput()
	if err == nil {
		t.Fatalf("migrate sem CA deveria falhar; saída: %s", saidaSemCA)
	}
	if !strings.Contains(string(saidaSemCA), "CA") {
		t.Errorf("mensagem não cita CA: %s", saidaSemCA)
	}
}

// TestHubctlMigrateAplicaPendentes roda o binário com DSN e CA.
func TestHubctlMigrateAplicaPendentes(t *testing.T) {
	if testing.Short() {
		t.Skip("teste de integração")
	}
	ctx := context.Background()
	amb := subirPostgres(t, ctx)

	dirBin := t.TempDir()
	bin := filepath.Join(dirBin, "hubctl.exe")
	build := exec.Command("go", "build", "-o", bin, "../../cmd/hubctl")
	build.Env = os.Environ()
	if saida, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build hubctl: %v\n%s", err, saida)
	}

	// A CA de teste vai para um arquivo.
	caPath := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(caPath, amb.rootPEM, 0o600); err != nil {
		t.Fatalf("gravar CA: %v", err)
	}

	// Pré-requisito do SEG-1 (00009): papel dono da função criado fora da
	// migration. Em produção é passo do runbook, feito por quem tem CREATEROLE.
	if _, err := amb.pool.Exec(ctx, `
		do $$
		begin
		  if not exists (select 1 from pg_roles where rolname='hub_privacy_owner') then
		    create role hub_privacy_owner nologin noinherit;
		  end if;
		end $$;`); err != nil {
		t.Fatalf("passo admin SEG-1: %v", err)
	}

	cmd := exec.Command(bin, "migrate", "--dsn-env", "HUB_TEST_DSN", "--ca-file", caPath)
	cmd.Env = append(os.Environ(), "HUB_TEST_DSN="+amb.dsn)
	if saida, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("migrate: %v\n%s", err, saida)
	}

	// Segunda execução: nada pendente.
	cmd2 := exec.Command(bin, "status", "--dsn-env", "HUB_TEST_DSN", "--ca-file", caPath)
	cmd2.Env = append(os.Environ(), "HUB_TEST_DSN="+amb.dsn)
	saida2, err := cmd2.CombinedOutput()
	if err != nil {
		t.Fatalf("status: %v\n%s", err, saida2)
	}
	if !strings.Contains(string(saida2), "tudo aplicado") {
		t.Fatalf("status após migrate = %q", saida2)
	}

	// As tabelas existem de fato.
	var n int
	if err := amb.pool.QueryRow(ctx,
		`select count(*) from information_schema.tables where table_schema = 'app'`).Scan(&n); err != nil {
		t.Fatalf("contar tabelas: %v", err)
	}
	if n < 4 {
		t.Fatalf("esperava ao menos 4 tabelas em app, achei %d", n)
	}
}

// TestHubctlMigrateRecusaSSLModesFraco prova que a DSN com sslmode=disable é
// recusada mesmo com CA: o modo vem da DSN, e o parseConfig barra.
func TestHubctlMigrateRecusaSSLModesFraco(t *testing.T) {
	if testing.Short() {
		t.Skip("teste de integração")
	}
	amb := subirPostgres(t, context.Background())

	dirBin := t.TempDir()
	bin := filepath.Join(dirBin, "hubctl.exe")
	build := exec.Command("go", "build", "-o", bin, "../../cmd/hubctl")
	if saida, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build hubctl: %v\n%s", err, saida)
	}

	caPath := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(caPath, amb.rootPEM, 0o600); err != nil {
		t.Fatalf("gravar CA: %v", err)
	}

	// DSN construída com sslmode=disable de propósito.
	dsnFraco := strings.Replace(amb.dsn, "sslmode=verify-full", "sslmode=disable", 1)
	if dsnFraco == amb.dsn {
		t.Fatalf("não consegui montar a DSN fraca a partir de %q", amb.dsn)
	}

	cmd := exec.Command(bin, "migrate", "--dsn-env", "HUB_TEST_DSN", "--ca-file", caPath)
	cmd.Env = append(os.Environ(), "HUB_TEST_DSN="+dsnFraco)
	saida, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("aceitou sslmode=disable; saída: %s", saida)
	}
	if !strings.Contains(string(saida), "verify-full") && !strings.Contains(string(saida), "TLS") {
		t.Errorf("mensagem não cita TLS: %s", saida)
	}
}
