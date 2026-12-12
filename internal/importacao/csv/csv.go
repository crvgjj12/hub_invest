// Package csv le um extrato CSV de banco usando o mapeamento salvo no perfil do
// usuario (delimitador, codificacao, formato de data e nomes das colunas).
//
// Valores viram centavos inteiros direto da string, sem float64: num CSV de
// banco brasileiro "5.500" e R$ 5.500,00, ao contrario do OFX, onde o separador
// decimal e sempre o ponto. Por isso o parse usa o separador do PERFIL, nunca a
// regra do formato OFX.
//
// O arquivo original nao e guardado: este pacote devolve linhas em memoria.
package csv

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

// maxBytes limita o extrato lido (protecao contra arquivo gigante).
const maxBytes = 10 << 20

// Erros sentinela para o chamador distinguir a causa.
var (
	ErrPerfil      = errors.New("csv: perfil de importacao incompleto ou invalido")
	ErrColuna      = errors.New("csv: coluna do perfil nao existe no cabecalho")
	ErrValor       = errors.New("csv: valor invalido")
	ErrData        = errors.New("csv: data invalida")
	ErrTipo        = errors.New("csv: tipo de lancamento desconhecido")
	ErrSemLinhas   = errors.New("csv: nenhum lancamento no arquivo")
	ErrTamanho     = errors.New("csv: arquivo grande demais")
	ErrValorZerado = errors.New("csv: lancamento com valor zero")
	ErrCampos      = errors.New("csv: linha com mais campos que o cabecalho")
)

// Perfil e o mapeamento de colunas salvo em app.import_profiles.
type Perfil struct {
	Delimiter  string // ";" "," ou tab
	Encoding   string // "utf-8" ou "iso-8859-1"
	DateFormat string // "DD/MM/YYYY", "YYYY-MM-DD" ou vazio (detecta)
	DecimalSep string // "." ou ","

	DateNome   string
	DescNome   string
	AmountNome string
	DebitNome  string
	CreditNome string
	KindNome   string
	FitidNome  string
	SkipRows   int
}

// LinhaCSV e um lancamento ja normalizado.
type LinhaCSV struct {
	Data      time.Time
	Valor     domain.Cents // sempre >= 0; o sinal esta em Kind
	Kind      domain.Kind  // income | expense
	Descricao string
	Fitid     string
}

// Parse le o extrato inteiro. Falha na primeira linha invalida, citando a
// posicao no arquivo (1 = primeira linha de dados), para o usuario corrigir.
func Parse(p Perfil, r io.Reader) ([]LinhaCSV, error) {
	if err := validarPerfil(p); err != nil {
		return nil, err
	}
	// O banco aceita skip_rows 0, mas o parser sempre pula a primeira linha como
	// cabecalho: 0 e 1 significam a mesma coisa aqui e nao existe "-1" (panico).
	if p.SkipRows < 1 {
		p.SkipRows = 1
	}
	bruto, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("csv: lendo arquivo: %w", err)
	}
	if len(bruto) > maxBytes {
		return nil, ErrTamanho
	}
	texto := decodificar(bruto, p.Encoding)

	leitor := csv.NewReader(strings.NewReader(texto))
	leitor.Comma = rune(p.Delimiter[0])
	leitor.FieldsPerRecord = -1
	// Com tab o csv.Reader trata o espaco inicial como preenchimento do campo
	// seguinte: "a\t\tb" viraria "a\t b". O TrimSpace de montar ja resolve.
	leitor.TrimLeadingSpace = p.Delimiter != "\t"

	registros, err := leitor.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("csv: lendo registros: %w", err)
	}
	if len(registros) <= p.SkipRows {
		return nil, ErrSemLinhas
	}
	cabecalho := registros[p.SkipRows-1]
	indice, err := mapearColunas(cabecalho, p)
	if err != nil {
		return nil, err
	}

	linhas := make([]LinhaCSV, 0, len(registros)-p.SkipRows)
	for i, registro := range registros[p.SkipRows:] {
		if vazia(registro) {
			continue
		}
		// Coluna a mais desloca a leitura: melhor recusar do que importar o
		// campo errado. Separador sobrando no fim gera campo vazio e passa.
		if len(registro) > len(cabecalho) && !vazia(registro[len(cabecalho):]) {
			return nil, fmt.Errorf("linha %d: %w", i+1, ErrCampos)
		}
		l, err := montar(p, indice, registro)
		if err != nil {
			return nil, fmt.Errorf("linha %d: %w", i+1, err)
		}
		linhas = append(linhas, l)
	}
	if len(linhas) == 0 {
		return nil, ErrSemLinhas
	}
	return linhas, nil
}

