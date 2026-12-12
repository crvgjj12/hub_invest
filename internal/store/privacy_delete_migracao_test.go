package store_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Reprodução da reprovação da Minúcia no SEG-1 (c3dd1a4).
//
// Os testes anteriores migravam com o superusuário do container, o que
// mascarava três defeitos que só aparecem com os papéis reais:
//
//  1. A 00009 não roda: `hub_migrator` não tem CREATEROLE (permission denied
//     to create role) e, mesmo com admin sem superusuário, dar a função a
//     `hub_privacy_owner` exige poder SET ROLE nele.
//  2. A guarda "sobrou linha" é cega sob RLS: sem a política de SELECT da
//     tabela, o count() da verificação devolve 0 linhas visíveis e a função
//     devolve sucesso com os dados ainda lá (204 falso).
//  3. O Down falha: o dono da função não pode ser dropado enquanto o EXECUTE
//     em app.current_user_id() continuar concedido a ele.

// passoAdminSeg1 faz o pré-requisito do runbook: cria o papel dono da função
// e concede ao hub_migrator. Idempotente: pode rodar em todo teste.
//
// Em produção isso é feito uma vez, por quem tem CREATEROLE, antes do
// `hubctl migrate`. O teste não pode criar o papel como hub_migrator porque
// ele não tem CREATEROLE — é exatamente o defeito que a Minúcia apontou.
func passoAdminSeg1(t *testing.T, ctx context.Context, amb *ambiente) {
	t.Helper()
	if _, err := amb.pool.Exec(ctx, `
		do $$
		begin
		  if not exists (select 1 from pg_roles where rolname='hub_privacy_owner') then
		    create role hub_privacy_owner nologin noinherit;
		  end if;
		end $$;`); err != nil {
		t.Fatalf("criar hub_privacy_owner (passo admin): %v", err)
	}
	if _, err := amb.pool.Exec(ctx, "grant hub_privacy_owner to hub_migrator"); err != nil {
		t.Fatalf("grant hub_privacy_owner to hub_migrator (passo admin): %v", err)
	}
}

