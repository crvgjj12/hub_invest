// Package legado lê o mapa "legacy" da planilha antiga e devolve itens validados,
// com centavos inteiros e hash estável (SEG-3). Sem banco e sem HTTP.
//
// O arquivo é dado não confiável: os erros citam a chave e a posição, nunca o
// nome nem o valor, e nada é logado.
package legado

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

// ErrFormato indica um mapa que não tem a forma esperada (vira 400).
var ErrFormato = errors.New("formato da planilha inválido")

// Ações possíveis de um item; vazio significa "importar".
const (
	AcaoIgnorar  = "ignorar"
	AcaoProblema = "problema"
)

const (
	maxItens   = 500
	maxTexto   = 500
	maxTipo    = 60
	chaveSal   = "mySalary"
	idSalario  = "salary"
	sepCampos  = "\x1f"
	versaoHash = "v1"
)

// Item é um lançamento candidato. Item com problema não tem Chave nem Hash.
type Item struct {
	Origem    string
	Acao      string
	Descricao string
	Centavos  int64
	Detalhe   string
	Chave     string // diz QUAL item é
	Hash      string // diz se ele MUDOU
}

// listas na ordem fixa de saída (salary vem antes de todas).
var listas = []struct{ chave, origem string }{
	{"myFixos", "fixos"}, {"myGeral", "geral"}, {"myInter", "inter"}, {"myMp", "mp"},
	{"myFuel", "fuel"}, {"myMarket", "market"}, {"myNaofixos", "naofixos"},
}

var reParcela = regexp.MustCompile(`^\s*(\d{1,3})\s*/\s*(\d{1,3})\s*$`)

// Ler converte o mapa legacy do mês de referencia em itens.
func Ler(referencia string, legacy map[string]interface{}) ([]Item, error) {
	if err := conferirChaves(legacy); err != nil {
		return nil, err
	}
	var itens []Item
	if v := legacy[chaveSal]; v != nil {
		it := Item{Origem: idSalario, Descricao: "Salário"}
		centavos, acao, motivo := emCentavos(v)
		it.Centavos, it.Acao, it.Detalhe = centavos, acao, motivo
		if acao != AcaoProblema {
			assinar(&it, referencia, idSalario, it.Descricao, "")
		}
		itens = append(itens, it)
	}
	for _, l := range listas {
		v := legacy[l.chave]
		if v == nil {
			continue
		}
		lista, ok := v.([]interface{})
		if !ok {
			return nil, fmt.Errorf("%w: %s não é uma lista", ErrFormato, l.chave)
		}
		if len(lista) > maxItens {
			return nil, fmt.Errorf("%w: %s passa de %d itens", ErrFormato, l.chave, maxItens)
		}
		vezes := map[string]int{}
		for _, e := range lista {
			m, _ := e.(map[string]interface{})
			if id, ok := lerID(m["id"]); ok {
				vezes[id]++
			}
		}
		for _, e := range lista {
			itens = append(itens, lerItem(referencia, l.origem, e, vezes))
		}
	}
	return itens, nil
}

func conferirChaves(legacy map[string]interface{}) error {
	var estranhas []string
	for k := range legacy {
		if k != chaveSal && !slices.ContainsFunc(listas, func(l struct{ chave, origem string }) bool { return l.chave == k }) {
			estranhas = append(estranhas, k)
		}
	}
	if len(estranhas) == 0 {
		return nil
	}
	slices.Sort(estranhas)
	return fmt.Errorf("%w: chave desconhecida %q", ErrFormato, cortar(estranhas[0], 40))
}

