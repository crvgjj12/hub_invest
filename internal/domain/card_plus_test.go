package domain_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

// Casos calculados à mão da aula HX5-01.

func TestSimulateRevolvingCasoDaAula(t *testing.T) {
	got, err := domain.SimulateRevolving(domain.RevolvingInput{
		InvoiceTotal: 100000,
		PaidNow:      15000,
		RateBp:       1000,
		Months:       3,
	})
	if err != nil {
		t.Fatalf("SimulateRevolving: %v", err)
	}
	want := []domain.Cents{93500, 102850, 113135}
	if !reflect.DeepEqual(got.Balances, want) {
		t.Errorf("saldos = %v, quer %v", got.Balances, want)
	}
	if got.TotalInterest != 28135 {
		t.Errorf("juros = %d, quer 28135", got.TotalInterest)
	}
	if got.TotalPaid != 128135 {
		t.Errorf("total pago = %d, quer 128135", got.TotalPaid)
	}
}

func TestSimulateRevolvingPagamentoMinimoPorPercentual(t *testing.T) {
	// 15% de 100000 = 15000, mesmo financiado do caso anterior.
	got, err := domain.SimulateRevolving(domain.RevolvingInput{
		InvoiceTotal: 100000,
		MinPercentBp: 1500,
		RateBp:       1000,
		Months:       3,
	})
	if err != nil {
		t.Fatalf("SimulateRevolving: %v", err)
	}
	if got.TotalPaid != 128135 {
		t.Errorf("total pago = %d, quer 128135", got.TotalPaid)
	}
}

func TestSimulateInstallmentPlanPriceCasoDaAula(t *testing.T) {
	got, err := domain.SimulateInstallmentPlan(domain.InstallmentSimInput{
		InvoiceTotal: 100000,
		Count:        3,
		RateBp:       1000,
	})
	if err != nil {
		t.Fatalf("SimulateInstallmentPlan: %v", err)
	}
	if want := []domain.Cents{40211, 40211, 40213}; !reflect.DeepEqual(got.Installments, want) {
		t.Errorf("parcelas = %v, quer %v", got.Installments, want)
	}
	if want := []domain.Cents{10000, 6979, 3656}; !reflect.DeepEqual(got.Interest, want) {
		t.Errorf("juros = %v, quer %v", got.Interest, want)
	}
	if got.TotalPaid != 120635 {
		t.Errorf("total pago = %d, quer 120635", got.TotalPaid)
	}
	if got.TotalInterest != 20635 {
		t.Errorf("juros totais = %d, quer 20635", got.TotalInterest)
	}
	if got.BalanceAfter != 0 {
		t.Errorf("saldo final = %d, quer 0", got.BalanceAfter)
	}
}

func TestSimulateInstallmentPlanSemJuros(t *testing.T) {
	got, err := domain.SimulateInstallmentPlan(domain.InstallmentSimInput{
		InvoiceTotal: 10000,
		Count:        3,
	})
	if err != nil {
		t.Fatalf("SimulateInstallmentPlan: %v", err)
	}
	if want := []domain.Cents{3334, 3333, 3333}; !reflect.DeepEqual(got.Installments, want) {
		t.Errorf("parcelas = %v, quer %v", got.Installments, want)
	}
	if got.TotalInterest != 0 {
		t.Errorf("juros totais = %d, quer 0", got.TotalInterest)
	}
	if got.BalanceAfter != 0 {
		t.Errorf("saldo final = %d, quer 0", got.BalanceAfter)
	}
}

func TestClosingAlertFevereiroComumEBissexto(t *testing.T) {
	card := domain.Card{ClosingDay: 31, DueDay: 10}

	comum, ok := domain.ClosingAlert(card, time.Date(2026, 2, 10, 12, 0, 0, 0, time.UTC), 20)
	if !ok {
		t.Fatal("alerta deveria disparar em fevereiro comum")
	}
	if want := time.Date(2026, 2, 28, 0, 0, 0, 0, time.UTC); !comum.ClosingDate.Equal(want) {
		t.Errorf("fechamento = %s, quer %s", comum.ClosingDate, want)
	}
	if want := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC); !comum.DueDate.Equal(want) {
		t.Errorf("vencimento = %s, quer %s", comum.DueDate, want)
	}
	if comum.DaysUntil != 18 {
		t.Errorf("dias = %d, quer 18", comum.DaysUntil)
	}

	bissexto, ok := domain.ClosingAlert(card, time.Date(2028, 2, 10, 0, 0, 0, 0, time.UTC), 19)
	if !ok {
		t.Fatal("alerta deveria disparar em fevereiro bissexto")
	}
	if want := time.Date(2028, 2, 29, 0, 0, 0, 0, time.UTC); !bissexto.ClosingDate.Equal(want) {
		t.Errorf("fechamento = %s, quer %s", bissexto.ClosingDate, want)
	}
	if bissexto.DaysUntil != 19 {
		t.Errorf("dias = %d, quer 19", bissexto.DaysUntil)
	}
}

