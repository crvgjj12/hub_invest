package ofx

import (
	"errors"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

func TestParseValorEmCentavos(t *testing.T) {
	casos := []struct {
		in  string
		val domain.Cents
		neg bool
	}{
		{"-10.50", 1050, true}, {"-123,45", 12345, true}, {"10", 1000, false},
		{"+3.5", 350, false}, {"1.234,56", 123456, false}, {"1,234.56", 123456, false},
		{"0.07", 7, false}, {"-0.99", 99, true}, {"5.500", 550, false}, {".5", 50, false},
	}
	for _, c := range casos {
		v, neg, err := ParseValor(c.in)
		if err != nil || v != c.val || neg != c.neg {
			t.Errorf("ParseValor(%q) = %d,%v,%v; quero %d,%v", c.in, v, neg, err, c.val, c.neg)
		}
	}
}

func TestParseValorInvalido(t *testing.T) {
	for _, s := range []string{"", "abc", "-", "1.2.3x", "10.505", "99999999999999999", "--5"} {
		if _, _, err := ParseValor(s); !errors.Is(err, ErrValor) {
			t.Errorf("ParseValor(%q) err = %v, quero ErrValor", s, err)
		}
	}
}

func TestParseDataIgnoraHoraEOffset(t *testing.T) {
	d, err := parseData("20261105000000[-3:BRT]")
	if err != nil || d.Format("2006-01-02") != "2026-11-05" {
		t.Errorf("parseData = %v, %v", d, err)
	}
	if _, err := parseData("2026"); !errors.Is(err, ErrData) {
		t.Errorf("data curta: %v", err)
	}
}
