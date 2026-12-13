package domain_test

import (
	"errors"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

// taxaUmPorCento é 1% ao mês, em pontos-base.
const taxaUmPorCento = 100

// dividaDaAula é o caso de referência da HX7-02: Price de 10.000,00 em 12x,
// depois da 3ª parcela (saldo 7.610,80, 9 parcelas de 888,49 restantes).
func dividaDaAula() domain.DividaQuitavel {
	return domain.DividaQuitavel{
		Saldo:   761080,
		Parcela: 88849,
		TaxaBp:  taxaUmPorCento,
		Meses:   9,
		Sistema: domain.SistemaPrice,
	}
}

// TestQuitacaoPriceBateComAReferencia: os três cenários batem centavo a centavo.
func TestQuitacaoPriceBateComAReferencia(t *testing.T) {
	sim, err := domain.SimularQuitacao(dividaDaAula(), 200000)
	if err != nil {
		t.Fatalf("simular: %v", err)
	}
	if sim.QuitacaoHoje != 761080 {
		t.Fatalf("quitação hoje = %d, quer 761080", sim.QuitacaoHoje)
	}

	casos := []struct {
		nome     string
		cenario  domain.CenarioQuitacao
		meses    int
		parcela  domain.Cents
		ultima   domain.Cents
		juros    domain.Cents
		economia domain.Cents
	}{
		{"base", sim.Base, 9, 88849, 88847, 38559, 0},
		{"menos meses", sim.MenosMeses, 7, 88849, 49488, 21502, 17057},
		{"parcela menor", sim.ParcelaMenor, 9, 65501, 65499, 28427, 10132},
	}
	for _, c := range casos {
		if c.cenario.Meses != c.meses || c.cenario.Parcela != c.parcela ||
			c.cenario.UltimaParcela != c.ultima || c.cenario.TotalJuros != c.juros ||
			c.cenario.Economia != c.economia {
			t.Errorf("%s = %+v, quer %d meses, parcela %d, última %d, juros %d, economia %d",
				c.nome, c.cenario, c.meses, c.parcela, c.ultima, c.juros, c.economia)
		}
	}
}

// TestQuitacaoExtraIgualAoSaldo: quitar tudo dá zero meses e zero juros.
func TestQuitacaoExtraIgualAoSaldo(t *testing.T) {
	sim, err := domain.SimularQuitacao(dividaDaAula(), 761080)
	if err != nil {
		t.Fatalf("simular: %v", err)
	}
	if sim.Base.Meses != 9 || sim.Base.TotalJuros != 38559 {
		t.Fatalf("base = %+v", sim.Base)
	}
	for nome, c := range map[string]domain.CenarioQuitacao{
		"menos meses": sim.MenosMeses, "parcela menor": sim.ParcelaMenor,
	} {
		if c.Meses != 0 || c.TotalJuros != 0 || c.UltimaParcela != 0 || c.Economia != 38559 {
			t.Errorf("%s = %+v, quer tudo zero e economia 38559", nome, c)
		}
	}
}

// TestQuitacaoRecusaExtraForaDaFaixa: zero, negativo ou acima do saldo é erro.
func TestQuitacaoRecusaExtraForaDaFaixa(t *testing.T) {
	for _, extra := range []domain.Cents{0, -1, 761081} {
		if _, err := domain.SimularQuitacao(dividaDaAula(), extra); !errors.Is(err, domain.ErrInvalidAmount) {
			t.Errorf("extra %d: err = %v, quer ErrInvalidAmount", extra, err)
		}
	}
}

// TestQuitacaoParcelaAbaixoDosJuros: nunca laço infinito.
func TestQuitacaoParcelaAbaixoDosJuros(t *testing.T) {
	d := domain.DividaQuitavel{Saldo: 100000, Parcela: 1000, TaxaBp: taxaUmPorCento, Meses: 12}
	if _, err := domain.SimularQuitacao(d, 10000); !errors.Is(err, domain.ErrParcelaNaoCobreJuros) {
		t.Fatalf("err = %v, quer ErrParcelaNaoCobreJuros", err)
	}
}

// TestQuitacaoSacComExtra: conta à mão no teste (amortização constante).
func TestQuitacaoSacComExtra(t *testing.T) {
	d := domain.DividaQuitavel{Saldo: 300000, TaxaBp: taxaUmPorCento, Meses: 6, Sistema: domain.SistemaSAC}
	sim, err := domain.SimularQuitacao(d, 100000)
	if err != nil {
		t.Fatalf("simular: %v", err)
	}
	// Base: 6 parcelas, juros 3000+2500+2000+1500+1000+500.
	if sim.Base.Meses != 6 || sim.Base.TotalJuros != 10500 || sim.Base.UltimaParcela != 50500 {
		t.Fatalf("base = %+v, quer 6 meses, 10500 de juros, última 50500", sim.Base)
	}
	// Menos meses: mantém a amortização de 500,00 e quita em 4.
	if sim.MenosMeses.Meses != 4 || sim.MenosMeses.TotalJuros != 5000 ||
		sim.MenosMeses.UltimaParcela != 50500 || sim.MenosMeses.Economia != 5500 {
		t.Fatalf("menos meses = %+v, quer 4 meses, 5000 de juros, última 50500, economia 5500", sim.MenosMeses)
	}
	// Parcela menor: mesmo prazo, parcela menor e menos juros que a base.
	if sim.ParcelaMenor.Meses != 6 || sim.ParcelaMenor.Parcela >= sim.Base.Parcela ||
		sim.ParcelaMenor.TotalJuros >= sim.Base.TotalJuros {
		t.Fatalf("parcela menor = %+v contra base %+v", sim.ParcelaMenor, sim.Base)
	}
}

// TestQuitacaoSistemaOutroUsaParcelaFixa: sistema sem tabela conhecida paga
// parcela fixa, igual ao Price.
func TestQuitacaoSistemaOutroUsaParcelaFixa(t *testing.T) {
	price := dividaDaAula()
	outro := dividaDaAula()
	outro.Sistema = domain.SistemaOutro

	a, err := domain.SimularQuitacao(price, 200000)
	if err != nil {
		t.Fatalf("price: %v", err)
	}
	b, err := domain.SimularQuitacao(outro, 200000)
	if err != nil {
		t.Fatalf("outro: %v", err)
	}
	if a.Base != b.Base || a.MenosMeses != b.MenosMeses {
		t.Fatalf("outro diferiu do price: %+v vs %+v", b, a)
	}
}

// TestQuitacaoTaxaAoAnoViraMensal: 12,6825% ao ano é 1% ao mês (D3).
func TestQuitacaoTaxaAoAnoViraMensal(t *testing.T) {
	d := dividaDaAula()
	d.TaxaBp = 1268
	d.Periodo = domain.TaxaAoAno

	sim, err := domain.SimularQuitacao(d, 200000)
	if err != nil {
		t.Fatalf("simular: %v", err)
	}
	// A taxa mensal equivalente de 12,68% ao ano é ~1%, então os juros ficam
	// a um ou dois centavos do caso mensal.
	if dif := sim.Base.TotalJuros - 38559; dif > 200 || dif < -200 {
		t.Fatalf("juros ao ano = %d, quer perto de 38559", sim.Base.TotalJuros)
	}
}

// TestConsorcioBateComAReferencia: 50.000,00, 15% de administração, 2% de
// reserva e 60 meses.
func TestConsorcioBateComAReferencia(t *testing.T) {
	sim, err := domain.SimularConsorcio(5000000, 1500, 200, 60)
	if err != nil {
		t.Fatalf("consórcio: %v", err)
	}
	if sim.Parcela != 97500 || sim.Ultima != 97500 || sim.TotalPago != 5850000 || sim.CustoTotal != 850000 {
		t.Fatalf("consórcio = %+v, quer parcela 97500, total 5850000, custo 850000", sim)
	}
}

// TestConsorcioSobraNaUltimaParcela: o resto fica na última.
func TestConsorcioSobraNaUltimaParcela(t *testing.T) {
	sim, err := domain.SimularConsorcio(100000, 1000, 0, 3) // 110.000 em 3
	if err != nil {
		t.Fatalf("consórcio: %v", err)
	}
	if sim.Parcela != 36666 || sim.Ultima != 36668 || sim.TotalPago != 110000 {
		t.Fatalf("consórcio = %+v, quer 36666, última 36668, total 110000", sim)
	}
}

func TestConsorcioValidaEntrada(t *testing.T) {
	casos := []struct {
		nome                    string
		credito                 domain.Cents
		admBp, reservaBp, meses int
		erro                    error
	}{
		{"crédito zero", 0, 1500, 200, 60, domain.ErrInvalidAmount},
		{"taxa negativa", 100000, -1, 0, 60, domain.ErrTaxaInvalida},
		{"reserva acima de 100%", 100000, 0, 10001, 60, domain.ErrTaxaInvalida},
		{"prazo zero", 100000, 0, 0, 0, domain.ErrPrazoInvalido},
		{"prazo acima de 480", 100000, 0, 0, 481, domain.ErrPrazoInvalido},
	}
	for _, c := range casos {
		if _, err := domain.SimularConsorcio(c.credito, c.admBp, c.reservaBp, c.meses); !errors.Is(err, c.erro) {
			t.Errorf("%s: err = %v, quer %v", c.nome, err, c.erro)
		}
	}
}