// migrarComMigrator aplica TODAS as migrations e depois reaplica a 00009 pelo
// caminho de produção (papel hub_migrator, sem superuser).
//
// O bootstrap até a 00008 usa o papel administrador do container porque é ele
// que cria o próprio hub_migrator na 00001 — em produção o papel já existe
// antes. O que importa aqui é que a 00009, a migration nova, seja exercitada
// pelo papel de DDL real.
func migrarComMigrator(t *testing.T, ctx context.Context, amb *ambiente) {
	t.Helper()

	// Passo administrativo do runbook: cria o papel dono e concede ao migrator.
	// É o que um DBA faz antes do `hubctl migrate` em produção.
	if _, err := amb.pool.Exec(ctx, `
		do $$
		begin
		  if not exists (select 1 from pg_roles where rolname='hub_privacy_owner') then
		    create role hub_privacy_owner nologin noinherit;
		  end if;
		end $$;`); err != nil {
		t.Fatalf("criar hub_privacy_owner (passo admin): %v", err)
	}
	if err := store.Migrate(ctx, store.Config{
		ConnectionString: amb.dsn,
		RootCertPEM:      amb.rootPEM,
	}); err != nil {
		t.Fatalf("migração de bootstrap: %v", err)
	}

	if _, err := amb.pool.Exec(ctx, "grant hub_privacy_owner to hub_migrator"); err != nil {
		t.Fatalf("grant hub_privacy_owner to hub_migrator (passo admin): %v", err)
	}

	// Desfaz a 00009 a 00014 aplicadas pelo superusuário e reaplica como hub_migrator.
	// (A 00011 entra aqui: se ficar aplicada, o goose recusa 9 e 10 como fora de ordem.
	// O mesmo vale para as 00012, 00013 e 00014.)
	desfazerMigrationsRecentes(t, ctx, amb)
	if _, err := amb.pool.Exec(ctx, "delete from goose_db_version where version_id in (9, 10, 11, 12, 13, 14, 15, 16)"); err != nil {
		t.Fatalf("reset das versões 9 a 14: %v", err)
	}
	// A 00012 (HX3-02) e a 00014 (HX6-02) criaram tabelas que o reapply recria:
	// derruba para valer a ordem.
	if _, err := amb.pool.Exec(ctx, "drop table if exists app.goal_contributions, app.goals, app.seasonal_expenses, app.budgets"); err != nil {
		t.Fatalf("drop tabelas 00012/00014: %v", err)
	}
	// A 00013 (HX4-02) criou colunas e índice que o reapply recria.
	down13, errDown := store.LerDownDaMigration("migrations/00013_contas_pagar_receber.sql")
	if errDown != nil {
		t.Fatalf("ler Down da 00013: %v", errDown)
	}
	if _, err := amb.pool.Exec(ctx, down13); err != nil {
		t.Fatalf("drop colunas/índice 00013: %v", err)
	}
	// A 00017 (HX1-02) tambem precisa voltar: sem o reset, o goose recusa
	// reaplicar 9..14 abaixo da versao 17. O Down dela restaura a função e
	// derruba as tabelas/colunas novas.
	if _, err := amb.pool.Exec(ctx, "delete from goose_db_version where version_id = 17"); err != nil {
		t.Fatalf("reset da versão 17: %v", err)
	}
	down17, errDown17 := store.LerDownDaMigration("migrations/00017_lancamentos_mais.sql")
	if errDown17 != nil {
		t.Fatalf("ler Down da 00017: %v", errDown17)
	}
	if _, err := amb.pool.Exec(ctx, down17); err != nil {
		t.Fatalf("drop tabelas/colunas 00017: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, "drop function if exists app.privacy_delete_my_account() cascade"); err != nil {
		t.Fatalf("drop função: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, "drop index if exists app.transactions_recorrencia_competencia_uq"); err != nil {
		t.Fatalf("drop índice 00010: %v", err)
	}
	// O bootstrap rodou a 00009 como superusuário e deixou grants no schema
	// concedidos por ele. Só o grantor revoga, então o hub_migrator não
	// conseguiria desfazer o CREATE da 00009. Limpa o estado para o reapply
	// refletir a produção, onde a 00009 roda uma única vez como migrator.
	if _, err := amb.pool.Exec(ctx, "revoke all on schema app from hub_privacy_owner"); err != nil {
		t.Fatalf("limpar grants do schema: %v", err)
	}
	// Em produção o schema nasce da 00001 rodada pelo hub_migrator, então o
	// dono é ele. Aqui o bootstrap foi pelo superusuário; passar a propriedade
	// é o que permite o reapply conceder e revogar o CREATE do dono da função.
	if _, err := amb.pool.Exec(ctx, "alter schema app owner to hub_migrator"); err != nil {
		t.Fatalf("owner do schema app: %v", err)
	}

	if _, err := amb.pool.Exec(ctx,
		"alter role hub_migrator with login password '"+senhaMig+"'"); err != nil {
		t.Fatalf("senha do migrator: %v", err)
	}
	// Em produção a tabela de versões é criada pelo próprio hub_migrator. Aqui
	// o bootstrap foi feito pelo superusuário, então a propriedade é passada.
	if _, err := amb.pool.Exec(ctx,
		"alter table goose_db_version owner to hub_migrator"); err != nil {
		t.Fatalf("owner de goose_db_version: %v", err)
	}
	// Em produção quem cria as tabelas é o hub_migrator; o bootstrap do teste
	// foi pelo superusuário, então a propriedade é passada para reproduzir o
	// ambiente real (é isso que faz o GRANT da 00009 valer).
	if _, err := amb.pool.Exec(ctx, `
		do $$
		declare t record;
		begin
		  for t in select tablename from pg_tables where schemaname='app' loop
		    execute format('alter table app.%I owner to hub_migrator', t.tablename);
		  end loop;
		end $$;`); err != nil {
		t.Fatalf("owner das tabelas: %v", err)
	}

	err := store.Migrate(ctx, store.Config{
		ConnectionString: amb.dsnComPapel(t, "hub_migrator", senhaMig),
		RootCertPEM:      amb.rootPEM,
	})
	if err != nil {
		t.Fatalf("00009 como hub_migrator (sem superuser) falhou: %v", err)
	}
}

// TestMigration00009RodaComMigratorSemSuperusuario é o teste que faltava:
// a migration nova aplicada pelo papel de DDL real, sem superusuário.
func TestMigration00009RodaComMigratorSemSuperusuario(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)

	migrarComMigrator(t, ctx, amb)

	var dono string
	if err := amb.pool.QueryRow(ctx, `
		select r.rolname from pg_proc p join pg_roles r on r.oid = p.proowner
		where p.proname = 'privacy_delete_my_account'`).Scan(&dono); err != nil {
		t.Fatalf("função ausente após migração: %v", err)
	}
	if dono != "hub_privacy_owner" {
		t.Errorf("dono da função = %s; esperado hub_privacy_owner", dono)
	}

	var pode bool
	if err := amb.pool.QueryRow(ctx,
		"select has_function_privilege('hub_app', 'app.privacy_delete_my_account()', 'EXECUTE')").
		Scan(&pode); err != nil {
		t.Fatalf("has_function_privilege: %v", err)
	}
	if !pode {
		t.Error("hub_app não recebeu EXECUTE na função")
	}

	// O CREATE no schema só existe durante o ALTER OWNER. Em repouso o dono
	// fica sem DDL (ADR-002): sem CREATE ele não cria tabela nem função.
	var podeCriar bool
	if err := amb.pool.QueryRow(ctx,
		"select has_schema_privilege('hub_privacy_owner', 'app', 'CREATE')").
		Scan(&podeCriar); err != nil {
		t.Fatalf("has_schema_privilege: %v", err)
	}
	if podeCriar {
		t.Error("hub_privacy_owner ainda tem CREATE no schema app em repouso")
	}
}

// TestMigration00009DownFunciona prova que o Down roda de verdade. Antes isso
// falhava com "role cannot be dropped": o EXECUTE em app.current_user_id()
// continuava concedido ao dono da função.
func TestMigration00009DownFunciona(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComMigrator(t, ctx, amb)

	db, limpar, err := store.AbrirSQLParaTeste(ctx, store.Config{
		ConnectionString: amb.dsnComPapel(t, "hub_migrator", senhaMig),
		RootCertPEM:      amb.rootPEM,
	})
	if err != nil {
		t.Fatalf("abrir conexão de migração: %v", err)
	}
	defer limpar()
	defer db.Close()

	down, err := store.LerDownDaMigration("migrations/00009_privacy_delete.sql")
	if err != nil {
		t.Fatalf("ler Down: %v", err)
	}
	if _, err := db.ExecContext(ctx, down); err != nil {
		t.Fatalf("Down da 00009 falhou: %v", err)
	}

	var funcao, politicas int
	if err := amb.pool.QueryRow(ctx, `
		select count(*) from pg_proc p join pg_namespace n on n.oid=p.pronamespace
		where n.nspname='app' and p.proname='privacy_delete_my_account'`).Scan(&funcao); err != nil {
		t.Fatalf("checar função: %v", err)
	}
	if funcao != 0 {
		t.Error("Down deixou a função privacy_delete_my_account criada")
	}
	if err := amb.pool.QueryRow(ctx, `
		select count(*) from pg_policy where polname like 'privacy_owner_%'`).Scan(&politicas); err != nil {
		t.Fatalf("checar políticas: %v", err)
	}
	if politicas != 0 {
		t.Errorf("Down deixou %d política(s) privacy_owner_*", politicas)
	}
}

// TestGuardaSobrouLinhaNaoEhCegaSobRLS é o teste central do defeito 2.
//
// Sem a política de SELECT de UMA tabela, a verificação "não sobrou linha"
// conta zero linhas invisíveis e a função devolve sucesso com os dados ainda
// lá. A correção tem que falhar ALTO nesse caso, não devolver 204.
func TestGuardaSobrouLinhaNaoEhCegaSobRLS(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComMigrator(t, ctx, amb)
	amb.definirSenha(t, ctx)
	tornarTabelasDoMigrator(t, ctx, amb)

	pool := abrirApp(t, ctx, amb)
	semearContaCompleta(t, ctx, amb, userA)

	// Tira a política de SELECT de `accounts`: a tabela fica invisível para a
	// verificação, mas as linhas continuam lá.
	if _, err := amb.pool.Exec(ctx,
		"drop policy if exists privacy_owner_select on app.accounts"); err != nil {
		t.Fatalf("drop policy: %v", err)
	}

	contagens, err := executarExclusaoComErro(ctx, pool, userA)
	if err == nil {
		var restou int
		_ = amb.pool.QueryRow(ctx,
			"select count(*) from app.accounts where user_id=$1", userA).Scan(&restou)
		if restou > 0 {
			t.Fatalf("204 FALSO: função devolveu %q mas %d linha(s) de accounts sobraram",
				contagens, restou)
		}
		return
	}
	msg := strings.ToLower(err.Error())
	if !strings.Contains(msg, "insegura") && !strings.Contains(msg, "politica") &&
		!strings.Contains(msg, "incompleta") {
		t.Errorf("erro inesperado da guarda: %v", err)
	}
}

// TestPrivacyDelete_SearchPathMalicioso prova a defesa do search_path fixo.
//
// Sem `pg_temp` por último e sem os catálogos qualificados, o Postgres acha
// primeiro uma tabela temporária do chamador: aqui, um `pg_class`/`pg_policy`
// falsos e vazios. A guarda da função consultaria essas tabelas, não veria
// política nenhuma e o `raise` nunca dispararia — a exclusão passaria apagando
// zero linhas (204 falso), que é o defeito de LGPD do ADR.
//
// O cenário força a guarda a abortar: dropa `privacy_owner_select` de uma
// tabela app. Com o search_path íntegro, a função vê a falta e levanta 23514.
func TestPrivacyDelete_SearchPathMalicioso(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComMigrator(t, ctx, amb)
	amb.definirSenha(t, ctx)
	tornarTabelasDoMigrator(t, ctx, amb)

	pool := abrirApp(t, ctx, amb)
	semearContaCompleta(t, ctx, amb, userA)

	if _, err := amb.pool.Exec(ctx,
		"drop policy if exists privacy_owner_select on app.accounts"); err != nil {
		t.Fatalf("drop policy: %v", err)
	}

	// Mesma sessão do chamador: cria as tabelas temporárias que sombreiam o
	// catálogo e chama a função na MESMA transação (SET LOCAL + SELECT).
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	for _, ddl := range []string{
		`create temp table pg_class (relname name, relnamespace oid, relkind char, oid oid)`,
		`create temp table pg_policy (polname name, polrelid oid, polcmd char)`,
	} {
		if _, err := tx.Exec(ctx, ddl); err != nil {
			t.Fatalf("criar isca temporária: %v", err)
		}
	}

	if _, err := tx.Exec(ctx, "select set_config('app.user_id', $1, true)", userA); err != nil {
		t.Fatalf("set app.user_id: %v", err)
	}

	_, err = tx.Exec(ctx, "select app.privacy_delete_my_account()")
	if err == nil {
		t.Fatal("guarda foi pulada: a função devolveu sucesso com a política ausente")
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		t.Fatalf("erro esperado 23514, veio: %v", err)
	}
}

// executarExclusaoComErro é a mesma chamada de executarExclusao, mas devolve o
// erro em vez de falhar o teste.
func executarExclusaoComErro(ctx context.Context, pool *pgxpool.Pool, userID string) (string, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, "select set_config('app.user_id', $1, true)", userID); err != nil {
		return "", err
	}
	var contagens string
	if err := tx.QueryRow(ctx, "select app.privacy_delete_my_account()::text").Scan(&contagens); err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return contagens, nil
}
