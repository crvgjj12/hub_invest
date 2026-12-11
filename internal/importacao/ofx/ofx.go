// Package ofx le extratos OFX v1 (SGML, tags sem fechamento) e v2 (XML) de conta
// corrente (BANKMSGSRSV1) e cartao (CREDITCARDMSGSRSV1), so com a stdlib.
//
// Valores viram centavos inteiros direto da string (nunca ponto flutuante). O arquivo
// original nao e guardado: este pacote so devolve linhas em memoria.
package ofx

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

// maxBytes limita o extrato lido (protecao contra arquivo gigante).
const maxBytes = 10 << 20

// Erros sentinela para o chamador distinguir a causa.
var (
	ErrSemSecao    = errors.New("ofx: arquivo sem secao de conta ou cartao")
	ErrFITID       = errors.New("ofx: lancamento sem FITID")
	ErrValor       = errors.New("ofx: TRNAMT invalido")
	ErrData        = errors.New("ofx: DTPOSTED invalida")
	ErrTamanho     = errors.New("ofx: arquivo grande demais")
	ErrSemLinhas   = errors.New("ofx: nenhum lancamento no arquivo")
	ErrValorZerado = errors.New("ofx: lancamento com valor zero")
)

// LinhaOFX e um lancamento ja normalizado.
type LinhaOFX struct {
	FITID     string
	Data      time.Time
	Valor     domain.Cents // sempre >= 0; o sinal esta em Kind
	Kind      domain.Kind  // income | expense
	Descricao string
	Memorando string
	DocNum    string
}

// Parse le o extrato inteiro. Falha no primeiro lancamento invalido, citando a
// posicao (1 = primeiro), para o usuario saber o que corrigir.
func Parse(r io.Reader) ([]LinhaOFX, error) {
	bruto, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("ofx: lendo arquivo: %w", err)
	}
	if len(bruto) > maxBytes {
		return nil, ErrTamanho
	}
	texto := decodificar(bruto)

	var (
		linhas  []LinhaOFX
		secao   bool
		atual   map[string]string
		ordinal int
	)
	fechar := func() error {
		if atual == nil {
			return nil
		}
		ordinal++
		l, err := montar(atual)
		atual = nil
		if err != nil {
			return fmt.Errorf("lancamento %d: %w", ordinal, err)
		}
		linhas = append(linhas, l)
		return nil
	}

	for _, tk := range tokens(texto) {
		switch {
		case tk.nome == "BANKMSGSRSV1" || tk.nome == "CREDITCARDMSGSRSV1":
			if !tk.fecha {
				secao = true
			}
		case tk.nome == "STMTTRN":
			if err := fechar(); err != nil {
				return nil, err
			}
			if !tk.fecha {
				atual = map[string]string{}
			}
		case tk.fecha:
			// fechamento de lista/extrato encerra o lancamento aberto (SGML).
			if tk.nome == "BANKTRANLIST" || tk.nome == "STMTRS" || tk.nome == "CCSTMTRS" {
				if err := fechar(); err != nil {
					return nil, err
				}
			}
		case atual != nil:
			if _, ja := atual[tk.nome]; !ja {
				atual[tk.nome] = tk.valor
			}
		}
	}
	if err := fechar(); err != nil {
		return nil, err
	}
	if !secao {
		return nil, ErrSemSecao
	}
	if len(linhas) == 0 {
		return nil, ErrSemLinhas
	}
	return linhas, nil
}

func montar(c map[string]string) (LinhaOFX, error) {
	fitid := strings.TrimSpace(c["FITID"])
	if fitid == "" {
		return LinhaOFX{}, ErrFITID
	}
	data, err := parseData(c["DTPOSTED"])
	if err != nil {
		return LinhaOFX{}, err
	}
	valor, negativo, err := ParseValor(c["TRNAMT"])
	if err != nil {
		return LinhaOFX{}, err
	}
	if valor == 0 {
		return LinhaOFX{}, ErrValorZerado
	}
	kind := domain.KindIncome
	if negativo {
		kind = domain.KindExpense
	}
	desc := strings.TrimSpace(c["NAME"])
	memo := strings.TrimSpace(c["MEMO"])
	if desc == "" {
		desc = memo
	}
	doc := strings.TrimSpace(c["CHECKNUM"])
	if doc == "" {
		doc = strings.TrimSpace(c["REFNUM"])
	}
	return LinhaOFX{FITID: fitid, Data: data, Valor: valor, Kind: kind,
		Descricao: desc, Memorando: memo, DocNum: doc}, nil
}

