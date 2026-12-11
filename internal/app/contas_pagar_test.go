package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

func mustUUID(t *testing.T, s string) uuid.UUID {
	t.Helper()
	u, err := uuid.Parse(s)
	if err != nil {
		t.Fatalf("uuid %q: %v", s, err)
	}
	return u
}

// inserirConta guarda uma conta `planned` direto no banco e devolve o id.
func inserirConta(t *testing.T, ctx context.Context, amb *ambiente, userID, contaID, cartaoID, kind string, valor int64, venc string, multaBp, jurosBp int32) string {
	t.Helper()
	var id string
	err := amb.super.QueryRow(ctx, `
		insert into app.transactions
			(user_id, account_id, card_id, kind, status, amount, description, occurred_on, competencia,
			 late_fee_bp, interest_month_bp)
		values ($1, nullif($2, '')::uuid, nullif($3, '')::uuid, $4, 'planned', $5, 'Conta de teste', $6::date,
		        left($6::text, 7), $7, $8)
		returning id::text`,
		userID, contaID, cartaoID, kind, valor, venc, multaBp, jurosBp).Scan(&id)
	if err != nil {
		t.Fatalf("inserir conta: %v", err)
	}
	return id
}

// estadoDaConta lê status, amount, late_charges e paid_on direto do banco.
func estadoDaConta(t *testing.T, ctx context.Context, amb *ambiente, id string) (string, int64, int64, string) {
	t.Helper()
	var status, paidOn string
	var amount, lateCharges int64
	err := amb.super.QueryRow(ctx, `
		select status, amount, late_charges, coalesce(paid_on::text, '')
		from app.transactions where id = $1`, id).Scan(&status, &amount, &lateCharges, &paidOn)
	if err != nil {
		t.Fatalf("ler conta %s: %v", id, err)
	}
	return status, amount, lateCharges, paidOn
}

func TestContasPagar(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoContasService(amb.app)
	conta := criarConta(t, ctx, amb, "Corrente")
	cartao, _ := criarCartao(t, ctx, amb, "Nubank")

	data := func(s string) time.Time {
		d, err := time.Parse("2006-01-02", s)
		if err != nil {
			t.Fatalf("data %q: %v", s, err)
		}
		return d
	}

	t.Run("em dia sem encargos", func(t *testing.T) {
		bill := inserirConta(t, ctx, amb, userA, conta, "", "expense", 10000, "2027-03-10", 200, 100)
		tr, err := svc.Pagar(ctx, userA, mustUUID(t, bill), data("2027-03-10"), nil)
		if err != nil {
			t.Fatalf("pagar: %v", err)
		}
		if tr.Status != "posted" || tr.Valor != 10000 {
			t.Fatalf("transação = %+v, quer posted 10000", tr)
		}
		status, amount, late, paidOn := estadoDaConta(t, ctx, amb, bill)
		if status != "posted" || amount != 10000 || late != 0 || paidOn != "2027-03-10" {
			t.Fatalf("banco = %s/%d/%d/%s, quer posted/10000/0/2027-03-10", status, amount, late, paidOn)
		}
	})

	t.Run("30 dias depois aplica 2%+1%", func(t *testing.T) {
		bill := inserirConta(t, ctx, amb, userA, conta, "", "expense", 10000, "2027-03-10", 200, 100)
		if _, err := svc.Pagar(ctx, userA, mustUUID(t, bill), data("2027-04-09"), nil); err != nil {
			t.Fatalf("pagar: %v", err)
		}
		_, amount, late, _ := estadoDaConta(t, ctx, amb, bill)
		if amount != 10300 || late != 300 {
			t.Fatalf("amount/late = %d/%d, quer 10300/300", amount, late)
		}
	})

	t.Run("encargos manuais zero perdoam", func(t *testing.T) {
		bill := inserirConta(t, ctx, amb, userA, conta, "", "expense", 10000, "2027-03-10", 200, 100)
		zero := int64(0)
		tr, err := svc.Pagar(ctx, userA, mustUUID(t, bill), data("2027-04-09"), &zero)
		if err != nil {
			t.Fatalf("pagar: %v", err)
		}
		if tr.Valor != 10000 {
			t.Fatalf("valor = %d, quer 10000", tr.Valor)
		}
		_, amount, late, _ := estadoDaConta(t, ctx, amb, bill)
		if amount != 10000 || late != 0 {
			t.Fatalf("amount/late = %d/%d, quer 10000/0", amount, late)
		}
	})

	t.Run("pagar duas vezes conflita", func(t *testing.T) {
		bill := inserirConta(t, ctx, amb, userA, conta, "", "expense", 10000, "2027-03-10", 200, 100)
		if _, err := svc.Pagar(ctx, userA, mustUUID(t, bill), data("2027-03-10"), nil); err != nil {
			t.Fatalf("primeira: %v", err)
		}
		if _, err := svc.Pagar(ctx, userA, mustUUID(t, bill), data("2027-03-11"), nil); !errors.Is(err, app.ErrConflito) {
			t.Fatalf("segunda = %v, quer ErrConflito", err)
		}
	})

	t.Run("conta de cartão conflita", func(t *testing.T) {
		bill := inserirConta(t, ctx, amb, userA, "", cartao, "expense", 10000, "2027-03-10", 0, 0)
		if _, err := svc.Pagar(ctx, userA, mustUUID(t, bill), data("2027-03-10"), nil); !errors.Is(err, app.ErrConflito) {
			t.Fatalf("cartão = %v, quer ErrConflito", err)
		}
	})

	t.Run("receita recebida é igual", func(t *testing.T) {
		bill := inserirConta(t, ctx, amb, userA, conta, "", "income", 50000, "2027-03-20", 0, 0)
		tr, err := svc.Pagar(ctx, userA, mustUUID(t, bill), data("2027-03-20"), nil)
		if err != nil {
			t.Fatalf("receber: %v", err)
		}
		if tr.Tipo != "income" || tr.Status != "posted" || tr.Valor != 50000 {
			t.Fatalf("transação = %+v, quer income/posted/50000", tr)
		}
	})

	t.Run("conta de outro usuário não existe", func(t *testing.T) {
		const userB = "22222222-2222-2222-2222-222222222222"
		contaB := criarContaPara(t, ctx, amb, userB, "Da B")
		bill := inserirConta(t, ctx, amb, userB, contaB, "", "expense", 7000, "2027-03-10", 0, 0)
		if _, err := svc.Pagar(ctx, userA, mustUUID(t, bill), data("2027-03-10"), nil); !errors.Is(err, app.ErrNaoEncontrado) {
			t.Fatalf("usuário B = %v, quer ErrNaoEncontrado", err)
		}
	})

	t.Run("saldo cai exatamente o valor pago", func(t *testing.T) {
		contaSaldo := criarConta(t, ctx, amb, "Saldo")
		bill := inserirConta(t, ctx, amb, userA, contaSaldo, "", "expense", 10000, "2027-03-10", 200, 100)
		if _, err := svc.Pagar(ctx, userA, mustUUID(t, bill), data("2027-04-09"), nil); err != nil {
			t.Fatalf("pagar: %v", err)
		}
		saldo, err := svc.SaldoDaConta(ctx, userA, mustUUID(t, contaSaldo))
		if err != nil {
			t.Fatalf("saldo: %v", err)
		}
		if saldo != -10300 {
			t.Fatalf("saldo = %d, quer -10300", saldo)
		}
	})
}
