package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/google/uuid"
)

func parte(valor domain.Cents) domain.Parte {
	return domain.Parte{CategoriaID: uuid.New(), Valor: valor}
}

func partesComTotal(total domain.Cents, n int) []domain.Parte {
	ps := make([]domain.Parte, 0, n)
	for i := 0; i < n-1; i++ {
		ps = append(ps, parte(1))
	}
	ps = append(ps, parte(total-domain.Cents(n-1)))
	return ps
}

func TestDivisao(t *testing.T) {
	catRepetida := uuid.New()
	casos := []struct {
		nome   string
		total  domain.Cents
		partes []domain.Parte
		quer   error
	}{
		{"duas partes dividem igual", 200, []domain.Parte{parte(100), parte(100)}, nil},
		{"uma parte", 100, []domain.Parte{parte(100)}, domain.ErrDivisaoInvalida},
		{"vinte e uma partes", 21, partesComTotal(21, 21), domain.ErrDivisaoInvalida},
		{"vinte partes no limite", 20, partesComTotal(20, 20), nil},
		{"soma um centavo menor", 100, []domain.Parte{parte(50), parte(49)}, domain.ErrDivisaoInvalida},
		{"soma um centavo maior", 100, []domain.Parte{parte(50), parte(51)}, domain.ErrDivisaoInvalida},
		{"parte zerada", 100, []domain.Parte{parte(100), parte(0)}, domain.ErrDivisaoInvalida},
		{"parte negativa", 100, []domain.Parte{parte(101), parte(-1)}, domain.ErrDivisaoInvalida},
		{"categoria repetida", 100, []domain.Parte{
			{CategoriaID: catRepetida, Valor: 50},
			{CategoriaID: catRepetida, Valor: 50},
		}, domain.ErrDivisaoInvalida},
		{"nulo total", 0, []domain.Parte{parte(0), parte(0)}, domain.ErrDivisaoInvalida},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			err := domain.ValidarDivisao(c.total, c.partes)
			if !errors.Is(err, c.quer) {
				t.Fatalf("erro = %v, quer %v", err, c.quer)
			}
		})
	}
}

func TestDivisaoEstouro(t *testing.T) {
	// Soma perto do limite de int64 não pode dar a volta.
	ps := []domain.Parte{parte(1 << 62), parte(1 << 62)}
	if err := domain.ValidarDivisao(1, ps); !errors.Is(err, domain.ErrOverflow) {
		t.Fatalf("erro = %v, quer ErrDivisaoInvalida", err)
	}
}

func TestTag(t *testing.T) {
	casos := []struct{ entrada, quer string }{
		{"  Mercado  ", "mercado"},
		{"Café  Com   Leite", "café com leite"},
		{"IPTU", "iptu"},
	}
	for _, c := range casos {
		got, err := domain.NormalizarTag(c.entrada)
		if err != nil || got != c.quer {
			t.Errorf("NormalizarTag(%q) = %q, %v; quer %q", c.entrada, got, err, c.quer)
		}
	}

	for _, ruim := range []string{"", "   ", strings.Repeat("a", 31)} {
		if _, err := domain.NormalizarTag(ruim); !errors.Is(err, domain.ErrTagInvalida) {
			t.Errorf("NormalizarTag(%q) aceitou; quer ErrTagInvalida", ruim)
		}
	}
	if _, err := domain.NormalizarTag(strings.Repeat("á", 30)); err != nil {
		t.Errorf("tag de 30 caracteres recusada: %v", err)
	}
}

func TestTags(t *testing.T) {
	got, err := domain.NormalizarTags([]string{" Mercado ", "mercado", "  Café "})
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if len(got) != 2 || got[0] != "mercado" || got[1] != "café" {
		t.Fatalf("tags = %v, quer [mercado café]", got)
	}

	onze := make([]string, 11)
	for i := range onze {
		onze[i] = strings.Repeat("t", i+1)
	}
	if _, err := domain.NormalizarTags(onze); !errors.Is(err, domain.ErrTagInvalida) {
		t.Fatalf("11 tags distintas aceitas; quer ErrTagInvalida")
	}

	if got, err := domain.NormalizarTags(nil); err != nil || len(got) != 0 {
		t.Fatalf("nil = %v, %v; quer vazio", got, err)
	}
}

func TestNecessidade(t *testing.T) {
	essencial, superfluo, outro := "essencial", "superfluo", "luxo"
	casos := []struct {
		nome string
		in   *string
		quer error
	}{
		{"nulo", nil, nil},
		{"essencial", &essencial, nil},
		{"superfluo", &superfluo, nil},
		{"valor desconhecido", &outro, domain.ErrNecessidadeInvalida},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if err := domain.ValidarNecessidade(c.in); !errors.Is(err, c.quer) {
				t.Fatalf("erro = %v, quer %v", err, c.quer)
			}
		})
	}
}

func TestLote(t *testing.T) {
	ids := func(n int) []uuid.UUID {
		out := make([]uuid.UUID, n)
		for i := range out {
			out[i] = uuid.New()
		}
		return out
	}
	idFixo := uuid.New()
	casos := []struct {
		nome string
		ids  []uuid.UUID
		quer error
	}{
		{"um id", ids(1), nil},
		{"duzentos ids", ids(200), nil},
		{"nenhum id", nil, domain.ErrLoteInvalido},
		{"duzentos e um ids", ids(201), domain.ErrLoteInvalido},
		{"id repetido", []uuid.UUID{idFixo, idFixo}, domain.ErrLoteInvalido},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if err := domain.ValidarLote(c.ids); !errors.Is(err, c.quer) {
				t.Fatalf("erro = %v, quer %v", err, c.quer)
			}
		})
	}
}

func TestAnexo(t *testing.T) {
	pdf := []byte("%PDF-1.7")
	jpeg := []byte{0xFF, 0xD8, 0xFF, 0xE0}
	png := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}
	exe := []byte("MZ\x90\x00")

	casos := []struct {
		nome      string
		cabecalho []byte
		tamanho   int64
		quer      string
		querErr   error
	}{
		{"pdf", pdf, 1024, "application/pdf", nil},
		{"jpeg", jpeg, 1024, "image/jpeg", nil},
		{"png", png, 1024, "image/png", nil},
		{"exe renomeado", exe, 1024, "", domain.ErrAnexoInvalido},
		{"cabecalho vazio", nil, 1024, "", domain.ErrAnexoInvalido},
		{"no limite de 5 MB", pdf, 5242880, "application/pdf", nil},
		{"um byte acima de 5 MB", pdf, 5242881, "", domain.ErrAnexoInvalido},
		{"arquivo vazio", pdf, 0, "", domain.ErrAnexoInvalido},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			mime, err := domain.TipoAnexo(c.cabecalho, c.tamanho)
			if !errors.Is(err, c.querErr) {
				t.Fatalf("erro = %v, quer %v", err, c.querErr)
			}
			if mime != c.quer {
				t.Fatalf("mime = %q, quer %q", mime, c.quer)
			}
		})
	}

	// .pdf com bytes de PNG continua PNG: vale a assinatura.
	if mime, err := domain.TipoAnexo(png, 10); err != nil || mime != "image/png" {
		t.Fatalf("png disfarçado de pdf = %q, %v", mime, err)
	}
}
