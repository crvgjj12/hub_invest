package store_test

import (
	"context"
	"testing"
)

// H02 / B08 (ADR-003) — migration 00011 (constraint transactions_conta_ou_cartao).
//
// Prova no banco real que o pagamento de fatura (transfer conta -> cartão)
// é aceito, e que as formas inválidas são recusadas. Sem Docker o teste dá
// SKIP e NÃO vale como prova (ADR-002).

func TestPagamentoFaturaConstraintFormasValidasEInvalidas(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)
	amb.definirSenha(t, ctx)
	tornarTabelasDoMigratorGet(t, ctx, amb)

	// Conta, categoria e cartão de userA (uma recorrência extra é inofensiva).
	semearRecorrencia(t, ctx, amb, userA, "2026-01")

	var conta, cartao, conta2, fatura string
	consulta := func(dst *string, sql string, args ...any) {
		t.Helper()
		if err := amb.pool.QueryRow(ctx, sql, args...).Scan(dst); err != nil {
			t.Fatalf("semear: %v", err)
		}
	}
	consulta(&conta, `select id from app.accounts where user_id = $1 limit 1`, userA)
	consulta(&cartao, `select id from app.cards where user_id = $1 limit 1`, userA)
	consulta(&conta2, `insert into app.accounts (user_id, name, kind, opening_balance)
	                   values ($1, 'Conta 2', 'checking', 0) returning id`, userA)
	consulta(&fatura, `insert into app.invoices (user_id, card_id, competencia, closing_date, due_date)
	                   values ($1, $2, '2026-03', '2026-03-05', '2026-03-15') returning id`, userA, cartao)

	// ins grava um lançamento de userA. Argumento nil vira NULL.
	ins := func(kind string, contaID, cartaoID, faturaID, destinoID any) error {
		_, err := amb.pool.Exec(ctx, `
			insert into app.transactions
			       (user_id, kind, amount, occurred_on, competencia,
			        account_id, card_id, invoice_id, transfer_account_id)
			values ($1, $2, 1000, '2026-03-10', '2026-03', $3, $4, $5, $6)`,
			userA, kind, contaID, cartaoID, faturaID, destinoID)
		return err
	}

	// Formas válidas.
	t.Run("a: transfer conta -> conta aceita", func(t *testing.T) {
		if err := ins("transfer", conta, nil, nil, conta2); err != nil {
			t.Errorf("recusou transferência entre contas: %v", err)
		}
	})
	t.Run("b: pagamento de fatura conta -> cartão aceito", func(t *testing.T) {
		if err := ins("transfer", conta, cartao, fatura, nil); err != nil {
			t.Errorf("recusou pagamento de fatura: %v", err)
		}
	})
	t.Run("c: despesa em cartão aceita", func(t *testing.T) {
		if err := ins("expense", nil, cartao, nil, nil); err != nil {
			t.Errorf("recusou despesa no cartão: %v", err)
		}
	})

	// Formas inválidas.
	t.Run("b sem fatura é recusada", func(t *testing.T) {
		if err := ins("transfer", conta, cartao, nil, nil); err == nil {
			t.Error("aceitou pagamento de fatura sem invoice_id")
		}
	})
	t.Run("transfer com cartão e conta destino juntos é recusada", func(t *testing.T) {
		if err := ins("transfer", conta, cartao, fatura, conta2); err == nil {
			t.Error("aceitou cartão e conta destino ao mesmo tempo")
		}
	})
	t.Run("transfer sem conta de origem é recusada", func(t *testing.T) {
		if err := ins("transfer", nil, cartao, fatura, nil); err == nil {
			t.Error("aceitou transferência sem conta de origem")
		}
	})
	t.Run("despesa com conta e cartão juntos é recusada", func(t *testing.T) {
		if err := ins("expense", conta, cartao, nil, nil); err == nil {
			t.Error("aceitou conta e cartão ao mesmo tempo")
		}
	})
	t.Run("lançamento sem conta nem cartão é recusado", func(t *testing.T) {
		if err := ins("expense", nil, nil, nil, nil); err == nil {
			t.Error("aceitou lançamento sem conta nem cartão")
		}
	})

	// O nome da constraint é mantido (testes antigos a procuram).
	var existe bool
	if err := amb.pool.QueryRow(ctx, `
		select exists(select 1 from pg_constraint c
		  join pg_class r on r.oid = c.conrelid
		  join pg_namespace n on n.oid = r.relnamespace
		 where n.nspname = 'app' and r.relname = 'transactions'
		   and c.conname = 'transactions_conta_ou_cartao')`).Scan(&existe); err != nil {
		t.Fatalf("consultar constraint: %v", err)
	}
	if !existe {
		t.Error("constraint transactions_conta_ou_cartao sumiu")
	}
}
