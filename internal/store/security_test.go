package store_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/store"
)

// TestNenhumaSenhaNoRepositorio é o critério de Cyber: nenhum arquivo
// versionado pode conter senha de papel, connection string ou chave.
func TestNenhumaSenhaNoRepositorio(t *testing.T) {
	raiz, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("raiz: %v", err)
	}

	// Padrões que aparecem quando alguém cola um segredo no código.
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
			// Ignora binários, módulos e o próprio diretório de teste.
			if nome == ".git" || nome == "node_modules" || nome == "bin" || nome == "graphify-out" {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(caminho))
		if ext != ".go" && ext != ".sql" && ext != ".yaml" && ext != ".yml" && ext != ".md" {
			return nil
		}
		// Arquivos de teste contêm DSNs fictícias: são o caso legítimo.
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

	// `password` só pode aparecer em comentário, nunca numa instrução.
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

	// Sem senha definida, o papel não tem como autenticar por senha.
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

// TestHubctlMigrateAplicaPendentes roda o binário de verdade contra o banco.
func TestHubctlMigrateAplicaPendentes(t *testing.T) {
	if testing.Short() {
		t.Skip("teste de integração")
	}
	ctx := context.Background()
	amb := subirPostgres(t, ctx)

	// Compila o hubctl.
	dirBin := t.TempDir()
	bin := filepath.Join(dirBin, "hubctl.exe")
	build := exec.Command("go", "build", "-o", bin, "../../cmd/hubctl")
	build.Env = os.Environ()
	if saida, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build hubctl: %v\n%s", err, saida)
	}

	// Sem --dsn-env e sem terminal, tem que recusar em vez de travar.
	semEnv := exec.Command(bin, "migrate")
	saida, err := semEnv.CombinedOutput()
	if err == nil {
		t.Fatalf("migrate sem DSN deveria falhar; saída: %s", saida)
	}

	// Com a variável de ambiente.
	cmd := exec.Command(bin, "migrate", "--dsn-env", "HUB_TEST_DSN")
	cmd.Env = append(os.Environ(), "HUB_TEST_DSN="+amb.dsn)
	if saida, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("migrate: %v\n%s", err, saida)
	}

	// Segunda execução: nada pendente.
	cmd2 := exec.Command(bin, "status", "--dsn-env", "HUB_TEST_DSN")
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

var _ = store.Migrate
