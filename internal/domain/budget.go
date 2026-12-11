package domain

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
)

// ErrInvalidCompetencia é a competência fora do formato YYYY-MM.
var ErrInvalidCompetencia = errors.New("competência inválida")

// maxEnvelopeMeses é a cadeia máxima lida pelo envelope: o mês atual e os 12 anteriores.
const maxEnvelopeMeses = 13

// BudgetMonth é o orçamento de uma competência, em centavos.
type BudgetMonth struct {
	Competencia string
	Orcado      int64
	Gasto       int64
	Rollover    bool
}

// EnvelopeResult é o envelope calculado de um mês (R3).
type EnvelopeResult struct {
	Competencia   string
	SobraAnterior int64
	Disponivel    int64
}

// Envelope calcula sobra anterior e disponível de cada mês, em ordem cronológica.
//
// Só carrega a sobra do mês imediatamente anterior e apenas se ele tiver
// rollover; estouro não é carregado (R3).
func Envelope(meses []BudgetMonth) ([]EnvelopeResult, error) {
	if len(meses) == 0 {
		return nil, nil
	}
	ord := make([]BudgetMonth, len(meses))
	copy(ord, meses)
	for _, m := range ord {
		if _, err := indiceMes(m.Competencia); err != nil {
			return nil, err
		}
	}
	sort.SliceStable(ord, func(i, j int) bool { return ord[i].Competencia < ord[j].Competencia })
	if len(ord) > maxEnvelopeMeses {
		ord = ord[len(ord)-maxEnvelopeMeses:]
	}

	out := make([]EnvelopeResult, 0, len(ord))
	for i, m := range ord {
		var sobra int64
		if i > 0 && ord[i-1].Rollover {
			if proximoMes(ord[i-1].Competencia, m.Competencia) && out[i-1].Disponivel > 0 {
				sobra = out[i-1].Disponivel
			}
		}
		soma, err := addChecked(Cents(m.Orcado), Cents(sobra))
		if err != nil {
			return nil, err
		}
		disponivel, err := addChecked(soma, Cents(-m.Gasto))
		if err != nil {
			return nil, err
		}
		out = append(out, EnvelopeResult{
			Competencia:   m.Competencia,
			SobraAnterior: sobra,
			Disponivel:    int64(disponivel),
		})
	}
	return out, nil
}

// Limiar devolve o percentual gasto e o maior limiar de alerta atingido (R4).
//
// percentual = gasto*100/(orcado+sobra), truncado; base zero com gasto > 0 dá 100.
func Limiar(orcado, sobra, gasto int64) (percentual int, limiar int) {
	base, err := addChecked(Cents(orcado), Cents(sobra))
	if err != nil || base <= 0 {
		if gasto > 0 {
			return 100, 100
		}
		return 0, 0
	}
	var p int64
	if gasto > math.MaxInt64/100 {
		p = math.MaxInt32
	} else {
		p = gasto * 100 / int64(base)
	}
	if p < 0 {
		p = 0
	}
	if p > math.MaxInt32 {
		p = math.MaxInt32
	}
	percentual = int(p)
	switch {
	case p >= 100:
		return percentual, 100
	case p >= 90:
		return percentual, 90
	case p >= 70:
		return percentual, 70
	default:
		return percentual, 0
	}
}

// Modelo503020 sugere a divisão da renda em necessidades, desejos e guardar (R6).
//
// A soma é sempre exata: o resto do arredondamento fica em "guardar".
func Modelo503020(renda int64) (necessidades, desejos, guardar int64) {
	necessidades = percentualTruncado(renda, 50)
	desejos = percentualTruncado(renda, 30)
	guardar = renda - necessidades - desejos
	return necessidades, desejos, guardar
}

// percentualTruncado calcula v*pct/100 truncado sem estourar int64.
func percentualTruncado(v, pct int64) int64 {
	return v/100*pct + v%100*pct/100
}

// ProvisaoSazonal devolve a provisão mensal de uma despesa sazonal (R7).
//
// Divide o valor em partes iguais de inicio até vencimento, inclusive; o resto
// de centavos vai nos primeiros meses. Mês fora do intervalo dá 0.
func ProvisaoSazonal(amount int64, inicio, vencimento, mes string) (int64, error) {
	i, err := indiceMes(inicio)
	if err != nil {
		return 0, err
	}
	v, err := indiceMes(vencimento)
	if err != nil {
		return 0, err
	}
	m, err := indiceMes(mes)
	if err != nil {
		return 0, err
	}
	if i > v {
		return 0, fmt.Errorf("%w: início %s depois do vencimento %s", ErrInvalidCompetencia, inicio, vencimento)
	}
	if m < i || m > v {
		return 0, nil
	}
	n := int64(v - i + 1)
	base := amount / n
	if int64(m-i) < amount%n {
		base++
	}
	return base, nil
}

// indiceMes converte YYYY-MM em um índice absoluto de mês.
func indiceMes(competencia string) (int, error) {
	if len(competencia) != 7 || competencia[4] != '-' {
		return 0, fmt.Errorf("%w: %q", ErrInvalidCompetencia, competencia)
	}
	ano, err := strconv.Atoi(competencia[:4])
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrInvalidCompetencia, competencia)
	}
	mes, err := strconv.Atoi(competencia[5:])
	if err != nil || mes < 1 || mes > 12 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidCompetencia, competencia)
	}
	return ano*12 + mes - 1, nil
}

// proximoMes informa se b é o mês imediatamente seguinte a a.
func proximoMes(a, b string) bool {
	ia, err := indiceMes(a)
	if err != nil {
		return false
	}
	ib, err := indiceMes(b)
	if err != nil {
		return false
	}
	return ib == ia+1
}
