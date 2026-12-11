package store_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// TestGastoPorCategoriaContaSoDespesaPostedMenosEstorno prova a R1 no SQL:
// despesa e estorno lancados entram, planned e transferencia nao.
func TestGastoPorCategoriaContaSoDespesaPostedMenosEstorno(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	conta := inserirConta(t, ctx, amb, userA, "Conta da A")
	outra := inserirConta(t, ctx, amb, userA, "Poupanca da A")
	cat := inserirCategoria(t, ctx, amb, userA, "Mercado")

	if _, err := amb.pool.Exec(ctx, `
		insert into app.budgets (user_id, category_id, competencia, amount)
		values ($1, $2, '2026-03', 20000)`, userA, cat); err != nil {
		t.Fatalf("semear orcamento: %v", err)
	}

	lancar := func(sql string, args ...any) {
		t.Helper()
		if _, err := amb.pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("lancar: %v", err)
		}
	}
	inserirDespesa(t, ctx, amb, userA, conta, cat, 10000)
	lancar(`insert into app.transactions (user_id, account_id, category_id, kind, status, amount, occurred_on, competencia)
	        values ($1, $2, $3, 'refund', 'posted', 2000, '2026-03-11', '2026-03')`, userA, conta, cat)
	lancar(`insert into app.transactions (user_id, account_id, category_id, kind, status, amount, occurred_on, competencia)
	        values ($1, $2, $3, 'expense', 'planned', 7000, '2026-03-12', '2026-03')`, userA, conta, cat)
	lancar(`insert into app.transactions (user_id, account_id, transfer_account_id, kind, status, amount, occurred_on, competencia)
	        values ($1, $2, $3, 'transfer', 'posted', 99000, '2026-03-13', '2026-03')`, userA, conta, outra)
	lancar(`insert into app.transactions (user_id, account_id, category_id, kind, status, amount, occurred_on, competencia)
	        values ($1, $2, $3, 'income', 'posted', 300000, '2026-03-05', '2026-03')`, userA, conta, cat)
	lancar(`insert into app.transactions (user_id, account_id, category_id, kind, status, amount, occurred_on, competencia)
	        values ($1, $2, $3, 'income', 'planned', 50000, '2026-03-20', '2026-03')`, userA, conta, cat)

	pool := abrirApp(t, ctx, amb)
	err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		gastos, err := q.GastoPorCategoria(ctx, sqldb.GastoPorCategoriaParams{De: "2026-03", Ate: "2026-03"})
		if err != nil {
			return err
		}
		if len(gastos) != 1 {
			t.Fatalf("gastos = %+v, quer 1 linha", gastos)
		}
		if g := gastos[0]; g.CategoryID != uuid.MustParse(cat) || g.Gasto != 8000 {
			t.Errorf("gasto = %+v, quer categoria %s com 8000 (10000 - 2000)", g, cat)
		}

		renda, err := q.RendaDoMes(ctx, "2026-03")
		if err != nil {
			return err
		}
		if renda != 350000 {
			t.Errorf("renda = %d, quer 350000 (posted + planned)", renda)
		}

		orcs, err := q.ListBudgetsRange(ctx, sqldb.ListBudgetsRangeParams{De: "2026-02", Ate: "2026-03"})
		if err != nil {
			return err
		}
		if len(orcs) != 1 || orcs[0].Amount != 20000 || orcs[0].CategoryName != "Mercado" {
			t.Errorf("orcamentos = %+v, quer 1 de 20000", orcs)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("consulta: %v", err)
	}
}
