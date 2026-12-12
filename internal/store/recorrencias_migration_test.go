package store_test

import (
	"context"
	"strings"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/store"
)

// B07 — migration 00010 (índice único parcial de ocorrência de recorrência).
//
// O que estes testes provam, e por que cada um importa:
//
//  1. A migration roda pelo papel de DDL REAL (hub_migrator, sem superuser).
//     A 00009 já ensinou que migrar com superusuário esconde permissão faltando.
//  2. A pré-checagem falha ALTO com o par duplicado na mensagem, em vez de
//     deixar o Postgres devolver "could not create unique index".
//  3. O índice NÃO filtra deleted_at: excluir logicamente a ocorrência não
//     libera a competência para ser gerada de novo (task 5.7).
//  4. O Down roda e remove o índice.

// migrarAte00010 aplica todas as migrations pelo caminho real e devolve o
// ambiente pronto. Reaproveita o helper de migração do SEG-1.
func migrarAte00010(t *testing.T, ctx context.Context, amb *ambiente) {
	t.Helper()
	migrarComoMigrator(t, ctx, amb)
}

// TestMigration00010RodaComMigratorSemSuperusuario prova o caminho de produção.
func TestMigration00010RodaComMigratorSemSuperusuario(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)

	var existe bool
	if err := amb.pool.QueryRow(ctx, `
		select exists(
		  select 1 from pg_indexes
		  where schemaname = 'app'
		    and indexname = 'transactions_recorrencia_competencia_uq')`).Scan(&existe); err != nil {
		t.Fatalf("consultar índice: %v", err)
	}
	if !existe {
		t.Fatal("B07: índice transactions_recorrencia_competencia_uq não foi criado")
	}

	// O índice precisa ser ÚNICO e PARCIAL (where recurrence_id is not null).
	var unico, parcial bool
	if err := amb.pool.QueryRow(ctx, `
		select i.indisunique, (i.indpred is not null)
		  from pg_index i
		  join pg_class c on c.oid = i.indexrelid
		  join pg_namespace n on n.oid = c.relnamespace
		 where n.nspname = 'app'
		   and c.relname = 'transactions_recorrencia_competencia_uq'`).
		Scan(&unico, &parcial); err != nil {
		t.Fatalf("consultar pg_index: %v", err)
	}
	if !unico {
		t.Error("B07: o índice não é único")
	}
	if !parcial {
		t.Error("B07: o índice deveria ser parcial (where recurrence_id is not null)")
	}
}

// TestMigration00010NaoFiltraDeletedAt é o teste do Achado 2: se o índice
// filtrasse deleted_at, excluir logicamente uma ocorrência liberaria a
// competência e a geração a recriaria — a ocorrência "ressuscitaria".
func TestMigration00010NaoFiltraDeletedAt(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)
	amb.definirSenha(t, ctx)
	tornarTabelasDoMigratorGet(t, ctx, amb)

	semearRecorrencia(t, ctx, amb, userA, "2026-01")

	// Pega a recorrência semeada e cria uma ocorrência.
	var recID string
	if err := amb.pool.QueryRow(ctx,
		"select id from app.recurrences where user_id = $1 limit 1", userA).
		Scan(&recID); err != nil {
		t.Fatalf("recorrência semeada ausente: %v", err)
	}

	const comp = "2026-03"
	inserir := func(extra string) error {
		_, err := amb.pool.Exec(ctx, `
			insert into app.transactions
			       (user_id, account_id, kind, amount, occurred_on, competencia,
			        recurrence_id`+extra+`)
			values ($1, (select id from app.accounts where user_id=$1 limit 1),
			        'expense', 1000, current_date, $2, $3`+extra+`)`,
			userA, comp, recID)
		return err
	}

	if err := inserir(""); err != nil {
		t.Fatalf("primeira ocorrência: %v", err)
	}
	// Duplicata: o índice tem que impedir.
	if err := inserir(""); err == nil {
		t.Fatal("B07: índice permitiu duas ocorrências da mesma recorrência/competência")
	}

	// Marca a primeira como excluída logicamente e tenta de novo: continua
	// sendo conflito, porque o índice NÃO filtra deleted_at.
	if _, err := amb.pool.Exec(ctx,
		"update app.transactions set deleted_at = now() where recurrence_id = $1 and competencia = $2",
		recID, comp); err != nil {
		t.Fatalf("soft delete: %v", err)
	}
	if err := inserir(""); err == nil {
		t.Fatal("B07: após soft delete, a competência foi liberada — o índice filtra deleted_at")
	}

	// E a linha excluída continua lá, excluída.
	var restou, vivas int
	_ = amb.pool.QueryRow(ctx,
		"select count(*), count(*) filter (where deleted_at is null) from app.transactions where recurrence_id = $1 and competencia = $2",
		recID, comp).Scan(&restou, &vivas)
	if restou != 1 {
		t.Errorf("B07: esperava 1 linha (excluída), veio %d", restou)
	}
	if vivas != 0 {
		t.Errorf("B07: a linha foi ressuscitada (%d viva(s))", vivas)
	}
}

