package csv

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

// Perfil de banco brasileiro: ';', DD/MM/YYYY, separador decimal ',' e coluna
// de tipo (D/C). Valores com milhar "1.234,56" e "5.500".
const csvBR = `Data;Descricao;Valor;Tipo
05/01/2026;Mercado;1.234,56;D
06/01/2026;Salario;5.500;C
`

// Perfil de banco americano: ',', YYYY-MM-DD, separador decimal '.', valor
// negativo sem coluna de tipo.
const csvUS = `Date,Description,Amount
2026-01-05,Coffee,-45.90
2026-01-06,Payroll,2500.00
`

func perfilBR() Perfil {
	return Perfil{
		Delimiter:  ";",
		Encoding:   "utf-8",
		DateFormat: "DD/MM/YYYY",
		DecimalSep: ",",
		DateNome:   "Data",
		DescNome:   "Descricao",
		AmountNome: "Valor",
		KindNome:   "Tipo",
		SkipRows:   1,
	}
}

func perfilUS() Perfil {
	return Perfil{
		Delimiter:  ",",
		Encoding:   "utf-8",
		DateFormat: "YYYY-MM-DD",
		DecimalSep: ".",
		DateNome:   "Date",
		DescNome:   "Description",
		AmountNome: "Amount",
		SkipRows:   1,
	}
}

func TestCSVFormatoBR(t *testing.T) {
	linhas, err := Parse(perfilBR(), strings.NewReader(csvBR))
	if err != nil {
		t.Fatalf("Parse BR: %v", err)
	}
	if len(linhas) != 2 {
		t.Fatalf("linhas = %d; esperado 2", len(linhas))
	}
	primeira := linhas[0]
	if primeira.Valor != 123456 {
		t.Errorf("1.234,56 = %d centavos; esperado 123456", primeira.Valor)
	}
	if primeira.Kind != domain.KindExpense {
		t.Errorf("Tipo D: kind = %q; esperado expense", primeira.Kind)
	}
	if !primeira.Data.Equal(time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("data = %v; esperado 2026-01-05", primeira.Data)
	}
	// "5.500" num CSV BR e R$ 5.500,00 (550000 centavos), nao R$ 5,50.
	if linhas[1].Valor != 550000 {
		t.Errorf("5.500 = %d centavos; esperado 550000", linhas[1].Valor)
	}
	if linhas[1].Kind != domain.KindIncome {
		t.Errorf("Tipo C: kind = %q; esperado income", linhas[1].Kind)
	}
}

func TestCSVFormatoUS(t *testing.T) {
	linhas, err := Parse(perfilUS(), strings.NewReader(csvUS))
	if err != nil {
		t.Fatalf("Parse US: %v", err)
	}
	if len(linhas) != 2 {
		t.Fatalf("linhas = %d; esperado 2", len(linhas))
	}
	if linhas[0].Valor != 4590 || linhas[0].Kind != domain.KindExpense {
		t.Errorf("-45.90 = (%d, %q); esperado (4590, expense)", linhas[0].Valor, linhas[0].Kind)
	}
	if linhas[1].Valor != 250000 || linhas[1].Kind != domain.KindIncome {
		t.Errorf("2500.00 = (%d, %q); esperado (250000, income)", linhas[1].Valor, linhas[1].Kind)
	}
}

func TestCSVDuasColunasDebitoCredito(t *testing.T) {
	const arquivo = `Data;Historico;Debito;Credito
05/01/2026;Mercado;1.234,56;
06/01/2026;Salario;;5.500,00
`
	p := Perfil{
		Delimiter: ";", Encoding: "utf-8", DateFormat: "DD/MM/YYYY", DecimalSep: ",",
		DateNome: "Data", DescNome: "Historico", DebitNome: "Debito", CreditNome: "Credito",
		SkipRows: 1,
	}
	linhas, err := Parse(p, strings.NewReader(arquivo))
	if err != nil {
		t.Fatalf("Parse debito/credito: %v", err)
	}
	if len(linhas) != 2 {
		t.Fatalf("linhas = %d; esperado 2", len(linhas))
	}
	if linhas[0].Valor != 123456 || linhas[0].Kind != domain.KindExpense {
		t.Errorf("debito = (%d, %q)", linhas[0].Valor, linhas[0].Kind)
	}
	if linhas[1].Valor != 550000 || linhas[1].Kind != domain.KindIncome {
		t.Errorf("credito = (%d, %q)", linhas[1].Valor, linhas[1].Kind)
	}
}

