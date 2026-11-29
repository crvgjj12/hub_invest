package store_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/store"
)

// Helpers do B07. Ficam aqui (e não em privacy_delete_migracao_test.go, que é
// do SEG-1) para a branch do B07 compilar sozinha — ela sai da main, sem o
// SEG-1. Quando as duas entrarem, quem duplicar some no merge.

// migrarComoMigrator aplica TODAS as migrations pelo papel de DDL real
// (hub_migrator, sem superuser). É o caminho de produção.
//
// O bootstrap até a 00008 usa o papel administrador do container porque é ele
// que cria o próprio hub_migrator na 00001; em produção o papel já existe.
// A migration nova (00010) é então exercitada pelo hub_migrator de verdade.
func migrarComoMigrator(t *testing.T, ctx context.Context, amb *ambiente) {
	t.Helper()

	// Pré-requisito do SEG-1 (00009) quando ele estiver presente: o papel dono
	// da função nasce fora da migration. Criar aqui é inofensivo na branch que
	// não tem a 00009 (o papel só fica sem uso).
	if _, err := amb.pool.Exec(ctx, `
		do $$
		begin
		  if not exists (select 1 from pg_roles where rolname='hub_privacy_owner') then
		    create role hub_privacy_owner nologin noinherit;
		  end if;
		end $$;`); err != nil {
		t.Fatalf("passo admin (papel): %v", err)
	}

	if err := store.Migrate(ctx, store.Config{
		ConnectionString: amb.dsn,
		RootCertPEM:      amb.rootPEM,
	}); err != nil {
		t.Fatalf("migração de bootstrap: %v", err)
	}

	if _, err := amb.pool.Exec(ctx, "grant hub_privacy_owner to hub_migrator"); err != nil {
		t.Fatalf("passo admin (grant): %v", err)
	}
	if _, err := amb.pool.Exec(ctx,
		"alter role hub_migrator with login password '"+senhaMig+"'"); err != nil {
		t.Fatalf("senha do migrator: %v", err)
	}
	if _, err := amb.pool.Exec(ctx,
		"alter table goose_db_version owner to hub_migrator"); err != nil {
		t.Fatalf("owner de goose_db_version: %v", err)
	}

	// Em produção quem cria as tabelas é o hub_migrator. Aqui o bootstrap foi
	// pelo superusuário, então a propriedade é passada para reproduzir o
	// ambiente real (é isso que faz o GRANT e o ALTER TABLE da 00010 valerem).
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
}

// tornarTabelasDoMigratorGet transfere a propriedade das tabelas de `app` para
// o hub_migrator (papel sem superuser/bypassrls), como em produção.
//
// Sem isso o `postgres` do container é dono e o RLS não é aplicado — e testes
// de DELETE/UNIQUE passam mesmo quando deveriam falhar.
func tornarTabelasDoMigratorGet(t *testing.T, ctx context.Context, amb *ambiente) []string {
	t.Helper()

	rows, err := amb.pool.Query(ctx,
		`select tablename from pg_tables where schemaname = 'app' order by tablename`)
	if err != nil {
		t.Fatalf("listar tabelas: %v", err)
	}
	var tabelas []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatalf("scan: %v", err)
		}
		tabelas = append(tabelas, n)
	}
	rows.Close()

	for _, n := range tabelas {
		if _, err := amb.pool.Exec(ctx,
			fmt.Sprintf("alter table app.%s owner to hub_migrator", n)); err != nil {
			t.Fatalf("owner de %s: %v", n, err)
		}
	}
	return tabelas
}

// semearRecorrencia cria o mínimo para exercitar a geração: conta, categoria,
// cartão e uma recorrência mensal. Devolve o id da recorrência.
func semearRecorrencia(t *testing.T, ctx context.Context, amb *ambiente, userID, startComp string) string {
	t.Helper()

	set := func(sql string, args ...any) {
		if _, err := amb.pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("semear: %v", err)
		}
	}

	set(`insert into app.accounts (user_id, name, kind, opening_balance)
	     values ($1, 'Conta', 'checking', 0)`, userID)
	set(`insert into app.categories (user_id, name, kind, nature)
	     values ($1, 'Mercado', 'expense', 'variable')`, userID)
	set(`insert into app.cards (user_id, name, credit_limit, closing_day, due_day)
	     values ($1, 'Cartão', 100000, 5, 15)`, userID)

	var id string
	err := amb.pool.QueryRow(ctx, `
		insert into app.recurrences
		       (user_id, account_id, kind, amount, description, day_of_month, start_comp)
		values ($1, (select id from app.accounts where user_id=$1 limit 1),
		        'expense', 500, 'Assinatura', 5, $2)
		returning id`, userID, startComp).Scan(&id)
	if err != nil {
		t.Fatalf("semear recorrência: %v", err)
	}
	return id
}
