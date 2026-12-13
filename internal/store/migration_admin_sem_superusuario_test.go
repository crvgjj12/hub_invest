package store_test

// HUB-PROD20-FIX (#2325): a 00001 precisa rodar com administrador SEM superusuário.
//
// O ensaio da #2172 migrou como o superusuário do container e não viu que
// `alter role hub_app nosuperuser ...` exige SUPERUSER: no Supabase o
// administrador não é superusuário e a 00001 parava com
// "permission denied to alter role". Os testes abaixo migram com um papel
// administrador de verdade — CREATEROLE, CREATEDB, REPLICATION e BYPASSRLS,
// sem SUPERUSER — que é o caso do Supabase.

import (
	"context"
	"fmt"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	adminSemSuper = "hub_admin_teste"
	senhaAdmin    = "senha-ficticia-admin"
	bancoAdmin    = "hub_admin_teste_db"
	bancoAdminPre = "hub_admin_pre_criado"
)

// criarAdminSemSuperusuario cria o papel administrador (tudo, menos SUPERUSER)
// e um banco vazio que pertence a ele. Devolve a DSN do administrador.
func criarAdminSemSuperusuario(t *testing.T, ctx context.Context, amb *ambiente, banco string) string {
	t.Helper()

	if _, err := amb.pool.Exec(ctx, fmt.Sprintf(
		`create role %s login password '%s' createrole createdb replication bypassrls`,
		adminSemSuper, senhaAdmin)); err != nil {
		t.Fatalf("criar papel administrador: %v", err)
	}
	var super bool
	if err := amb.pool.QueryRow(ctx,
		"select rolsuper from pg_roles where rolname = $1", adminSemSuper).Scan(&super); err != nil {
		t.Fatalf("conferir rolsuper: %v", err)
	}
	if super {
		t.Fatalf("%s virou superusuário; o teste perde o sentido", adminSemSuper)
	}
	if _, err := amb.pool.Exec(ctx, fmt.Sprintf("create database %s owner %s", banco, adminSemSuper)); err != nil {
		t.Fatalf("criar banco %s: %v", banco, err)
	}
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=verify-full",
		adminSemSuper, senhaAdmin, amb.host, amb.port, banco)
}

