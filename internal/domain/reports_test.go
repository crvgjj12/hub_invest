package domain

import (
	"math"
	"testing"
	"time"
)

func TestProjetarCaixa(t *testing.T) {
	nov := Calendar{2026, time.November}
	ms, err := ProjetarCaixa(10000, nov, 3, []EventoCaixa{
		{Calendar{2026, time.September}, EventoSaidaConta, 3000}, // atrasado: entra em novembro
		{nov, EventoEntrada, 5000},
		{nov, EventoFatura, 20000},                                // saldo negativo
		{Calendar{2027, time.January}, EventoEntrada, 9000},       // virada de ano
		{Calendar{2027, time.February}, EventoEntrada, 1_000_000}, // fora do horizonte
	})
	if err != nil {
		t.Fatal(err)
	}
	quer := []MesCaixa{
		{Calendar{2026, time.November}, 10000, 5000, 3000, 20000, -8000},
		{Calendar{2026, time.December}, -8000, 0, 0, 0, -8000},
		{Calendar{2027, time.January}, -8000, 9000, 0, 0, 1000},
	}
	for i := range quer {
		if ms[i] != quer[i] {
			t.Errorf("mês %d: %+v, quer %+v", i, ms[i], quer[i])
		}
	}
	for _, n := range []int{6, 12} {
		if ms, err := ProjetarCaixa(0, nov, n, nil); err != nil || len(ms) != n {
			t.Errorf("%d meses: %d, %v", n, len(ms), err)
		}
	}
	for nome, c := range map[string]struct {
		saldo Cents
		meses int
		ev    []EventoCaixa
	}{
		"horizonte": {0, 4, nil},
		"tipo":      {0, 3, []EventoCaixa{{nov, 0, 1}}},
		"negativo":  {0, 3, []EventoCaixa{{nov, EventoEntrada, -1}}},
		"estouro":   {math.MaxInt64, 3, []EventoCaixa{{nov, EventoEntrada, 1}}},
	} {
		if _, err := ProjetarCaixa(c.saldo, nov, c.meses, c.ev); err == nil {
			t.Errorf("%s: esperava erro", nome)
		}
	}
}

func TestVariacaoBp(t *testing.T) {
	for _, c := range []struct {
		atual, anterior Cents
		quer            int64
		ok              bool
	}{
		{15000, 10000, 5000, true}, {5000, 10000, -5000, true}, {100, 300, -6666, true},
		{100, -100, 20000, true}, {100, 0, 0, false}, {math.MaxInt64, 1, 0, false},
	} {
		got, ok := VariacaoBp(c.atual, c.anterior)
		if got != c.quer || ok != c.ok {
			t.Errorf("VariacaoBp(%d,%d) = %d,%v", c.atual, c.anterior, got, ok)
		}
	}
}

func TestTaxaPoupancaBp(t *testing.T) {
	for _, c := range []struct {
		receitas, despesas Cents
		quer               int64
		ok                 bool
	}{
		{10000, 7500, 2500, true}, {10000, 15000, -5000, true}, {10000, 0, 10000, true}, {0, 500, 0, false},
	} {
		got, ok := TaxaPoupancaBp(c.receitas, c.despesas)
		if got != c.quer || ok != c.ok {
			t.Errorf("TaxaPoupancaBp(%d,%d) = %d,%v", c.receitas, c.despesas, got, ok)
		}
	}
}

func TestForaDoPadrao(t *testing.T) {
	serie := []Cents{0, 0, 0, 2, 2, 2} // média 1, desvio 1: limite 3
	constante := []Cents{500, 500, 500, 500, 500, 500}
	grande := []Cents{MaxSafeCents, MaxSafeCents, MaxSafeCents, MaxSafeCents, MaxSafeCents, MaxSafeCents}
	for nome, c := range map[string]struct {
		atual Cents
		ant   []Cents
		quer  bool
	}{
		"no limite":         {3, serie, false},
		"acima do limite":   {4, serie, true},
		"constante igual":   {500, constante, false},
		"constante +1":      {501, constante, true},
		"abaixo da média":   {0, constante, false},
		"cinco meses":       {1_000_000, constante[:5], false},
		"sem estouro int64": {MaxSafeCents, grande, false},
		"grande +1 alerta":  {MaxSafeCents + 1, grande, true},
	} {
		if got := ForaDoPadrao(c.atual, c.ant); got != c.quer {
			t.Errorf("%s: %v", nome, got)
		}
	}
}

func TestRotuloEstabelecimento(t *testing.T) {
	for entrada, quer := range map[string]string{
		"  Padaria   São João (3/10) ": "padaria sao joao",
		"Loja (2) Centro":              "loja (2) centro",
		"(1/2)":                        "sem descrição",
		"":                             "sem descrição",
	} {
		if got := RotuloEstabelecimento(entrada); got != quer {
			t.Errorf("%q => %q, quer %q", entrada, got, quer)
		}
	}
}
