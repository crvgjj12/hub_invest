package app_test

import (
	"context"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// TestExportMarcasIREDocumentos: o export do dono traz as marcas de categoria e
// os documentos de IR dele, e nao os do outro usuario.
func TestExportMarcasIREDocumentos(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)

	var categoriaA, categoriaB, contaA, lancamentoA string
	if err := amb.super.QueryRow(ctx, `
		insert into app.categories (user_id, name, kind, nature)
		values ($1, 'Saude', 'expense', 'variable') returning id`, userA).Scan(&categoriaA); err != nil {
		t.Fatalf("semear categoria A: %v", err)
	}
	if err := amb.super.QueryRow(ctx, `
		insert into app.categories (user_id, name, kind, nature)
		values ($1, 'Educacao', 'expense', 'variable') returning id`, userB).Scan(&categoriaB); err != nil {
		t.Fatalf("semear categoria B: %v", err)
	}
	if err := amb.super.QueryRow(ctx, `
		insert into app.accounts (user_id, name, kind, opening_balance)
		values ($1, 'Conta', 'checking', 0) returning id`, userA).Scan(&contaA); err != nil {
		t.Fatalf("semear conta: %v", err)
	}
	if err := amb.super.QueryRow(ctx, `
		insert into app.transactions (user_id, account_id, kind, amount, occurred_on, competencia)
		values ($1, $2, 'expense', 1000, '2026-03-10', '2026-03') returning id`,
		userA, contaA).Scan(&lancamentoA); err != nil {
		t.Fatalf("semear lancamento: %v", err)
	}

	if _, err := amb.super.Exec(ctx, `
		insert into app.tax_category_marks (user_id, category_id, tax_group)
		values ($1, $2, 'health'), ($3, $4, 'education')`,
		userA, categoriaA, userB, categoriaB); err != nil {
		t.Fatalf("semear marcas: %v", err)
	}
	if _, err := amb.super.Exec(ctx, `
		insert into app.tax_documents (user_id, transaction_id, tax_year)
		values ($1, $2, 2026)`, userA, lancamentoA); err != nil {
		t.Fatalf("semear documento: %v", err)
	}

	dados, err := app.NovoPrivacidadeService(amb.app).ExportarDados(ctx, userA)
	if err != nil {
		t.Fatalf("exportar: %v", err)
	}
	if len(dados.MarcasCategoriaIR) != 1 || dados.MarcasCategoriaIR[0].Grupo != "health" {
		t.Fatalf("marcas de IR = %+v, quer so a de A", dados.MarcasCategoriaIR)
	}
	if len(dados.DocumentosIR) != 1 || dados.DocumentosIR[0].Ano != 2026 {
		t.Fatalf("documentos de IR = %+v, quer so o de A", dados.DocumentosIR)
	}
	if dados.DocumentosIR[0].TransacaoID.String() != lancamentoA {
		t.Fatalf("documento exportado = %s, quer %s", dados.DocumentosIR[0].TransacaoID, lancamentoA)
	}
}