func validarPerfil(p Perfil) error {
	if len(p.Delimiter) != 1 || !strings.ContainsRune(";,\t", rune(p.Delimiter[0])) {
		return fmt.Errorf("%w: delimitador %q", ErrPerfil, p.Delimiter)
	}
	if p.Encoding != "utf-8" && p.Encoding != "iso-8859-1" {
		return fmt.Errorf("%w: codificacao %q", ErrPerfil, p.Encoding)
	}
	if p.DecimalSep != "." && p.DecimalSep != "," {
		return fmt.Errorf("%w: separador decimal %q", ErrPerfil, p.DecimalSep)
	}
	if strings.TrimSpace(p.DateNome) == "" {
		return fmt.Errorf("%w: coluna de data ausente", ErrPerfil)
	}
	umaColuna := p.AmountNome != ""
	duasColunas := p.DebitNome != "" || p.CreditNome != ""
	if umaColuna == duasColunas {
		return fmt.Errorf("%w: use amount ou o par debito/credito, nao os dois", ErrPerfil)
	}
	if duasColunas && (p.DebitNome == "" || p.CreditNome == "") {
		return fmt.Errorf("%w: debito e credito precisam vir juntos", ErrPerfil)
	}
	if p.SkipRows < 0 {
		return fmt.Errorf("%w: skip_rows negativo", ErrPerfil)
	}
	return nil
}

// indices guarda a posicao de cada coluna usada pelo perfil.
type indices struct {
	data, desc, amount, debit, credit, kind, fitid int
}

func mapearColunas(cabecalho []string, p Perfil) (indices, error) {
	pos := make(map[string]int, len(cabecalho))
	for i, nome := range cabecalho {
		pos[normalizar(nome)] = i
	}
	idx := indices{data: -1, desc: -1, amount: -1, debit: -1, credit: -1, kind: -1, fitid: -1}
	procurar := func(nome string, destino *int) error {
		if nome == "" {
			return nil
		}
		i, ok := pos[normalizar(nome)]
		if !ok {
			return fmt.Errorf("%w: %q", ErrColuna, nome)
		}
		*destino = i
		return nil
	}
	for _, par := range []struct {
		nome    string
		destino *int
	}{
		{p.DateNome, &idx.data},
		{p.DescNome, &idx.desc},
		{p.AmountNome, &idx.amount},
		{p.DebitNome, &idx.debit},
		{p.CreditNome, &idx.credit},
		{p.KindNome, &idx.kind},
		{p.FitidNome, &idx.fitid},
	} {
		if err := procurar(par.nome, par.destino); err != nil {
			return indices{}, err
		}
	}
	return idx, nil
}

func montar(p Perfil, idx indices, registro []string) (LinhaCSV, error) {
	valorDa := func(i int) string {
		if i < 0 || i >= len(registro) {
			return ""
		}
		return strings.TrimSpace(registro[i])
	}

	data, err := parseData(valorDa(idx.data), p.DateFormat)
	if err != nil {
		return LinhaCSV{}, err
	}
	l := LinhaCSV{Data: data, Descricao: valorDa(idx.desc), Fitid: valorDa(idx.fitid)}

	if idx.amount >= 0 {
		centavos, negativo, err := parseValor(valorDa(idx.amount), p.DecimalSep)
		if err != nil {
			return LinhaCSV{}, err
		}
		if centavos == 0 {
			return LinhaCSV{}, ErrValorZerado
		}
		kind := domain.KindIncome
		if negativo {
			kind = domain.KindExpense
		}
		if idx.kind >= 0 {
			kind, err = parseTipo(valorDa(idx.kind))
			if err != nil {
				return LinhaCSV{}, err
			}
		}
		l.Valor, l.Kind = domain.Cents(abs(centavos)), kind
		return l, nil
	}

	debito := valorDa(idx.debit)
	credito := valorDa(idx.credit)
	switch {
	case debito != "" && credito != "":
		return LinhaCSV{}, fmt.Errorf("%w: debito e credito na mesma linha", ErrValor)
	case debito != "":
		centavos, _, err := parseValor(debito, p.DecimalSep)
		if err != nil {
			return LinhaCSV{}, err
		}
		if centavos == 0 {
			return LinhaCSV{}, ErrValorZerado
		}
		l.Valor, l.Kind = domain.Cents(abs(centavos)), domain.KindExpense
	case credito != "":
		centavos, _, err := parseValor(credito, p.DecimalSep)
		if err != nil {
			return LinhaCSV{}, err
		}
		if centavos == 0 {
			return LinhaCSV{}, ErrValorZerado
		}
		l.Valor, l.Kind = domain.Cents(abs(centavos)), domain.KindIncome
	default:
		return LinhaCSV{}, ErrValorZerado
	}
	return l, nil
}