// ParseValor converte "-123.45", "-123,45", "1.234,56" ou "10" em centavos
// (valor absoluto) e o sinal, sem ponto flutuante. Mais de 2 casas so se as extras forem zero.
// No OFX o TRNAMT usa ponto (ou virgula) como DECIMAL e nao tem separador de milhar,
// entao "5.500" e R$ 5,50 de proposito. ParseBRL (domain/money.go) e para valor
// digitado pelo usuario e continua diferente, aceitando milhar sem ponto.
func ParseValor(s string) (domain.Cents, bool, error) {
	orig := s
	s = strings.ReplaceAll(strings.TrimSpace(s), " ", "")
	if s == "" {
		return 0, false, fmt.Errorf("%w: vazio", ErrValor)
	}
	neg := false
	switch s[0] {
	case '-':
		neg, s = true, s[1:]
	case '+':
		s = s[1:]
	}
	// O ultimo separador e o decimal; o de milhar so aparece antes dele, e apenas
	// em grupos de 3 digitos. Separador repetido do mesmo tipo sem o outro ("1.2.3",
	// "1.234.567") nao tem como ser milhar valido e e recusado.
	pos := strings.LastIndexAny(s, ".,")
	inteiro, frac := s, ""
	if pos >= 0 {
		inteiro, frac = s[:pos], s[pos+1:]
		mil := byte('.')
		if s[pos] == '.' {
			mil = ','
		}
		if strings.ContainsRune(inteiro, rune(s[pos])) {
			return 0, false, fmt.Errorf("%w: %q (mais de um separador decimal)", ErrValor, orig)
		}
		if strings.ContainsRune(inteiro, rune(mil)) {
			grupos := strings.Split(inteiro, string(mil))
			if len(grupos[0]) < 1 || len(grupos[0]) > 3 {
				return 0, false, fmt.Errorf("%w: %q (grupo de milhar errado)", ErrValor, orig)
			}
			for _, g := range grupos[1:] {
				if len(g) != 3 {
					return 0, false, fmt.Errorf("%w: %q (grupo de milhar errado)", ErrValor, orig)
				}
			}
		}
		inteiro = strings.ReplaceAll(inteiro, string(mil), "")
	}
	if inteiro == "" && frac == "" {
		return 0, false, fmt.Errorf("%w: %q", ErrValor, orig)
	}
	if len(inteiro) > 15 {
		return 0, false, fmt.Errorf("%w: %q (grande demais)", ErrValor, orig)
	}
	if len(frac) > 2 {
		if strings.Trim(frac[2:], "0") != "" {
			return 0, false, fmt.Errorf("%w: %q (mais de 2 casas)", ErrValor, orig)
		}
		frac = frac[:2]
	}
	for len(frac) < 2 {
		frac += "0"
	}
	var total int64
	for _, d := range inteiro + frac {
		if d < '0' || d > '9' {
			return 0, false, fmt.Errorf("%w: %q", ErrValor, orig)
		}
		total = total*10 + int64(d-'0')
	}
	return domain.Cents(total), neg, nil
}

// parseData le YYYYMMDD[HHMMSS[.XXX]][offset]; hora e offset sao ignorados.
func parseData(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if len(s) < 8 {
		return time.Time{}, fmt.Errorf("%w: %q", ErrData, s)
	}
	t, err := time.Parse("20060102", s[:8])
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %q", ErrData, s)
	}
	return t, nil
}

type token struct {
	nome  string
	valor string
	fecha bool
}

// tokens varre "<TAG>valor" sem exigir XML bem formado (SGML omite </TAG>).
func tokens(t string) []token {
	var out []token
	for {
		i := strings.IndexByte(t, '<')
		if i < 0 {
			return out
		}
		t = t[i+1:]
		j := strings.IndexByte(t, '>')
		if j < 0 {
			return out
		}
		tag := strings.TrimSpace(t[:j])
		t = t[j+1:]
		if tag == "" || tag[0] == '?' || tag[0] == '!' {
			continue
		}
		fecha := false
		if tag[0] == '/' {
			fecha, tag = true, tag[1:]
		}
		tag = strings.ToUpper(strings.TrimSuffix(tag, "/"))
		if fecha {
			out = append(out, token{nome: tag, fecha: true})
			continue
		}
		k := strings.IndexByte(t, '<')
		valor := t
		if k >= 0 {
			valor = t[:k]
		}
		out = append(out, token{nome: tag, valor: unescape(strings.TrimSpace(valor))})
	}
}

var entidades = strings.NewReplacer("&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&apos;", "'")

func unescape(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	return entidades.Replace(s)
}

// decodificar entrega UTF-8. Se o cabecalho declara ISO-8859-1/Windows-1252
// (CHARSET:1252, ENCODING:USASCII, encoding="ISO-8859-1") ou os bytes nao sao
// UTF-8 validos, converte byte a byte (Go puro, sem alterar o go.mod).
func decodificar(b []byte) string {
	cab := strings.ToUpper(string(b[:min(len(b), 600)]))
	latin := strings.Contains(cab, "CHARSET:1252") ||
		strings.Contains(cab, "CHARSET:8859") ||
		strings.Contains(cab, "ISO-8859-1") ||
		strings.Contains(cab, "WINDOWS-1252")
	utf8Declarado := strings.Contains(cab, "ENCODING:UTF-8") ||
		strings.Contains(cab, `ENCODING="UTF-8"`) || strings.Contains(cab, "CHARSET:UTF-8")
	if !latin && (utf8Declarado || utf8.Valid(b)) {
		return strings.TrimPrefix(string(b), "\uFEFF")
	}
	var sb strings.Builder
	sb.Grow(len(b) + len(b)/8)
	for _, c := range b {
		sb.WriteRune(cp1252(c))
	}
	return sb.String()
}

// cp1252 mapeia a faixa 0x80-0x9F do Windows-1252; o resto e igual ao ISO-8859-1.
func cp1252(c byte) rune {
	if c < 0x80 || c >= 0xA0 {
		return rune(c)
	}
	faixa := [32]rune{
		0x20AC, 0x81, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
		0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0x8D, 0x017D, 0x8F,
		0x90, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
		0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0x9D, 0x017E, 0x0178,
	}
	return faixa[c-0x80]
}
