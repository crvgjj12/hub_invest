package store_test

import (
	"context"
	"strings"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/store"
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

	// Desfaz a 00009 aplicada pelo superusuário e reaplica como hub_migrator.
	if _, err := amb.pool.Exec(ctx, "delete from goose_db_version where version_id = 9"); err != nil {
		t.Fatalf("reset da versão 9: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, "drop function if exists app.privacy_delete_my_account() cascade"); err != nil {
		t.Fatalf("drop função: %v", err)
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
