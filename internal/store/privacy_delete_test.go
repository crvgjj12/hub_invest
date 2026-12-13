package store_test

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SEG-1 — exclusão LGPD por `app.privacy_delete_my_account()`.
//
// O que estes testes provam, em ordem de gravidade:
//
//  1. DELETE REAL: com FORCE ROW LEVEL SECURITY ativo, a função apaga todas as
//     linhas do usuário da sessão e NENHUMA do outro. Sem as políticas
//     privacy_owner_*, isso apagaria zero linhas sem erro (204 falso) — a
//     falha silenciosa que o ADR chama de grave.
//  2. AUTO-FK DE TRANSACTIONS: par original+estorno sai na ordem certa. Uma
//     passada única pode esbarrar na FK transactions_refund_same_user.
//  3. TABELA SEM POLÍTICA: o teste lê pg_policies e falha se faltar
//     SELECT/DELETE para hub_privacy_owner em qualquer tabela com user_id.
//     Tabela nova sem cobertura quebra aqui, não em produção.
//  4. SEM app.user_id: a função recusa. O alvo nunca vem de fora da sessão.
//  5. PERMISSÕES: hub_app não tem DELETE direto; anon não executa a função.

// semearContaCompleta cria um grafo completo do usuário: conta, cartão,
// categoria, transação, estorno, fatura, recorrência, parcelamento,
// imported_item e idempotency_key. Devolve os ids para conferência.
func semearContaCompleta(t *testing.T, ctx context.Context, amb *ambiente, userID string) {
	t.Helper()

	// Semeadura pelo pool administrativo: é o setup do teste, não o caminho da
	// API. Passar pelo hub_app exigiria app.user_id e injetaria a política no
	// que se quer justamente medir depois.
	pool := amb.pool

	set := func(sql string, args ...any) {
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("semear (%s): %v", sql[:40], err)
		}
	}

	set(`insert into app.accounts (id, user_id, name, kind, opening_balance)
	     values (gen_random_uuid(), $1, 'Conta', 'checking', 0)`, userID)
	set(`insert into app.categories (id, user_id, name, kind, nature)
	     values (gen_random_uuid(), $1, 'Mercado', 'expense', 'variable')`, userID)
	set(`insert into app.cards (id, user_id, name, credit_limit, closing_day, due_day)
	     values (gen_random_uuid(), $1, 'Cartão', 100000, 5, 15)`, userID)

	// Transação original + estorno, para exercitar a auto-FK.
	var txOriginal string
	if err := pool.QueryRow(ctx,
		`insert into app.transactions (id, user_id, account_id, kind, amount, occurred_on, competencia)
		 values (gen_random_uuid(), $1,
		         (select id from app.accounts where user_id = $1 limit 1),
		         'expense', 1000, current_date, to_char(current_date,'YYYY-MM'))
		 returning id`, userID).Scan(&txOriginal); err != nil {
		t.Fatalf("semear transação: %v", err)
	}
	set(`insert into app.transactions (id, user_id, account_id, kind, amount, occurred_on, competencia, refund_of_id)
	     values (gen_random_uuid(), $1,
	             (select id from app.accounts where user_id = $1 limit 1),
	             'income', 1000, current_date, to_char(current_date,'YYYY-MM'), $2)`, userID, txOriginal)

	set(`insert into app.cost_centers (user_id, name) values ($1, 'Centro')`, userID)
	set(`insert into app.tags (user_id, name) values ($1, 'tag')`, userID)
	set(`insert into app.transaction_tags (transaction_id, tag_id, user_id)
	     values ($1, (select id from app.tags where user_id = $2 limit 1), $2)`, txOriginal, userID)
	set(`insert into app.transaction_splits (transaction_id, user_id, category_id, amount)
	     values ($1, $2, (select id from app.categories where user_id = $2 limit 1), 1000)`,
		txOriginal, userID)
	set(`insert into app.invoices (id, user_id, card_id, competencia, status, closing_date, due_date)
	     values (gen_random_uuid(), $1,
	             (select id from app.cards where user_id = $1 limit 1),
	             to_char(current_date,'YYYY-MM'), 'open', current_date, current_date + 5)`, userID)
	set(`insert into app.recurrences (id, user_id, account_id, kind, amount, description, day_of_month, start_comp)
	     values (gen_random_uuid(), $1,
	             (select id from app.accounts where user_id = $1 limit 1),
	             'expense', 500, 'Assinatura', 5, to_char(current_date,'YYYY-MM'))`, userID)
	set(`insert into app.installment_plans (id, user_id, card_id, total, count, start_number)
	     values (gen_random_uuid(), $1,
	             (select id from app.cards where user_id = $1 limit 1),
	             12000, 12, 1)`, userID)
	set(`insert into app.imported_items (id, user_id, origem, item_hash)
	     values (gen_random_uuid(), $1, 'geral', md5(random()::text || $1::uuid::text))`, userID)
	set(`insert into app.budgets (id, user_id, category_id, competencia, amount)
	     values (gen_random_uuid(), $1,
	             (select id from app.categories where user_id = $1 limit 1),
	             '2026-03', 50000)`, userID)
	set(`insert into app.seasonal_expenses (id, user_id, category_id, name, amount, inicio, vencimento)
	     values (gen_random_uuid(), $1,
	             (select id from app.categories where user_id = $1 limit 1),
	             'IPVA', 120000, '2026-01', '2026-03')`, userID)
	set(`insert into app.category_rules (id, user_id, pattern_norm, category_id)
	     values (gen_random_uuid(), $1, 'padaria',
	             (select id from app.categories where user_id = $1 limit 1))`, userID)
	set(`insert into app.category_corrections (user_id, pattern_norm, to_category_id, count)
	     values ($1, 'padaria',
	             (select id from app.categories where user_id = $1 limit 1), 3)`, userID)
	set(`insert into app.subscription_marks (user_id, pattern_norm, status)
	     values ($1, 'streaming', 'unused')`, userID)
	set(`insert into app.tax_category_marks (user_id, category_id, tax_group)
	     values ($1, (select id from app.categories where user_id = $1 limit 1), 'health')`, userID)
	set(`insert into app.tax_documents (user_id, transaction_id, tax_year)
	     values ($1, (select id from app.transactions
	                   where user_id = $1 and refund_of_id is null limit 1), 2026)`, userID)
	set(`insert into app.goals (id, user_id, account_id, kind, name, target_amount)
	     values (gen_random_uuid(), $1,
	             (select id from app.accounts where user_id = $1 limit 1),
	             'goal', 'Viagem', 500000)`, userID)
	set(`insert into app.goal_contributions (id, user_id, goal_id, kind, amount, occurred_on)
	     values (gen_random_uuid(), $1,
	             (select id from app.goals where user_id = $1 limit 1),
	             'deposit', 5000, current_date)`, userID)
	set(`insert into app.idempotency_keys (id, user_id, chave, operacao)
	     values (gen_random_uuid(), $1, md5(random()::text || $1::uuid::text), '/x')`, userID)
}