func lerItem(referencia, origem string, e interface{}, vezes map[string]int) Item {
	it := Item{Origem: origem}
	var problemas, avisos []string
	m, ok := e.(map[string]interface{})
	if !ok {
		it.Acao, it.Detalhe = AcaoProblema, "item não é um objeto"
		return it
	}

	nome, _ := m["name"].(string)
	nome = strings.TrimSpace(norm.NFC.String(nome))
	parcela, sufixo := "", ""
	switch p := m["installmentStr"].(type) {
	case nil:
	case string:
		if s := strings.TrimSpace(p); s != "" {
			parcela = s
			if k, n, ok := lerParcela(s); ok {
				parcela = fmt.Sprintf("%d/%d", k, n)
				sufixo = " (" + parcela + ")"
			} else {
				avisos = append(avisos, "parcela não reconhecida: confira")
			}
		}
	default:
		avisos = append(avisos, "parcela não reconhecida: confira")
	}
	switch {
	case nome == "":
		problemas = append(problemas, "nome vazio")
	case utf8.RuneCountInString(nome+sufixo) > maxTexto:
		problemas = append(problemas, "nome longo demais")
	case strings.Contains(nome, sepCampos):
		problemas = append(problemas, "nome com caractere inválido")
	default:
		it.Descricao = nome + sufixo
	}

	id, ok := lerID(m["id"])
	switch {
	case !ok:
		problemas = append(problemas, "id ausente ou inválido")
	case vezes[id] > 1:
		// nenhum dos repetidos identifica um item: todos viram problema
		problemas = append(problemas, "id repetido na lista")
	}

	centavos, acao, motivo := emCentavos(m["value"])
	it.Centavos, it.Acao = centavos, acao
	if acao == AcaoProblema {
		problemas = append(problemas, motivo)
	} else if motivo != "" {
		avisos = append(avisos, motivo)
	}
	if t, _ := m["type"].(string); strings.TrimSpace(t) != "" {
		avisos = append(avisos, "tipo na planilha: "+cortar(strings.TrimSpace(t), maxTipo))
	}

	if len(problemas) > 0 {
		it.Acao = AcaoProblema
		avisos = append(problemas, avisos...)
	} else {
		assinar(&it, referencia, id, nome, parcela)
	}
	it.Detalhe = cortar(strings.Join(avisos, "; "), maxTexto)
	return it
}

func lerParcela(s string) (k, n int, ok bool) {
	m := reParcela.FindStringSubmatch(s)
	if m == nil {
		return 0, 0, false
	}
	k, _ = strconv.Atoi(m[1])
	n, _ = strconv.Atoi(m[2])
	return k, n, k >= 1 && k <= n
}

// lerID aceita texto ou número inteiro exato.
func lerID(v interface{}) (string, bool) {
	if s, ok := v.(string); ok {
		s = strings.TrimSpace(s)
		return s, s != "" && !strings.Contains(s, sepCampos) && utf8.RuneCountInString(s) <= maxTexto
	}
	f, ok := numero(v)
	if !ok || f != math.Trunc(f) || math.Abs(f) > float64(domain.MaxSafeCents) {
		return "", false
	}
	return strconv.FormatFloat(f, 'f', 0, 64), true
}

func numero(v interface{}) (float64, bool) {
	var f float64
	switch x := v.(type) {
	case float64:
		f = x
	case json.Number:
		var err error
		if f, err = x.Float64(); err != nil {
			return 0, false
		}
	default:
		return 0, false
	}
	return f, !math.IsNaN(f) && !math.IsInf(f, 0)
}

// emCentavos converte reais em centavos pelo texto decimal do número, meio para
// cima. Nunca multiplica float por 100.
func emCentavos(v interface{}) (centavos int64, acao, motivo string) {
	f, ok := numero(v)
	if !ok {
		return 0, AcaoProblema, "valor não é um número"
	}
	if f < 0 {
		return 0, AcaoProblema, "valor negativo"
	}
	r, ok := new(big.Rat).SetString(strconv.FormatFloat(f, 'f', -1, 64))
	if !ok {
		return 0, AcaoProblema, "valor não é um número"
	}
	r.Mul(r, big.NewRat(100, 1))
	// floor(r + 1/2), com r >= 0
	num := new(big.Int).Lsh(r.Num(), 1)
	num.Add(num, r.Denom())
	q := num.Quo(num, new(big.Int).Lsh(r.Denom(), 1))
	if !q.IsInt64() || q.Int64() > int64(domain.MaxSafeCents) {
		return 0, AcaoProblema, "valor acima do máximo"
	}
	if q.Sign() == 0 {
		return 0, AcaoIgnorar, "valor zero"
	}
	return q.Int64(), "", ""
}

// assinar calcula Chave e Hash com os campos em ordem fixa (nunca a struct inteira).
func assinar(it *Item, referencia, id, nome, parcela string) {
	it.Chave = sha(versaoHash, it.Origem, referencia, id)
	it.Hash = sha(versaoHash, it.Origem, referencia, id, nome, strconv.FormatInt(it.Centavos, 10), parcela)
}

func sha(campos ...string) string {
	s := sha256.Sum256([]byte(strings.Join(campos, sepCampos)))
	return hex.EncodeToString(s[:])
}

func cortar(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}