func TestCSVValorInvalidoRecusa(t *testing.T) {
	const arquivo = "Data;Descricao;Valor\n05/01/2026;Errado;1.2.3\n"
	p := perfilBR()
	p.KindNome = ""
	if _, err := Parse(p, strings.NewReader(arquivo)); !errors.Is(err, ErrValor) {
		t.Fatalf("err = %v; esperado ErrValor", err)
	}
}

func TestCSVColunaAusenteNoCabecalho(t *testing.T) {
	const arquivo = "Data;Descricao;OutraCoisa\n05/01/2026;X;10,00\n"
	p := perfilBR()
	p.KindNome = ""
	if _, err := Parse(p, strings.NewReader(arquivo)); !errors.Is(err, ErrColuna) {
		t.Fatalf("err = %v; esperado ErrColuna", err)
	}
}

func TestCSVPerfilIncompleto(t *testing.T) {
	p := perfilBR()
	p.AmountNome = ""
	if _, err := Parse(p, strings.NewReader(csvBR)); !errors.Is(err, ErrPerfil) {
		t.Fatalf("err = %v; esperado ErrPerfil", err)
	}
}

func TestCSVIso88591(t *testing.T) {
	// "Descrição" em ISO-8859-1: o 'ç' e 0xE7 e o 'ã' e 0xE3.
	cabecalho := []byte("Data;Descri\xe7\xe3o")
	arquivo := append(cabecalho, []byte(";Valor\n05/01/2026;Padaria;10,00\n")...)
	p := Perfil{
		Delimiter: ";", Encoding: "iso-8859-1", DateFormat: "DD/MM/YYYY", DecimalSep: ",",
		DateNome: "Data", DescNome: "Descrição", AmountNome: "Valor", SkipRows: 1,
	}
	linhas, err := Parse(p, strings.NewReader(string(arquivo)))
	if err != nil {
		t.Fatalf("Parse ISO-8859-1: %v", err)
	}
	if linhas[0].Descricao != "Padaria" || linhas[0].Valor != 1000 {
		t.Fatalf("linha = %+v", linhas[0])
	}
}

func TestCSVVazio(t *testing.T) {
	if _, err := Parse(perfilBR(), strings.NewReader("Data;Descricao;Valor;Tipo\n")); !errors.Is(err, ErrSemLinhas) {
		t.Fatalf("err = %v; esperado ErrSemLinhas", err)
	}
}

// TestSkipRowsZeroTrataComoUm: o banco aceita 0, mas 0 nao pode virar indice -1
// (panic) nem engolir a primeira linha de dados. Vale o mesmo que 1.
func TestSkipRowsZeroTrataComoUm(t *testing.T) {
	perfil := perfilBR()
	perfil.SkipRows = 0
	linhas, err := Parse(perfil, strings.NewReader(csvBR))
	if err != nil {
		t.Fatalf("Parse skipRows=0: %v", err)
	}
	if len(linhas) != 2 {
		t.Fatalf("linhas = %d; esperado 2", len(linhas))
	}
	if linhas[0].Descricao != "Mercado" || linhas[0].Valor != 123456 {
		t.Fatalf("linha 0 = %+v", linhas[0])
	}
}

// TestParseValorMordida trava a regra do milhar: sem separar grupos de 3
// digitos, "1.2.3" viraria 123 e "1.234,56" sairia errado.
func TestParseValorMordida(t *testing.T) {
	casos := []struct {
		texto string
		sep   string
		want  int64
	}{
		{"1.234,56", ",", 123456},
		{"5.500", ",", 550000},
		{"-45.90", ".", -4590},
		{"1,234.56", ".", 123456},
		{"0,05", ",", 5},
	}
	for _, c := range casos {
		got, _, err := parseValor(c.texto, c.sep)
		if err != nil {
			t.Fatalf("parseValor(%q): %v", c.texto, err)
		}
		if got != c.want {
			t.Errorf("parseValor(%q) = %d; esperado %d", c.texto, got, c.want)
		}
	}
	for _, invalido := range []string{"1.2.3", "12,34,56", "abc", "",
		// > 15 digitos inteiros: antes viravam negativo/1 centavo por estouro.
		"92233720368547758,08", "184467440737095516,17"} {
		if _, _, err := parseValor(invalido, ","); !errors.Is(err, ErrValor) {
			t.Errorf("parseValor(%q) devia recusar, err = %v", invalido, err)
		}
	}
	// O limite de 15 digitos ainda aceita o maior valor representavel com
	// centavos: 999.999.999.999.999,99.
	if got, _, err := parseValor("999999999999999,99", ","); err != nil || got != 99999999999999999 {
		t.Fatalf("limite = %d, err = %v", got, err)
	}
}

