package domain

import (
	"math/big"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Detector de assinaturas (HX10-01): funções puras, sem banco e sem relógio.
// O app só aponta o que parece assinatura; nunca cancela nada (A8).

const (
	// MesesParaConfirmar é quantos meses seguidos confirmam uma assinatura (A3).
	MesesParaConfirmar = 3
	// JanelaMeses é o mês de referência mais os 12 anteriores (A3).
	JanelaMeses = 13
	// LimiteVariacaoBp é o limite de 5% em pontos-base (A4).
	LimiteVariacaoBp = 500
)

// Cobranca é uma cobrança candidata. O chamador só entrega despesa lançada,
// não apagada e com descrição, e já com o estorno abatido (A1). Data é a data
// do lançamento (occurred_on), não a competência da fatura.
type Cobranca struct {
	Descricao   string
	Valor       Cents
	Data        time.Time
	CategoriaID uuid.UUID
	ContaID     uuid.UUID
	CartaoID    uuid.UUID
}

// Assinatura é uma série recorrente apontada pelo detector.
type Assinatura struct {
	Chave       string
	Descricao   string
	CategoriaID uuid.UUID
	Valor       Cents // último valor cobrado
	Ultima      time.Time
	Meses       int // meses seguidos que confirmaram a série
	Ativa       bool
	Reajuste    bool // A4: subiu mais de 5% no mês de referência
	Duplicada   bool // A5: cobrada duas vezes no mês de referência
}

// MarcaAssinatura é a marca que a pessoa dá a uma assinatura (A8).
type MarcaAssinatura string

const (
	// MarcaIgnorada tira a assinatura dos totais e dos alertas.
	MarcaIgnorada MarcaAssinatura = "ignored"
	// MarcaSemUso alimenta o total sem uso.
	MarcaSemUso MarcaAssinatura = "unused"
)

// TotaisAssinaturas é a soma mensal, anual e sem uso das assinaturas (A7).
type TotaisAssinatura struct {
	Mensal Cents
	Anual  Cents
	SemUso Cents
}

// EhParcela diz se a descrição termina em parcela k/n ou (k/n), com 1 <= k <= n
// e n >= 2 (A1). "24/7 ACADEMIA" não é parcela (não está no fim) e "PLANO 24/7"
// também não (k > n).
func EhParcela(descricao string) bool {
	s := strings.TrimSpace(descricao)
	if strings.HasSuffix(s, ")") {
		if i := strings.LastIndex(s, "("); i >= 0 {
			return parcelaValida(s[i+1 : len(s)-1])
		}
		return false
	}
	if i := strings.LastIndexAny(s, " \t"); i >= 0 {
		return parcelaValida(s[i+1:])
	}
	return parcelaValida(s)
}

// parcelaValida confere o trecho k/n.
func parcelaValida(trecho string) bool {
	k, n, achou := strings.Cut(trecho, "/")
	if !achou {
		return false
	}
	parte, errK := strconv.Atoi(strings.TrimSpace(k))
	total, errN := strconv.Atoi(strings.TrimSpace(n))
	if errK != nil || errN != nil {
		return false
	}
	return parte >= 1 && total >= 2 && parte <= total
}

// DetectarAssinaturas aplica A3 a A6 e devolve a lista em ordem fixa: valor
// decrescente e, no empate, a chave (A2). O mês de referência vem por parâmetro.
func DetectarAssinaturas(cobrancas []Cobranca, referencia time.Time) []Assinatura {
	ref := mesDe(referencia)
	primeiro := ref
	for i := 1; i < JanelaMeses; i++ {
		primeiro = primeiro.Prev()
	}

	grupos := map[string][]Cobranca{}
	for _, c := range cobrancas {
		if c.Valor <= 0 || strings.TrimSpace(c.Descricao) == "" || EhParcela(c.Descricao) {
			continue
		}
		m := mesDe(c.Data)
		if comparaCalendar(m, primeiro) < 0 || comparaCalendar(m, ref) > 0 {
			continue
		}
		chave := NormalizarDescricao(c.Descricao)
		if chave == "" {
			continue
		}
		grupos[chave] = append(grupos[chave], c)
	}

	saida := make([]Assinatura, 0, len(grupos))
	for chave, itens := range grupos {
		if a, ok := montarAssinatura(chave, itens, ref); ok {
			saida = append(saida, a)
		}
	}
	sort.Slice(saida, func(i, j int) bool {
		if saida[i].Valor != saida[j].Valor {
			return saida[i].Valor > saida[j].Valor
		}
		return saida[i].Chave < saida[j].Chave
	})
	return saida
}

// mesCobranca é o resumo de um mês de uma chave.
type mesCobranca struct {
	valor    Cents // cobrança mais recente do mês
	itens    int   // quantas cobranças o mês teve
	uniforme bool  // todas as cobranças do mês ficam a até 5% entre si
	recente  Cobranca
}

func montarAssinatura(chave string, cobrancas []Cobranca, ref Calendar) (Assinatura, bool) {
	porMes := map[Calendar]*mesCobranca{}
	minimo := map[Calendar]Cents{}
	maximo := map[Calendar]Cents{}
	for _, c := range cobrancas {
		m := mesDe(c.Data)
		e := porMes[m]
		if e == nil {
			e = &mesCobranca{uniforme: true}
			porMes[m] = e
			minimo[m], maximo[m] = c.Valor, c.Valor
		}
		if c.Valor < minimo[m] {
			minimo[m] = c.Valor
		}
		if c.Valor > maximo[m] {
			maximo[m] = c.Valor
		}
		if e.itens == 0 || !c.Data.Before(e.recente.Data) {
			e.recente = c
		}
		e.itens++
	}
	// O mês só conta se todas as cobranças dele ficam até 5% entre si; senão
	// quebra a série (é assim que mercado e aplicativo de corrida ficam fora).
	for m, e := range porMes {
		e.valor = e.recente.Valor
		e.uniforme = !variacaoAcimaDoLimite(maximo[m], minimo[m])
	}
	meses := make([]Calendar, 0, len(porMes))
	for m := range porMes {
		meses = append(meses, m)
	}
	sort.Slice(meses, func(i, j int) bool { return comparaCalendar(meses[i], meses[j]) < 0 })

	// A série anda do mês mais antigo para o mais recente. Só uma série já
	// confirmada (3 meses) atravessa uma alta acima de 5% (A4); queda acima de
	// 5%, buraco ou mês desigual recomeçam a contagem (A3).
	ultimo := meses[len(meses)-1]
	serie := 0
	var anterior Cents
	for atual := meses[0]; comparaCalendar(atual, ultimo) <= 0; atual = atual.Next() {
		e := porMes[atual]
		if e == nil || !e.uniforme {
			serie = 0
			continue
		}
		if serie > 0 && variacaoAcimaDoLimite(e.valor, anterior) &&
			(e.valor < anterior || serie < MesesParaConfirmar) {
			serie = 0
		}
		serie++
		anterior = e.valor
	}
	if serie < MesesParaConfirmar {
		return Assinatura{}, false
	}

	// Último mês cobrado antes do mês de referência (A4 e A5).
	anteriorRef := Calendar{}
	for _, m := range meses {
		if comparaCalendar(m, ref) < 0 {
			anteriorRef = m
		}
	}
	temAnterior := anteriorRef.Valido()

	doRef := porMes[ref]
	// A5: duas ou mais no mês de referência e mais do que o mês anterior.
	duplicada := false
	if doRef != nil && doRef.itens >= 2 {
		contAnterior := 0
		if temAnterior {
			contAnterior = porMes[anteriorRef].itens
		}
		duplicada = doRef.itens > contAnterior
	}

	// A4: subiu mais de 5% no mês de referência contra o último mês cobrado.
	reajuste := false
	if doRef != nil && temAnterior {
		reajuste = doRef.valor > porMes[anteriorRef].valor &&
			variacaoAcimaDoLimite(doRef.valor, porMes[anteriorRef].valor)
	}

	// A6: ativa quando a última cobrança é do mês de referência ou do anterior.
	ativa := comparaCalendar(ultimo, ref) == 0 || comparaCalendar(ultimo, ref.Prev()) == 0

	return Assinatura{
		Chave:       chave,
		Descricao:   porMes[ultimo].recente.Descricao,
		CategoriaID: porMes[ultimo].recente.CategoriaID,
		Valor:       porMes[ultimo].valor,
		Ultima:      porMes[ultimo].recente.Data,
		Meses:       serie,
		Ativa:       ativa,
		Reajuste:    reajuste,
		Duplicada:   duplicada,
	}, true
}

// TotaisAssinaturas aplica A7: ignoradas ficam fora dos três totais; inativas
// também; sem uso soma só as ativas marcadas "unused".
func TotaisAssinaturas(itens []Assinatura, marcas map[string]MarcaAssinatura) TotaisAssinatura {
	totais := TotaisAssinatura{}
	for _, a := range itens {
		marca := marcas[a.Chave]
		if !a.Ativa || marca == MarcaIgnorada {
			continue
		}
		totais.Mensal += a.Valor
		if marca == MarcaSemUso {
			totais.SemUso += a.Valor
		}
	}
	totais.Anual = totais.Mensal * 12
	return totais
}

// variacaoAcimaDoLimite diz se atual difere de base em mais de 5%. Multiplicação
// inteira com math/big: centavos vezes 10000 estouram int64 no limite do front.
func variacaoAcimaDoLimite(atual, base Cents) bool {
	if base <= 0 {
		return false
	}
	d := atual - base
	if d < 0 {
		d = -d
	}
	var esquerda, direita big.Int
	esquerda.Mul(big.NewInt(int64(d)), big.NewInt(10000))
	direita.Mul(big.NewInt(int64(base)), big.NewInt(LimiteVariacaoBp))
	return esquerda.Cmp(&direita) > 0
}

// mesDe devolve a competência (ano/mês) da data.
func mesDe(t time.Time) Calendar {
	return Calendar{Year: t.Year(), Month: t.Month()}
}
