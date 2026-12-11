package domain

import (
	"bytes"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"
)

// RegraCategoria é uma regra de categorização com o padrão já normalizado.
type RegraCategoria struct {
	ID                 uuid.UUID
	PadraoNorm         string
	CategoriaID        uuid.UUID
	CriadaEm           time.Time
	CategoriaArquivada bool
}

// Correcao registra que o usuário trocou a categoria de uma transação (R5).
type Correcao struct {
	PatternNorm string
	CategoriaID uuid.UUID
}

// SugestaoRegra é um padrão que se repetiu e pode virar regra (R5).
type SugestaoRegra struct {
	Pattern     string
	CategoriaID uuid.UUID
	Correcoes   int
}

// CandidatoDuplicado é uma transação comparada na checagem de duplicada (R6).
type CandidatoDuplicado struct {
	Kind          string
	Amount        Cents
	Data          time.Time
	DescricaoNorm string
	AccountID     *uuid.UUID
	CardID        *uuid.UUID
}

// NormalizarDescricao deixa a descrição em minúsculas, sem acento e com
// espaços colapsados, para comparar padrão e descrição sempre igual (R1).
func NormalizarDescricao(s string) string {
	decomposto := norm.NFD.String(s)
	var b strings.Builder
	b.Grow(len(decomposto))
	for _, r := range decomposto {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// CasarRegra devolve a regra que casa com a descrição por "contém" (R3).
//
// Vence o padrão mais longo; empate vai para a regra mais antiga e depois para
// o menor id. Regra com categoria arquivada é ignorada.
func CasarRegra(descricaoNorm string, regras []RegraCategoria) (RegraCategoria, bool) {
	descricaoNorm = NormalizarDescricao(descricaoNorm)
	var melhor RegraCategoria
	achou := false
	for _, r := range regras {
		if r.CategoriaArquivada {
			continue
		}
		padrao := NormalizarDescricao(r.PadraoNorm)
		if padrao == "" || !strings.Contains(descricaoNorm, padrao) {
			continue
		}
		if !achou || venceRegra(r, padrao, melhor) {
			melhor = r
			achou = true
		}
	}
	return melhor, achou
}

func venceRegra(r RegraCategoria, padrao string, atual RegraCategoria) bool {
	atualPadrao := NormalizarDescricao(atual.PadraoNorm)
	if len(padrao) != len(atualPadrao) {
		return len(padrao) > len(atualPadrao)
	}
	if !r.CriadaEm.Equal(atual.CriadaEm) {
		return r.CriadaEm.Before(atual.CriadaEm)
	}
	return bytes.Compare(r.ID[:], atual.ID[:]) < 0
}

// ChaveSugestao é a chave usada em dispensadas e nos agrupamentos de sugestão:
// o par (padrão normalizado, categoria) é a identidade de uma sugestão (R5).
func ChaveSugestao(patternNorm string, categoriaID uuid.UUID) string {
	return patternNorm + "\x00" + categoriaID.String()
}

// SugestoesDeRegra agrupa correções iguais e devolve as que passaram de 3 (R5).
//
// Ignora padrão que já tem regra e sugestão dispensada; ordena por contagem
// decrescente e padrão crescente.
func SugestoesDeRegra(correcoes []Correcao, regrasExistentes, dispensadas map[string]bool) []SugestaoRegra {
	type acumulado struct {
		pattern   string
		categoria uuid.UUID
		contagem  int
	}
	porChave := map[string]*acumulado{}
	ordem := make([]string, 0, len(correcoes))
	for _, c := range correcoes {
		padrao := NormalizarDescricao(c.PatternNorm)
		if padrao == "" {
			continue
		}
		chave := ChaveSugestao(padrao, c.CategoriaID)
		a, ok := porChave[chave]
		if !ok {
			a = &acumulado{pattern: padrao, categoria: c.CategoriaID}
			porChave[chave] = a
			ordem = append(ordem, chave)
		}
		a.contagem++
	}

	out := make([]SugestaoRegra, 0, len(ordem))
	for _, chave := range ordem {
		a := porChave[chave]
		if a.contagem < 3 || regrasExistentes[a.pattern] || dispensadas[chave] {
			continue
		}
		out = append(out, SugestaoRegra{Pattern: a.pattern, CategoriaID: a.categoria, Correcoes: a.contagem})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Correcoes != out[j].Correcoes {
			return out[i].Correcoes > out[j].Correcoes
		}
		if out[i].Pattern != out[j].Pattern {
			return out[i].Pattern < out[j].Pattern
		}
		return out[i].CategoriaID.String() < out[j].CategoriaID.String()
	})
	return out
}

// PareceDuplicada diz se dois candidatos se parecem o bastante para avisar (R6).
//
// Mesmo tipo, mesmo valor exato, mesma conta ou mesmo cartão (nulos não casam),
// data a até 1 dia e descrição igual ou com Jaccard de palavras >= 0,5.
func PareceDuplicada(a, b CandidatoDuplicado) bool {
	if a.Kind != b.Kind || a.Amount != b.Amount {
		return false
	}
	if !mesmaContaOuCartao(a, b) {
		return false
	}
	if diasEntre(a.Data, b.Data) > 1 {
		return false
	}
	da := NormalizarDescricao(a.DescricaoNorm)
	db := NormalizarDescricao(b.DescricaoNorm)
	if da == db {
		return true
	}
	return jaccardPalavras(da, db) >= 0.5
}

// mesmaContaOuCartao exige que os dois lados tenham o mesmo id não nulo.
// Duas transações sem conta e sem cartão não são "da mesma conta".
func mesmaContaOuCartao(a, b CandidatoDuplicado) bool {
	if a.AccountID != nil && b.AccountID != nil && *a.AccountID == *b.AccountID {
		return true
	}
	if a.CardID != nil && b.CardID != nil && *a.CardID == *b.CardID {
		return true
	}
	return false
}

func diasEntre(a, b time.Time) int {
	da := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	db := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	dias := int(da.Sub(db) / (24 * time.Hour))
	if dias < 0 {
		dias = -dias
	}
	return dias
}

func jaccardPalavras(a, b string) float64 {
	palavrasA := palavrasRelevantes(a)
	palavrasB := palavrasRelevantes(b)
	if len(palavrasA) == 0 || len(palavrasB) == 0 {
		return 0
	}
	setA := make(map[string]bool, len(palavrasA))
	for _, p := range palavrasA {
		setA[p] = true
	}
	inter := 0
	setB := make(map[string]bool, len(palavrasB))
	for _, p := range palavrasB {
		if setB[p] {
			continue
		}
		setB[p] = true
		if setA[p] {
			inter++
		}
	}
	uniao := len(setA)
	for p := range setB {
		if !setA[p] {
			uniao++
		}
	}
	return float64(inter) / float64(uniao)
}

func palavrasRelevantes(s string) []string {
	campos := strings.Fields(s)
	out := make([]string, 0, len(campos))
	for _, p := range campos {
		if len([]rune(p)) >= 3 {
			out = append(out, p)
		}
	}
	return out
}
