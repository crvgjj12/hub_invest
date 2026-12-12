package app_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// TestExportBaseCompleta: dois usuários; o export do dono traz lixeira, cartão
// adicional, orçamento, sazonal e encargos, e nada do outro usuário.
func TestExportBaseCompleta(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := amb.super.Exec(ctx, q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}

	conta := criarConta(t, ctx, amb, "Corrente")
	cat := novaCategoria(t, ctx, amb, "Moradia", "expense", nil)

	var pai, filho uuid.UUID
	if err := amb.super.QueryRow(ctx,
		`insert into app.cards (user_id, name, closing_day, due_day) values ($1, 'Pai', 5, 15) returning id`,
		userA).Scan(&pai); err != nil {
		t.Fatalf("cartão pai: %v", err)
	}
	if err := amb.super.QueryRow(ctx,
		`insert into app.cards (user_id, parent_card_id, name, holder_name, closing_day, due_day)
		 values ($1, $2, 'Filho', 'Ana', 5, 15) returning id`, userA, pai).Scan(&filho); err != nil {
		t.Fatalf("cartão adicional: %v", err)
	}

	var lixeira, paga uuid.UUID
	if err := amb.super.QueryRow(ctx,
		`insert into app.transactions (user_id, account_id, category_id, kind, status, amount, occurred_on, competencia, notes, necessity, deleted_at)
		 values ($1, $2, $3, 'expense', 'posted', 10000, '2026-06-02', '2026-06', 'nota', 'essencial', now())
		 returning id`, userA, conta, cat).Scan(&lixeira); err != nil {
		t.Fatalf("transação na lixeira: %v", err)
	}
	if err := amb.super.QueryRow(ctx,
		`insert into app.transactions (user_id, account_id, category_id, kind, status, amount, occurred_on, competencia, paid_on, late_fee_bp, interest_month_bp, late_charges)
		 values ($1, $2, $3, 'expense', 'posted', 20000, '2026-06-03', '2026-06', '2026-06-10', 200, 100, 300)
		 returning id`, userA, conta, cat).Scan(&paga); err != nil {
		t.Fatalf("transação com encargos: %v", err)
	}

	if err := orcamentos(amb).Gravar(ctx, userA, "2026-06", cat, 80000, true); err != nil {
		t.Fatalf("orçamento: %v", err)
	}
	exec(`insert into app.seasonal_expenses (user_id, category_id, name, amount, inicio, vencimento)
	      values ($1, $2, 'IPTU', 60000, '2026-01', '2026-03')`, userA, cat)

	// Isca do outro usuário: mesmo formato, nada pode vazar.
	var contaB, catB, txB uuid.UUID
	if err := amb.super.QueryRow(ctx,
		`insert into app.accounts (user_id, name, kind) values ($1, 'Conta B', 'checking') returning id`,
		userB).Scan(&contaB); err != nil {
		t.Fatalf("conta B: %v", err)
	}
	if err := amb.super.QueryRow(ctx,
		`insert into app.categories (user_id, name, kind, nature) values ($1, 'Cat B', 'expense', 'fixed') returning id`,
		userB).Scan(&catB); err != nil {
		t.Fatalf("categoria B: %v", err)
	}
	if err := amb.super.QueryRow(ctx,
		`insert into app.transactions (user_id, account_id, category_id, kind, status, amount, occurred_on, competencia)
		 values ($1, $2, $3, 'expense', 'posted', 5000, '2026-06-04', '2026-06') returning id`,
		userB, contaB, catB).Scan(&txB); err != nil {
		t.Fatalf("transação B: %v", err)
	}
	exec(`insert into app.cards (user_id, name, closing_day, due_day) values ($1, 'Cartão B', 5, 15)`, userB)

	exp, err := app.NovoPrivacidadeService(amb.app).ExportarDados(ctx, userA)
	if err != nil {
		t.Fatalf("exportar: %v", err)
	}

	// Dono: tudo o que é dele, inclusive a lixeira e o adicional.
	transacao := map[uuid.UUID]app.Transacao{}
	for _, tx := range exp.Transacoes {
		if tx.ID == txB {
			t.Fatalf("export trouxe transação do outro usuário")
		}
		transacao[tx.ID] = tx
	}
	if l, ok := transacao[lixeira]; !ok || l.ExcluidaEm == nil {
		t.Fatalf("transação da lixeira ausente ou sem ExcluidaEm: %+v", l)
	}
	if p, ok := transacao[paga]; !ok || p.Observacao != nil {
		t.Fatalf("transação paga ausente: %+v", p)
	}

	adicional := false
	for _, c := range exp.Cartoes {
		if c.ID == filho {
			adicional = c.ParentCardID != nil && *c.ParentCardID == pai &&
				c.HolderName != nil && *c.HolderName == "Ana"
		}
	}
	if !adicional {
		t.Fatalf("cartão adicional sem parentCardId/holderName: %+v", exp.Cartoes)
	}

	if len(exp.EncargosTransacoes) != 1 || exp.EncargosTransacoes[0].TransacaoID != paga ||
		exp.EncargosTransacoes[0].PagoEm == nil || exp.EncargosTransacoes[0].MultaBp != 200 ||
		exp.EncargosTransacoes[0].JurosMesBp != 100 || exp.EncargosTransacoes[0].EncargosAtraso != 300 {
		t.Fatalf("encargos da transação = %+v", exp.EncargosTransacoes)
	}
	if len(exp.Orcamentos) != 1 || len(exp.Sazonais) != 1 {
		t.Fatalf("orçamentos/sazonais = %d/%d", len(exp.Orcamentos), len(exp.Sazonais))
	}
	for _, c := range exp.Contas {
		if c.ID == contaB {
			t.Fatalf("export trouxe conta do outro usuário")
		}
	}
	for _, c := range exp.Categorias {
		if c.ID == catB {
			t.Fatalf("export trouxe categoria do outro usuário")
		}
	}
}
