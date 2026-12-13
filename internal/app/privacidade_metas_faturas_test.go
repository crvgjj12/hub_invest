package app_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// TestExportMetasFaturas: dois usuarios; o export do dono traz uma linha de
// goals, goal_contributions, invoices e installment_plans, com os valores em
// centavos gravados, e nada do outro usuario.
func TestExportMetasFaturas(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := amb.super.Exec(ctx, q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}

	conta := criarConta(t, ctx, amb, "Corrente")
	cat := novaCategoria(t, ctx, amb, "Viagem", "expense", nil)

	var cartao, cartaoB, meta uuid.UUID
	if err := amb.super.QueryRow(ctx,
		`insert into app.cards (user_id, name, closing_day, due_day) values ($1, 'Visa', 5, 15) returning id`,
		userA).Scan(&cartao); err != nil {
		t.Fatalf("cartao A: %v", err)
	}
	if err := amb.super.QueryRow(ctx,
		`insert into app.cards (user_id, name, closing_day, due_day) values ($1, 'Cartao B', 5, 15) returning id`,
		userB).Scan(&cartaoB); err != nil {
		t.Fatalf("cartao B: %v", err)
	}

	if err := amb.super.QueryRow(ctx,
		`insert into app.goals (user_id, account_id, kind, name, target_amount, current_amount, deadline, emergency_months, rounding_step_cents)
		 values ($1, $2, 'emergency_fund', 'Reserva', 9007199254740991, 1234567, '2027-01-31', 6, 500)
		 returning id`, userA, conta).Scan(&meta); err != nil {
		t.Fatalf("meta A: %v", err)
	}
	exec(`insert into app.goal_contributions (user_id, goal_id, kind, amount, occurred_on, note)
	      values ($1, $2, 'deposit', 99999, '2026-06-02', 'mesada')`, userA, meta)
	exec(`insert into app.invoices (user_id, card_id, competencia, status, closing_date, due_date)
	      values ($1, $2, '2026-06', 'closed', '2026-06-05', '2026-06-15')`, userA, cartao)
	exec(`insert into app.installment_plans (user_id, card_id, category_id, total, count, start_number, description)
	      values ($1, $2, $3, 300000, 10, 3, 'Notebook')`, userA, cartao, cat)

	// Isca do outro usuario: mesmas tabelas, nada pode vazar.
	if err := amb.super.QueryRow(ctx,
		`insert into app.goals (user_id, kind, name, target_amount) values ($1, 'goal', 'Meta B', 1000) returning id`,
		userB).Scan(&meta); err != nil {
		t.Fatalf("meta B: %v", err)
	}
	exec(`insert into app.invoices (user_id, card_id, competencia, status, closing_date, due_date)
	      values ($1, $2, '2026-06', 'open', '2026-06-05', '2026-06-15')`, userB, cartaoB)
	exec(`insert into app.installment_plans (user_id, card_id, total, count) values ($1, $2, 5000, 2)`, userB, cartaoB)

	dados, err := app.NovoPrivacidadeService(amb.app).ExportarDados(ctx, userA)
	if err != nil {
		t.Fatalf("exportar: %v", err)
	}

	if len(dados.Metas) != 1 {
		t.Fatalf("metas: quer 1, veio %d", len(dados.Metas))
	}
	m := dados.Metas[0]
	if m.Nome != "Reserva" || m.ValorAlvo != 9007199254740991 || m.ValorAtual != 1234567 {
		t.Fatalf("meta: %+v", m)
	}
	if m.MesesEmergencia == nil || *m.MesesEmergencia != 6 || m.PassoArredondar != 500 {
		t.Fatalf("meta opcionais: %+v", m)
	}
	if m.Prazo == nil || m.Prazo.Format("2006-01-02") != "2027-01-31" {
		t.Fatalf("prazo: %v", m.Prazo)
	}

	if len(dados.ContribuicoesMeta) != 1 {
		t.Fatalf("contribuicoes: quer 1, veio %d", len(dados.ContribuicoesMeta))
	}
	c := dados.ContribuicoesMeta[0]
	if c.MetaID != dados.Metas[0].ID || c.Valor != 99999 || c.Tipo != "deposit" {
		t.Fatalf("contribuicao: %+v", c)
	}

	if len(dados.Faturas) != 1 {
		t.Fatalf("faturas: quer 1, veio %d", len(dados.Faturas))
	}
	f := dados.Faturas[0]
	if f.Competencia != "2026-06" || f.Status != "closed" || f.CartaoID != cartao {
		t.Fatalf("fatura: %+v", f)
	}

	if len(dados.Parcelamentos) != 1 {
		t.Fatalf("parcelamentos: quer 1, veio %d", len(dados.Parcelamentos))
	}
	p := dados.Parcelamentos[0]
	if p.Total != 300000 || p.Parcelas != 10 || p.PrimeiraParcela != 3 {
		t.Fatalf("parcelamento: %+v", p)
	}
	if p.Descricao == nil || *p.Descricao != "Notebook" || p.CategoriaID == nil {
		t.Fatalf("parcelamento opcionais: %+v", p)
	}
}
