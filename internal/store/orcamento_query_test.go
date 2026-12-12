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

// TestGastoPorCategoriaEAnualComDivisao prova HX1-04d: despesa dividida conta
// pelas partes em GastoPorCategoria, GastoAnoPorCategoria e SumByCategoryCompetencia,
// excluindo lixeira e outro usuario.
func TestGastoPorCategoriaEAnualComDivisao(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	contaA := inserirConta(t, ctx, amb, userA, "Conta da A")
	catA := inserirCategoria(t, ctx, amb, userA, "Categoria A")
	catB := inserirCategoria(t, ctx, amb, userA, "Categoria B")

	contaB := inserirConta(t, ctx, amb, userB, "Conta da B")
	catUserB := inserirCategoria(t, ctx, amb, userB, "Categoria User B")

	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := amb.pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("exec: %v", err)
		}
	}

	exec(`insert into app.budgets (user_id, category_id, competencia, amount)
	      values ($1, $2, '2026-03', 50000), ($1, $3, '2026-03', 50000)`, userA, catA, catB)

	// Despesa de 100,00 dividida em 60,00 (A) e 40,00 (B).
	var txDivID string
	if err := amb.pool.QueryRow(ctx, `
		insert into app.transactions (user_id, account_id, category_id, kind, status, amount, occurred_on, competencia)
		values ($1, $2, null, 'expense', 'posted', 10000, '2026-03-10', '2026-03')
		returning id::text`, userA, contaA).Scan(&txDivID); err != nil {
		t.Fatalf("inserir despesa dividida: %v", err)
	}
	exec(`insert into app.transaction_splits (transaction_id, user_id, category_id, amount)
	      values ($1, $2, $3, 6000), ($1, $2, $4, 4000)`, txDivID, userA, catA, catB)

	// Despesa de 10,00 sem divisao em A.
	inserirDespesa(t, ctx, amb, userA, contaA, catA, 1000)

	// Dividido na lixeira nao conta.
	var txLixoID string
	if err := amb.pool.QueryRow(ctx, `
		insert into app.transactions (user_id, account_id, category_id, kind, status, amount, occurred_on, competencia, deleted_at)
		values ($1, $2, null, 'expense', 'posted', 5000, '2026-03-11', '2026-03', now())
		returning id::text`, userA, contaA).Scan(&txLixoID); err != nil {
		t.Fatalf("inserir despesa dividida na lixeira: %v", err)
	}
	exec(`insert into app.transaction_splits (transaction_id, user_id, category_id, amount)
	      values ($1, $2, $3, 5000)`, txLixoID, userA, catA)

	// Outro usuario nao vaza para A.
	var txUserBID string
	if err := amb.pool.QueryRow(ctx, `
		insert into app.transactions (user_id, account_id, category_id, kind, status, amount, occurred_on, competencia)
		values ($1, $2, null, 'expense', 'posted', 9000, '2026-03-12', '2026-03')
		returning id::text`, userB, contaB).Scan(&txUserBID); err != nil {
		t.Fatalf("inserir despesa userB: %v", err)
	}
	exec(`insert into app.transaction_splits (transaction_id, user_id, category_id, amount)
	      values ($1, $2, $3, 9000)`, txUserBID, userB, catUserB)

	idA, idB := uuid.MustParse(catA), uuid.MustParse(catB)
	pool := abrirApp(t, ctx, amb)
	err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		q := sqldb.New(tx)

		gastos, err := q.GastoPorCategoria(ctx, sqldb.GastoPorCategoriaParams{De: "2026-03", Ate: "2026-03"})
		if err != nil {
			return err
		}
		gotPorCat := map[uuid.UUID]int64{}
		for _, g := range gastos {
			gotPorCat[g.CategoryID] = g.Gasto
		}
		if len(gotPorCat) != 2 || gotPorCat[idA] != 7000 || gotPorCat[idB] != 4000 {
			t.Errorf("GastoPorCategoria = %+v, quer catA=7000 e catB=4000", gotPorCat)
		}

		anuais, err := q.GastoAnoPorCategoria(ctx, sqldb.GastoAnoPorCategoriaParams{De: "2026-01", Ate: "2026-12"})
		if err != nil {
			return err
		}
		gotAnual := map[uuid.UUID]int64{}
		for _, a := range anuais {
			gotAnual[uuid.UUID(a.CategoryID.Bytes)] = a.Gasto
		}
		if len(gotAnual) != 2 || gotAnual[idA] != 7000 || gotAnual[idB] != 4000 {
			t.Errorf("GastoAnoPorCategoria = %+v, quer catA=7000 e catB=4000", gotAnual)
		}

		dash, err := q.SumByCategoryCompetencia(ctx, sqldb.SumByCategoryCompetenciaParams{Competencia: "2026-03", Status: "posted"})
		if err != nil {
			return err
		}
		gotDash := map[uuid.UUID]int64{}
		for _, d := range dash {
			gotDash[uuid.UUID(d.CategoryID.Bytes)] = d.Total
		}
		if len(gotDash) != 2 || gotDash[idA] != 7000 || gotDash[idB] != 4000 {
			t.Errorf("SumByCategoryCompetencia = %+v, quer catA=7000 e catB=4000", gotDash)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("consulta: %v", err)
	}
}
