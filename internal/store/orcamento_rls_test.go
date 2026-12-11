package store_test

import (
	"context"
	"testing"
)

// semearOrcamento cria categoria + orcamento + sazonal do usuario (pool admin).
func semearOrcamento(t *testing.T, ctx context.Context, amb *ambiente, userID, nome string) (cat, orc, saz string) {
	t.Helper()
	cat = inserirCategoria(t, ctx, amb, userID, nome)
	if err := amb.pool.QueryRow(ctx, `
		insert into app.budgets (user_id, category_id, competencia, amount)
		values ($1, $2, '2026-03', 50000) returning id`, userID, cat).Scan(&orc); err != nil {
		t.Fatalf("semear orcamento: %v", err)
	}
	if err := amb.pool.QueryRow(ctx, `
		insert into app.seasonal_expenses (user_id, category_id, name, amount, inicio, vencimento)
		values ($1, $2, 'IPVA', 120000, '2026-01', '2026-03') returning id`, userID, cat).Scan(&saz); err != nil {
		t.Fatalf("semear sazonal: %v", err)
	}
	return cat, orc, saz
}

// TestUserBNaoLeOrcamentoNemSazonalDeA: RLS esconde as duas tabelas de B.
func TestUserBNaoLeOrcamentoNemSazonalDeA(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	semearOrcamento(t, ctx, amb, userA, "Mercado A")
	pool := abrirApp(t, ctx, amb)

	for _, tab := range []string{"budgets", "seasonal_expenses"} {
		q := "select id from app." + tab
		if n := contarComo(t, ctx, pool, userB, q); n != 0 {
			t.Errorf("B leu %d linhas de %s de A, quer 0", n, tab)
		}
		if n := contarComo(t, ctx, pool, userA, q); n != 1 {
			t.Errorf("A viu %d linhas de %s, quer 1", n, tab)
		}
	}
}

// TestUserBNaoEditaOrcamentoNemSazonalDeA: UPDATE de B nao acha linha.
func TestUserBNaoEditaOrcamentoNemSazonalDeA(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	_, orc, saz := semearOrcamento(t, ctx, amb, userA, "Mercado A")
	pool := abrirApp(t, ctx, amb)

	if n := executarComo(t, ctx, pool, userB,
		"update app.budgets set amount = 1 where id = $1", orc); n != 0 {
		t.Fatalf("B alterou %d orcamentos de A, quer 0", n)
	}
	if n := executarComo(t, ctx, pool, userB,
		"update app.seasonal_expenses set deleted_at = now() where id = $1", saz); n != 0 {
		t.Fatalf("B alterou %d sazonais de A, quer 0", n)
	}
	if got := contarComo(t, ctx, pool, userA,
		"select id from app.budgets where id = $1 and amount = 50000", orc); got != 1 {
		t.Fatalf("orcamento de A foi alterado por B")
	}
}

// TestOrcamentoComCategoriaDeOutroUsuarioFalhaPorFK: a FK composta
// (category_id, user_id) barra categoria de B no orcamento e no sazonal de A.
func TestOrcamentoComCategoriaDeOutroUsuarioFalhaPorFK(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	catB := inserirCategoria(t, ctx, amb, userB, "Mercado B")

	if _, err := amb.pool.Exec(ctx, `
		insert into app.budgets (user_id, category_id, competencia, amount)
		values ($1, $2, '2026-03', 100)`, userA, catB); err == nil {
		t.Error("orcamento de A com categoria de B foi aceito, quer erro de FK")
	}
	if _, err := amb.pool.Exec(ctx, `
		insert into app.seasonal_expenses (user_id, category_id, name, amount, inicio, vencimento)
		values ($1, $2, 'X', 100, '2026-01', '2026-02')`, userA, catB); err == nil {
		t.Error("sazonal de A com categoria de B foi aceito, quer erro de FK")
	}
}

// TestOrcamentoChecksEIndiceUnico: valores e competencias invalidos e
// duplicata ativa sao barrados pelo banco.
func TestOrcamentoChecksEIndiceUnico(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	cat, _, _ := semearOrcamento(t, ctx, amb, userA, "Mercado A")

	casos := map[string]string{
		"duplicata ativa":    `insert into app.budgets (user_id, category_id, competencia, amount) values ($1, $2, '2026-03', 1)`,
		"valor negativo":     `insert into app.budgets (user_id, category_id, competencia, amount) values ($1, $2, '2026-04', -1)`,
		"competencia ruim":   `insert into app.budgets (user_id, category_id, competencia, amount) values ($1, $2, '2026-13', 1)`,
		"limiar invalido":    `insert into app.budgets (user_id, category_id, competencia, amount, alerted_threshold) values ($1, $2, '2026-05', 1, 50)`,
		"sazonal valor zero": `insert into app.seasonal_expenses (user_id, category_id, name, amount, inicio, vencimento) values ($1, $2, 'X', 0, '2026-01', '2026-02')`,
		"sazonal invertido":  `insert into app.seasonal_expenses (user_id, category_id, name, amount, inicio, vencimento) values ($1, $2, 'X', 1, '2026-05', '2026-02')`,
		"sazonal sem nome":   `insert into app.seasonal_expenses (user_id, category_id, name, amount, inicio, vencimento) values ($1, $2, '  ', 1, '2026-01', '2026-02')`,
	}
	for nome, sql := range casos {
		if _, err := amb.pool.Exec(ctx, sql, userA, cat); err == nil {
			t.Errorf("%s: o banco aceitou, quer erro", nome)
		}
	}

	// Depois de apagar (soft delete) o orcamento, a mesma competencia pode voltar.
	if _, err := amb.pool.Exec(ctx,
		`update app.budgets set deleted_at = now() where user_id = $1`, userA); err != nil {
		t.Fatalf("soft delete: %v", err)
	}
	if _, err := amb.pool.Exec(ctx,
		`insert into app.budgets (user_id, category_id, competencia, amount) values ($1, $2, '2026-03', 7)`,
		userA, cat); err != nil {
		t.Errorf("recriar apos soft delete deveria passar: %v", err)
	}
}