// tornarTabelasDoMigrator faz as tabelas de `app` pertencerem ao hub_migrator
// (papel sem superuser/bypassrls), como em produção. Sem isso o `postgres` do
// container é dono e o RLS não é aplicado — e o teste de DELETE real passaria
// mesmo com a função apagando zero linhas (o 204 falso do ADR).
func tornarTabelasDoMigrator(t *testing.T, ctx context.Context, amb *ambiente) {
	t.Helper()
	rows, err := amb.pool.Query(ctx,
		`select tablename from pg_tables where schemaname = 'app'`)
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
			`alter table app.`+n+` owner to hub_migrator`); err != nil {
			t.Fatalf("owner de %s: %v", n, err)
		}
	}
}

// contarDoUsuario conta linhas de uma tabela para o usuário.
func contarDoUsuario(t *testing.T, ctx context.Context, amb *ambiente, tabela, userID string) int {
	t.Helper()
	var n int
	q := "select count(*) from app." + tabela + " where user_id = $1"
	if err := amb.pool.QueryRow(ctx, q, userID).Scan(&n); err != nil {
		t.Fatalf("contar %s: %v", tabela, err)
	}
	return n
}

// executarExclusao chama a função na MESMA transação que define app.user_id
// (condição 2 do Agente 2FA: SET LOCAL + SELECT na mesma transação).
func executarExclusao(t *testing.T, ctx context.Context, pool *pgxpool.Pool, userID string) string {
	t.Helper()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, "select set_config('app.user_id', $1, true)", userID); err != nil {
		t.Fatalf("set_config: %v", err)
	}
	var contagens string
	if err := tx.QueryRow(ctx, "select app.privacy_delete_my_account()::text").Scan(&contagens); err != nil {
		t.Fatalf("privacy_delete_my_account: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}
	return contagens
}

var tabelasDoUsuario = []string{
	"accounts", "categories", "cards", "transactions",
	"invoices", "recurrences", "installment_plans",
	"imported_items", "idempotency_keys",
	"budgets", "seasonal_expenses",
	"category_rules", "category_corrections", "subscription_marks",
	"tax_category_marks", "tax_documents",
	"goals", "goal_contributions",
	"cost_centers", "tags", "transaction_tags", "transaction_splits",
}

// TestPrivacyDeleteApagaTudoDoUsuarioEDoOutroNao é o teste de aceite central:
// DELETE real, com FORCE RLS, apagando o usuário da sessão e preservando o
// outro — inclusive o par original+estorno.
func TestPrivacyDeleteApagaTudoDoUsuarioEDoOutroNao(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)
	tornarTabelasDoMigrator(t, ctx, amb)

	pool := abrirApp(t, ctx, amb)

	semearContaCompleta(t, ctx, amb, userA)
	semearContaCompleta(t, ctx, amb, userB)

	// Antes: cada tabela tem linha dos dois.
	for _, tab := range tabelasDoUsuario {
		if n := contarDoUsuario(t, ctx, amb, tab, userA); n == 0 {
			t.Fatalf("semeadura falhou: %s vazia para userA", tab)
		}
	}
	antesB := map[string]int{}
	for _, tab := range tabelasDoUsuario {
		antesB[tab] = contarDoUsuario(t, ctx, amb, tab, userB)
	}

	contagens := executarExclusao(t, ctx, pool, userA)
	if !strings.Contains(contagens, "transactions") {
		t.Fatalf("contagens sem transactions: %s", contagens)
	}

	// Depois: userA zerado em TODAS as tabelas.
	for _, tab := range tabelasDoUsuario {
		if n := contarDoUsuario(t, ctx, amb, tab, userA); n != 0 {
			t.Errorf("SEG-1: %s ainda tem %d linha(s) de userA após exclusão", tab, n)
		}
	}
	// E userB intacto — a exclusão não vaza entre usuários.
	for _, tab := range tabelasDoUsuario {
		if n := contarDoUsuario(t, ctx, amb, tab, userB); n != antesB[tab] {
			t.Errorf("SEG-1: exclusão de userA alterou %s de userB (%d -> %d)", tab, antesB[tab], n)
		}
	}
}

