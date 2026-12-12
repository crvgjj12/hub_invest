package store_test

import (
	"context"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

// abrirComoMigrator abre um pool como o dono real das tabelas (hub_migrator,
// sem BYPASSRLS), para provar que o FORCE RLS vale para ele.
func abrirComoMigrator(t *testing.T, ctx context.Context, amb *ambiente) *pgxpool.Pool {
	t.Helper()
	pool, err := store.NewPool(ctx, store.Config{
		ConnectionString: amb.dsnComPapel(t, "hub_migrator", senhaMig),
		RootCertPEM:      amb.rootPEM,
		MaxConns:         2,
	})
	if err != nil {
		t.Fatalf("abrir pool hub_migrator: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// semearMeta cria conta, meta e um aporte do usuario. Devolve o id da meta.
func semearMeta(t *testing.T, ctx context.Context, amb *ambiente, userID, kind, nome string) string {
	t.Helper()
	conta := inserirConta(t, ctx, amb, userID, "Conta "+nome)
	var meta string
	if err := amb.pool.QueryRow(ctx, `
		insert into app.goals (user_id, account_id, kind, name, target_amount)
		values ($1, $2, $3, $4, 500000) returning id`,
		userID, conta, kind, nome).Scan(&meta); err != nil {
		t.Fatalf("semear meta: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, `
		insert into app.goal_contributions (user_id, goal_id, kind, amount, occurred_on)
		values ($1, $2, 'deposit', 1000, '2026-03-10')`, userID, meta); err != nil {
		t.Fatalf("semear aporte: %v", err)
	}
	return meta
}

// TestUserBNaoLeMetaNemContribuicaoDeA: RLS esconde as duas tabelas de B.
func TestUserBNaoLeMetaNemContribuicaoDeA(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	metaA := semearMeta(t, ctx, amb, userA, "goal", "Viagem A")
	semearMeta(t, ctx, amb, userB, "goal", "Viagem B")
	pool := abrirApp(t, ctx, amb)

	for _, tab := range []string{"goals", "goal_contributions"} {
		q := "select id from app." + tab
		if n := contarComo(t, ctx, pool, userB, q); n != 1 {
			t.Errorf("B viu %d linhas de %s, quer 1 (so a dele)", n, tab)
		}
		if n := contarComo(t, ctx, pool, userA, q); n != 1 {
			t.Errorf("A viu %d linhas de %s, quer 1", n, tab)
		}
	}
	if n := contarComo(t, ctx, pool, userB,
		"select id from app.goals where id = $1", metaA); n != 0 {
		t.Errorf("B leu a meta de A, quer 0")
	}
	if n := contarComo(t, ctx, pool, userA,
		"select id from app.goal_contributions where goal_id = $1", metaA); n != 1 {
		t.Errorf("A nao leu o proprio aporte, quer 1")
	}
}

// TestUserBNaoEditaMetaDeA: UPDATE de B nao acha linha e nao altera A.
func TestUserBNaoEditaMetaDeA(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	metaA := semearMeta(t, ctx, amb, userA, "goal", "Viagem A")
	pool := abrirApp(t, ctx, amb)

	if n := executarComo(t, ctx, pool, userB,
		"update app.goals set target_amount = 1 where id = $1", metaA); n != 0 {
		t.Fatalf("B alterou %d metas de A, quer 0", n)
	}
	if n := executarComo(t, ctx, pool, userB,
		"update app.goal_contributions set amount = 1 where goal_id = $1", metaA); n != 0 {
		t.Fatalf("B alterou %d aportes de A, quer 0", n)
	}
	if got := contarComo(t, ctx, pool, userA,
		"select id from app.goals where id = $1 and target_amount = 500000", metaA); got != 1 {
		t.Fatalf("meta de A foi alterada por B")
	}
}

// TestGoalForceRlsEscondeDoDono prova a parte "force": mesmo o dono das
// tabelas (hub_migrator, sem BYPASSRLS) nao ve linha sem app.user_id.
func TestGoalForceRlsEscondeDoDono(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)

	semearMeta(t, ctx, amb, userA, "goal", "Viagem A")

	dono := abrirComoMigrator(t, ctx, amb)
	for _, tab := range []string{"goals", "goal_contributions"} {
		if n := contarComo(t, ctx, dono, "", "select id from app."+tab); n != 0 {
			t.Errorf("dono viu %d linhas de %s sem app.user_id, quer 0 (force RLS)", n, tab)
		}
	}
}

// TestMetaComContaDeOutroUsuarioFalhaPorFK: a FK composta (account_id, user_id)
// barra conta de B na meta de A.
func TestMetaComContaDeOutroUsuarioFalhaPorFK(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	contaB := inserirConta(t, ctx, amb, userB, "Conta B")
	if _, err := amb.pool.Exec(ctx, `
		insert into app.goals (user_id, account_id, kind, name, target_amount)
		values ($1, $2, 'goal', 'X', 100)`, userA, contaB); err == nil {
		t.Error("meta de A com conta de B foi aceita, quer erro de FK")
	}
}

// TestMetasChecksEIndicesUnicos: valores invalidos, segunda reserva ativa e
// aporte de meta alheia sao barrados pelo banco.
func TestMetasChecksEIndicesUnicos(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	metaA := semearMeta(t, ctx, amb, userA, "goal", "Viagem A")
	metaB := semearMeta(t, ctx, amb, userB, "goal", "Viagem B")
	reserva := semearMeta(t, ctx, amb, userA, "emergency_fund", "Reserva A")

	casos := map[string]string{
		"kind invalido": `insert into app.goals (user_id, kind, name, target_amount)
		                  values ($1, 'outro', 'X', 100)`,
		"nome vazio": `insert into app.goals (user_id, kind, name, target_amount)
		               values ($1, 'goal', '  ', 100)`,
		"alvo zero": `insert into app.goals (user_id, kind, name, target_amount)
		              values ($1, 'goal', 'X', 0)`,
		"step invalido": `insert into app.goals (user_id, kind, name, target_amount, rounding_step_cents)
		                  values ($1, 'goal', 'X', 100, 250)`,
		"meses reserva fora": `insert into app.goals (user_id, kind, name, target_amount, emergency_months)
		                       values ($1, 'piggy_bank', 'X', 100, 37)`,
		"segunda reserva ativa": `insert into app.goals (user_id, kind, name, target_amount)
		                          values ($1, 'emergency_fund', 'Reserva 2', 100)`,
	}
	for nome, sql := range casos {
		if _, err := amb.pool.Exec(ctx, sql, userA); err == nil {
			t.Errorf("%s: o banco aceitou, quer erro", nome)
		}
	}

	aportes := map[string]string{
		"aporte zero": `insert into app.goal_contributions (user_id, goal_id, kind, amount, occurred_on)
		                values ($1, $2, 'deposit', 0, '2026-03-10')`,
		"aporte kind invalido": `insert into app.goal_contributions (user_id, goal_id, kind, amount, occurred_on)
		                         values ($1, $2, 'saque', 100, '2026-03-10')`,
		"aporte nota longa": `insert into app.goal_contributions (user_id, goal_id, kind, amount, occurred_on, note)
		                      values ($1, $2, 'deposit', 100, '2026-03-10', repeat('x', 201))`,
	}
	for nome, sql := range aportes {
		if _, err := amb.pool.Exec(ctx, sql, userA, metaA); err == nil {
			t.Errorf("%s: o banco aceitou, quer erro", nome)
		}
	}

	// Aporte de A numa meta de B bate na FK composta (goal_id, user_id).
	if _, err := amb.pool.Exec(ctx, `
		insert into app.goal_contributions (user_id, goal_id, kind, amount, occurred_on)
		values ($1, $2, 'deposit', 100, '2026-03-10')`, userA, metaB); err == nil {
		t.Error("Aporte de A na meta de B foi aceito, quer erro de FK")
	}

	// Depois do soft delete a reserva pode ser recriada (indice parcial).
	if _, err := amb.pool.Exec(ctx,
		"update app.goals set deleted_at = now() where id = $1", reserva); err != nil {
		t.Fatalf("soft delete da reserva: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, `
		insert into app.goals (user_id, kind, name, target_amount)
		values ($1, 'emergency_fund', 'Reserva nova', 100)`, userA); err != nil {
		t.Errorf("recriar reserva apos soft delete deveria passar: %v", err)
	}
}

// TestMigration00014UpDownUp prova o ciclo da migration no banco real.
func TestMigration00014UpDownUp(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)

	existe := func(tabela string) bool {
		var ok bool
		if err := amb.pool.QueryRow(ctx, `
			select exists(select 1 from information_schema.tables
			              where table_schema = 'app' and table_name = $1)`, tabela).Scan(&ok); err != nil {
			t.Fatalf("consultar %s: %v", tabela, err)
		}
		return ok
	}
	for _, tab := range []string{"goals", "goal_contributions"} {
		if !existe(tab) {
			t.Fatalf("up: app.%s nao existe", tab)
		}
	}

	down, err := store.LerDownDaMigration("migrations/00014_metas_reserva.sql")
	if err != nil {
		t.Fatalf("ler Down da 00014: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, down); err != nil {
		t.Fatalf("Down da 00014 falhou: %v", err)
	}
	for _, tab := range []string{"goals", "goal_contributions"} {
		if existe(tab) {
			t.Errorf("down: app.%s continuou existindo", tab)
		}
	}

	desfazerMigrationsRecentes(t, ctx, amb)
	desfazerLancamentos00017(t, ctx, amb)
	if _, err := amb.pool.Exec(ctx,
		"delete from goose_db_version where version_id in (14, 15, 16)"); err != nil {
		t.Fatalf("reset das versoes 14 a 16: %v", err)
	}
	if err := store.Migrate(ctx, store.Config{ConnectionString: amb.dsn, RootCertPEM: amb.rootPEM}); err != nil {
		t.Fatalf("reapply da 00014: %v", err)
	}
	for _, tab := range []string{"goals", "goal_contributions"} {
		if !existe(tab) {
			t.Errorf("up reaplicado: app.%s nao voltou", tab)
		}
	}
}
