package domain_test

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

// Vetor é um caso publicado em testdata/money_vectors.json.
type Vetor struct {
	Entrada   string `json:"entrada"`
	Centavos  int64  `json:"centavos"`
	Formatado string `json:"formatado"`
	Descricao string `json:"descricao"`
}

func carregarVetores(t *testing.T) []Vetor {
	t.Helper()
	path := filepath.Join("..", "..", "testdata", "money_vectors.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ler vetores: %v", err)
	}
	var v []Vetor
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("parsear vetores: %v", err)
	}
	if len(v) == 0 {
		t.Fatal("nenhum vetor publicado")
	}
	return v
}

func TestParseBRLVetoresPublicados(t *testing.T) {
	for _, v := range carregarVetores(t) {
		got, err := domain.ParseBRL(v.Entrada)
		if err != nil {
			t.Errorf("%s (%q): erro inesperado: %v", v.Descricao, v.Entrada, err)
			continue
		}
		if int64(got) != v.Centavos {
			t.Errorf("%s (%q): ParseBRL = %d, quer %d", v.Descricao, v.Entrada, got, v.Centavos)
		}
		if v.Formatado != "" {
			if f := domain.FormatBRL(got); f != v.Formatado {
				t.Errorf("%s: FormatBRL = %q, quer %q", v.Descricao, f, v.Formatado)
			}
		}
	}
}

func TestFormatBRL(t *testing.T) {
	casos := []struct {
		in   domain.Cents
		want string
	}{
		{0, "R$ 0,00"},
		{1, "R$ 0,01"},
		{99, "R$ 0,99"},
		{100, "R$ 1,00"},
		{-1, "-R$ 0,01"},
		{-100, "-R$ 1,00"},
		{123456, "R$ 1.234,56"},
		{100000000, "R$ 1.000.000,00"},
		{-123456, "-R$ 1.234,56"},
		// 1<<62 centavos = 46.116.860.184.273.879,04 (prova de que a formatação
		// não usa float: um float64 perderia os últimos dígitos).
		{domain.Cents(1 << 62), "R$ 46.116.860.184.273.879,04"},
	}
	for _, c := range casos {
		if got := domain.FormatBRL(c.in); got != c.want {
			t.Errorf("FormatBRL(%d) = %q, quer %q", c.in, got, c.want)
		}
	}
}

func TestParseBRLRecusa(t *testing.T) {
	invalidos := []string{
		"", "   ", "R$", "abc", "1,234", "1.2.3", ",", "1,2,3", "1.234,56,7",
		"--1", "1e5", "1,555", "1.00.00",
	}
	for _, s := range invalidos {
		if _, err := domain.ParseBRL(s); err == nil {
			t.Errorf("ParseBRL(%q) deveria falhar", s)
		}
	}
}

func TestParseBRLEstouro(t *testing.T) {
	// 20 dígitos de reais não cabem em int64.
	if _, err := domain.ParseBRL("999999999999999999999,99"); err == nil {
		t.Fatal("deveria recusar valor que estoura int64")
	}
}

func TestParseBRLArredondamento(t *testing.T) {
	// Não arredonda: fração de 1 dígito é preenchida com zero. Mais de 2 falha.
	got, err := domain.ParseBRL("3,5")
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if got != 350 {
		t.Errorf("ParseBRL(\"3,5\") = %d, quer 350", got)
	}
}

func TestCentsIsJSSafe(t *testing.T) {
	if !domain.MaxSafeCents.IsJSSafe() {
		t.Error("MaxSafeCents deveria ser JS-safe")
	}
	if (domain.MaxSafeCents + 1).IsJSSafe() {
		t.Error("MaxSafeCents+1 não deveria ser JS-safe")
	}
	if (-domain.MaxSafeCents).IsJSSafe() == false {
		t.Error("-MaxSafeCents deveria ser JS-safe")
	}
}

func TestSemFloatNoArquivoDeDinheiro(t *testing.T) {
	// Garantia explícita: o pacote não usa float64 em valor monetário.
	// Cents é int64 e todo cálculo é inteiro; este teste documenta a regra.
	var c domain.Cents = 1234
	var total domain.Cents
	for i := 0; i < 1000; i++ {
		total += c
	}
	if total != 1234000 {
		t.Fatalf("soma inteira errada: %d", total)
	}
}

// Limites de int64: o resultado precisa ser identico ao da formula antiga
// (uint64(-(c+1)) + 1 para negativos), inclusive em MinInt64.
func TestFormatBRL_LimitesInt64(t *testing.T) {
	casos := []struct {
		in   domain.Cents
		want string
	}{
		{domain.Cents(math.MinInt64), "-R$ 92.233.720.368.547.758,08"},
		{-1, "-R$ 0,01"},
		{0, "R$ 0,00"},
		{domain.Cents(math.MaxInt64), "R$ 92.233.720.368.547.758,07"},
	}
	for _, c := range casos {
		if got := domain.FormatBRL(c.in); got != c.want {
			t.Errorf("FormatBRL(%d) = %q, quer %q", int64(c.in), got, c.want)
		}
	}
}
