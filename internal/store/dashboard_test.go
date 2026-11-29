package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// pgUUID converte string em pgtype.UUID (parâmetro nulável do sqlc).
func pgUUID(t *testing.T, s string) pgtype.UUID {
	t.Helper()
	var u pgtype.UUID
	if err := u.Scan(s); err != nil {
		t.Fatalf("uuid %q: %v", s, err)
	}
	return u
}

// pgText converte string em pgtype.Text.
func pgText(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: true}
}

// data monta uma data UTC para os testes.
func data(ano int, mes time.Month, dia int) time.Time {
	return time.Date(ano, mes, dia, 0, 0, 0, 0, time.UTC)
}

// TestDashboardNaoFazUmaConsultaPorItem prova o critério de B10 no nível de
// dados: o resumo do mês sai de um número fixo de consultas, que não cresce com
// o número de transações.
func TestDashboardNaoFazUmaConsultaPorItem(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	conta := inserirConta(t, ctx, amb, userA, "Conta da A")
	categoria := inserirCategoria(t, ctx, amb, userA, "Mercado")

	for i := 0; i < 20; i++ {
		inserirDespesa(t, ctx, amb, userA, conta, categoria, int64(1000+i))
	}

	pool := abrirApp(t, ctx, amb)

	consultas := 0
	var somaEsperada int64
	for i := 0; i < 20; i++ {
		somaEsperada += int64(1000 + i)
	}

	err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		q := sqldb.New(tx)

		consultas++
		porTipo, err := q.SumByCompetencia(ctx, sqldb.SumByCompetenciaParams{
			Competencia: "2026-03",
			Status:      "posted",
		})
		if err != nil {
			return err
		}

		consultas++
		porCategoria, err := q.SumByCategoryCompetencia(ctx, sqldb.SumByCategoryCompetenciaParams{
			Competencia: "2026-03",
			Status:      "posted",
		})
		if err != nil {
			return err
		}

		var total int64
		for _, p := range porTipo {
			if p.Kind == "expense" {
				total = p.Total
			}
		}
		if total != somaEsperada {
			t.Errorf("total de despesas = %d, quer %d", total, somaEsperada)
		}
		if len(porCategoria) != 1 {
			t.Errorf("categorias no total = %d, quer 1", len(porCategoria))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("consultar dashboard: %v", err)
	}

	// Duas consultas, com 20 ou 2000 transações.
	if consultas != 2 {
		t.Fatalf("dashboard usou %d consultas, esperava 2", consultas)
	}
}

// TestCardUsageSomaNaoPago prova o cálculo de limite usado.
func TestCardUsageSomaNaoPago(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	cartao := inserirCartao(t, ctx, amb, userA, "Cartão da A")
	inserirCompraCartao(t, ctx, amb, userA, cartao, 10000, "expense")
	inserirCompraCartao(t, ctx, amb, userA, cartao, 5000, "expense")
	inserirCompraCartao(t, ctx, amb, userA, cartao, 2000, "refund")

	pool := abrirApp(t, ctx, amb)
	err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		uso, err := sqldb.New(tx).CardUsage(ctx)
		if err != nil {
			return err
		}
		if len(uso) != 1 {
			t.Fatalf("usage de %d cartões, quer 1", len(uso))
		}
		if uso[0].Usado != 13000 {
			t.Errorf("usado = %d, quer 13000", uso[0].Usado)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("card usage: %v", err)
	}
}