// TestPrivacyDeleteSemUserIDRecusa prova que o alvo nunca vem de fora: sem
// app.user_id na sessão, a função falha em vez de apagar qualquer coisa.
func TestPrivacyDeleteSemUserIDRecusa(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)
	tornarTabelasDoMigrator(t, ctx, amb)

	pool := abrirApp(t, ctx, amb)
	semearContaCompleta(t, ctx, amb, userA)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Sem set_config: a função tem que recusar.
	_, err = tx.Exec(ctx, "select app.privacy_delete_my_account()")
	if err == nil {
		t.Fatal("SEG-1: função executou sem app.user_id; deveria recusar")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "user_id ausente") {
		t.Errorf("erro esperado 'user_id ausente', veio: %v", err)
	}
}

// TestPrivacyOwnerTemPoliticasEmTodaTabela lê pg_policies e falha se alguma
// tabela com user_id não tiver SELECT e DELETE para hub_privacy_owner.
// Tabela nova sem cobertura quebra aqui, não em produção.
func TestPrivacyOwnerTemPoliticasEmTodaTabela(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	rows, err := amb.pool.Query(ctx, `
		select c.relname as tabela,
		       count(*) filter (where p.polcmd = 'r') as sel,
		       count(*) filter (where p.polcmd = 'd') as del
		from pg_class c
		join pg_namespace n on n.oid = c.relnamespace
		left join pg_policy p on p.polrelid = c.oid and p.polname like 'privacy_owner_%'
		where n.nspname = 'app' and c.relkind = 'r'
		  and exists (
		    select 1 from information_schema.columns col
		    where col.table_schema = 'app' and col.table_name = c.relname
		      and col.column_name = 'user_id')
		group by c.relname
		order by c.relname`)
	if err != nil {
		t.Fatalf("consultar pg_policies: %v", err)
	}
	defer rows.Close()

	faltando := []string{}
	total := 0
	for rows.Next() {
		var tabela string
		var sel, del int
		if err := rows.Scan(&tabela, &sel, &del); err != nil {
			t.Fatalf("scan: %v", err)
		}
		total++
		if sel == 0 || del == 0 {
			faltando = append(faltando, tabela)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	if total == 0 {
		t.Fatal("nenhuma tabela com user_id encontrada; espera-se 9")
	}
	if len(faltando) > 0 {
		t.Errorf("SEG-1: tabela(s) sem política privacy_owner_select/delete: %s",
			strings.Join(faltando, ", "))
	}
}

// TestHubAppNaoApagaDireto prova que a API não tem DELETE: mesmo com
// app.user_id correta, o hub_app recebe permission denied.
func TestHubAppNaoApagaDireto(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)
	tornarTabelasDoMigrator(t, ctx, amb)

	pool := abrirApp(t, ctx, amb)
	semearContaCompleta(t, ctx, amb, userA)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, "select set_config('app.user_id', $1, true)", userA); err != nil {
		t.Fatalf("set_config: %v", err)
	}
	if _, err := tx.Exec(ctx, "delete from app.accounts where user_id = $1", userA); err == nil {
		t.Fatal("SEG-1: hub_app conseguiu DELETE direto; deveria ser permission denied")
	}
}

// TestAnonNaoExecutaAFuncao prova que só o hub_app executa.
func TestAnonNaoExecutaAFuncao(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	var podeExecutar bool
	if err := amb.pool.QueryRow(ctx, `
		select coalesce(has_function_privilege('anon',
		       'app.privacy_delete_my_account()', 'EXECUTE'), false)`).Scan(&podeExecutar); err != nil {
		t.Fatalf("has_function_privilege: %v", err)
	}
	if podeExecutar {
		t.Error("SEG-1: anon pode executar privacy_delete_my_account(); deveria ser negado")
	}
}

// TestPrivacyDeleteIdempotente prova que rodar duas vezes não explode e a
// segunda devolve contagens zeradas.
func TestPrivacyDeleteIdempotente(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)
	tornarTabelasDoMigrator(t, ctx, amb)

	pool := abrirApp(t, ctx, amb)
	semearContaCompleta(t, ctx, amb, userA)

	executarExclusao(t, ctx, pool, userA)
	segunda := executarExclusao(t, ctx, pool, userA)

	if !strings.Contains(segunda, `"accounts": 0`) {
		t.Errorf("segunda execução deveria ter accounts = 0, veio: %s", segunda)
	}
}
