package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

// TestBestPurchaseDay cobre o dia do fechamento ajustado ao mês e a fatura que
// uma compra nesse dia cai (regra D1, via InvoiceFor).
func TestBestPurchaseDay(t *testing.T) {
	casos := []struct {
		nome    string
		cartao  domain.Card
		hoje    domain.Calendar
		diaQuer int
		fatQuer domain.Calendar
	}{
		{"fecha dia 5, vence depois do fechamento", domain.Card{ClosingDay: 5, DueDay: 15}, comp(2027, time.March), 5, comp(2027, time.April)},
		{"31 em fevereiro vira 28 (ano comum)", domain.Card{ClosingDay: 31, DueDay: 10}, comp(2027, time.February), 28, comp(2027, time.April)},
		{"31 em fevereiro vira 29 (bissexto)", domain.Card{ClosingDay: 31, DueDay: 10}, comp(2028, time.February), 29, comp(2028, time.April)},
		{"31 em abril vira 30", domain.Card{ClosingDay: 31, DueDay: 10}, comp(2027, time.April), 30, comp(2027, time.June)},
		{"virada de ano", domain.Card{ClosingDay: 20, DueDay: 25}, comp(2027, time.December), 20, comp(2028, time.January)},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			dia, fatura, err := domain.BestPurchaseDay(c.cartao, c.hoje)
			if err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}
			if dia != c.diaQuer {
				t.Errorf("dia = %d, quer %d", dia, c.diaQuer)
			}
			if fatura != c.fatQuer {
				t.Errorf("fatura = %s, quer %s", fatura, c.fatQuer)
			}
		})
	}
}

// TestBestPurchaseDayCartaoInvalido: fechamento fora de 1..31 recusado.
func TestBestPurchaseDayCartaoInvalido(t *testing.T) {
	_, _, err := domain.BestPurchaseDay(domain.Card{ClosingDay: 0, DueDay: 10}, comp(2027, time.March))
	if !errors.Is(err, domain.ErrInvalidDay) {
		t.Fatalf("erro = %v, quer ErrInvalidDay", err)
	}
}
