package domain_test

import (
	"errors"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

// dividasDaAula é a tabela de referência da HX7-03: A = 1.000,00 a 4% a.m. com
// parcela de 100,00; B = 500,00 a 1% a.m. com parcela de 50,00.
func dividasDaAula() []domain.DividaDoPlano {
	return []domain.DividaDoPlano{
		{ID: "A", Saldo: 100000, Parcela: 10000, TaxaBp: 400},
		{ID: "B", Saldo: 50000, Parcela: 5000, TaxaBp: 100},
	}
}

// TestBolaDeNeveBateComATabela: B (menor saldo) primeiro, quita em 3; A em 6;
// juros 175,48.
func TestBolaDeNeveBateComATabela(t *testing.T) {
	plano, err := domain.PlanejarQuitacao(dividasDaAula(), 15000, domain.EstrategiaBolaDeNeve)
	if err != nil {
		t.Fatalf("planejar: %v", err)
	}
	if len(plano.Ordem) != 2 || plano.Ordem[0] != "B" || plano.Ordem[1] != "A" {
		t.Fatalf("ordem = %v, quer [B A]", plano.Ordem)
	}
	if plano.Meses != 6 || plano.TotalJuros != 17548 {
		t.Fatalf("meses/juros = %d/%d, quer 6/17548", plano.Meses, plano.TotalJuros)
	}
	meses := map[string]int{}
	for _, q := range plano.Quitacoes {
		meses[q.DividaID] = q.Mes
	}
	if meses["B"] != 3 || meses["A"] != 6 {
		t.Fatalf("quitações = %v, quer B em 3 e A em 6", meses)
	}
}

// TestAvalancheBateComATabela: A (maior taxa) primeiro, quita em 5; B em 6;
// juros 134,36.
func TestAvalancheBateComATabela(t *testing.T) {
	plano, err := domain.PlanejarQuitacao(dividasDaAula(), 15000, domain.EstrategiaAvalanche)
	if err != nil {
		t.Fatalf("planejar: %v", err)
	}
	if len(plano.Ordem) != 2 || plano.Ordem[0] != "A" || plano.Ordem[1] != "B" {
		t.Fatalf("ordem = %v, quer [A B]", plano.Ordem)
	}
	if plano.Meses != 6 || plano.TotalJuros != 13436 {
		t.Fatalf("meses/juros = %d/%d, quer 6/13436", plano.Meses, plano.TotalJuros)
	}
	meses := map[string]int{}
	for _, q := range plano.Quitacoes {
		meses[q.DividaID] = q.Mes
	}
	if meses["A"] != 5 || meses["B"] != 6 {
		t.Fatalf("quitações = %v, quer A em 5 e B em 6", meses)
	}
}

// TestEstrategiaIgnoraOrdemDaEntrada: a tabela é a mesma com a lista invertida.
func TestEstrategiaIgnoraOrdemDaEntrada(t *testing.T) {
	aoContrario := []domain.DividaDoPlano{dividasDaAula()[1], dividasDaAula()[0]}
	for _, estrategia := range []domain.Estrategia{domain.EstrategiaBolaDeNeve, domain.EstrategiaAvalanche} {
		a, err := domain.PlanejarQuitacao(dividasDaAula(), 15000, estrategia)
		if err != nil {
			t.Fatalf("ordem original: %v", err)
		}
		b, err := domain.PlanejarQuitacao(aoContrario, 15000, estrategia)
		if err != nil {
			t.Fatalf("ordem invertida: %v", err)
		}
		if b.Meses != a.Meses || b.TotalJuros != a.TotalJuros ||
			len(b.Ordem) != len(a.Ordem) || b.Ordem[0] != a.Ordem[0] || b.Ordem[1] != a.Ordem[1] {
			t.Fatalf("estratégia %d mudou com a entrada invertida: %+v vs %+v", estrategia, b, a)
		}
	}
}

// TestEmpateUsaOOutroCriterioDepoisOID: mesma taxa e mesmo saldo desempatam
// pelo id, para a ordem não depender do banco.
func TestEmpateUsaOOutroCriterioDepoisOID(t *testing.T) {
	empate := []domain.DividaDoPlano{
		{ID: "z", Saldo: 50000, Parcela: 5000, TaxaBp: 100},
		{ID: "a", Saldo: 50000, Parcela: 5000, TaxaBp: 100},
	}
	for _, estrategia := range []domain.Estrategia{domain.EstrategiaBolaDeNeve, domain.EstrategiaAvalanche} {
		plano, err := domain.PlanejarQuitacao(empate, 0, estrategia)
		if err != nil {
			t.Fatalf("planejar: %v", err)
		}
		if len(plano.Ordem) != 2 || plano.Ordem[0] != "a" {
			t.Fatalf("estratégia %d: ordem = %v, quer [a z]", estrategia, plano.Ordem)
		}
	}
}

// TestAvalancheComparaTaxaMensal: 30% ao ano (2,21% ao mês) perde para 3% ao mês.
func TestAvalancheComparaTaxaMensal(t *testing.T) {
	dividas := []domain.DividaDoPlano{
		{ID: "anual", Saldo: 100000, Parcela: 10000, TaxaBp: 3000, Periodo: domain.TaxaAoAno},
		{ID: "mensal", Saldo: 100000, Parcela: 10000, TaxaBp: 300},
	}
	plano, err := domain.PlanejarQuitacao(dividas, 0, domain.EstrategiaAvalanche)
	if err != nil {
		t.Fatalf("planejar: %v", err)
	}
	if len(plano.Ordem) != 2 || plano.Ordem[0] != "mensal" {
		t.Fatalf("ordem = %v, quer [mensal anual]", plano.Ordem)
	}
}

// TestExtraZeroAindaReaproveitaParcelaLiberada: sem extra, a parcela da dívida
// quitada continua no jogo (D7), então nunca fica pior que a base.
func TestExtraZeroAindaReaproveitaParcelaLiberada(t *testing.T) {
	base, err := domain.PlanejarBase(dividasDaAula())
	if err != nil {
		t.Fatalf("base: %v", err)
	}
	for _, estrategia := range []domain.Estrategia{domain.EstrategiaBolaDeNeve, domain.EstrategiaAvalanche} {
		plano, err := domain.PlanejarQuitacao(dividasDaAula(), 0, estrategia)
		if err != nil {
			t.Fatalf("planejar: %v", err)
		}
		if plano.Meses > base.Meses || plano.TotalJuros > base.TotalJuros {
			t.Fatalf("estratégia %d com extra 0 = %d meses/%d juros, pior que a base %d/%d",
				estrategia, plano.Meses, plano.TotalJuros, base.Meses, base.TotalJuros)
		}
	}
}

// TestPlanoBasePagaSoAsParcelas: A em 14 meses, B em 11; ordem vazia.
func TestPlanoBasePagaSoAsParcelas(t *testing.T) {
	plano, err := domain.PlanejarBase(dividasDaAula())
	if err != nil {
		t.Fatalf("base: %v", err)
	}
	if len(plano.Ordem) != 0 {
		t.Fatalf("base devolveu ordem %v, quer vazia", plano.Ordem)
	}
	if plano.Meses != 14 || plano.TotalJuros != 33197 || len(plano.Quitacoes) != 2 {
		t.Fatalf("base = %+v, quer 14 meses, 33197 de juros, 2 quitações", plano)
	}
}

// TestForaDoPlano: consórcio, sem taxa e parcela abaixo dos juros ficam de fora.
func TestForaDoPlano(t *testing.T) {
	dividas := []domain.DividaDoPlano{
		{ID: "ok", Saldo: 100000, Parcela: 10000, TaxaBp: 400},
		{ID: "consorcio", Saldo: 500000, Parcela: 10000, TaxaBp: 100, Consorcio: true},
		{ID: "sem-taxa", Saldo: 50000, Parcela: 5000, TaxaBp: 0},
		{ID: "juros", Saldo: 100000, Parcela: 500, TaxaBp: 400},
	}
	plano, err := domain.PlanejarQuitacao(dividas, 0, domain.EstrategiaBolaDeNeve)
	if err != nil {
		t.Fatalf("planejar: %v", err)
	}
	if len(plano.Ordem) != 1 || plano.Ordem[0] != "ok" {
		t.Fatalf("ordem = %v, quer só [ok]", plano.Ordem)
	}
	motivos := map[string]string{}
	for _, f := range plano.ForaDoPlano {
		motivos[f.DividaID] = f.Motivo
	}
	if motivos["consorcio"] != domain.MotivoConsorcio ||
		motivos["sem-taxa"] != domain.MotivoSemTaxa ||
		motivos["juros"] != domain.MotivoParcelaAbaixoJuros {
		t.Fatalf("fora do plano = %v", plano.ForaDoPlano)
	}
}

// TestTodasForaDoPlanoDevolvePlanoVazio: nenhuma dívida possível não é erro.
func TestTodasForaDoPlanoDevolvePlanoVazio(t *testing.T) {
	dividas := []domain.DividaDoPlano{{ID: "x", Saldo: 500000, Parcela: 10000, Consorcio: true}}
	plano, err := domain.PlanejarQuitacao(dividas, 1000, domain.EstrategiaAvalanche)
	if err != nil {
		t.Fatalf("planejar: %v", err)
	}
	if plano.Meses != 0 || plano.TotalJuros != 0 || len(plano.Ordem) != 0 {
		t.Fatalf("plano = %+v, quer vazio", plano)
	}
}

// TestListaVaziaNaoEhErro.
func TestListaVaziaNaoEhErro(t *testing.T) {
	for _, fn := range []func([]domain.DividaDoPlano) (domain.PlanoQuitacao, error){
		domain.PlanejarBase,
		func(d []domain.DividaDoPlano) (domain.PlanoQuitacao, error) {
			return domain.PlanejarQuitacao(d, 0, domain.EstrategiaBolaDeNeve)
		},
	} {
		plano, err := fn(nil)
		if err != nil {
			t.Fatalf("lista vazia: %v", err)
		}
		if plano.Meses != 0 || len(plano.Ordem) != 0 {
			t.Fatalf("plano = %+v, quer vazio", plano)
		}
	}
}

// TestEstrategiaInvalidaEhErro.
func TestEstrategiaInvalidaEhErro(t *testing.T) {
	if _, err := domain.PlanejarQuitacao(dividasDaAula(), 0, domain.Estrategia(99)); !errors.Is(err, domain.ErrUnknownKind) {
		t.Fatalf("err = %v, quer ErrUnknownKind", err)
	}
	if _, err := domain.PlanejarQuitacao(dividasDaAula(), -1, domain.EstrategiaAvalanche); !errors.Is(err, domain.ErrInvalidAmount) {
		t.Fatalf("extra negativo: err = %v, quer ErrInvalidAmount", err)
	}
}

// TestTetoDe600MesesAceitaExatamente600: D8 vale para o mes seguinte, entao um
// plano que quita no mes 600 e valido; 601 meses estoura ErrPrazoInvalido.
func TestTetoDe600MesesAceitaExatamente600(t *testing.T) {
	noLimite := []domain.DividaDoPlano{{ID: "x", Saldo: 1000000, Parcela: 1720, TaxaBp: 1}}
	passou := []domain.DividaDoPlano{{ID: "x", Saldo: 1000000, Parcela: 1715, TaxaBp: 1}}

	base, err := domain.PlanejarBase(noLimite)
	if err != nil {
		t.Fatalf("base em 600 meses: %v", err)
	}
	if base.Meses != 600 {
		t.Fatalf("base em 600 meses = %d, quer 600", base.Meses)
	}
	for _, estrategia := range []domain.Estrategia{domain.EstrategiaBolaDeNeve, domain.EstrategiaAvalanche} {
		plano, err := domain.PlanejarQuitacao(noLimite, 0, estrategia)
		if err != nil {
			t.Fatalf("estrategia %d em 600 meses: %v", estrategia, err)
		}
		if plano.Meses != 600 {
			t.Fatalf("estrategia %d em 600 meses = %d, quer 600", estrategia, plano.Meses)
		}
		if _, err := domain.PlanejarQuitacao(passou, 0, estrategia); !errors.Is(err, domain.ErrPrazoInvalido) {
			t.Fatalf("estrategia %d em 601 meses: err = %v, quer ErrPrazoInvalido", estrategia, err)
		}
	}
	if _, err := domain.PlanejarBase(passou); !errors.Is(err, domain.ErrPrazoInvalido) {
		t.Fatalf("base em 601 meses: err = %v, quer ErrPrazoInvalido", err)
	}
}

// TestSobraDaParcelaNoMesDaQuitacaoVaiParaAProxima: D7 tem orcamento fixo. A
// divida "pequena" fecha no mes 1 gastando so 101 de uma parcela de 10.000; os
// 9.899 de sobra precisam abater a "grande" no mesmo mes, senao o plano leva 10
// meses e 5.623 de juros em vez de 9 e 4.772.
func TestSobraDaParcelaNoMesDaQuitacaoVaiParaAProxima(t *testing.T) {
	dividas := []domain.DividaDoPlano{
		{ID: "pequena", Saldo: 100, Parcela: 10000, TaxaBp: 100},
		{ID: "grande", Saldo: 100000, Parcela: 2500, TaxaBp: 100},
	}
	for _, estrategia := range []domain.Estrategia{domain.EstrategiaBolaDeNeve, domain.EstrategiaAvalanche} {
		plano, err := domain.PlanejarQuitacao(dividas, 0, estrategia)
		if err != nil {
			t.Fatalf("estrategia %d: %v", estrategia, err)
		}
		meses := map[string]int{}
		for _, q := range plano.Quitacoes {
			meses[q.DividaID] = q.Mes
		}
		if meses["pequena"] != 1 || meses["grande"] != 9 {
			t.Fatalf("estrategia %d quitacoes = %v, quer pequena em 1 e grande em 9", estrategia, meses)
		}
		if plano.Meses != 9 || plano.TotalJuros != 4772 {
			t.Fatalf("estrategia %d = %d meses/%d juros, quer 9/4772", estrategia, plano.Meses, plano.TotalJuros)
		}
	}
}