func TestClosingAlertLimites(t *testing.T) {
	card := domain.Card{ClosingDay: 31, DueDay: 10}
	asOf := time.Date(2026, 2, 8, 0, 0, 0, 0, time.UTC) // 20 dias até 28/02.

	if _, ok := domain.ClosingAlert(card, asOf, 0); ok {
		t.Error("alertDays=0 deve desligar o alerta")
	}
	if _, ok := domain.ClosingAlert(card, asOf, 19); ok {
		t.Error("19 dias não deve disparar para 20 dias restantes")
	}
	window, ok := domain.ClosingAlert(card, asOf, 20)
	if !ok {
		t.Fatal("daysUntil == alertDays deve disparar")
	}
	if window.DaysUntil != 20 {
		t.Errorf("dias = %d, quer 20", window.DaysUntil)
	}
}

func TestSharedAvailableLimitCasoDaAula(t *testing.T) {
	children := []domain.ChildUsage{{ID: "c1", Spent: 20000, Sublimit: 40000}}

	parent, child, err := domain.SharedAvailableLimit(100000, 30000, children)
	if err != nil {
		t.Fatalf("SharedAvailableLimit: %v", err)
	}
	if parent != 50000 {
		t.Errorf("disponível do titular = %d, quer 50000", parent)
	}
	if child["c1"] != 20000 {
		t.Errorf("disponível do adicional = %d, quer 20000", child["c1"])
	}

	parent, child, err = domain.SharedAvailableLimit(100000, 70000, children)
	if err != nil {
		t.Fatalf("SharedAvailableLimit: %v", err)
	}
	if parent != 10000 {
		t.Errorf("disponível do titular = %d, quer 10000", parent)
	}
	if child["c1"] != 10000 {
		t.Errorf("disponível do adicional = %d, quer 10000", child["c1"])
	}
}

func TestSharedAvailableLimitSemSublimite(t *testing.T) {
	parent, child, err := domain.SharedAvailableLimit(100000, 30000, []domain.ChildUsage{
		{ID: "c1", Spent: 10000},
	})
	if err != nil {
		t.Fatalf("SharedAvailableLimit: %v", err)
	}
	if parent != 60000 {
		t.Errorf("disponível do titular = %d, quer 60000", parent)
	}
	if child["c1"] != 60000 {
		t.Errorf("adicional sem sublimite = %d, quer 60000", child["c1"])
	}
}

func TestCardPlusValidaEntradas(t *testing.T) {
	if _, err := domain.SimulateRevolving(domain.RevolvingInput{InvoiceTotal: 0, Months: 1}); err == nil {
		t.Error("total zero deveria falhar")
	}
	if _, err := domain.SimulateRevolving(domain.RevolvingInput{InvoiceTotal: 100, PaidNow: 100, Months: 1}); err == nil {
		t.Error("paidNow igual ao total deveria falhar")
	}
	if _, err := domain.SimulateRevolving(domain.RevolvingInput{InvoiceTotal: 100, PaidNow: 10, Months: 37}); err == nil {
		t.Error("37 meses deveria falhar")
	}
	if _, err := domain.SimulateRevolving(domain.RevolvingInput{InvoiceTotal: 100, PaidNow: 10, Months: 1, RateBp: 10001}); err == nil {
		t.Error("taxa acima de 10000 bp deveria falhar")
	}
	if _, err := domain.SimulateInstallmentPlan(domain.InstallmentSimInput{InvoiceTotal: 100, Count: 1}); err == nil {
		t.Error("1 parcela deveria falhar")
	}
	if _, err := domain.SimulateInstallmentPlan(domain.InstallmentSimInput{InvoiceTotal: 100, DownPayment: 100, Count: 3}); err == nil {
		t.Error("entrada igual ao total deveria falhar")
	}
	if _, _, err := domain.SharedAvailableLimit(100, 0, []domain.ChildUsage{{ID: "c1", Spent: -1}}); err == nil {
		t.Error("gasto negativo deveria falhar")
	}
}
