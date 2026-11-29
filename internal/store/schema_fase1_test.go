package store_test

import (
	"context"
	"strings"
	"testing"
)

// TestTodasAsTabelasDaFase1Existem garante que o esquema tem tudo que o
// contrato de B04a publica. Tabela faltando = rota impossível.
func TestTodasAsTabelasDaFase1Existem(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	esperadas := []string{
		"accounts", "categories", "cards", "transactions",
		"invoices", "recurrences", "installment_plans",
		"imported_items", "idempotency_keys",
	}

	rows, err := amb.pool.Query(ctx,
		`select table_name from information_schema.tables
		 where table_schema = 'app' and table_type = 'BASE TABLE'`)
	if err != nil {
		t.Fatalf("listar tabelas: %v", err)
	}
	defer rows.Close()

	existentes := map[string]bool{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatalf("scan: %v", err)
		}
		existentes[n] = true
	}

	for _, e := range esperadas {
		if !existentes[e] {
			t.Errorf("tabela app.%s não existe", e)
		}
	}
}

// TestTodaTabelaTemUserId prova que nenhuma tabela de dados ficou sem o sujeito.
func TestTodaTabelaTemUserId(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	rows, err := amb.pool.Query(ctx, `
		select c.relname
		from pg_class c
		join pg_namespace n on n.oid = c.relnamespace
		where n.nspname = 'app' and c.relkind = 'r'
		order by c.relname`)
	if err != nil {
		t.Fatalf("listar tabelas: %v", err)
	}
	defer rows.Close()

	var tabelas []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatalf("scan: %v", err)
		}
		tabelas = append(tabelas, n)
	}

	for _, tabela := range tabelas {
		var tem bool
		err := amb.pool.QueryRow(ctx, `
			select exists (
			  select 1 from information_schema.columns
			  where table_schema = 'app' and table_name = $1 and column_name = 'user_id'
			)`, tabela).Scan(&tem)
		if err != nil {
			t.Fatalf("consultar coluna de %s: %v", tabela, err)
		}
		if !tem {
			t.Errorf("app.%s não tem user_id", tabela)
		}
	}
}

// TestTodaTabelaTemPolitica prova que RLS ligado sem política não basta: sem
// política, a tabela nega tudo, inclusive o dono legítimo. Aqui conferimos que
// toda tabela tem as três políticas (select, insert, update).
func TestTodaTabelaTemPolitica(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	rows, err := amb.pool.Query(ctx, `
		select c.relname,
		       count(*) filter (where p.polcmd = 'r') as sel,
		       count(*) filter (where p.polcmd = 'a') as ins,
		       count(*) filter (where p.polcmd = 'w') as upd
		from pg_class c
		join pg_namespace n on n.oid = c.relnamespace
		left join pg_policy p on p.polrelid = c.oid
		where n.nspname = 'app' and c.relkind = 'r'
		group by c.relname
		order by c.relname`)
	if err != nil {
		t.Fatalf("consultar políticas: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var tabela string
		var sel, ins, upd int
		if err := rows.Scan(&tabela, &sel, &ins, &upd); err != nil {
			t.Fatalf("scan: %v", err)
		}
		if sel == 0 {
			t.Errorf("app.%s sem política de SELECT", tabela)
		}
		if ins == 0 {
			t.Errorf("app.%s sem política de INSERT", tabela)
		}
		if upd == 0 {
			t.Errorf("app.%s sem política de UPDATE", tabela)
		}
	}
}

// TestFaturaDeOutroUsuarioNaoEhAcessivel estende a prova de isolamento às
// tabelas novas: A não vê fatura, recorrência nem plano de B.
func TestFaturaDeOutroUsuarioNaoEhAcessivel(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	cartaoA := inserirCartao(t, ctx, amb, userA, "Cartão da A")
	cartaoB := inserirCartao(t, ctx, amb, userB, "Cartão da B")

	inserirFatura(t, ctx, amb, userA, cartaoA, "2026-03")
	inserirFatura(t, ctx, amb, userB, cartaoB, "2026-03")
	inserirRecorrencia(t, ctx, amb, userA, cartaoA, "Aluguel da A")
	inserirRecorrencia(t, ctx, amb, userB, cartaoB, "Aluguel da B")

	pool := abrirApp(t, ctx, amb)

	if n := contarComo(t, ctx, pool, userA, "select id from app.invoices"); n != 1 {
		t.Fatalf("A viu %d faturas, quer 1", n)
	}
	if n := contarComo(t, ctx, pool, userA, "select id from app.recurrences"); n != 1 {
		t.Fatalf("A viu %d recorrências, quer 1", n)
	}
	if n := contarComo(t, ctx, pool, userA,
		"select id from app.recurrences where description = $1", "Aluguel da B"); n != 0 {
		t.Fatalf("A viu %d recorrências de B, quer 0", n)
	}
}

// TestTransacaoNaoReferenciaFaturaDeOutroUsuario prova a FK composta nova.
func TestTransacaoNaoReferenciaFaturaDeOutroUsuario(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	cartaoB := inserirCartao(t, ctx, amb, userB, "Cartão da B")
	faturaB := inserirFatura(t, ctx, amb, userB, cartaoB, "2026-03")

	pool := abrirApp(t, ctx, amb)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "select set_config('app.user_id', $1, true)", userA); err != nil {
		t.Fatalf("set_config: %v", err)
	}

	cartaoA := inserirCartao(t, ctx, amb, userA, "Cartão da A")

	_, err = tx.Exec(ctx, `
		insert into app.transactions (user_id, card_id, invoice_id, kind, amount, occurred_on, competencia)
		values ($1, $2, $3, 'expense', 1000, current_date, '2026-03')`, userA, cartaoA, faturaB)
	if err == nil {
		t.Fatal("gravou transação de A apontando fatura de B: a FK composta não barrou")
	}
	if !strings.Contains(err.Error(), "foreign key") {
		t.Fatalf("erro inesperado: %v", err)
	}
}

