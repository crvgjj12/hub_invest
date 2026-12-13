package domain

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

// Regras puras dos relatórios (HX9-00, R1 a R8). Sem banco.

// TipoEventoCaixa diz se o evento entra ou sai do caixa.
type TipoEventoCaixa int

const (
	EventoEntrada TipoEventoCaixa = iota + 1
	EventoSaidaConta
	EventoFatura
)

// EventoCaixa é um movimento previsto. Valor é sempre positivo (ou zero): o tipo dá o sinal.
type EventoCaixa struct {
	Competencia Calendar
	Tipo        TipoEventoCaixa
	Valor       Cents
}

// MesCaixa é um mês da projeção.
type MesCaixa struct {
	Competencia                         Calendar
	SaldoInicial, Entradas, SaidasConta Cents
	Faturas, SaldoFinal                 Cents
}

// ProjetarCaixa projeta o saldo mês a mês (R1). Evento anterior a inicio cai no
// primeiro mês (vencido e não pago); posterior ao fim é ignorado.
func ProjetarCaixa(saldo Cents, inicio Calendar, meses int, eventos []EventoCaixa) ([]MesCaixa, error) {
	if meses != 3 && meses != 6 && meses != 12 {
		return nil, fmt.Errorf("horizonte inválido: %d meses", meses)
	}
	out := make([]MesCaixa, meses)
	for i, c := 0, inicio; i < meses; i, c = i+1, c.Next() {
		out[i].Competencia = c
	}
	for _, e := range eventos {
		if e.Valor < 0 {
			return nil, fmt.Errorf("%w: evento negativo", ErrInvalidAmount)
		}
		i := (e.Competencia.Year-inicio.Year)*12 + int(e.Competencia.Month) - int(inicio.Month)
		if i >= meses {
			continue
		}
		i = max(i, 0)
		var campo *Cents
		switch e.Tipo {
		case EventoEntrada:
			campo = &out[i].Entradas
		case EventoSaidaConta:
			campo = &out[i].SaidasConta
		case EventoFatura:
			campo = &out[i].Faturas
		default:
			return nil, ErrUnknownKind
		}
		soma, err := addChecked(*campo, e.Valor)
		if err != nil {
			return nil, err
		}
		*campo = soma
	}
	for i := range out {
		m := &out[i]
		m.SaldoInicial = saldo
		var err error
		// as três parcelas são >= 0, então negar não estoura
		for _, v := range [...]Cents{m.Entradas, -m.SaidasConta, -m.Faturas} {
			if saldo, err = addChecked(saldo, v); err != nil {
				return nil, err
			}
		}
		m.SaldoFinal = saldo
	}
	return out, nil
}

// razaoBp devolve num*10000/den em pontos-base, truncado. Falso se den é 0 ou não couber.
func razaoBp(num, den *big.Int) (int64, bool) {
	if den.Sign() == 0 {
		return 0, false
	}
	q := new(big.Int).Mul(num, big.NewInt(10000))
	q.Quo(q, den)
	if !q.IsInt64() {
		return 0, false
	}
	return q.Int64(), true
}

// VariacaoBp é a variação de anterior para atual, em pontos-base. Falso se anterior é 0.
func VariacaoBp(atual, anterior Cents) (int64, bool) {
	ant := big.NewInt(int64(anterior))
	num := new(big.Int).Sub(big.NewInt(int64(atual)), ant)
	return razaoBp(num, ant.Abs(ant))
}

// TaxaPoupancaBp é (receitas − despesas) / receitas. Falso sem receita; pode ser negativa.
func TaxaPoupancaBp(receitas, despesas Cents) (int64, bool) {
	if receitas <= 0 {
		return 0, false
	}
	r := big.NewInt(int64(receitas))
	return razaoBp(new(big.Int).Sub(r, big.NewInt(int64(despesas))), r)
}

// ForaDoPadrao (R8): atual > média + 2 desvios (populacional) dos 6 meses anteriores.
// Mês sem gasto vale 0; com menos (ou mais) de 6 valores não há alerta.
func ForaDoPadrao(atual Cents, anteriores []Cents) bool {
	if len(anteriores) != 6 {
		return false
	}
	n := big.NewInt(6)
	soma, quadrados := new(big.Int), new(big.Int)
	for _, v := range anteriores {
		x := big.NewInt(int64(v))
		soma.Add(soma, x)
		quadrados.Add(quadrados, x.Mul(x, x))
	}
	// sem raiz nem float: (n·atual − S) > 0 e (n·atual − S)² > 4·(n·Σx² − S²)
	d := new(big.Int).Mul(n, big.NewInt(int64(atual)))
	d.Sub(d, soma)
	if d.Sign() <= 0 {
		return false
	}
	v := new(big.Int).Mul(n, quadrados)
	v.Sub(v, soma.Mul(soma, soma))
	return d.Mul(d, d).Cmp(v.Mul(v, big.NewInt(4))) > 0
}

var reFimParcela = regexp.MustCompile(`\s*\(\d{1,3}/\d{1,3}\)\s*$`)

// RotuloEstabelecimento agrupa parcelas do mesmo estabelecimento no ranking.
func RotuloEstabelecimento(descricao string) string {
	r := NormalizarDescricao(reFimParcela.ReplaceAllString(strings.TrimSpace(descricao), ""))
	if r == "" {
		return "sem descrição"
	}
	return r
}
