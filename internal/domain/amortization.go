package domain

import (
	"errors"
	"math/big"
)

// Regras D3, D4 e D5 do épico de dívidas: taxa efetiva, juros do mês e as
// tabelas Price e SAC. Tudo em inteiro; a taxa vive na escala 10^12.

// taxaEscala é a escala da taxa mensal: 10^12 = 100% ao mês.
const taxaEscala int64 = 1_000_000_000_000

// maxTaxaBp limita a taxa informada a 100% (mensal ou anual).
const maxTaxaBp = 10_000

// Erros das dívidas.
var (
	ErrTaxaInvalida         = errors.New("taxa inválida")
	ErrPeriodoInvalido      = errors.New("período da taxa inválido")
	ErrParcelaNaoCobreJuros = errors.New("parcela não cobre os juros do mês")
	ErrPrazoInvalido        = errors.New("prazo inválido")
)

// PeriodoTaxa diz se a taxa em pontos-base foi informada ao mês ou ao ano.
type PeriodoTaxa int

const (
	// TaxaAoMes é a taxa efetiva mensal.
	TaxaAoMes PeriodoTaxa = iota
	// TaxaAoAno é a taxa efetiva anual.
	TaxaAoAno
)

// LinhaAmortizacao é uma linha da tabela de um financiamento.
type LinhaAmortizacao struct {
	Numero      int
	Parcela     Cents
	Juros       Cents
	Amortizacao Cents
	Saldo       Cents
}

// Tabela é o resultado de uma simulação de Price ou SAC.
type Tabela struct {
	Linhas     []LinhaAmortizacao
	TotalPago  Cents
	TotalJuros Cents
}

// TaxaMensal converte pontos-base (1 bp = 0,01%) na taxa mensal efetiva na
// escala 10^12. Anual vira mensal por (1+a)^(1/12)-1, nunca por divisão por 12.
func TaxaMensal(bp int, periodo PeriodoTaxa) (int64, error) {
	if bp < 0 || bp > maxTaxaBp {
		return 0, ErrTaxaInvalida
	}
	switch periodo {
	case TaxaAoMes:
		return int64(bp) * (taxaEscala / 10_000), nil
	case TaxaAoAno:
		return taxaAnualParaMensal(int64(bp))
	}
	return 0, ErrPeriodoInvalido
}

// taxaAnualParaMensal resolve (1+t)^12 = 1+a por busca binária em big.Int,
// arredondando para o valor mais próximo (empate sobe).
func taxaAnualParaMensal(bp int64) (int64, error) {
	if bp == 0 {
		return 0, nil
	}
	anual := big.NewInt(taxaEscala + bp*(taxaEscala/10_000))
	// (1+a)·10^132 tem a mesma escala de (10^12+s)^12, que é 10^144.
	rhs := new(big.Int).Mul(anual, pot10(132))
	base := big.NewInt(taxaEscala)
	doze := big.NewInt(12)

	// lhsMenosRhs(s) = (10^12+s)^12 - rhs, crescente em s.
	lhsMenosRhs := func(s int64) *big.Int {
		x := new(big.Int).Add(base, big.NewInt(s))
		x.Exp(x, doze, nil)
		return x.Sub(x, rhs)
	}

	lo, hi := int64(0), taxaEscala
	for lo < hi {
		meio := lo + (hi-lo)/2
		if lhsMenosRhs(meio).Sign() >= 0 {
			hi = meio
		} else {
			lo = meio + 1
		}
	}
	// lo é o menor s com (1+s)^12 >= (1+a)^1; o vizinho de baixo pode estar
	// mais perto. Empate fica em lo (arredondamento meio sobe).
	if lo > 0 {
		acima := lhsMenosRhs(lo)
		abaixo := new(big.Int).Neg(lhsMenosRhs(lo - 1))
		if abaixo.Cmp(acima) < 0 {
			lo--
		}
	}
	return lo, nil
}

func pot10(n int64) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(n), nil)
}

// dividirArredondado divide num por den devolvendo centavos, arredondando para
// o mais próximo (meio para longe do zero), e recusa o que não cabe no JSON.
func dividirArredondado(num, den *big.Int) (Cents, error) {
	if den.Sign() == 0 {
		return 0, ErrTaxaInvalida
	}
	q, r := new(big.Int).QuoRem(num, den, new(big.Int))
	dobroR := new(big.Int).Abs(r)
	dobroR.Lsh(dobroR, 1)
	dobroDen := new(big.Int).Abs(den)
	if dobroR.Cmp(dobroDen) >= 0 {
		if num.Sign()*den.Sign() >= 0 {
			q.Add(q, big.NewInt(1))
		} else {
			q.Sub(q, big.NewInt(1))
		}
	}
	if !q.IsInt64() {
		return 0, ErrOverflow
	}
	c := Cents(q.Int64())
	if !c.IsJSSafe() {
		return 0, ErrOverflow
	}
	return c, nil
}