// abrirComoAdmin abre um pool com o papel administrador sem superusuário.
func abrirComoAdmin(t *testing.T, ctx context.Context, amb *ambiente, dsn string) *pgxpool.Pool {
	t.Helper()
	pool, err := store.NewPool(ctx, store.Config{
		ConnectionString: dsn,
		RootCertPEM:      amb.rootPEM,
		MaxConns:         2,
	})
	if err != nil {
		t.Fatalf("abrir pool do administrador: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// TestMigration00001RodaComAdminSemSuperusuario é o caso do Supabase: papel
// administrador sem SUPERUSER, banco vazio, todas as migrations do zero.
func TestMigration00001RodaComAdminSemSuperusuario(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	dsn := criarAdminSemSuperusuario(t, ctx, amb, bancoAdmin)
	admin := abrirComoAdmin(t, ctx, amb, dsn)

	// Passo administrativo do runbook, feito pelo próprio administrador.
	if _, err := admin.Exec(ctx, `
		do $$
		begin
		  if not exists (select 1 from pg_roles where rolname='hub_privacy_owner') then
		    create role hub_privacy_owner nologin noinherit;
		  end if;
		end $$;`); err != nil {
		t.Fatalf("criar hub_privacy_owner como administrador: %v", err)
	}
	if _, err := admin.Exec(ctx, "grant hub_privacy_owner to current_user"); err != nil {
		t.Fatalf("grant hub_privacy_owner to current_user: %v", err)
	}

	if err := store.Migrate(ctx, store.Config{
		ConnectionString: dsn,
		RootCertPEM:      amb.rootPEM,
	}); err != nil {
		t.Fatalf("migrations com administrador sem superusuário: %v", err)
	}

	pendentes, err := store.MigrateStatus(ctx, store.Config{
		ConnectionString: dsn,
		RootCertPEM:      amb.rootPEM,
	})
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if len(pendentes) != 0 {
		t.Fatalf("esperava 0 migrations pendentes, veio %v", pendentes)
	}

	var tabelas int
	if err := admin.QueryRow(ctx, `
		select count(*) from information_schema.tables
		where table_schema = 'app' and table_type = 'BASE TABLE'`).Scan(&tabelas); err != nil {
		t.Fatalf("contar tabelas: %v", err)
	}
	if tabelas != 22 {
		t.Errorf("tabelas em app = %d, quer 22", tabelas)
	}

	var dono string
	if err := admin.QueryRow(ctx, `
		select r.rolname
		from pg_proc p
		join pg_namespace n on n.oid = p.pronamespace
		join pg_roles r on r.oid = p.proowner
		where n.nspname = 'app' and p.proname = 'privacy_delete_my_account'`).Scan(&dono); err != nil {
		t.Fatalf("dono de app.privacy_delete_my_account: %v", err)
	}
	if dono != "hub_privacy_owner" {
		t.Errorf("dono da função = %s, quer hub_privacy_owner", dono)
	}

	var superApp, bypassApp bool
	if err := admin.QueryRow(ctx,
		"select rolsuper, rolbypassrls from pg_roles where rolname = 'hub_app'").Scan(&superApp, &bypassApp); err != nil {
		t.Fatalf("conferir hub_app: %v", err)
	}
	if superApp {
		t.Error("hub_app saiu superusuário")
	}
	if bypassApp {
		t.Error("hub_app saiu com BYPASSRLS")
	}
}

// TestMigration00001DesligaPoderesDoHubAppCriadoAntes cobre a base em que
// `hub_app` já existe com CREATEDB ligado: a guarda da 00001 dispara e o ALTER
// desliga os poderes. Roda como superusuário porque negar esses atributos é
// justamente o que exige SUPERUSER — com administrador comum a migration falha
// alto, que é a outra metade da garantia.
func TestMigration00001DesligaPoderesDoHubAppCriadoAntes(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)

	if _, err := amb.pool.Exec(ctx, "create role hub_app nologin noinherit createdb"); err != nil {
		t.Fatalf("criar hub_app com CREATEDB: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, fmt.Sprintf("create database %s", bancoAdminPre)); err != nil {
		t.Fatalf("criar banco: %v", err)
	}
	dsnPre := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=verify-full",
		testUser, testPass, amb.host, amb.port, bancoAdminPre)

	// Mesmo passo administrativo do runbook, agora antes do migrate.
	if _, err := amb.pool.Exec(ctx, `
		do $$
		begin
		  if not exists (select 1 from pg_roles where rolname='hub_privacy_owner') then
		    create role hub_privacy_owner nologin noinherit;
		  end if;
		end $$;`); err != nil {
		t.Fatalf("criar hub_privacy_owner: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, "grant hub_privacy_owner to current_user"); err != nil {
		t.Fatalf("grant hub_privacy_owner: %v", err)
	}

	if err := store.Migrate(ctx, store.Config{
		ConnectionString: dsnPre,
		RootCertPEM:      amb.rootPEM,
	}); err != nil {
		t.Fatalf("migrations com hub_app pré-existente: %v", err)
	}

	var superApp, bypassApp, createdbApp, createroleApp bool
	if err := amb.pool.QueryRow(ctx, `
		select rolsuper, rolbypassrls, rolcreatedb, rolcreaterole
		from pg_roles where rolname = 'hub_app'`).
		Scan(&superApp, &bypassApp, &createdbApp, &createroleApp); err != nil {
		t.Fatalf("conferir hub_app: %v", err)
	}
	if superApp || bypassApp || createdbApp || createroleApp {
		t.Errorf("hub_app ainda tem poder a mais: super=%v bypassrls=%v createdb=%v createrole=%v",
			superApp, bypassApp, createdbApp, createroleApp)
	}
}
