package store_test

import (
	"context"
	"strings"
	"testing"
)

// H33: a 00021 dá identidade ao item importado (legacy_key) e aceita o lote
// 'legacy'. Down remove sem apagar dado; up reaplica.

func TestMigration00021LegacyKey(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)

	conferir00021(t, ctx, amb, true)

	// Down: coluna, índice e o formato 'legacy' somem.
	desfazer(t, ctx, amb, "migrations/00023_marcas_ir.sql", 23)
	desfazer(t, ctx, amb, "migrations/00022_assinaturas_marcas.sql", 22)
	desfazer(t, ctx, amb, "migrations/00021_importacao_legado.sql", 21)
	conferir00021(t, ctx, amb, false)

	// Up de novo: idempotente e volta ao estado final.
	migrarComoMigrator(t, ctx, amb)
	conferir00021(t, ctx, amb, true)
}

// conferir00021 checa o estado esperado da migration no banco.
func conferir00021(t *testing.T, ctx context.Context, amb *ambiente, aplicada bool) {
	t.Helper()

	var existe bool
	if err := amb.pool.QueryRow(ctx, `
		select exists(
		  select 1 from information_schema.columns
		   where table_schema = 'app' and table_name = 'imported_items'
		     and column_name = 'legacy_key')`).Scan(&existe); err != nil {
		t.Fatalf("consultar coluna: %v", err)
	}
	if existe != aplicada {
		t.Fatalf("legacy_key existe = %v, quer %v", existe, aplicada)
	}

	var indice bool
	if err := amb.pool.QueryRow(ctx, `
		select exists(select 1 from pg_indexes
		 where schemaname = 'app' and indexname = 'imported_items_legacy_uidx')`).Scan(&indice); err != nil {
		t.Fatalf("consultar índice: %v", err)
	}
	if indice != aplicada {
		t.Fatalf("índice existe = %v, quer %v", indice, aplicada)
	}

	var definicao string
	if err := amb.pool.QueryRow(ctx, `
		select pg_get_constraintdef(oid)
		  from pg_constraint
		 where conrelid = 'app.import_batches'::regclass
		   and contype = 'c'
		   and pg_get_constraintdef(oid) ilike '%format%'`).Scan(&definicao); err != nil {
		t.Fatalf("consultar CHECK de format: %v", err)
	}
	if strings.Contains(definicao, "legacy") != aplicada {
		t.Fatalf("CHECK de format = %s, quer legacy = %v", definicao, aplicada)
	}
}