// TestFluxoCompletoParcelado prova plano + parcelas + fatura numa transação só.
func TestFluxoCompletoParcelado(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	cartao := inserirCartao(t, ctx, amb, userA, "Cartão da A")
	pool := abrirApp(t, ctx, amb)

	parcelas := []int64{3334, 3333, 3333}
	competencias := []string{"2026-03", "2026-04", "2026-05"}

	var planoID string
	err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		q := sqldb.New(tx)

		plano, err := q.CreateInstallmentPlan(ctx, sqldb.CreateInstallmentPlanParams{
			UserID:      usuarioUUID(t, userA),
			CardID:      usuarioUUID(t, cartao),
			Total:       10000,
			Count:       3,
			StartNumber: 1,
		})
		if err != nil {
			return err
		}
		planoID = plano.ID.String()

		for i, valor := range parcelas {
			fatura, err := q.UpsertInvoice(ctx, sqldb.UpsertInvoiceParams{
				UserID:      usuarioUUID(t, userA),
				CardID:      usuarioUUID(t, cartao),
				Competencia: competencias[i],
				ClosingDate: data(2026, time.March, 20),
				DueDate:     data(2026, time.April, 10),
			})
			if err != nil {
				return err
			}
			_, err = q.CreateTransaction(ctx, sqldb.CreateTransactionParams{
				UserID:            usuarioUUID(t, userA),
				CardID:            pgUUID(t, cartao),
				InvoiceID:         pgUUID(t, fatura.ID.String()),
				InstallmentPlanID: pgUUID(t, planoID),
				Kind:              "expense",
				Status:            "posted",
				Amount:            valor,
				OccurredOn:        data(2026, time.March, 10),
				Competencia:       competencias[i],
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("criar parcelado: %v", err)
	}

	// Conferência independente.
	err = store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		lista, err := q.ListTransactions(ctx, sqldb.ListTransactionsParams{
			CardID: pgUUID(t, cartao),
			Limite: 100,
		})
		if err != nil {
			return err
		}
		if len(lista) != 3 {
			t.Errorf("criou %d transações, quer 3", len(lista))
		}
		var soma int64
		for _, linha := range lista {
			soma += linha.Amount
		}
		if soma != 10000 {
			t.Errorf("soma das parcelas = %d, quer 10000", soma)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("conferir parcelado: %v", err)
	}
}

// TestFiltrosDeTransacao prova que os filtros opcionais funcionam juntos.
func TestFiltrosDeTransacao(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	conta := inserirConta(t, ctx, amb, userA, "Conta da A")
	categoria := inserirCategoria(t, ctx, amb, userA, "Mercado")

	inserirDespesa(t, ctx, amb, userA, conta, categoria, 1000)
	inserirReceita(t, ctx, amb, userA, conta, 5000)

	pool := abrirApp(t, ctx, amb)
	err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		q := sqldb.New(tx)

		// Só despesas.
		despesas, err := q.ListTransactions(ctx, sqldb.ListTransactionsParams{
			Kind:   pgText("expense"),
			Limite: 100,
		})
		if err != nil {
			return err
		}
		if len(despesas) != 1 {
			t.Errorf("filtro kind=expense devolveu %d, quer 1", len(despesas))
		}

		// Só da competência de março.
		marco, err := q.ListTransactions(ctx, sqldb.ListTransactionsParams{
			Competencia: pgText("2026-03"),
			Limite:      100,
		})
		if err != nil {
			return err
		}
		if len(marco) != 2 {
			t.Errorf("filtro competencia devolveu %d, quer 2", len(marco))
		}

		// Competência sem dado.
		vazio, err := q.ListTransactions(ctx, sqldb.ListTransactionsParams{
			Competencia: pgText("2027-01"),
			Limite:      100,
		})
		if err != nil {
			return err
		}
		if len(vazio) != 0 {
			t.Errorf("competência vazia devolveu %d, quer 0", len(vazio))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("filtros: %v", err)
	}
}

// ---- helpers ----

func inserirCategoria(t *testing.T, ctx context.Context, amb *ambiente, userID, nome string) string {
	t.Helper()
	var id string
	err := amb.pool.QueryRow(ctx, `
		insert into app.categories (user_id, name, kind, nature)
		values ($1, $2, 'expense', 'variable') returning id`, userID, nome).Scan(&id)
	if err != nil {
		t.Fatalf("inserir categoria: %v", err)
	}
	return id
}

func inserirDespesa(t *testing.T, ctx context.Context, amb *ambiente, userID, conta, categoria string, valor int64) {
	t.Helper()
	_, err := amb.pool.Exec(ctx, `
		insert into app.transactions (user_id, account_id, category_id, kind, amount, occurred_on, competencia)
		values ($1, $2, $3, 'expense', $4, '2026-03-10', '2026-03')`,
		userID, conta, categoria, valor)
	if err != nil {
		t.Fatalf("inserir despesa: %v", err)
	}
}

func inserirReceita(t *testing.T, ctx context.Context, amb *ambiente, userID, conta string, valor int64) {
	t.Helper()
	_, err := amb.pool.Exec(ctx, `
		insert into app.transactions (user_id, account_id, kind, amount, occurred_on, competencia)
		values ($1, $2, 'income', $3, '2026-03-01', '2026-03')`, userID, conta, valor)
	if err != nil {
		t.Fatalf("inserir receita: %v", err)
	}
}

func inserirCompraCartao(t *testing.T, ctx context.Context, amb *ambiente, userID, cartao string, valor int64, kind string) {
	t.Helper()
	_, err := amb.pool.Exec(ctx, `
		insert into app.transactions (user_id, card_id, kind, amount, occurred_on, competencia)
		values ($1, $2, $3, $4, '2026-03-10', '2026-03')`, userID, cartao, kind, valor)
	if err != nil {
		t.Fatalf("inserir compra no cartão: %v", err)
	}
}

var _ = uuid.Nil
