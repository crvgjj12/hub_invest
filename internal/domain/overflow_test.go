package domain_test

import (
	"errors"
	"math"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

// TestSomasDetectamEstouro garante que somar valores no limite de int64 vira
// erro, não um resultado silenciosamente errado.
func TestSomasDetectamEstouro(t *testing.T) {
	marco := comp(2026, 3)
	quaseMaximo := domain.Cents(math.MaxInt64 - 10)

	t.Run("BalanceMonth", func(t *testing.T) {
		txs := []domain.Transaction{
			tx(domain.KindIncome, quaseMaximo, marco, "conta-1"),
			tx(domain.KindIncome, quaseMaximo, marco, "conta-1"),
		}
		if _, err := domain.BalanceMonth(marco, txs); !errors.Is(err, domain.ErrOverflow) {
			t.Fatalf("esperava ErrOverflow, veio %v", err)
		}
	})

	t.Run("AccountBalance", func(t *testing.T) {
		txs := []domain.Transaction{
			tx(domain.KindIncome, quaseMaximo, marco, "conta-1"),
			tx(domain.KindIncome, quaseMaximo, marco, "conta-1"),
		}
		if _, err := domain.AccountBalance("conta-1", txs); !errors.Is(err, domain.ErrOverflow) {
			t.Fatalf("esperava ErrOverflow, veio %v", err)
		}
	})

	t.Run("InvoiceTotal", func(t *testing.T) {
		txs := []domain.Transaction{
			{Kind: domain.KindExpense, Amount: quaseMaximo, Competencia: marco, CardID: "c", Status: domain.StatusPosted},
			{Kind: domain.KindExpense, Amount: quaseMaximo, Competencia: marco, CardID: "c", Status: domain.StatusPosted},
		}
		if _, err := domain.InvoiceTotal("c", marco, txs); !errors.Is(err, domain.ErrOverflow) {
			t.Fatalf("esperava ErrOverflow, veio %v", err)
		}
	})

	t.Run("AvailableLimit", func(t *testing.T) {
		txs := []domain.Transaction{
			{Kind: domain.KindExpense, Amount: quaseMaximo, Competencia: marco, CardID: "c", Status: domain.StatusPosted},
			{Kind: domain.KindExpense, Amount: quaseMaximo, Competencia: marco, CardID: "c", Status: domain.StatusPosted},
		}
		if _, err := domain.AvailableLimit(math.MaxInt64, "c", txs); !errors.Is(err, domain.ErrOverflow) {
			t.Fatalf("esperava ErrOverflow, veio %v", err)
		}
	})

	t.Run("Net", func(t *testing.T) {
		m := domain.MonthBalance{Income: quaseMaximo, Refund: quaseMaximo}
		if _, err := m.Net(); !errors.Is(err, domain.ErrOverflow) {
			t.Fatalf("esperava ErrOverflow, veio %v", err)
		}
	})
}

func TestSomaNegativaDetectaEstouro(t *testing.T) {
	marco := comp(2026, 3)
	// O maior valor positivo válido; despesa entra negativa no saldo.
	maximo := domain.Cents(math.MaxInt64)
	txs := []domain.Transaction{
		tx(domain.KindExpense, maximo, marco, "conta-1"),
		tx(domain.KindExpense, maximo, marco, "conta-1"),
	}
	if _, err := domain.AccountBalance("conta-1", txs); !errors.Is(err, domain.ErrOverflow) {
		t.Fatalf("esperava ErrOverflow, veio %v", err)
	}
}

func TestSignedAmount(t *testing.T) {
	casos := []struct {
		kind domain.Kind
		want domain.Cents
	}{
		{domain.KindIncome, 100},
		{domain.KindRefund, 100},
		{domain.KindExpense, -100},
		{domain.KindTransfer, 0},
	}
	for _, c := range casos {
		got := domain.Transaction{Kind: c.kind, Amount: 100}.SignedAmount()
		if got != c.want {
			t.Errorf("SignedAmount(%s) = %d, quer %d", c.kind, got, c.want)
		}
	}
}

func TestPrévViraAno(t *testing.T) {
	// Cobre o ramo de janeiro → dezembro do ano anterior.
	if got := comp(2026, 1).Prev(); got != comp(2025, 12) {
		t.Errorf("Prev jan = %s, quer 2025-12", got)
	}
	if got := comp(2026, 6).Prev(); got != comp(2026, 5) {
		t.Errorf("Prev jun = %s, quer 2026-05", got)
	}
}

func TestClampDayRecusa(t *testing.T) {
	for _, dia := range []int{0, -1, 32} {
		if _, err := comp(2026, 3).ClampDay(dia); !errors.Is(err, domain.ErrInvalidDay) {
			t.Errorf("ClampDay(%d) deveria dar ErrInvalidDay, veio %v", dia, err)
		}
	}
}

func TestDueDateCardInvalido(t *testing.T) {
	ref := domain.InvoiceRef{Competencia: comp(2026, 3)}
	if _, err := ref.DueDate(domain.Card{ClosingDay: 0, DueDay: 10}); !errors.Is(err, domain.ErrInvalidDay) {
		t.Fatalf("esperava ErrInvalidDay, veio %v", err)
	}
}

func TestParseBRLFracaoLonga(t *testing.T) {
	// Três dígitos depois do ponto são milhar, não fração.
	got, err := domain.ParseBRL("1.234")
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if got != 123400 {
		t.Errorf("ParseBRL(\"1.234\") = %d, quer 123400", got)
	}
}

func TestParseBRLSoCentavos(t *testing.T) {
	got, err := domain.ParseBRL(",99")
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if got != 99 {
		t.Errorf("ParseBRL(\",99\") = %d, quer 99", got)
	}
}

func TestParseBRLHifenSozinho(t *testing.T) {
	if _, err := domain.ParseBRL("-"); err == nil {
		t.Fatal("'-' deveria ser recusado")
	}
}
