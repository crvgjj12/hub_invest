package domain_test

import (
	"testing"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

func tx(kind domain.Kind, amount domain.Cents, comp domain.Calendar, acc string) domain.Transaction {
	return domain.Transaction{
		Kind:        kind,
		Amount:      amount,
		Competencia: comp,
		AccountID:   acc,
		Status:      domain.StatusPosted,
	}
}

// neto devolve o resultado do mês, falhando o teste em caso de erro.
func neto(t *testing.T, m domain.MonthBalance) domain.Cents {
	t.Helper()
	v, err := m.Net()
	if err != nil {
		t.Fatalf("Net: %v", err)
	}
	return v
}

func TestBalanceMonth(t *testing.T) {
	marco := comp(2026, 3)
	txs := []domain.Transaction{
		tx(domain.KindIncome, 500000, marco, "conta-1"),
		tx(domain.KindExpense, 120000, marco, "conta-1"),
		tx(domain.KindExpense, 30000, marco, "conta-1"),
		tx(domain.KindRefund, 20000, marco, "conta-1"),
	}

	got, err := domain.BalanceMonth(marco, txs)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if got.Income != 500000 {
		t.Errorf("receita = %d, quer 500000", got.Income)
	}
	if got.Expense != 150000 {
		t.Errorf("despesa = %d, quer 150000", got.Expense)
	}
	if got.Refund != 20000 {
		t.Errorf("estorno = %d, quer 20000", got.Refund)
	}
	// 500000 + 20000 - 150000 = 370000
	if neto(t, got) != 370000 {
		t.Errorf("resultado = %d, quer 370000", neto(t, got))
	}
}

func TestBalanceMonthIgnoraOutrasCompetencias(t *testing.T) {
	marco := comp(2026, 3)
	txs := []domain.Transaction{
		tx(domain.KindExpense, 10000, comp(2026, 2), "conta-1"),
		tx(domain.KindExpense, 25000, marco, "conta-1"),
	}
	got, err := domain.BalanceMonth(marco, txs)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if got.Expense != 25000 {
		t.Errorf("despesa = %d, quer 25000", got.Expense)
	}
}

func TestBalanceMonthIgnoraPlanejados(t *testing.T) {
	marco := comp(2026, 3)
	previsto := tx(domain.KindExpense, 90000, marco, "conta-1")
	previsto.Status = domain.StatusPlanned

	got, err := domain.BalanceMonth(marco, []domain.Transaction{previsto})
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if got.Expense != 0 {
		t.Errorf("despesa = %d, quer 0 (planned não conta)", got.Expense)
	}
}

func TestBalanceMonthTransferenciaNaoConta(t *testing.T) {
	marco := comp(2026, 3)
	transf := domain.Transaction{
		Kind:              domain.KindTransfer,
		Amount:            200000,
		Competencia:       marco,
		AccountID:         "conta-1",
		TransferAccountID: "conta-2",
		Status:            domain.StatusPosted,
	}
	got, err := domain.BalanceMonth(marco, []domain.Transaction{transf})
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if got.Income != 0 || got.Expense != 0 || neto(t, got) != 0 {
		t.Errorf("transferência virou receita/despesa: %+v", got)
	}
}

func TestBalanceMonthEstornoReduzDespesa(t *testing.T) {
	marco := comp(2026, 3)
	txs := []domain.Transaction{
		tx(domain.KindExpense, 100000, marco, "conta-1"),
		tx(domain.KindRefund, 100000, marco, "conta-1"),
	}
	got, err := domain.BalanceMonth(marco, txs)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if neto(t, got) != 0 {
		t.Errorf("resultado = %d, quer 0 (estorno total)", neto(t, got))
	}
}

func TestBalanceMonthListaVazia(t *testing.T) {
	got, err := domain.BalanceMonth(comp(2026, 3), nil)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if neto(t, got) != 0 {
		t.Errorf("resultado = %d, quer 0", neto(t, got))
	}
}

func TestBalanceMonthRecusaLancamentoInvalido(t *testing.T) {
	marco := comp(2026, 3)
	ruim := domain.Transaction{Kind: domain.KindExpense, Amount: 100, Competencia: marco, Status: domain.StatusPosted}
	if _, err := domain.BalanceMonth(marco, []domain.Transaction{ruim}); err == nil {
		t.Fatal("deveria recusar lançamento sem conta nem cartão")
	}
}

func TestAccountBalance(t *testing.T) {
	txs := []domain.Transaction{
		tx(domain.KindIncome, 100000, comp(2026, 3), "conta-1"),
		tx(domain.KindExpense, 30000, comp(2026, 3), "conta-1"),
		tx(domain.KindRefund, 5000, comp(2026, 3), "conta-1"),
		tx(domain.KindExpense, 999999, comp(2026, 3), "conta-2"),
	}
	got, err := domain.AccountBalance("conta-1", txs)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	// 100000 - 30000 + 5000
	if got != 75000 {
		t.Errorf("saldo = %d, quer 75000", got)
	}
}

func TestAccountBalanceTransferencia(t *testing.T) {
	transf := domain.Transaction{
		Kind:              domain.KindTransfer,
		Amount:            50000,
		Competencia:       comp(2026, 3),
		AccountID:         "conta-1",
		TransferAccountID: "conta-2",
		Status:            domain.StatusPosted,
	}
	origem, err := domain.AccountBalance("conta-1", []domain.Transaction{transf})
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if origem != -50000 {
		t.Errorf("origem = %d, quer -50000", origem)
	}
	destino, err := domain.AccountBalance("conta-2", []domain.Transaction{transf})
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if destino != 50000 {
		t.Errorf("destino = %d, quer 50000", destino)
	}
}

func TestAccountBalanceNegativo(t *testing.T) {
	txs := []domain.Transaction{
		tx(domain.KindExpense, 50000, comp(2026, 3), "conta-1"),
	}
	got, err := domain.AccountBalance("conta-1", txs)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if got != -50000 {
		t.Errorf("saldo = %d, quer -50000", got)
	}
}

func TestAvailableLimit(t *testing.T) {
	txs := []domain.Transaction{
		{Kind: domain.KindExpense, Amount: 100000, Competencia: comp(2026, 3), CardID: "cartao-1", Status: domain.StatusPosted},
		{Kind: domain.KindExpense, Amount: 50000, Competencia: comp(2026, 3), CardID: "cartao-1", Status: domain.StatusPosted},
		{Kind: domain.KindRefund, Amount: 20000, Competencia: comp(2026, 3), CardID: "cartao-1", Status: domain.StatusPosted},
		{Kind: domain.KindExpense, Amount: 9999, Competencia: comp(2026, 3), CardID: "cartao-2", Status: domain.StatusPosted},
	}
	got, err := domain.AvailableLimit(500000, "cartao-1", txs)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	// 500000 - (100000 + 50000 - 20000)
	if got != 370000 {
		t.Errorf("limite disponível = %d, quer 370000", got)
	}
}

func TestAvailableLimitEstourado(t *testing.T) {
	txs := []domain.Transaction{
		{Kind: domain.KindExpense, Amount: 600000, Competencia: comp(2026, 3), CardID: "cartao-1", Status: domain.StatusPosted},
	}
	got, err := domain.AvailableLimit(500000, "cartao-1", txs)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if got != -100000 {
		t.Errorf("limite = %d, quer -100000 (estourado)", got)
	}
}

func TestAvailableLimitNegativoRecusado(t *testing.T) {
	if _, err := domain.AvailableLimit(-1, "cartao-1", nil); err == nil {
		t.Fatal("limite negativo deveria ser recusado")
	}
}

func TestInvoiceTotal(t *testing.T) {
	marco := comp(2026, 3)
	txs := []domain.Transaction{
		{Kind: domain.KindExpense, Amount: 100000, Competencia: marco, CardID: "cartao-1", Status: domain.StatusPosted},
		{Kind: domain.KindExpense, Amount: 30000, Competencia: marco, CardID: "cartao-1", Status: domain.StatusPosted},
		{Kind: domain.KindRefund, Amount: 10000, Competencia: marco, CardID: "cartao-1", Status: domain.StatusPosted},
		// outra competência: fora
		{Kind: domain.KindExpense, Amount: 77777, Competencia: comp(2026, 4), CardID: "cartao-1", Status: domain.StatusPosted},
		// previsto: fora
		{Kind: domain.KindExpense, Amount: 55555, Competencia: marco, CardID: "cartao-1", Status: domain.StatusPlanned},
		// outro cartão: fora
		{Kind: domain.KindExpense, Amount: 22222, Competencia: marco, CardID: "cartao-2", Status: domain.StatusPosted},
	}
	got, err := domain.InvoiceTotal("cartao-1", marco, txs)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	// 100000 + 30000 - 10000
	if got != 120000 {
		t.Errorf("total da fatura = %d, quer 120000", got)
	}
}

func TestTransactionValidate(t *testing.T) {
	marco := comp(2026, 3)
	casos := []struct {
		nome string
		tx   domain.Transaction
		ok   bool
	}{
		{"despesa em conta", domain.Transaction{Kind: domain.KindExpense, Amount: 100, Competencia: marco, AccountID: "a", Status: domain.StatusPosted}, true},
		{"despesa em cartão", domain.Transaction{Kind: domain.KindExpense, Amount: 100, Competencia: marco, CardID: "c", Status: domain.StatusPosted}, true},
		{"conta e cartão juntos", domain.Transaction{Kind: domain.KindExpense, Amount: 100, Competencia: marco, AccountID: "a", CardID: "c", Status: domain.StatusPosted}, false},
		{"sem conta nem cartão", domain.Transaction{Kind: domain.KindExpense, Amount: 100, Competencia: marco, Status: domain.StatusPosted}, false},
		{"tipo desconhecido", domain.Transaction{Kind: "x", Amount: 100, Competencia: marco, AccountID: "a", Status: domain.StatusPosted}, false},
		{"valor negativo", domain.Transaction{Kind: domain.KindExpense, Amount: -1, Competencia: marco, AccountID: "a", Status: domain.StatusPosted}, false},
		{"status desconhecido", domain.Transaction{Kind: domain.KindExpense, Amount: 1, Competencia: marco, AccountID: "a", Status: "x"}, false},
		{"transferência válida", domain.Transaction{Kind: domain.KindTransfer, Amount: 1, Competencia: marco, AccountID: "a", TransferAccountID: "b", Status: domain.StatusPosted}, true},
		{"transferência sem destino", domain.Transaction{Kind: domain.KindTransfer, Amount: 1, Competencia: marco, AccountID: "a", Status: domain.StatusPosted}, false},
		{"transferência para mesma conta", domain.Transaction{Kind: domain.KindTransfer, Amount: 1, Competencia: marco, AccountID: "a", TransferAccountID: "a", Status: domain.StatusPosted}, false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			err := c.tx.Validate()
			if c.ok && err != nil {
				t.Errorf("esperava válido, veio erro: %v", err)
			}
			if !c.ok && err == nil {
				t.Error("esperava erro, passou")
			}
		})
	}
}
