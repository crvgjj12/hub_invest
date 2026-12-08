package domain_test

import (
	"testing"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

// H02 / B08 (ADR-003): pagamento de fatura é transfer conta -> cartão.

func pagamentoFatura(conta, cartao, fatura string, valor domain.Cents, c domain.Calendar) domain.Transaction {
	return domain.Transaction{
		Kind:        domain.KindTransfer,
		Amount:      valor,
		Competencia: c,
		AccountID:   conta,
		CardID:      cartao,
		InvoiceID:   fatura,
		Status:      domain.StatusPosted,
	}
}

func TestPagamentoFaturaValidate(t *testing.T) {
	marco := comp(2026, 3)
	casos := []struct {
		nome string
		tx   domain.Transaction
		ok   bool
	}{
		{"forma b válida", pagamentoFatura("a", "c", "f", 100, marco), true},
		{"forma b sem fatura", pagamentoFatura("a", "c", "", 100, marco), false},
		{"forma b com conta destino", domain.Transaction{Kind: domain.KindTransfer, Amount: 1, Competencia: marco, AccountID: "a", CardID: "c", InvoiceID: "f", TransferAccountID: "b", Status: domain.StatusPosted}, false},
		{"forma b sem conta origem", pagamentoFatura("", "c", "f", 100, marco), false},
		{"forma a válida", domain.Transaction{Kind: domain.KindTransfer, Amount: 1, Competencia: marco, AccountID: "a", TransferAccountID: "b", Status: domain.StatusPosted}, true},
		{"forma a com fatura", domain.Transaction{Kind: domain.KindTransfer, Amount: 1, Competencia: marco, AccountID: "a", TransferAccountID: "b", InvoiceID: "f", Status: domain.StatusPosted}, false},
		{"forma a para mesma conta", domain.Transaction{Kind: domain.KindTransfer, Amount: 1, Competencia: marco, AccountID: "a", TransferAccountID: "a", Status: domain.StatusPosted}, false},
		{"forma c despesa em cartão com fatura", domain.Transaction{Kind: domain.KindExpense, Amount: 1, Competencia: marco, CardID: "c", InvoiceID: "f", Status: domain.StatusPosted}, true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			err := c.tx.Validate()
			if c.ok && err != nil {
				t.Errorf("quer válido, veio erro: %v", err)
			}
			if !c.ok && err == nil {
				t.Errorf("quer inválido, veio nil")
			}
		})
	}
}

func TestPagamentoFaturaTotalPagoEmAberto(t *testing.T) {
	marco := comp(2026, 3)
	txs := []domain.Transaction{
		{Kind: domain.KindExpense, Amount: 10000, Competencia: marco, CardID: "c", InvoiceID: "f", Status: domain.StatusPosted},
		pagamentoFatura("a", "c", "f", 4000, marco),
		// outro cartão: fora
		pagamentoFatura("a", "c2", "f2", 999, marco),
		// planejado: fora
		{Kind: domain.KindTransfer, Amount: 500, Competencia: marco, AccountID: "a", CardID: "c", InvoiceID: "f", Status: domain.StatusPlanned},
	}

	total, err := domain.InvoiceTotal("c", marco, txs)
	if err != nil {
		t.Fatalf("InvoiceTotal: %v", err)
	}
	if total != 10000 {
		t.Errorf("total = %d, quer 10000 (pagamento não entra no total)", total)
	}

	pago, err := domain.InvoicePaid("c", marco, txs)
	if err != nil {
		t.Fatalf("InvoicePaid: %v", err)
	}
	if pago != 4000 {
		t.Errorf("pago = %d, quer 4000", pago)
	}
	if aberto := total - pago; aberto != 6000 {
		t.Errorf("em aberto = %d, quer 6000", aberto)
	}
}

func TestPagamentoFaturaDevolveLimite(t *testing.T) {
	marco := comp(2026, 3)
	compra := domain.Transaction{Kind: domain.KindExpense, Amount: 10000, Competencia: marco, CardID: "c", InvoiceID: "f", Status: domain.StatusPosted}

	antes, err := domain.AvailableLimit(50000, "c", []domain.Transaction{compra})
	if err != nil {
		t.Fatalf("AvailableLimit: %v", err)
	}
	depois, err := domain.AvailableLimit(50000, "c", []domain.Transaction{compra, pagamentoFatura("a", "c", "f", 4000, marco)})
	if err != nil {
		t.Fatalf("AvailableLimit com pagamento: %v", err)
	}
	if depois-antes != 4000 {
		t.Errorf("limite subiu %d, quer 4000", depois-antes)
	}
}

func TestPagamentoFaturaNaoEhDespesaDoMes(t *testing.T) {
	marco := comp(2026, 3)
	txs := []domain.Transaction{
		{Kind: domain.KindExpense, Amount: 10000, Competencia: marco, CardID: "c", InvoiceID: "f", Status: domain.StatusPosted},
		pagamentoFatura("a", "c", "f", 4000, marco),
	}
	m, err := domain.BalanceMonth(marco, txs)
	if err != nil {
		t.Fatalf("BalanceMonth: %v", err)
	}
	if m.Expense != 10000 {
		t.Errorf("despesa do mês = %d, quer 10000 (pagamento não soma)", m.Expense)
	}
}

func TestPagamentoFaturaDebitaContaDeOrigem(t *testing.T) {
	marco := comp(2026, 3)
	txs := []domain.Transaction{
		{Kind: domain.KindIncome, Amount: 10000, Competencia: marco, AccountID: "a", Status: domain.StatusPosted},
		pagamentoFatura("a", "c", "f", 4000, marco),
	}
	saldo, err := domain.AccountBalance("a", txs)
	if err != nil {
		t.Fatalf("AccountBalance: %v", err)
	}
	if saldo != 6000 {
		t.Errorf("saldo da conta = %d, quer 6000", saldo)
	}
}
