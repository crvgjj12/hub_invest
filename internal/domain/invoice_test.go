package domain_test

import (
	"testing"
	"time"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

func data(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func comp(y int, m time.Month) domain.Calendar {
	return domain.Calendar{Year: y, Month: m}
}

// Cartão do teste: fecha dia 20, vence dia 10 (vencimento antes do fechamento,
// portanto no mês seguinte).
var cartao = domain.Card{ClosingDay: 20, DueDay: 10}

func TestInvoiceForArredorDoFechamento(t *testing.T) {
	casos := []struct {
		nome      string
		compra    time.Time
		esperada  domain.Calendar
		descricao string
	}{
		{"véspera do fechamento (19)", data(2026, time.March, 19), comp(2026, time.April), "fecha em março, vence em abril"},
		{"dia do fechamento (20)", data(2026, time.March, 20), comp(2026, time.May), "D1: igual ao fechamento vai para a fatura que fecha em abril, vence em maio"},
		{"dia seguinte ao fechamento (21)", data(2026, time.March, 21), comp(2026, time.May), "já é a fatura de abril"},
		{"começo do mês (1)", data(2026, time.March, 1), comp(2026, time.April), "mesma fatura"},
		{"último dia (31)", data(2026, time.March, 31), comp(2026, time.May), "depois do fechamento"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			ref, err := domain.InvoiceFor(cartao, domain.Purchase{Date: c.compra})
			if err != nil {
				t.Fatalf("erro: %v", err)
			}
			if ref.Competencia != c.esperada {
				t.Errorf("%s: competência = %s, quer %s", c.descricao, ref.Competencia, c.esperada)
			}
		})
	}
}

func TestInvoiceForViradaDeAno(t *testing.T) {
	casos := []struct {
		nome     string
		compra   time.Time
		esperada domain.Calendar
	}{
		{"compra 15/dez antes do fechamento", data(2026, time.December, 15), comp(2027, time.January)},
		{"compra 25/dez depois do fechamento", data(2026, time.December, 25), comp(2027, time.February)},
		{"compra 1/jan", data(2027, time.January, 1), comp(2027, time.February)},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			ref, err := domain.InvoiceFor(cartao, domain.Purchase{Date: c.compra})
			if err != nil {
				t.Fatalf("erro: %v", err)
			}
			if ref.Competencia != c.esperada {
				t.Errorf("competência = %s, quer %s", ref.Competencia, c.esperada)
			}
		})
	}
}

func TestInvoiceForFevereiroEDia31(t *testing.T) {
	// Fechamento dia 31: em fevereiro ajusta para o último dia existente.
	card31 := domain.Card{ClosingDay: 31, DueDay: 10}
	casos := []struct {
		nome     string
		card     domain.Card
		compra   time.Time
		esperada domain.Calendar
	}{
		{"fev 28 = fechamento ajustado", card31, data(2026, time.February, 28), comp(2026, time.April)},
		{"fev 27 antes do fechamento", card31, data(2026, time.February, 27), comp(2026, time.March)},
		{"bissexto: 29/fev = último dia", card31, data(2028, time.February, 29), comp(2028, time.April)},
		{"bissexto: 28/fev antes", card31, data(2028, time.February, 28), comp(2028, time.March)},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			ref, err := domain.InvoiceFor(c.card, domain.Purchase{Date: c.compra})
			if err != nil {
				t.Fatalf("erro: %v", err)
			}
			if ref.Competencia != c.esperada {
				t.Errorf("competência = %s, quer %s", ref.Competencia, c.esperada)
			}
		})
	}
}

func TestInvoiceForVencimentoAntesDoFechamento(t *testing.T) {
	// Vence dia 5, fecha dia 20 → vencimento cai no mês seguinte ao fechamento.
	card := domain.Card{ClosingDay: 20, DueDay: 5}
	ref, err := domain.InvoiceFor(card, domain.Purchase{Date: data(2026, time.March, 10)})
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if ref.Competencia != comp(2026, time.April) {
		t.Errorf("competência = %s, quer 2026-04", ref.Competencia)
	}

	// Vencimento depois do fechamento: mesma mês do fechamento.
	card2 := domain.Card{ClosingDay: 20, DueDay: 28}
	ref2, err := domain.InvoiceFor(card2, domain.Purchase{Date: data(2026, time.March, 10)})
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if ref2.Competencia != comp(2026, time.March) {
		t.Errorf("competência = %s, quer 2026-03", ref2.Competencia)
	}
}

func TestInvoiceForCardInvalido(t *testing.T) {
	casos := []domain.Card{
		{ClosingDay: 0, DueDay: 10},
		{ClosingDay: 32, DueDay: 10},
		{ClosingDay: 20, DueDay: 0},
		{ClosingDay: 20, DueDay: 32},
	}
	for _, c := range casos {
		if _, err := domain.InvoiceFor(c, domain.Purchase{Date: data(2026, time.March, 1)}); err == nil {
			t.Errorf("cartão %+v deveria ser recusado", c)
		}
	}
}

func TestDueDate(t *testing.T) {
	ref := domain.InvoiceRef{Competencia: comp(2026, time.February)}
	due, err := ref.DueDate(domain.Card{ClosingDay: 20, DueDay: 31})
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if due.Day() != 28 || due.Month() != time.February {
		t.Errorf("vencimento = %s, quer 2026-02-28", due.Format("2006-01-02"))
	}

	due2, err := ref.DueDate(domain.Card{ClosingDay: 20, DueDay: 31})
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	_ = due2

	// Ano bissexto: 29.
	bissexto := domain.InvoiceRef{Competencia: comp(2028, time.February)}
	due3, err := bissexto.DueDate(domain.Card{ClosingDay: 20, DueDay: 31})
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if due3.Day() != 29 {
		t.Errorf("vencimento bissexto = %d, quer 29", due3.Day())
	}
}

func TestCalendarNextPrev(t *testing.T) {
	if got := comp(2026, time.December).Next(); got != comp(2027, time.January) {
		t.Errorf("Next dez = %s", got)
	}
	if got := comp(2026, time.January).Prev(); got != comp(2025, time.December) {
		t.Errorf("Prev jan = %s", got)
	}
	if got := comp(2026, time.March).String(); got != "2026-03" {
		t.Errorf("String = %q", got)
	}
}

func TestLastDayEDias(t *testing.T) {
	casos := []struct {
		cal  domain.Calendar
		last int
	}{
		{comp(2026, time.January), 31},
		{comp(2026, time.February), 28},
		{comp(2028, time.February), 29},
		{comp(2026, time.April), 30},
		{comp(2100, time.February), 28}, // século não bissexto
		{comp(2000, time.February), 29}, // século bissexto
	}
	for _, c := range casos {
		if got := c.cal.LastDay(); got != c.last {
			t.Errorf("%s: LastDay = %d, quer %d", c.cal, got, c.last)
		}
	}

	if !domain.IsLeapYear(2028) || !domain.IsLeapYear(2000) {
		t.Error("2028 e 2000 são bissextos")
	}
	if domain.IsLeapYear(2100) || domain.IsLeapYear(2026) {
		t.Error("2100 e 2026 não são bissextos")
	}
}