func perfilTab(cabecalho string) Perfil {
	return Perfil{
		Delimiter:  "\t",
		Encoding:   "utf-8",
		DateFormat: "DD/MM/YYYY",
		DecimalSep: ",",
		DateNome:   "Data",
		DescNome:   "Desc",
		AmountNome: "Valor",
		SkipRows:   1,
	}
}

// TestCSVTabCampoVazio: com tab, TrimLeadingSpace comia o campo vazio e
// deslocava as colunas (o saldo entrava como receita).
func TestCSVTabCampoVazio(t *testing.T) {
	casos := []struct {
		nome      string
		cabecalho string
		linha     string
	}{
		{"campo vazio no meio", "Data\tDesc\tDoc\tValor\tSaldo", "01/12/2026\tMercado\t\t-10,00\t5.000,00"},
		{"linha comecando com tab", "Doc\tData\tDesc\tValor", "\t01/12/2026\tMercado\t-10,00"},
		{"dois campos vazios", "Data\tDesc\tDoc\tRef\tValor\tSaldo", "01/12/2026\tMercado\t\t\t-10,00\t5.000,00"},
	}
	for _, c := range casos {
		linhas, err := Parse(perfilTab(c.cabecalho), strings.NewReader(c.cabecalho+"\n"+c.linha+"\n"))
		if err != nil {
			t.Fatalf("%s: %v", c.nome, err)
		}
		if len(linhas) != 1 {
			t.Fatalf("%s: linhas = %d", c.nome, len(linhas))
		}
		if linhas[0].Valor != 1000 || linhas[0].Kind != domain.KindExpense {
			t.Errorf("%s: valor = %d, kind = %q; esperado 1000 expense", c.nome, linhas[0].Valor, linhas[0].Kind)
		}
	}
}

func perfilSimples(delim, decimal string) Perfil {
	return Perfil{
		Delimiter:  delim,
		Encoding:   "utf-8",
		DateFormat: "DD/MM/YYYY",
		DecimalSep: decimal,
		DateNome:   "Data",
		DescNome:   "Desc",
		AmountNome: "Valor",
		SkipRows:   1,
	}
}

// TestCSVCamposSobrando: campo a mais desloca a coluna lida e sumia com o
// valor, sem erro. Separador sobrando no fim continua aceito.
func TestCSVCamposSobrando(t *testing.T) {
	casos := []struct {
		nome      string
		perfil    Perfil
		cabecalho string
		linha     string
	}{
		{"virgula", perfilSimples(",", ","), "Data,Desc,Valor", "01/12/2026,Mercado,-10,55"},
		{"ponto e virgula", perfilSimples(";", ","), "Data;Desc;Valor;Saldo", "01/12/2026;Loja;12;-10,00;5.000,00"},
	}
	for _, c := range casos {
		_, err := Parse(c.perfil, strings.NewReader(c.cabecalho+"\n"+c.linha+"\n"))
		if !errors.Is(err, ErrCampos) {
			t.Errorf("%s: err = %v; esperado ErrCampos", c.nome, err)
		}
	}

	// Separador sobrando no fim gera campo vazio, nao coluna a mais.
	linhas, err := Parse(perfilSimples(";", ","), strings.NewReader("Data;Desc;Valor\n01/12/2026;Mercado;-10,00;\n"))
	if err != nil {
		t.Fatalf("separador sobrando: %v", err)
	}
	if len(linhas) != 1 || linhas[0].Valor != 1000 || linhas[0].Kind != domain.KindExpense {
		t.Fatalf("separador sobrando = %+v", linhas)
	}
}
