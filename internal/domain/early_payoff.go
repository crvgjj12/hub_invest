package domain

import "math/big"

// Regras D6 do épico de dívidas: quitação antecipada em funções puras.
//
// O valor para quitar hoje é o saldo informado (D1): o app não inventa saldo.
// O extra gera dois cenários de D6: mesma parcela com menos meses, ou mesmo
// prazo com parcela menor. `Economia` compara com não pagar nada a mais, e só
// conta juros que FALTAM (juros já pagos não entram).

// maxMesesQuitacao é o teto do laço (D8).
const maxMesesQuitacao = 600

// SistemaDivida é o sistema de amortização da dívida.
type SistemaDivida int

const (
	// SistemaOutro é parcela fixa sem tabela conhecida (tratado como Price).
	SistemaOutro SistemaDivida = iota
	// SistemaPrice é parcela fixa (D5).
	SistemaPrice
	// SistemaSAC é amortização constante (D5).
	SistemaSAC
)

// DividaQuitavel é a dívida como a pessoa informou (D1).
type DividaQuitavel struct {
	Saldo   Cents
	Parcela Cents // parcela das restantes (Price e other)
	TaxaBp  int   // taxa efetiva em pontos-base, com Periodo
	Periodo PeriodoTaxa
	Meses   int // parcelas restantes
	Sistema SistemaDivida
}

// CenarioQuitacao é um cenário de D6.
type CenarioQuitacao struct {
	Parcela       Cents
	Meses         int
	TotalJuros    Cents
	UltimaParcela Cents
	Economia      Cents
}

// SimulacaoQuitacao é a resposta do early-payoff.
type SimulacaoQuitacao struct {
	QuitacaoHoje Cents
	Base         CenarioQuitacao
	MenosMeses   CenarioQuitacao
	ParcelaMenor CenarioQuitacao
}

// SimularQuitacao monta a base e os dois cenários de pagar `extra` a mais.
func SimularQuitacao(d DividaQuitavel, extra Cents) (SimulacaoQuitacao, error) {
	if err := validarDividaQuitavel(d); err != nil {
		return SimulacaoQuitacao{}, err
	}
	// Extra acima do saldo não é quitação: é entrada errada. Zero ou negativo
	// também não muda nada.
	if extra <= 0 || extra > d.Saldo {
		return SimulacaoQuitacao{}, ErrInvalidAmount
	}

	taxa, err := TaxaMensal(d.TaxaBp, d.Periodo)
	if err != nil {
		return SimulacaoQuitacao{}, err
	}

	base, err := d.cenarioBase(taxa)
	if err != nil {
		return SimulacaoQuitacao{}, err
	}
	saida := SimulacaoQuitacao{QuitacaoHoje: d.Saldo, Base: base}

	// Quitar tudo de uma vez: zero meses e zero juros.
	if extra == d.Saldo {
		zero := CenarioQuitacao{Economia: base.TotalJuros}
		saida.MenosMeses = zero
		saida.ParcelaMenor = zero
		return saida, nil
	}

	saldoMenor := d.Saldo - extra

	// Menos meses: abate o extra e mantém a parcela (SAC mantém a amortização
	// de antes do extra).
	var menosMeses CenarioQuitacao
	if d.Sistema == SistemaSAC {
		menosMeses, err = cenarioComAmortizacaoFixa(saldoMenor, taxa, d.Saldo/Cents(d.Meses))
	} else {
		menosMeses, err = cenarioComParcelaFixa(saldoMenor, taxa, d.Parcela)
	}
	if err != nil {
		return SimulacaoQuitacao{}, err
	}
	menosMeses.Economia = base.TotalJuros - menosMeses.TotalJuros
	saida.MenosMeses = menosMeses

	// Parcela menor: mesmo número de parcelas, parcela recalculada.
	var tabela Tabela
	if d.Sistema == SistemaSAC {
		tabela, err = TabelaSAC(saldoMenor, taxa, d.Meses)
	} else {
		tabela, err = TabelaPrice(saldoMenor, taxa, d.Meses)
	}
	if err != nil {
		return SimulacaoQuitacao{}, err
	}
	saida.ParcelaMenor = cenarioDeTabela(tabela)
	saida.ParcelaMenor.Economia = base.TotalJuros - saida.ParcelaMenor.TotalJuros
	return saida, nil
}

