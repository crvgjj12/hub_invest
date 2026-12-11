package ofx

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

func abrir(t *testing.T, nome string) []LinhaOFX {
	t.Helper()
	f, err := os.Open("testdata/" + nome)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	l, err := Parse(f)
	if err != nil {
		t.Fatalf("Parse(%s): %v", nome, err)
	}
	return l
}

func dia(a, m, d int) time.Time { return time.Date(a, time.Month(m), d, 0, 0, 0, 0, time.UTC) }

func TestBanco1SGMLContaSemTagsFechadas(t *testing.T) {
	l := abrir(t, "banco1_sgml_conta.ofx")
	if len(l) != 3 {
		t.Fatalf("linhas = %d, quero 3", len(l))
	}
	esperado := []LinhaOFX{
		{FITID: "20261103001", Data: dia(2026, 11, 3), Valor: 1050, Kind: domain.KindExpense, Descricao: "Padaria Teste", Memorando: "Padaria Teste", DocNum: "0001"},
		{FITID: "20261105002", Data: dia(2026, 11, 5), Valor: 250000, Kind: domain.KindIncome, Descricao: "Salario Banco Exemplo", Memorando: "Credito de salario"},
		{FITID: "20261110003", Data: dia(2026, 11, 10), Valor: 123456, Kind: domain.KindExpense, Descricao: "Aluguel Teste"},
	}
	for i := range esperado {
		if l[i] != esperado[i] {
			t.Errorf("linha %d = %+v, quero %+v", i, l[i], esperado[i])
		}
	}
}

func TestBanco2XMLCartao(t *testing.T) {
	l := abrir(t, "banco2_xml_cartao.ofx")
	if len(l) != 2 {
		t.Fatalf("linhas = %d, quero 2", len(l))
	}
	if l[0].Valor != 8990 || l[0].Kind != domain.KindExpense || l[0].Descricao != "Mercado & Cia Teste" || l[0].Memorando != "Parcela 1/3" {
		t.Errorf("linha 0 = %+v", l[0])
	}
	if !l[0].Data.Equal(dia(2026, 12, 1)) {
		t.Errorf("data ignora hora/offset: %v", l[0].Data)
	}
	if l[1].Valor != 1500 || l[1].Kind != domain.KindIncome {
		t.Errorf("linha 1 = %+v", l[1])
	}
}

func TestBanco3CP1252ComAcentosEValores(t *testing.T) {
	l := abrir(t, "banco3_sgml_cp1252.ofx")
	if len(l) != 2 {
		t.Fatalf("linhas = %d, quero 2", len(l))
	}
	if l[0].Descricao != "Açougue São João" {
		t.Errorf("acentos CP1252 = %q", l[0].Descricao)
	}
	if l[0].Memorando != "Compra – cartão débito" {
		t.Errorf("travessao 0x96 e acentos = %q", l[0].Memorando)
	}
	if l[0].Valor != 4507 || l[0].Kind != domain.KindExpense {
		t.Errorf("linha 0 = %+v", l[0])
	}
	if l[1].Valor != 30010 || l[1].Kind != domain.KindIncome || l[1].Descricao != "Pix recebido José" {
		t.Errorf("linha 1 = %+v", l[1])
	}
}

func TestParseValorEmCentavos(t *testing.T) {
	casos := []struct {
		in  string
		val domain.Cents
		neg bool
	}{
		{"-10.50", 1050, true}, {"-123,45", 12345, true}, {"10", 1000, false},
		{"+3.5", 350, false}, {"1.234,56", 123456, false}, {"1,234.56", 123456, false},
		{"0.07", 7, false}, {"-0.99", 99, true}, {"5.500", 550, false}, {".5", 50, false},
	}
	for _, c := range casos {
		v, neg, err := ParseValor(c.in)
		if err != nil || v != c.val || neg != c.neg {
			t.Errorf("ParseValor(%q) = %d,%v,%v; quero %d,%v", c.in, v, neg, err, c.val, c.neg)
		}
	}
}

func TestParseValorInvalido(t *testing.T) {
	for _, s := range []string{"", "abc", "-", "1.2.3x", "10.505", "99999999999999999", "--5",
		"1.2.3", "1,2,3", "1.23,45", "12.3456,00"} {
		if _, _, err := ParseValor(s); !errors.Is(err, ErrValor) {
			t.Errorf("ParseValor(%q) err = %v, quero ErrValor", s, err)
		}
	}
}

func extrato(trn string) string {
	return "OFXHEADER:100\n\n<OFX><BANKMSGSRSV1><STMTTRNRS><STMTRS><BANKTRANLIST>" + trn +
		"</BANKTRANLIST></STMTRS></STMTTRNRS></BANKMSGSRSV1></OFX>"
}

func TestErrosDeLancamento(t *testing.T) {
	casos := []struct {
		nome string
		trn  string
		erro error
	}{
		{"fitid ausente", "<STMTTRN><DTPOSTED>20261101<TRNAMT>-1.00</STMTTRN>", ErrFITID},
		{"fitid vazio", "<STMTTRN><DTPOSTED>20261101<TRNAMT>-1.00<FITID> </STMTTRN>", ErrFITID},
		{"valor invalido", "<STMTTRN><DTPOSTED>20261101<TRNAMT>dez<FITID>1</STMTTRN>", ErrValor},
		{"valor ausente", "<STMTTRN><DTPOSTED>20261101<FITID>1</STMTTRN>", ErrValor},
		{"valor zero", "<STMTTRN><DTPOSTED>20261101<TRNAMT>0.00<FITID>1</STMTTRN>", ErrValorZerado},
		{"data invalida", "<STMTTRN><DTPOSTED>20261340<TRNAMT>-1.00<FITID>1</STMTTRN>", ErrData},
		{"data curta", "<STMTTRN><DTPOSTED>2026<TRNAMT>-1.00<FITID>1</STMTTRN>", ErrData},
	}
	for _, c := range casos {
		_, err := Parse(strings.NewReader(extrato(c.trn)))
		if !errors.Is(err, c.erro) {
			t.Errorf("%s: err = %v, quero %v", c.nome, err, c.erro)
		}
	}
}

func TestErrosDeArquivo(t *testing.T) {
	if _, err := Parse(strings.NewReader("<OFX><SIGNONMSGSRSV1></SIGNONMSGSRSV1></OFX>")); !errors.Is(err, ErrSemSecao) {
		t.Errorf("sem secao: %v", err)
	}
	if _, err := Parse(strings.NewReader(extrato(""))); !errors.Is(err, ErrSemLinhas) {
		t.Errorf("sem linhas: %v", err)
	}
	if _, err := Parse(strings.NewReader("lixo qualquer")); err == nil {
		t.Error("lixo deveria falhar")
	}
	if _, err := Parse(strings.NewReader(strings.Repeat("x", maxBytes+10))); !errors.Is(err, ErrTamanho) {
		t.Errorf("tamanho: %v", err)
	}
}

func TestUltimoLancamentoSemFechamentoEntraNaLista(t *testing.T) {
	l, err := Parse(strings.NewReader("<OFX><BANKMSGSRSV1><STMTTRN><DTPOSTED>20261101<TRNAMT>-2.00<FITID>9<NAME>Teste"))
	if err != nil || len(l) != 1 || l[0].Valor != 200 {
		t.Fatalf("l=%+v err=%v", l, err)
	}
}
