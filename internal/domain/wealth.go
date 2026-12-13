package domain

import (
	"cmp"
	"math"
	"math/big"
	"slices"
)

// Patrimônio (HX8-01): regras P3, P4, P6 e P7 da HX8-00. Quem chama entrega só
// o que conta (sem arquivados, apagados, dívidas quitadas ou fatura aberta).

// ClasseAtivo é a classe de um ativo (P3).
type ClasseAtivo string

// Investimentos entram na alocação; bens não.
const (
	ClasseRendaFixa ClasseAtivo = "fixed_income"
	ClasseAcao      ClasseAtivo = "stock"
	ClasseFII       ClasseAtivo = "reit"
	ClasseCripto    ClasseAtivo = "crypto"
	ClasseFundo     ClasseAtivo = "fund"
	ClasseImovel    ClasseAtivo = "property"
	ClasseVeiculo   ClasseAtivo = "vehicle"
	ClasseOutro     ClasseAtivo = "other"
)

func (c ClasseAtivo) investimento() (bool, error) {
	switch c {
	case ClasseRendaFixa, ClasseAcao, ClasseFII, ClasseCripto, ClasseFundo:
		return true, nil
	case ClasseImovel, ClasseVeiculo, ClasseOutro:
		return false, nil
	}
	return false, ErrUnknownKind
}

// AtivoPatrimonio é o que as contas precisam saber de um ativo.
type AtivoPatrimonio struct {
	Classe ClasseAtivo
	Valor  Cents
}

// Patrimonio é o patrimônio líquido aberto por parcela. Total pode ser negativo.
type Patrimonio struct {
	Contas, Investimentos, Bens, Dividas, Total Cents
}

// PatrimonioLiquido calcula contas + investimentos + bens - dívidas (P7).
func PatrimonioLiquido(contas []Cents, ativos []AtivoPatrimonio, dividas []Cents) (Patrimonio, error) {
	var p Patrimonio
	var err error
	for _, saldo := range contas {
		if p.Contas, err = addChecked(p.Contas, saldo); err != nil {
			return Patrimonio{}, err
		}
	}
	for _, a := range ativos {
		investimento, err := a.Classe.investimento()
		if err != nil {
			return Patrimonio{}, err
		}
		destino := &p.Bens
		if investimento {
			destino = &p.Investimentos
		}
		if *destino, err = addChecked(*destino, a.Valor); err != nil {
			return Patrimonio{}, err
		}
	}
	for _, d := range dividas {
		if p.Dividas, err = addChecked(p.Dividas, d); err != nil {
			return Patrimonio{}, err
		}
	}
	for _, parcela := range []Cents{p.Contas, p.Investimentos, p.Bens} {
		if p.Total, err = addChecked(p.Total, parcela); err != nil {
			return Patrimonio{}, err
		}
	}
	if p.Dividas == math.MinInt64 {
		return Patrimonio{}, ErrOverflow
	}
	if p.Total, err = addChecked(p.Total, -p.Dividas); err != nil {
		return Patrimonio{}, err
	}
	return p, nil
}

// FatiaAlocacao é a participação de uma classe, em pontos-base.
type FatiaAlocacao struct {
	Classe  ClasseAtivo
	Valor   Cents
	ShareBp int
}

// Alocacao reparte os investimentos por classe (P6) pelo método do maior resto:
// as fatias somam exatamente 10000. Ordem: valor decrescente, depois classe.
func Alocacao(ativos []AtivoPatrimonio) ([]FatiaAlocacao, error) {
	porClasse := map[ClasseAtivo]Cents{}
	var total Cents
	for _, a := range ativos {
		investimento, err := a.Classe.investimento()
		if err != nil {
			return nil, err
		}
		if !investimento || a.Valor <= 0 {
			continue
		}
		if total, err = addChecked(total, a.Valor); err != nil {
			return nil, err
		}
		porClasse[a.Classe] += a.Valor // cabe: parte <= total já conferido
	}

	fatias := make([]FatiaAlocacao, 0, len(porClasse))
	for classe, valor := range porClasse {
		fatias = append(fatias, FatiaAlocacao{Classe: classe, Valor: valor})
	}
	slices.SortFunc(fatias, func(a, b FatiaAlocacao) int {
		return cmp.Or(cmp.Compare(b.Valor, a.Valor), cmp.Compare(a.Classe, b.Classe))
	})

	restos := make([]*big.Int, len(fatias))
	ordem := make([]int, len(fatias))
	sobra := 10000
	for i := range fatias {
		n := new(big.Int).Mul(big.NewInt(int64(fatias[i].Valor)), big.NewInt(10000))
		q, r := n.QuoRem(n, big.NewInt(int64(total)), new(big.Int))
		fatias[i].ShareBp = int(q.Int64())
		sobra -= fatias[i].ShareBp
		restos[i], ordem[i] = r, i
	}
	// Estável: resto igual mantém a ordem de exibição.
	slices.SortStableFunc(ordem, func(a, b int) int { return restos[b].Cmp(restos[a]) })
	for _, i := range ordem[:min(sobra, len(ordem))] {
		fatias[i].ShareBp++
	}
	return fatias, nil
}

// GanhoAtivo é o ganho sobre o valor investido (P4). Bp nil = sem percentual.
type GanhoAtivo struct {
	Valor Cents
	Bp    *int64
}

// Ganho devolve nil quando a pessoa não informou o investido. Os pontos-base
// arredondam para o mais próximo (meio se afasta do zero).
func Ganho(atual Cents, investido *Cents) (*GanhoAtivo, error) {
	if investido == nil {
		return nil, nil
	}
	if *investido == math.MinInt64 {
		return nil, ErrOverflow
	}
	valor, err := addChecked(atual, -*investido)
	if err != nil {
		return nil, err
	}
	g := &GanhoAtivo{Valor: valor}
	if *investido <= 0 {
		return g, nil
	}
	n := new(big.Int).Mul(big.NewInt(int64(valor)), big.NewInt(10000))
	d := big.NewInt(int64(*investido))
	q, r := n.QuoRem(n, d, new(big.Int))
	if r.Lsh(r.Abs(r), 1).Cmp(d) >= 0 {
		q.Add(q, big.NewInt(int64(cmp.Compare(valor, 0))))
	}
	if !q.IsInt64() {
		return nil, ErrOverflow
	}
	bp := q.Int64()
	g.Bp = &bp
	return g, nil
}