func validarDividaQuitavel(d DividaQuitavel) error {
	if d.Saldo <= 0 || d.Saldo > MaxSafeCents {
		return ErrInvalidAmount
	}
	if d.Meses < 1 || d.Meses > 480 {
		return ErrPrazoInvalido
	}
	if d.Sistema != SistemaSAC && d.Parcela <= 0 {
		return ErrParcelaNaoCobreJuros
	}
	return nil
}

// cenarioBase paga só as parcelas já contratadas até zerar.
func (d DividaQuitavel) cenarioBase(taxa int64) (CenarioQuitacao, error) {
	if d.Sistema == SistemaSAC {
		return cenarioComAmortizacaoFixa(d.Saldo, taxa, d.Saldo/Cents(d.Meses))
	}
	return cenarioComParcelaFixa(d.Saldo, taxa, d.Parcela)
}

// cenarioComParcelaFixa paga a mesma parcela todo mês; a última absorve a sobra.
func cenarioComParcelaFixa(saldo Cents, taxa int64, parcela Cents) (CenarioQuitacao, error) {
	if parcela <= 0 {
		return CenarioQuitacao{}, ErrParcelaNaoCobreJuros
	}
	return projetarCenario(saldo, taxa, func(saldo, juros Cents) (Cents, error) {
		amort, err := addChecked(parcela, -juros)
		if err != nil {
			return 0, ErrOverflow
		}
		if amort <= 0 {
			return 0, ErrParcelaNaoCobreJuros
		}
		return amort, nil
	})
}

// cenarioComAmortizacaoFixa paga amortização constante (SAC) até zerar.
func cenarioComAmortizacaoFixa(saldo Cents, taxa int64, amortFixa Cents) (CenarioQuitacao, error) {
	if amortFixa <= 0 {
		return CenarioQuitacao{}, ErrParcelaNaoCobreJuros
	}
	return projetarCenario(saldo, taxa, func(saldo, _ Cents) (Cents, error) {
		return amortFixa, nil
	})
}

// projetarCenario roda o laço mensal com a amortização escolhida por função.
func projetarCenario(saldo Cents, taxa int64,
	amortDoMes func(saldo, juros Cents) (Cents, error)) (CenarioQuitacao, error) {
	var c CenarioQuitacao
	for saldo > 0 {
		if c.Meses >= maxMesesQuitacao {
			return CenarioQuitacao{}, ErrPrazoInvalido
		}
		juros, err := JurosDoMes(saldo, taxa)
		if err != nil {
			return CenarioQuitacao{}, err
		}
		amort, err := amortDoMes(saldo, juros)
		if err != nil {
			return CenarioQuitacao{}, err
		}
		if amort > saldo {
			amort = saldo
		}
		parcela, err := addChecked(amort, juros)
		if err != nil {
			return CenarioQuitacao{}, ErrOverflow
		}
		total, err := addChecked(c.TotalJuros, juros)
		if err != nil {
			return CenarioQuitacao{}, ErrOverflow
		}
		c.TotalJuros = total
		if c.Meses == 0 {
			c.Parcela = parcela
		}
		c.UltimaParcela = parcela
		c.Meses++
		saldo -= amort
	}
	return c, nil
}

// cenarioDeTabela converte uma tabela de Price/SAC no cenário de D6.
func cenarioDeTabela(t Tabela) CenarioQuitacao {
	c := CenarioQuitacao{Meses: len(t.Linhas), TotalJuros: t.TotalJuros}
	if len(t.Linhas) > 0 {
		c.Parcela = t.Linhas[0].Parcela
		c.UltimaParcela = t.Linhas[len(t.Linhas)-1].Parcela
	}
	return c
}

// totalConsorcio é D10: crédito × (1 + administração + fundo de reserva).
// A conta usa big.Int porque crédito grande × 30.000 passa do int64.
func totalConsorcio(credito Cents, admBp, reservaBp int) (Cents, error) {
	num := big.NewInt(int64(credito))
	num.Mul(num, big.NewInt(int64(10_000+admBp+reservaBp)))
	return dividirArredondado(num, big.NewInt(10_000))
}
