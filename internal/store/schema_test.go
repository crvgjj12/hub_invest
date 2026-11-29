package store_test

import (
	"context"
	"strings"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/store"
)

// TestMigracoesSobemERepetirNaoMuda prova que a migration aplica em banco vazio
// e que rodar de novo não altera o esquema.
func TestMigracoesSobemERepetirNaoMuda(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)

	amb.migrar(t, ctx)

	// Snapshot do esquema depois da primeira aplicação.
	antes := esquemaDeApp(t, ctx, amb)

	// Segunda chamada: tem que ser no-op.
	if err := store.Migrate(ctx, store.Config{ConnectionString: amb.dsn, RootCertPEM: amb.rootPEM}); err != nil {
		t.Fatalf("migrate repetido: %v", err)
	}
	depois := esquemaDeApp(t, ctx, amb)

	if antes != depois {
		t.Fatalf("esquema mudou na segunda execução:\nantes:\n%s\ndepois:\n%s", antes, depois)
	}

	// Permanecem as versões aplicadas.
	pendentes, err := store.MigrateStatus(ctx, store.Config{ConnectionString: amb.dsn, RootCertPEM: amb.rootPEM})
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if len(pendentes) != 0 {
		t.Fatalf("esperava 0 migrations pendentes, veio %v", pendentes)
	}
}

// TestTabelasFicamNoSchemaApp prova que nada foi criado em `public` por engano.
func TestTabelasFicamNoSchemaApp(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	rows, err := amb.pool.Query(ctx,
		`select table_name from information_schema.tables
		 where table_schema = 'app' and table_type = 'BASE TABLE'
		 order by table_name`)
	if err != nil {
		t.Fatalf("listar tabelas: %v", err)
	}
	defer rows.Close()

	var nomes []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatalf("scan: %v", err)
		}
		nomes = append(nomes, n)
	}
	esperadas := map[string]bool{
		"accounts": false, "categories": false, "cards": false, "transactions": false,
	}
	for _, n := range nomes {
		if _, ok := esperadas[n]; ok {
			esperadas[n] = true
		}
	}
	for nome, achou := range esperadas {
		if !achou {
			t.Errorf("tabela %s não existe em app", nome)
		}
	}
}

// TestRLLigadoEForcadoEmTodasAsTabelas prova o requisito de Cyber: nenhuma
// tabela de `app` pode estar sem RLS e sem FORCE.
func TestRLLigadoEForcadoEmTodasAsTabelas(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	rows, err := amb.pool.Query(ctx,
		`select c.relname, c.relrowsecurity, c.relforcerowsecurity
		 from pg_class c
		 join pg_namespace n on n.oid = c.relnamespace
		 where n.nspname = 'app' and c.relkind = 'r'
		 order by c.relname`)
	if err != nil {
		t.Fatalf("consultar pg_class: %v", err)
	}
	defer rows.Close()

	total := 0
	for rows.Next() {
		var nome string
		var rls, force bool
		if err := rows.Scan(&nome, &rls, &force); err != nil {
			t.Fatalf("scan: %v", err)
		}
		total++
		if !rls {
			t.Errorf("%s está sem RLS", nome)
		}
		if !force {
			t.Errorf("%s está sem FORCE ROW LEVEL SECURITY", nome)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("rows: %v", err)
		}
	}
	if total == 0 {
		t.Fatal("nenhuma tabela encontrada em app")
	}
}

// TestAnonEAuthenticatedSemAcessoAoApp prova que os papéis do Supabase não
// conseguem sequer enxergar o schema `app`. É o que impede o PostgREST de
// expor as tabelas mesmo com a chave `anon` vazada.
func TestAnonEAuthenticatedSemAcessoAoApp(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	for _, papel := range []string{"anon", "authenticated"} {
		var temUso, temSelect, temAppInsert bool
		err := amb.pool.QueryRow(ctx, `
			select
			  has_schema_privilege($1, 'app', 'usage'),
			  has_schema_privilege($1, 'app', 'create'),
			  case when exists (select 1 from pg_class c join pg_namespace n on n.oid=c.relnamespace
			                    where n.nspname='app' and c.relname='accounts')
			       then has_table_privilege($1, 'app.accounts', 'select')
			       else false end
		`, papel).Scan(&temUso, &temSelect, &temAppInsert)
		if err != nil {
			t.Fatalf("consultar privilégios de %s: %v", papel, err)
		}
		if temUso {
			t.Errorf("%s tem USAGE no schema app", papel)
		}
		if temSelect {
			t.Errorf("%s tem CREATE no schema app", papel)
		}
		if temAppInsert {
			t.Errorf("%s consegue SELECT em app.accounts", papel)
		}
	}
}

// TestHubAppNaoFazDDLNemDelete prova o papel mínimo: só DML.
func TestHubAppNaoFazDDLNemDelete(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	var temCreate, temDelete, temTruncate, temSuper, temBypass bool
	err := amb.pool.QueryRow(ctx, `
		select
		  has_schema_privilege('hub_app', 'app', 'create'),
		  has_table_privilege('hub_app', 'app.accounts', 'delete'),
		  has_table_privilege('hub_app', 'app.accounts', 'truncate'),
		  r.rolsuper,
		  r.rolbypassrls
		from pg_roles r where r.rolname = 'hub_app'
	`).Scan(&temCreate, &temDelete, &temTruncate, &temSuper, &temBypass)
	if err != nil {
		t.Fatalf("consultar hub_app: %v", err)
	}
	if temCreate {
		t.Error("hub_app tem CREATE no schema app")
	}
	if temDelete {
		t.Error("hub_app tem DELETE em app.accounts")
	}
	if temTruncate {
		t.Error("hub_app tem TRUNCATE em app.accounts")
	}
	if temSuper {
		t.Error("hub_app é superusuário")
	}
	if temBypass {
		t.Error("hub_app tem BYPASSRLS")
	}
}

func esquemaDeApp(t *testing.T, ctx context.Context, amb *ambiente) string {
	t.Helper()
	rows, err := amb.pool.Query(ctx, `
		select table_name || '.' || column_name || ':' || data_type
		from information_schema.columns
		where table_schema = 'app'
		order by table_name, ordinal_position`)
	if err != nil {
		t.Fatalf("snapshot do esquema: %v", err)
	}
	defer rows.Close()

	var sb strings.Builder
	for rows.Next() {
		var linha string
		if err := rows.Scan(&linha); err != nil {
			t.Fatalf("scan: %v", err)
		}
		sb.WriteString(linha)
		sb.WriteString("\n")
	}
	return sb.String()
}
