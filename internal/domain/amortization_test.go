package domain_test

import (
	"testing"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

func TestTaxaMensal(t *testing.T) {
	casos := []struct {
		nome    string
		bp      int
		periodo domain.PeriodoTaxa
		quer    int64
	}{
		{"mensal 1%", 100, domain.TaxaAoMes, 10_000_000_000},
		{"mensal zero", 0, domain.TaxaAoMes, 0},
		{"anual 12,68%", 1268, domain.TaxaAoAno, 9_998_130_389},
		{"anual 10,49%", 1049, domain.TaxaAoAno, 8_347_550_880},
		{"anual zero", 0, domain.TaxaAoAno, 0},
	}
	for _, c := range casos {
		got, err := domain.TaxaMensal(c.bp, c.periodo)
		if err != nil {
			t.Fatalf("%s: erro inesperado: %v", c.nome, err)
		}
		if got != c.quer {
			t.Errorf("%s: got %d, quer %d", c.nome, got, c.quer)
		}
	}

	if _, err := domain.TaxaMensal(-1, domain.TaxaAoMes); err == nil {
		t.Error("taxa negativa devia falhar")
	}
	if _, err := domain.TaxaMensal(20_000, domain.TaxaAoMes); err == nil {
		t.Error("taxa acima de 100% devia falhar")
	}
	if _, err := domain.TaxaMensal(100, domain.PeriodoTaxa(9)); err == nil {
		t.Error("período desconhecido devia falhar")
	}
}

func TestJurosDoMes(t *testing.T) {
	got, err := domain.JurosDoMes(10_000, 10_000_000_000) // R$ 100,00 a 1%
	if err != nil || got != 100 {
		t.Fatalf("1%% de R$ 100,00: got %d, err %v", got, err)
	}
	// 2,5 centavos sobe para 3 (meio sobe).
	got, err = domain.JurosDoMes(50, 50_000_000_000)
	if err != nil || got != 3 {
		t.Fatalf("arredondamento meio sobe: got %d, err %v", got, err)
	}
	if _, err := domain.JurosDoMes(100, -1); err == nil {
		t.Error("taxa negativa devia falhar")
	}
}

// Referência da aula: R$ 10.000,00, 1% a.m., 3 meses.
func TestTabelaPriceReferencia(t *testing.T) {
	tabela, err := domain.TabelaPrice(10_000_00, 10_000_000_000, 3)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	parcelas := []domain.Cents{3_400_22, 3_400_22, 3_400_23}
	juros := []domain.Cents{100_00, 67_00, 33_67}
	saldos := []domain.Cents{6_699_78, 3_366_56, 0}
	if len(tabela.Linhas) != 3 {
		t.Fatalf("quer 3 linhas, veio %d", len(tabela.Linhas))
	}
	var somaAmort domain.Cents
	for i, l := range tabela.Linhas {
		if l.Numero != i+1 {
			t.Errorf("linha %d: número %d", i+1, l.Numero)
		}
		if l.Parcela != parcelas[i] || l.Juros != juros[i] || l.Saldo != saldos[i] {
			t.Errorf("linha %d: parcela %d juros %d saldo %d, quer %d/%d/%d",
				i+1, l.Parcela, l.Juros, l.Saldo, parcelas[i], juros[i], saldos[i])
		}
		somaAmort += l.Amortizacao
	}
	if tabela.TotalJuros != 200_67 {
		t.Errorf("total de juros %d, quer 20067", tabela.TotalJuros)
	}
	if somaAmort != 10_000_00 {
		t.Errorf("soma das amortizações %d, quer 1000000", somaAmort)
	}
}

// Referência da aula: R$ 10.000,00, 1% a.m., 3 meses.
func TestTabelaSACReferencia(t *testing.T) {
	tabela, err := domain.TabelaSAC(10_000_00, 10_000_000_000, 3)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	parcelas := []domain.Cents{3_433_33, 3_400_00, 3_366_67}
	juros := []domain.Cents{100_00, 66_67, 33_33}
	saldos := []domain.Cents{6_666_67, 3_333_34, 0}
	var somaAmort domain.Cents
	for i, l := range tabela.Linhas {
		if l.Parcela != parcelas[i] || l.Juros != juros[i] || l.Saldo != saldos[i] {
			t.Errorf("linha %d: parcela %d juros %d saldo %d, quer %d/%d/%d",
				i+1, l.Parcela, l.Juros, l.Saldo, parcelas[i], juros[i], saldos[i])
		}
		somaAmort += l.Amortizacao
	}
	if tabela.TotalJuros != 200_00 {
		t.Errorf("total de juros %d, quer 20000", tabela.TotalJuros)
	}
	if somaAmort != 10_000_00 {
		t.Errorf("soma das amortizações %d, quer 1000000", somaAmort)
	}
}

func TestTabelasLongas(t *testing.T) {
	price, err := domain.TabelaPrice(200_000_00, 10_000_000_000, 360)
	if err != nil {
		t.Fatalf("Price 360: %v", err)
	}
	if len(price.Linhas) != 360 {
		t.Fatalf("Price 360: %d linhas", len(price.Linhas))
	}
	if price.Linhas[0].Parcela != 2_057_23 {
		t.Errorf("Price 360 primeira parcela %d, quer 205723", price.Linhas[0].Parcela)
	}
	if price.Linhas[359].Parcela != 2_040_88 {
		t.Errorf("Price 360 última parcela %d, quer 204088", price.Linhas[359].Parcela)
	}
	if price.Linhas[359].Saldo != 0 {
		t.Errorf("Price 360 saldo final %d", price.Linhas[359].Saldo)
	}

	sac, err := domain.TabelaSAC(200_000_00, 10_000_000_000, 360)
	if err != nil {
		t.Fatalf("SAC 360: %v", err)
	}
	if sac.Linhas[0].Parcela != 2_555_55 {
		t.Errorf("SAC 360 primeira parcela %d, quer 255555", sac.Linhas[0].Parcela)
	}
	if sac.Linhas[359].Parcela != 563_13 {
		t.Errorf("SAC 360 última parcela %d, quer 56313", sac.Linhas[359].Parcela)
	}
	if sac.Linhas[359].Saldo != 0 {
		t.Errorf("SAC 360 saldo final %d", sac.Linhas[359].Saldo)
	}

	var soma domain.Cents
	for _, l := range sac.Linhas {
		soma += l.Amortizacao
	}
	if soma != 200_000_00 {
		t.Errorf("SAC 360 soma das amortizações %d", soma)
	}
}

func TestTabelaTaxaZero(t *testing.T) {
	price, err := domain.TabelaPrice(10_000, 0, 3)
	if err != nil {
		t.Fatalf("Price taxa 0: %v", err)
	}
	if price.TotalJuros != 0 || price.TotalPago != 10_000 {
		t.Errorf("Price taxa 0: pago %d juros %d", price.TotalPago, price.TotalJuros)
	}
	sac, err := domain.TabelaSAC(10_000, 0, 3)
	if err != nil {
		t.Fatalf("SAC taxa 0: %v", err)
	}
	if sac.TotalJuros != 0 || sac.Linhas[2].Saldo != 0 {
		t.Errorf("SAC taxa 0: juros %d saldo final %d", sac.TotalJuros, sac.Linhas[2].Saldo)
	}
}

func TestTabelaEntradasInvalidas(t *testing.T) {
	if _, err := domain.TabelaPrice(0, 10_000_000_000, 3); err == nil {
		t.Error("principal zero devia falhar")
	}
	if _, err := domain.TabelaPrice(-1, 10_000_000_000, 3); err == nil {
		t.Error("principal negativo devia falhar")
	}
	if _, err := domain.TabelaPrice(10_000, 10_000_000_000, 0); err == nil {
		t.Error("zero meses devia falhar")
	}
	if _, err := domain.TabelaPrice(10_000, 10_000_000_000, 481); err == nil {
		t.Error("mais de 480 meses devia falhar")
	}
	if _, err := domain.TabelaPrice(10_000, 1_000_000_000_000, 3); err == nil {
		t.Error("taxa de 100% devia falhar")
	}
	if _, err := domain.TabelaPrice(1, 10_000_000_000, 1); err != nil {
		t.Errorf("menor caso válido não pode falhar: %v", err)
	}
}