func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// parseValor converte "1.234,56" (separador do perfil) em centavos, sem float64.
// Devolve tambem se o valor veio negativo.
func parseValor(texto, decimalSep string) (int64, bool, error) {
	s := strings.TrimSpace(texto)
	if s == "" {
		return 0, false, fmt.Errorf("%w: valor vazio", ErrValor)
	}
	negativo := false
	switch s[0] {
	case '-':
		negativo, s = true, s[1:]
	case '+':
		s = s[1:]
	}
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return 0, false, fmt.Errorf("%w: %q", ErrValor, texto)
	}

	// Separa parte inteira e decimal pelo separador do PERFIL.
	inteira, fracao := s, ""
	if i := strings.LastIndex(s, decimalSep); i >= 0 {
		inteira, fracao = s[:i], s[i+len(decimalSep):]
		if len(fracao) > 2 {
			return 0, false, fmt.Errorf("%w: %q tem mais de 2 decimais", ErrValor, texto)
		}
	}

	grupo := ","
	if decimalSep == "," {
		grupo = "."
	}
	if strings.Contains(fracao, decimalSep) {
		return 0, false, fmt.Errorf("%w: %q", ErrValor, texto)
	}
	digitos, err := semGrupos(inteira, grupo, texto)
	if err != nil {
		return 0, false, err
	}
	centavos, err := semGrupos(fracao, grupo, texto)
	if err != nil {
		return 0, false, err
	}
	// Mesmo teto do ofx.ParseValor: 15 digitos inteiros cabem em int64 com os
	// centavos, sem estourar para negativo (R8: nada de valor corrompido).
	if len(digitos) > 15 {
		return 0, false, fmt.Errorf("%w: %q (grande demais)", ErrValor, texto)
	}
	for len(centavos) < 2 {
		centavos += "0"
	}

	var valor int64
	for _, c := range digitos + centavos {
		valor = valor*10 + int64(c-'0')
	}
	if negativo && valor > 0 {
		return -valor, true, nil
	}
	return valor, negativo, nil
}

// semGrupos exige que os separadores de milhar formem grupos de 3 digitos: e o
// que recusa "1.2.3" em vez de transformar em 123.
func semGrupos(parte, grupo, original string) (string, error) {
	if parte == "" {
		return "0", nil
	}
	pedacos := strings.Split(parte, grupo)
	if len(pedacos) > 1 {
		if n := len(pedacos[0]); n < 1 || n > 3 {
			return "", fmt.Errorf("%w: %q", ErrValor, original)
		}
		for _, p := range pedacos[1:] {
			if len(p) != 3 || !soDigitos(p) {
				return "", fmt.Errorf("%w: %q", ErrValor, original)
			}
		}
	}
	var b strings.Builder
	for _, p := range pedacos {
		if !soDigitos(p) {
			return "", fmt.Errorf("%w: %q", ErrValor, original)
		}
		b.WriteString(p)
	}
	return b.String(), nil
}

func soDigitos(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func parseData(texto, formato string) (time.Time, error) {
	s := strings.TrimSpace(texto)
	if s == "" {
		return time.Time{}, fmt.Errorf("%w: vazia", ErrData)
	}
	tentativas := []string{"02/01/2006", "2006-01-02"}
	switch strings.ToUpper(formato) {
	case "DD/MM/YYYY":
		tentativas = []string{"02/01/2006"}
	case "YYYY-MM-DD":
		tentativas = []string{"2006-01-02"}
	}
	for _, layout := range tentativas {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("%w: %q", ErrData, texto)
}

func parseTipo(texto string) (domain.Kind, error) {
	switch normalizar(texto) {
	case "d", "debito", "debit", "despesa", "expense", "saida":
		return domain.KindExpense, nil
	case "c", "credito", "credit", "receita", "income", "entrada":
		return domain.KindIncome, nil
	}
	return "", fmt.Errorf("%w: %q", ErrTipo, texto)
}

func normalizar(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func vazia(registro []string) bool {
	for _, campo := range registro {
		if strings.TrimSpace(campo) != "" {
			return false
		}
	}
	return true
}

// decodificar converte ISO-8859-1 para UTF-8 sem dependencia externa: cada byte
// vira o rune de mesmo codigo. UTF-8 passa direto (so o BOM sai).
func decodificar(bruto []byte, encoding string) string {
	if encoding != "iso-8859-1" {
		return strings.TrimPrefix(string(bruto), "\ufeff")
	}
	runes := make([]rune, len(bruto))
	for i, b := range bruto {
		runes[i] = rune(b)
	}
	return strings.TrimPrefix(string(runes), "\ufeff")
}
