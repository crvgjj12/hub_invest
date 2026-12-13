package legado

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

const ref = "2026-12"

// mapa decodifica como o handler faz: números viram float64. Só dados fictícios.
func mapa(t testing.TB, s string) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func ler(t *testing.T, s string) []Item {
	t.Helper()
	itens, err := Ler(ref, mapa(t, s))
	if err != nil {
		t.Fatal(err)
	}
	return itens
}

func TestOitoOrigensNaOrdemFixa(t *testing.T) {
	itens := ler(t, `{
	 "myNaofixos":[{"id":1,"name":"h","value":8}], "myMarket":[{"id":1,"name":"g","value":7}],
	 "myFuel":[{"id":1,"name":"f","value":6}], "myMp":[{"id":1,"name":"e","value":5,"type":"x","installmentStr":""}],
	 "myInter":[{"id":1,"name":"d","value":4}], "myGeral":[{"id":1,"name":"c","value":3}],
	 "myFixos":[{"id":"a","name":"b","value":2},{"id":"z","name":"a","value":2}], "mySalary":1}`)
	var origens, descricoes []string
	chaves := map[string]bool{}
	for _, it := range itens {
		origens = append(origens, it.Origem)
		descricoes = append(descricoes, it.Descricao)
		chaves[it.Chave] = true
		if it.Acao != "" || len(it.Hash) != 64 || len(it.Chave) != 64 {
			t.Errorf("%+v", it)
		}
	}
	if got := strings.Join(origens, " "); got != "salary fixos fixos geral inter mp fuel market naofixos" {
		t.Errorf("origens %q", got)
	}
	if got := strings.Join(descricoes, " "); got != "Salário b a c d e f g h" {
		t.Errorf("descrições %q", got)
	}
	if len(chaves) != len(itens) {
		t.Errorf("chaves repetidas: %d de %d", len(chaves), len(itens))
	}
	if itens[5].Detalhe != "tipo na planilha: x" {
		t.Errorf("detalhe %q", itens[5].Detalhe)
	}
}

func TestCentavos(t *testing.T) {
	for valor, quer := range map[string]struct {
		c    int64
		acao string
	}{
		"0.30000000000000004": {30, ""}, // 0.1+0.2
		"1.005":               {101, ""},
		"19.99":               {1999, ""},
		"0.29":                {29, ""},
		"0":                   {0, AcaoIgnorar},
		"0.001":               {0, AcaoIgnorar},
		"-1":                  {0, AcaoProblema},
		"90071992547409.9":    {9007199254740990, ""},
		"90071992547410":      {0, AcaoProblema},
		"1e300":               {0, AcaoProblema},
		`"10"`:                {0, AcaoProblema},
		"null":                {0, AcaoProblema},
		"true":                {0, AcaoProblema},
	} {
		it := ler(t, `{"myGeral":[{"id":1,"name":"n","value":`+valor+`}]}`)[0]
		if it.Centavos != quer.c || it.Acao != quer.acao {
			t.Errorf("%s: %d %q", valor, it.Centavos, it.Acao)
		}
	}
}

func TestParcela(t *testing.T) {
	const aviso = "parcela não reconhecida: confira"
	for entrada, quer := range map[string]struct{ descricao, detalhe string }{
		"3/10":     {"n (3/10)", ""},
		" 3 / 10 ": {"n (3/10)", ""},
		"":         {"n", ""},
		"0/5":      {"n", aviso},
		"6/5":      {"n", aviso},
		"à vista":  {"n", aviso},
	} {
		b, _ := json.Marshal(entrada)
		itens := ler(t, `{"myInter":[{"id":1,"name":"n","value":1,"installmentStr":`+string(b)+`}]}`)
		if len(itens) != 1 || itens[0].Descricao != quer.descricao || itens[0].Detalhe != quer.detalhe || itens[0].Acao != "" {
			t.Errorf("%q: %+v", entrada, itens)
		}
	}
}

func TestProblemasNaoDerrubamOsOutros(t *testing.T) {
	longo := strings.Repeat("é", 501)
	itens := ler(t, `{"myFixos":[
	 {"id":"r","name":"a","value":1},{"id":"r","name":"b","value":1},
	 {"name":"sem id","value":1},{"id":"","name":"id vazio","value":1},{"id":1.5,"name":"id quebrado","value":1},
	 {"id":"v","name":"   ","value":1},{"id":"l","name":"`+longo+`","value":1},
	 "solto",{"id":1000000,"name":"bom","value":1}]}`)
	for i, it := range itens[:8] {
		if it.Acao != AcaoProblema || it.Hash != "" || it.Chave != "" || it.Detalhe == "" {
			t.Errorf("item %d: %+v", i, it)
		}
	}
	bom := itens[8]
	soma := sha256.Sum256([]byte("v1\x1ffixos\x1f" + ref + "\x1f1000000"))
	if bom.Acao != "" || bom.Chave != hex.EncodeToString(soma[:]) {
		t.Errorf("id numérico: %+v", bom)
	}
}

func TestHashEstavel(t *testing.T) {
	nfc := ler(t, `{"myGeral":[{"id":1,"name":"Café","value":2.5}]}`)
	nfd := ler(t, `{"myGeral":[{"value":2.5,"name":"  Café ","id":1}]}`)
	if !reflect.DeepEqual(nfc, nfd) {
		t.Errorf("NFC/NFD ou ordem das chaves mudou o item: %+v x %+v", nfc, nfd)
	}
	outro := ler(t, `{"myGeral":[{"id":1,"name":"Café","value":2.51}]}`)
	if outro[0].Chave != nfc[0].Chave || outro[0].Hash == nfc[0].Hash {
		t.Error("valor novo deve manter a chave e mudar o hash")
	}
}

func TestErrFormato(t *testing.T) {
	grande := "[" + strings.Repeat(`{},`, 500) + `{}]`
	for _, s := range []string{`{"outra":1}`, `{"myFixos":{}}`, `{"myGeral":"x"}`, `{"myMp":` + grande + `}`} {
		if _, err := Ler(ref, mapa(t, s)); !errors.Is(err, ErrFormato) {
			t.Errorf("%.40s: %v", s, err)
		}
	}
	if itens := ler(t, `{"mySalary":null,"myFixos":null}`); len(itens) != 0 {
		t.Errorf("%+v", itens)
	}
}

func FuzzLer(f *testing.F) {
	f.Add(`{"mySalary":1.005,"myInter":[{"id":1,"name":"n","value":2,"installmentStr":"1/2","type":"t"}]}`)
	f.Add(`{"myFixos":[null,[],{"id":1e300,"name":5,"value":"x"}]}`)
	f.Fuzz(func(t *testing.T, s string) {
		var m map[string]interface{}
		if json.Unmarshal([]byte(s), &m) != nil {
			return
		}
		_, _ = Ler(ref, m)
	})
}
