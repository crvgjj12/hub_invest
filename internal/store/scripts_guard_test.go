package store_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestScriptsBackupERestoreContraPostgresReal roda os scripts de ponta a ponta:
// backup de um Postgres TLS de teste e restore do dump no mesmo banco.
func TestScriptsBackupERestoreContraPostgresReal(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("scripts sao PowerShell 5.1 (Windows)")
	}
	ps, err := exec.LookPath("powershell.exe")
	if err != nil {
		t.Skip("powershell.exe nao encontrado")
	}
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)

	raiz, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("raiz do repo: %v", err)
	}
	dir := t.TempDir()
	ca := filepath.Join(dir, "ca.pem")
	if err := os.WriteFile(ca, amb.rootPEM, 0o600); err != nil {
		t.Fatalf("ca: %v", err)
	}
	dsn := fmt.Sprintf("postgres://postgres:%s@localhost:%s/%s?sslmode=verify-full",
		testPass, amb.port, testDB)
	backups := filepath.Join(dir, "backups")

	rodarScript := func(nome string, env []string, args ...string) (string, error) {
		t.Helper()
		cmd := exec.Command(ps, append([]string{"-NoProfile", "-ExecutionPolicy", "Bypass", "-File",
			filepath.Join(raiz, "scripts", nome)}, args...)...)
		cmd.Dir = raiz
		cmd.Env = append(os.Environ(), env...)
		saida, err := cmd.CombinedOutput()
		return string(saida), err
	}

	saida, err := rodarScript("backup-local.ps1",
		[]string{"HUB_BACKUP_DSN=" + dsn, "HUB_DB_CA_FILE=" + ca},
		"-OutDir", backups)
	if err != nil {
		t.Fatalf("backup falhou: %v\n%s", err, saida)
	}
	dumps, _ := filepath.Glob(filepath.Join(backups, "*.dump"))
	if len(dumps) != 1 {
		t.Fatalf("dumps gerados = %d, quero 1\n%s", len(dumps), saida)
	}
	info, err := os.Stat(dumps[0])
	if err != nil || info.Size() == 0 {
		t.Fatalf("dump vazio ou ilegivel: %v", err)
	}

	saida, err = rodarScript("restore-local.ps1",
		[]string{"HUB_RESTORE_DSN=" + dsn, "HUB_DB_CA_FILE=" + ca},
		"-DumpFile", dumps[0], "-ConfirmarSobrescrita")
	if err != nil {
		t.Fatalf("restore falhou: %v\n%s", err, saida)
	}
}

// TestScriptsLocaisRecusamEntradasPerigosas executa os .ps1 de verdade e prova
// as duas guardas: pasta dentro do repo e DSN com host remoto (inclusive
// escondido em ?host= na query).
func TestScriptsLocaisRecusamEntradasPerigosas(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("scripts sao PowerShell 5.1 (Windows)")
	}
	ps, err := exec.LookPath("powershell.exe")
	if err != nil {
		t.Skip("powershell.exe nao encontrado")
	}

	raiz, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("raiz do repo: %v", err)
	}
	rodar := func(nome string, env []string, args ...string) (string, error) {
		t.Helper()
		cmd := exec.Command(ps, append([]string{"-NoProfile", "-ExecutionPolicy", "Bypass", "-File",
			filepath.Join(raiz, "scripts", nome)}, args...)...)
		cmd.Dir = raiz
		cmd.Env = append(os.Environ(), env...)
		saida, err := cmd.CombinedOutput()
		return string(saida), err
	}

	// (1) backup dentro do repositorio Git tem de falhar.
	saida, err := rodar("backup-local.ps1", nil, "-OutDir", raiz)
	if err == nil {
		t.Fatalf("backup dentro do repo nao falhou:\n%s", saida)
	}
	if !strings.Contains(saida, "dentro de um repositorio Git") {
		t.Fatalf("mensagem esperada ausente: %s", saida)
	}

	// (2) restore com host remoto na query (?host=) tem de falhar antes de tocar
	// no banco. CA e dump existem para passar as guardas anteriores.
	dir := t.TempDir()
	ca := filepath.Join(dir, "ca.pem")
	dump := filepath.Join(dir, "x.dump")
	if err := os.WriteFile(ca, []byte("nao-e-uma-ca-real"), 0o600); err != nil {
		t.Fatalf("ca: %v", err)
	}
	if err := os.WriteFile(dump, []byte("nao-e-um-dump-real"), 0o600); err != nil {
		t.Fatalf("dump: %v", err)
	}
	dsn := "postgres://u@127.0.0.1:5432/hub?host=db.x.supabase.co&sslmode=verify-full"
	saida, err = rodar("restore-local.ps1",
		[]string{"HUB_RESTORE_DSN=" + dsn, "HUB_DB_CA_FILE=" + ca},
		"-DumpFile", dump, "-ConfirmarSobrescrita")
	if err == nil {
		t.Fatalf("restore com host remoto na query nao falhou:\n%s", saida)
	}
	if !strings.Contains(saida, "host remoto") {
		t.Fatalf("mensagem esperada ausente: %s", saida)
	}
}