// JurosDoMes é D4: saldo × taxa, arredondado para o centavo mais próximo.
func JurosDoMes(saldo Cents, taxa int64) (Cents, error) {
	if taxa < 0 {
		return 0, ErrTaxaInvalida
	}
	num := new(big.Int).Mul(big.NewInt(int64(saldo)), big.NewInt(taxa))
	return dividirArredondado(num, big.NewInt(taxaEscala))
}

func validarDebito(principal Cents, taxa int64, meses int) error {
	if principal <= 0 || principal > MaxSafeCents {
		return ErrInvalidAmount
	}
	if taxa < 0 || taxa >= taxaEscala {
		return ErrTaxaInvalida
	}
	if meses < 1 || meses > 480 {
		return ErrPrazoInvalido
	}
	return nil
}

// TabelaPrice monta a tabela de parcelas fixas (D5). A última parcela absorve
// a sobra de arredondamento e zera o saldo.
func TabelaPrice(principal Cents, taxa int64, meses int) (Tabela, error) {
	if err := validarDebito(principal, taxa, meses); err != nil {
		return Tabela{}, err
	}

	parcela := (principal + Cents(meses) - 1) / Cents(meses) // taxa 0: P/n para cima
	if taxa > 0 {
		// P·i·(1+i)^n / ((1+i)^n - 1), sem arredondar nada no meio.
		x := new(big.Int).Add(big.NewInt(taxaEscala), big.NewInt(taxa))
		xn := new(big.Int).Exp(x, big.NewInt(int64(meses)), nil)
		xmenos1 := new(big.Int).Sub(xn, pot10(12*int64(meses)))
		num := new(big.Int).Mul(big.NewInt(int64(principal)), big.NewInt(taxa))
		num.Mul(num, xn)
		den := new(big.Int).Mul(xmenos1, big.NewInt(taxaEscala))
		var err error
		parcela, err = dividirArredondado(num, den)
		if err != nil {
			return Tabela{}, err
		}
	}
	if parcela <= 0 {
		return Tabela{}, ErrParcelaNaoCobreJuros
	}

	return montarTabela(principal, taxa, meses, func(m int, saldo, juros Cents) (Cents, Cents, error) {
		if m == meses {
			return saldo, juros, nil
		}
		amort := parcela - juros
		if amort <= 0 {
			return 0, 0, ErrParcelaNaoCobreJuros
		}
		return amort, juros, nil
	})
}

// TabelaSAC monta a tabela de amortização constante (D5): P/n truncado, juros
// sobre o saldo, e a última linha absorve a sobra.
func TabelaSAC(principal Cents, taxa int64, meses int) (Tabela, error) {
	if err := validarDebito(principal, taxa, meses); err != nil {
		return Tabela{}, err
	}
	amortFixa := principal / Cents(meses)
	if amortFixa <= 0 {
		return Tabela{}, ErrParcelaNaoCobreJuros
	}

	return montarTabela(principal, taxa, meses, func(m int, saldo, juros Cents) (Cents, Cents, error) {
		if m == meses {
			return saldo, juros, nil
		}
		return amortFixa, juros, nil
	})
}

// montarTabela percorre os meses aplicando a regra de cada sistema. A função
// escolhe a amortização do mês; a última linha sempre quita o saldo.
func montarTabela(principal Cents, taxa int64, meses int,
	amortDoMes func(m int, saldo, juros Cents) (Cents, Cents, error)) (Tabela, error) {
	t := Tabela{Linhas: make([]LinhaAmortizacao, 0, meses)}
	saldo := principal
	for m := 1; m <= meses; m++ {
		juros, err := JurosDoMes(saldo, taxa)
		if err != nil {
			return Tabela{}, err
		}
		amort, juros, err := amortDoMes(m, saldo, juros)
		if err != nil {
			return Tabela{}, err
		}
		parcela, err := addChecked(amort, juros)
		if err != nil || !parcela.IsJSSafe() {
			return Tabela{}, ErrOverflow
		}
		if amort > saldo {
			// Arredondamento para cima quitou o saldo um mês antes: fica o que falta.
			amort = saldo
			parcela = amort + juros
		}
		saldo -= amort
		pago, err := addChecked(t.TotalPago, parcela)
		if err != nil {
			return Tabela{}, ErrOverflow
		}
		totalJuros, err := addChecked(t.TotalJuros, juros)
		if err != nil || !pago.IsJSSafe() || !totalJuros.IsJSSafe() {
			return Tabela{}, ErrOverflow
		}
		t.TotalPago = pago
		t.TotalJuros = totalJuros
		t.Linhas = append(t.Linhas, LinhaAmortizacao{
			Numero:      m,
			Parcela:     parcela,
			Juros:       juros,
			Amortizacao: amort,
			Saldo:       saldo,
		})
	}
	if saldo != 0 {
		return Tabela{}, ErrOverflow
	}
	return t, nil
}