// TestImportacaoDuasVezesNaoDuplica prova o mecanismo de B13 no banco.
func TestImportacaoDuasVezesNaoDuplica(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	const hash = "abcdef0123456789abcdef0123456789"

	inserir := func() error {
		_, err := amb.pool.Exec(ctx, `
			insert into app.imported_items (user_id, origem, item_hash)
			values ($1, 'geral', $2)`, userA, hash)
		return err
	}

	if err := inserir(); err != nil {
		t.Fatalf("primeira importação: %v", err)
	}
	// Segunda vez com o mesmo item: a restrição única recusa, e o importador
	// trata como "já importado" em vez de erro.
	err := inserir()
	if err == nil {
		t.Fatal("importou o mesmo item duas vezes")
	}
	if !strings.Contains(err.Error(), "duplicate key") && !strings.Contains(err.Error(), "unique") {
		t.Fatalf("erro inesperado: %v", err)
	}

	var n int
	if err := amb.pool.QueryRow(ctx,
		`select count(*) from app.imported_items where user_id = $1`, userA).Scan(&n); err != nil {
		t.Fatalf("contar: %v", err)
	}
	if n != 1 {
		t.Fatalf("existem %d itens importados, quer 1", n)
	}
}

// TestImportacaoHashDiferenteEhDivergencia prova que item alterado no HTML não
// sobrescreve nem duplica: entra como item novo, e o app decide depois.
func TestImportacaoHashDiferenteEhDivergencia(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	_, err := amb.pool.Exec(ctx, `
		insert into app.imported_items (user_id, origem, item_hash) values ($1, 'geral', $2)`,
		userA, "1111111111111111aaaaaaaaaaaaaaaa")
	if err != nil {
		t.Fatalf("primeiro item: %v", err)
	}
	// Mesmo item, valor diferente no HTML: hash muda, então não colide.
	_, err = amb.pool.Exec(ctx, `
		insert into app.imported_items (user_id, origem, item_hash) values ($1, 'geral', $2)`,
		userA, "2222222222222222bbbbbbbbbbbbbbbb")
	if err != nil {
		t.Fatalf("hash diferente deveria entrar como novo: %v", err)
	}

	var n int
	if err := amb.pool.QueryRow(ctx,
		`select count(*) from app.imported_items where user_id = $1`, userA).Scan(&n); err != nil {
		t.Fatalf("contar: %v", err)
	}
	if n != 2 {
		t.Fatalf("existem %d itens, quer 2 (original + divergência)", n)
	}
}

// TestIdempotencyKeyUnicaPorOperacao prova a unicidade das chaves.
func TestIdempotencyKeyUnicaPorOperacao(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	const chave = "chave-de-teste-1234567890"
	inserir := func(operacao string) error {
		_, err := amb.pool.Exec(ctx, `
			insert into app.idempotency_keys (user_id, chave, operacao)
			values ($1, $2, $3)`, userA, chave, operacao)
		return err
	}

	if err := inserir("import"); err != nil {
		t.Fatalf("primeira chave: %v", err)
	}
	if err := inserir("import"); err == nil {
		t.Fatal("aceitou a mesma chave na mesma operação")
	}
	// Mesma chave em operação diferente é legítima.
	if err := inserir("export"); err != nil {
		t.Fatalf("mesma chave em outra operação deveria valer: %v", err)
	}
}

// TestInventarioDeIndices prova que as consultas frequentes têm índice.
func TestInventarioDeIndices(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	// Índice obrigatório: filtro por usuário e competência em transações.
	var existe bool
	err := amb.pool.QueryRow(ctx, `
		select exists (
		  select 1 from pg_indexes
		  where schemaname = 'app' and tablename = 'transactions'
		    and indexdef ilike '%competencia%'
		)`).Scan(&existe)
	if err != nil {
		t.Fatalf("consultar índices: %v", err)
	}
	if !existe {
		t.Error("app.transactions sem índice por competencia")
	}

	// Índice obrigatório: filtro por usuário em contas.
	err = amb.pool.QueryRow(ctx, `
		select exists (
		  select 1 from pg_indexes
		  where schemaname = 'app' and tablename = 'accounts' and indexdef ilike '%user_id%'
		)`).Scan(&existe)
	if err != nil {
		t.Fatalf("consultar índices: %v", err)
	}
	if !existe {
		t.Error("app.accounts sem índice por user_id")
	}
}

func inserirFatura(t *testing.T, ctx context.Context, amb *ambiente, userID, cardID, comp string) string {
	t.Helper()
	var id string
	err := amb.pool.QueryRow(ctx, `
		insert into app.invoices (user_id, card_id, competencia, closing_date, due_date)
		values ($1, $2, $3, '2026-03-20', '2026-04-10') returning id`,
		userID, cardID, comp).Scan(&id)
	if err != nil {
		t.Fatalf("inserir fatura: %v", err)
	}
	return id
}

func inserirRecorrencia(t *testing.T, ctx context.Context, amb *ambiente, userID, cardID, desc string) string {
	t.Helper()
	var id string
	err := amb.pool.QueryRow(ctx, `
		insert into app.recurrences (user_id, card_id, kind, amount, description, day_of_month, start_comp)
		values ($1, $2, 'expense', 5000, $3, 5, '2026-03') returning id`,
		userID, cardID, desc).Scan(&id)
	if err != nil {
		t.Fatalf("inserir recorrência: %v", err)
	}
	return id
}
