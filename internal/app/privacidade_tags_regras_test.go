package app_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// TestExportTagsRegras: dois usuarios; o export do dono traz uma linha de
// tags, transaction_tags, transaction_splits, cost_centers, category_rules e
// category_corrections, e a soma das divisoes fecha com o valor da transacao.
func TestExportTagsRegras(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := amb.super.Exec(ctx, q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}

	conta := criarConta(t, ctx, amb, "Corrente")
	cat := novaCategoria(t, ctx, amb, "Mercado", "expense", nil)
	outra := novaCategoria(t, ctx, amb, "Casa", "expense", nil)

	var transacao, tag, centro uuid.UUID
	if err := amb.super.QueryRow(ctx,
		`insert into app.transactions (user_id, account_id, category_id, kind, status, amount, occurred_on, competencia)
		 values ($1, $2, $3, 'expense', 'posted', 100000, '2026-06-01', '2026-06')
		 returning id`, userA, conta, cat).Scan(&transacao); err != nil {
		t.Fatalf("transacao A: %v", err)
	}
	if err := amb.super.QueryRow(ctx,
		`insert into app.tags (user_id, name) values ($1, 'viagem') returning id`,
		userA).Scan(&tag); err != nil {
		t.Fatalf("tag A: %v", err)
	}
	if err := amb.super.QueryRow(ctx,
		`insert into app.cost_centers (user_id, name) values ($1, 'Reforma') returning id`,
		userA).Scan(&centro); err != nil {
		t.Fatalf("centro A: %v", err)
	}

	exec(`insert into app.transaction_tags (user_id, transaction_id, tag_id) values ($1, $2, $3)`,
		userA, transacao, tag)
	exec(`insert into app.transaction_splits (user_id, transaction_id, category_id, amount)
	      values ($1, $2, $3, 60000), ($1, $2, $4, 40000)`, userA, transacao, cat, outra)
	exec(`insert into app.category_rules (user_id, pattern_norm, category_id)
	      values ($1, 'padaria do ze', $2)`, userA, cat)
	exec(`insert into app.category_corrections (user_id, pattern_norm, to_category_id, count, dismissed)
	      values ($1, 'padaria do ze', $2, 3, true)`, userA, outra)

	// Isca do outro usuario: mesmas tabelas, nada pode vazar.
	var contaB, catB uuid.UUID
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
	var transacaoB, tagB uuid.UUID
	if err := amb.super.QueryRow(ctx,
		`insert into app.transactions (user_id, account_id, category_id, kind, status, amount, occurred_on, competencia)
		 values ($1, $2, $3, 'expense', 'posted', 5000, '2026-06-01', '2026-06')
		 returning id`, userB, contaB, catB).Scan(&transacaoB); err != nil {
		t.Fatalf("transacao B: %v", err)
	}
	if err := amb.super.QueryRow(ctx,
		`insert into app.tags (user_id, name) values ($1, 'isca') returning id`,
		userB).Scan(&tagB); err != nil {
		t.Fatalf("tag B: %v", err)
	}
	exec(`insert into app.transaction_tags (user_id, transaction_id, tag_id) values ($1, $2, $3)`,
		userB, transacaoB, tagB)
	exec(`insert into app.transaction_splits (user_id, transaction_id, category_id, amount)
	      values ($1, $2, $3, 5000)`, userB, transacaoB, catB)
	exec(`insert into app.cost_centers (user_id, name) values ($1, 'Isca')`, userB)
	exec(`insert into app.category_rules (user_id, pattern_norm, category_id)
	      values ($1, 'isca do outro', $2)`, userB, catB)
	exec(`insert into app.category_corrections (user_id, pattern_norm, to_category_id)
	      values ($1, 'isca do outro', $2)`, userB, catB)

	dados, err := app.NovoPrivacidadeService(amb.app).ExportarDados(ctx, userA)
	if err != nil {
		t.Fatalf("exportar: %v", err)
	}

	if len(dados.Tags) != 1 {
		t.Fatalf("tags: quer 1, veio %d", len(dados.Tags))
	}
	if dados.Tags[0].ID != tag || dados.Tags[0].Nome != "viagem" {
		t.Fatalf("tag: %+v", dados.Tags[0])
	}

	if len(dados.EtiquetasTransacao) != 1 {
		t.Fatalf("etiquetas: quer 1, veio %d", len(dados.EtiquetasTransacao))
	}
	e := dados.EtiquetasTransacao[0]
	if e.TransacaoID != transacao || e.TagID != tag {
		t.Fatalf("etiqueta: %+v", e)
	}

	if len(dados.DivisoesTransacao) != 2 {
		t.Fatalf("divisoes: quer 2, veio %d", len(dados.DivisoesTransacao))
	}
	var soma int64
	for _, d := range dados.DivisoesTransacao {
		if d.TransacaoID != transacao {
			t.Fatalf("divisao de outra transacao: %+v", d)
		}
		soma += d.Valor
	}
	if soma != 100000 {
		t.Fatalf("soma das divisoes = %d, quer 100000", soma)
	}

	if len(dados.CentrosCusto) != 1 {
		t.Fatalf("centros: quer 1, veio %d", len(dados.CentrosCusto))
	}
	if dados.CentrosCusto[0].ID != centro || dados.CentrosCusto[0].Nome != "Reforma" {
		t.Fatalf("centro: %+v", dados.CentrosCusto[0])
	}

	if len(dados.RegrasCategoria) != 1 {
		t.Fatalf("regras: quer 1, veio %d", len(dados.RegrasCategoria))
	}
	r := dados.RegrasCategoria[0]
	if r.PadraoNorm != "padaria do ze" || r.CategoriaID != cat {
		t.Fatalf("regra: %+v", r)
	}

	if len(dados.CorrecoesCategoria) != 1 {
		t.Fatalf("correcoes: quer 1, veio %d", len(dados.CorrecoesCategoria))
	}
	c := dados.CorrecoesCategoria[0]
	if c.PadraoNorm != "padaria do ze" || c.ParaCategoriaID != outra || c.Contagem != 3 || !c.Dispensada {
		t.Fatalf("correcao: %+v", c)
	}
}
