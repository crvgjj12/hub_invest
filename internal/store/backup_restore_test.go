package store_test

import (
	"context"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/store"
)

// TestBackupERestoreLocalPreservaDadosERLS roda o ciclo completo do que os
// scripts locais fazem: pg_dump do schema app + public, restauração num banco
// limpo e conferência de dados e RLS pelo papel hub_app.
func TestBackupERestoreLocalPreservaDadosERLS(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)
	amb.definirSenha(t, ctx)

	// Dados fictícios de dois usuários.
	contaA := inserirConta(t, ctx, amb, userA, "Conta da A")
	inserirContaBill(t, ctx, amb, userA, contaA, "expense", "posted", 10000, "2026-03-10")
	inserirContaBill(t, ctx, amb, userA, contaA, "expense", "planned", 20000, "2026-03-11")
	contaB := inserirConta(t, ctx, amb, userB, "Conta da B")
	inserirContaBill(t, ctx, amb, userB, contaB, "income", "posted", 5000, "2026-03-12")

	contasAntesA := contarLinhas(t, ctx, amb, "app.accounts", userA)
	transAntesA := contarLinhas(t, ctx, amb, "app.transactions", userA)
	contasAntesB := contarLinhas(t, ctx, amb, "app.accounts", userB)
	transAntesB := contarLinhas(t, ctx, amb, "app.transactions", userB)

	exec := func(cmd string) string {
		t.Helper()
		codigo, leitor, err := amb.container.Exec(ctx, []string{"sh", "-c", cmd})
		if err != nil {
			t.Fatalf("exec %q: %v", cmd, err)
		}
		saida, _ := io.ReadAll(leitor)
		if codigo != 0 {
			t.Fatalf("comando %q saiu com %d: %s", cmd, codigo, string(saida))
		}
		return string(saida)
	}

	// O mesmo comando que o script roda, dentro do container (senha fictícia).
	senha := "PGPASSWORD=" + testPass + " "
	dump := "/tmp/hub_backup.dump"
	exec(senha + "pg_dump -h 127.0.0.1 -U postgres -Fc --schema=app --schema=public " +
		"-f " + dump + " " + testDB)
	exec("pg_restore --list " + dump + " > /tmp/lista.txt 2>&1")

	rc, err := amb.container.CopyFileFromContainer(ctx, "/tmp/lista.txt")
	if err != nil {
		t.Fatalf("ler lista do dump: %v", err)
	}
	listaBytes, _ := io.ReadAll(rc)
	_ = rc.Close()
	lista := string(listaBytes)
	for _, exigido := range []string{"TABLE app transactions", "TABLE public goose_db_version"} {
		if !strings.Contains(lista, exigido) {
			t.Fatalf("pg_restore --list sem %q:\n%s", exigido, lista)
		}
	}

	// Banco limpo e restauração como o script faz (--single-transaction).
	const restoreDB = "hub_restore_test"
	exec(senha + "psql -h 127.0.0.1 -U postgres -d postgres -c 'create database " + restoreDB + "'")
	exec(senha + "pg_restore -h 127.0.0.1 -U postgres -d " + restoreDB +
		" --clean --if-exists --no-owner --single-transaction " + dump)

	// O pg_restore recria o schema public e perde o ACL do initdb; o script
	// local repete este GRANT. Sem ele hub_app/hub_migrator não veem public.
	exec(senha + "psql -h 127.0.0.1 -U postgres -d " + restoreDB +
		" -v ON_ERROR_STOP=1 -c 'grant usage on schema public to public'")

	// Pool como hub_app no banco restaurado, TLS verify-full.
	pool, err := store.NewPool(ctx, store.Config{
		ConnectionString: fmt.Sprintf("postgres://hub_app:%s@%s:%s/%s?sslmode=verify-full",
			senhaApp, amb.host, amb.port, restoreDB),
		RootCertPEM: amb.rootPEM,
		MaxConns:    2,
	})
	if err != nil {
		t.Fatalf("pool hub_app no banco restaurado: %v", err)
	}
	defer pool.Close()

	// (1) contagens idênticas para os dois usuários.
	if v := contarComo(t, ctx, pool, userA, "select id from app.accounts"); v != contasAntesA {
		t.Fatalf("contas de A = %d, quero %d", v, contasAntesA)
	}
	if v := contarComo(t, ctx, pool, userA, "select id from app.transactions"); v != transAntesA {
		t.Fatalf("transações de A = %d, quero %d", v, transAntesA)
	}
	if v := contarComo(t, ctx, pool, userB, "select id from app.accounts"); v != contasAntesB {
		t.Fatalf("contas de B = %d, quero %d", v, contasAntesB)
	}
	if v := contarComo(t, ctx, pool, userB, "select id from app.transactions"); v != transAntesB {
		t.Fatalf("transações de B = %d, quero %d", v, transAntesB)
	}

	// (2) RLS: A não enxerga nada de B e vice-versa.
	if v := contarComo(t, ctx, pool, userA, "select id from app.accounts where user_id = $1", userB); v != 0 {
		t.Fatalf("A viu %d conta(s) de B", v)
	}
	if v := contarComo(t, ctx, pool, userA, "select id from app.transactions where user_id = $1", userB); v != 0 {
		t.Fatalf("A viu %d transação(ões) de B", v)
	}
	if v := contarComo(t, ctx, pool, userB, "select id from app.transactions where user_id = $1", userA); v != 0 {
		t.Fatalf("B viu %d transação(ões) de A", v)
	}

	// (3) migrations: o goose_db_version veio no dump, nada pendente. O
	// --no-owner do restore deixa a tabela com o papel que restaurou; por isso
	// o status usa a mesma conexão do restore.
	pendentes, err := store.MigrateStatus(ctx, store.Config{
		ConnectionString: fmt.Sprintf("postgres://postgres:%s@%s:%s/%s?sslmode=verify-full",
			testPass, amb.host, amb.port, restoreDB),
		RootCertPEM: amb.rootPEM,
	})
	if err != nil {
		t.Fatalf("status do banco restaurado: %v", err)
	}
	if len(pendentes) != 0 {
		t.Fatalf("migrations pendentes no banco restaurado: %v", pendentes)
	}
}

// contarLinhas conta as linhas de uma tabela do schema app para um usuário,
// usando o pool do superusuário (setup do teste).
func contarLinhas(t *testing.T, ctx context.Context, amb *ambiente, tabela, userID string) int {
	t.Helper()
	var n int
	if err := amb.pool.QueryRow(ctx,
		"select count(*) from "+tabela+" where user_id = $1", userID).Scan(&n); err != nil {
		t.Fatalf("contar %s de %s: %v", tabela, userID, err)
	}
	return n
}
