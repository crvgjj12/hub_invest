package domain

import (
	"errors"
	"math/big"
)

// Regras P9 e P10 do épico de patrimônio: simulações de futuro em inteiros.
// Tudo aqui é função pura: simular nunca grava e nunca usa float64.

const (
	// maxMesesSimulacao é o teto do contrato (P10: passou de 1200, não atinge).
	maxMesesSimulacao = 1200
	// Limites de retirada do contrato (padrão 400 = 4%).
	minRetiradaBp = 100
	maxRetiradaBp = 1000
)

// ErrRetiradaInvalida sinaliza taxa de retirada fora de 100..1000 bp.
var ErrRetiradaInvalida = errors.New("taxa de retirada inválida")

// AnoJurosCompostos é o fecho de um ano da simulação; o último pode ser parcial.
// Investido e Juros são acumulados desde o início.
type AnoJurosCompostos struct {
	Ano       int
	Investido Cents
	Juros     Cents
	Saldo     Cents
}

// SimulacaoJurosCompostos é o resultado de P9.
type SimulacaoJurosCompostos struct {
	Final     Cents
	Investido Cents
	Juros     Cents
	Anos      []AnoJurosCompostos
}

// SimulacaoFIRE é o resultado de P10. Meses só vale quando Atingiu; zero
// significa que o patrimônio já estava no alvo no primeiro dia.
type SimulacaoFIRE struct {
	Alvo    Cents
	Atingiu bool
	Meses   int
}

// SimularJurosCompostos aplica P9: todo mês o saldo rende e depois entra o
// aporte. Taxa na escala de TaxaMensal (10^12 = 100% ao mês).
func SimularJurosCompostos(inicial, aporte Cents, meses int, taxa int64) (SimulacaoJurosCompostos, error) {
	if inicial < 0 || aporte < 0 || !inicial.IsJSSafe() || !aporte.IsJSSafe() {
		return SimulacaoJurosCompostos{}, ErrInvalidAmount
	}
	if meses < 1 || meses > maxMesesSimulacao {
		return SimulacaoJurosCompostos{}, ErrPrazoInvalido
	}
	if taxa < 0 {
		return SimulacaoJurosCompostos{}, ErrTaxaInvalida
	}

	res := SimulacaoJurosCompostos{Investido: inicial}
	saldo := inicial
	for m := 1; m <= meses; m++ {
		juros, err := JurosDoMes(saldo, taxa)
		if err != nil {
			return SimulacaoJurosCompostos{}, err
		}
		saldo, err = addChecked(saldo, juros)
		if err != nil {
			return SimulacaoJurosCompostos{}, ErrOverflow
		}
		saldo, err = addChecked(saldo, aporte)
		if err != nil || !saldo.IsJSSafe() {
			return SimulacaoJurosCompostos{}, ErrOverflow
		}
		res.Investido, err = addChecked(res.Investido, aporte)
		if err != nil || !res.Investido.IsJSSafe() {
			return SimulacaoJurosCompostos{}, ErrOverflow
		}
		res.Juros, err = addChecked(res.Juros, juros)
		if err != nil || !res.Juros.IsJSSafe() {
			return SimulacaoJurosCompostos{}, ErrOverflow
		}
		if m%12 == 0 || m == meses {
			res.Anos = append(res.Anos, AnoJurosCompostos{
				Ano:       (m + 11) / 12,
				Investido: res.Investido,
				Juros:     res.Juros,
				Saldo:     saldo,
			})
		}
	}
	res.Final = saldo
	return res, nil
}

// SimularFIRE aplica P10: alvo = gasto anual × 10000 / retiradaBp, para cima.
// A taxa é real (acima da inflação), no formato de TaxaMensal.
func SimularFIRE(gastoMensal, patrimonio, aporte Cents, taxaReal int64, retiradaBp int) (SimulacaoFIRE, error) {
	if gastoMensal < 0 || patrimonio < 0 || aporte < 0 ||
		!gastoMensal.IsJSSafe() || !patrimonio.IsJSSafe() || !aporte.IsJSSafe() {
		return SimulacaoFIRE{}, ErrInvalidAmount
	}
	if retiradaBp < minRetiradaBp || retiradaBp > maxRetiradaBp {
		return SimulacaoFIRE{}, ErrRetiradaInvalida
	}
	if taxaReal < 0 {
		return SimulacaoFIRE{}, ErrTaxaInvalida
	}

	alvo, err := alvoFIRE(gastoMensal, retiradaBp)
	if err != nil {
		return SimulacaoFIRE{}, err
	}
	if patrimonio >= alvo {
		return SimulacaoFIRE{Alvo: alvo, Atingiu: true}, nil
	}
	// Sem rendimento e sem aporte o saldo nunca cresce: não atinge na hora.
	if taxaReal == 0 && aporte == 0 {
		return SimulacaoFIRE{Alvo: alvo}, nil
	}

	saldo := patrimonio
	for m := 1; m <= maxMesesSimulacao; m++ {
		juros, err := JurosDoMes(saldo, taxaReal)
		if err != nil {
			return SimulacaoFIRE{}, err
		}
		saldo, err = addChecked(saldo, juros)
		if err != nil {
			return SimulacaoFIRE{}, ErrOverflow
		}
		saldo, err = addChecked(saldo, aporte)
		if err != nil || !saldo.IsJSSafe() {
			return SimulacaoFIRE{}, ErrOverflow
		}
		if saldo >= alvo {
			return SimulacaoFIRE{Alvo: alvo, Atingiu: true, Meses: m}, nil
		}
	}
	return SimulacaoFIRE{Alvo: alvo}, nil
}

// alvoFIRE calcula gasto anual × 10000 / retiradaBp em big.Int e arredonda
// para cima, para não subestimar o alvo.
func alvoFIRE(gastoMensal Cents, retiradaBp int) (Cents, error) {
	num := new(big.Int).Mul(big.NewInt(int64(gastoMensal)), big.NewInt(12*10000))
	q, r := new(big.Int).QuoRem(num, big.NewInt(int64(retiradaBp)), new(big.Int))
	if r.Sign() > 0 {
		q.Add(q, big.NewInt(1))
	}
	if !q.IsInt64() {
		return 0, ErrOverflow
	}
	alvo := Cents(q.Int64())
	if !alvo.IsJSSafe() {
		return 0, ErrOverflow
	}
	return alvo, nil
}