// TestMigration00010FalhaComDuplicataPrevia prova a pré-checagem: em vez de
// "could not create unique index", a mensagem nomeia a recorrência e a
// competência duplicadas.
func TestMigration00010FalhaComDuplicataPrevia(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	// Migra SÓ até a 00008 pelo superusuário: aqui o cenário é "banco de
	// produção antes da 00010", com o índice ausente e duplicata já existente.
	migrarComoMigrator(t, ctx, amb)
	amb.definirSenha(t, ctx)
	tornarTabelasDoMigratorGet(t, ctx, amb)

	// Remove o índice e a versão 10 para simular um banco pré-00010 com
	// duplicata já existente (é o cenário real de quem rodou B06 sem o índice).
	if _, err := amb.pool.Exec(ctx,
		"drop index if exists app.transactions_recorrencia_competencia_uq"); err != nil {
		t.Fatalf("drop index: %v", err)
	}
	desfazerMigrationsRecentes(t, ctx, amb)
	desfazerLancamentos00017(t, ctx, amb)
	if _, err := amb.pool.Exec(ctx,
		"delete from goose_db_version where version_id in (10, 11, 12, 13, 14, 15, 16)"); err != nil {
		t.Fatalf("reset versões 10 a 16: %v", err)
	}
	// A 00014 (HX6-02) também é reaplicada depois da 00010: derruba as tabelas
	// dela para o reapply não bater em "already exists".
	if _, err := amb.pool.Exec(ctx,
		"drop table if exists app.goal_contributions, app.goals"); err != nil {
		t.Fatalf("drop tabelas 00014: %v", err)
	}
	// A 00013 (HX4-02) criou colunas e índice que o reapply recria.
	down13, errDown := store.LerDownDaMigration("migrations/00013_contas_pagar_receber.sql")
	if errDown != nil {
		t.Fatalf("ler Down da 00013: %v", errDown)
	}
	if _, err := amb.pool.Exec(ctx, down13); err != nil {
		t.Fatalf("drop colunas/índice 00013: %v", err)
	}

	semearRecorrencia(t, ctx, amb, userA, "2026-01")
	var recID string
	_ = amb.pool.QueryRow(ctx,
		"select id from app.recurrences where user_id = $1 limit 1", userA).Scan(&recID)

	for i := 0; i < 2; i++ {
		if _, err := amb.pool.Exec(ctx, `
			insert into app.transactions
			       (user_id, account_id, kind, amount, occurred_on, competencia, recurrence_id)
			values ($1, (select id from app.accounts where user_id=$1 limit 1),
			        'expense', 1000, current_date, '2026-03', $2)`, userA, recID); err != nil {
			t.Fatalf("semear duplicata: %v", err)
		}
	}

	err := store.Migrate(ctx, store.Config{
		ConnectionString: amb.dsnComPapel(t, "hub_migrator", senhaMig),
		RootCertPEM:      amb.rootPEM,
	})
	if err == nil {
		t.Fatal("B07: a 00010 foi aplicada com duplicata existente; deveria falhar")
	}
	msg := err.Error()
	if !strings.Contains(msg, "duplicatas") {
		t.Errorf("mensagem sem a palavra 'duplicatas': %v", err)
	}
	if !strings.Contains(msg, "2026-03") {
		t.Errorf("mensagem não nomeia a competência duplicada: %v", err)
	}
}

// TestMigration00010DownRemoveIndice prova que o Down roda e limpa.
func TestMigration00010DownRemoveIndice(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)

	db, limpar, err := store.AbrirSQLParaTeste(ctx, store.Config{
		ConnectionString: amb.dsnComPapel(t, "hub_migrator", senhaMig),
		RootCertPEM:      amb.rootPEM,
	})
	if err != nil {
		t.Fatalf("abrir conexão de migração: %v", err)
	}
	defer limpar()
	defer db.Close()

	down, err := store.LerDownDaMigration("migrations/00010_recorrencias_idempotencia.sql")
	if err != nil {
		t.Fatalf("ler Down: %v", err)
	}
	if _, err := db.ExecContext(ctx, down); err != nil {
		t.Fatalf("Down da 00010 falhou: %v", err)
	}

	var existe bool
	if err := amb.pool.QueryRow(ctx, `
		select exists(select 1 from pg_indexes
		   where schemaname='app' and indexname='transactions_recorrencia_competencia_uq')`).
		Scan(&existe); err != nil {
		t.Fatalf("consultar índice: %v", err)
	}
	if existe {
		t.Error("B07: Down deixou o índice criado")
	}
}
