package domain_test

import (
	"errors"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

// Referência da aula HX8-02: R$ 1.000,00 + R$ 100,00 por mês, 1% a.m., 12 meses.
func TestSimularJurosCompostosReferencia(t *testing.T) {
	got, err := domain.SimularJurosCompostos(100_000, 10_000, 12, 10_000_000_000)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if got.Final != 239_507 {
		t.Errorf("final %d, quer 239507", got.Final)
	}
	if got.Investido != 220_000 {
		t.Errorf("investido %d, quer 220000", got.Investido)
	}
	if got.Juros != 19_507 {
		t.Errorf("juros %d, quer 19507", got.Juros)
	}
	if got.Final != got.Investido+got.Juros {
		t.Errorf("final %d != investido %d + juros %d", got.Final, got.Investido, got.Juros)
	}
	if len(got.Anos) != 1 {
		t.Fatalf("quer 1 linha anual, veio %d", len(got.Anos))
	}
	if a := got.Anos[0]; a.Ano != 1 || a.Saldo != 239_507 || a.Investido != 220_000 || a.Juros != 19_507 {
		t.Errorf("linha anual %+v", a)
	}
}

// 13 meses fecha o ano 1 e abre o ano 2 parcial.
func TestSimularJurosCompostosTrezeMeses(t *testing.T) {
	got, err := domain.SimularJurosCompostos(100_000, 10_000, 13, 10_000_000_000)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if len(got.Anos) != 2 {
		t.Fatalf("quer 2 linhas anuais, veio %d", len(got.Anos))
	}
	if a := got.Anos[0]; a.Saldo != 239_507 || a.Investido != 220_000 {
		t.Errorf("ano 1: %+v", a)
	}
	if a := got.Anos[1]; a.Ano != 2 || a.Saldo != 251_902 || a.Investido != 230_000 || a.Juros != 21_902 {
		t.Errorf("ano 2: %+v", a)
	}
	if got.Final != 251_902 {
		t.Errorf("final %d, quer 251902", got.Final)
	}
}

// Taxa zero: o saldo cresce só pelo aporte, sem juros.
func TestSimularJurosCompostosTaxaZero(t *testing.T) {
	got, err := domain.SimularJurosCompostos(100_000, 10_000, 12, 0)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if got.Final != 220_000 || got.Juros != 0 {
		t.Errorf("final %d juros %d, quer 220000/0", got.Final, got.Juros)
	}
}

func TestSimularJurosCompostosEntradasInvalidas(t *testing.T) {
	if _, err := domain.SimularJurosCompostos(100, 0, 0, 0); !errors.Is(err, domain.ErrPrazoInvalido) {
		t.Errorf("meses 0: err %v", err)
	}
	if _, err := domain.SimularJurosCompostos(100, 0, 1201, 0); !errors.Is(err, domain.ErrPrazoInvalido) {
		t.Errorf("meses 1201: err %v", err)
	}
	if _, err := domain.SimularJurosCompostos(-1, 0, 12, 0); !errors.Is(err, domain.ErrInvalidAmount) {
		t.Errorf("inicial negativo: err %v", err)
	}
	if _, err := domain.SimularJurosCompostos(100, 0, 12, -1); !errors.Is(err, domain.ErrTaxaInvalida) {
		t.Errorf("taxa negativa: err %v", err)
	}
}

// Valor acima do inteiro seguro do JSON falha alto, nunca corta em silêncio.
func TestSimularJurosCompostosEstouro(t *testing.T) {
	if _, err := domain.SimularJurosCompostos(domain.MaxSafeCents, 0, 2, 1_000_000_000_000); !errors.Is(err, domain.ErrOverflow) {
		t.Errorf("estouro: err %v", err)
	}
}

// Referência da aula HX8-02: gasto R$ 3.000,00, alvo 4% = R$ 900.000,00;
// R$ 50.000,00 + R$ 2.000,00 a 0,5% real chega em 213 meses.
func TestSimularFIREReferencia(t *testing.T) {
	got, err := domain.SimularFIRE(300_000, 5_000_000, 200_000, 5_000_000_000, 400)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if got.Alvo != 90_000_000 {
		t.Errorf("alvo %d, quer 90000000", got.Alvo)
	}
	if !got.Atingiu || got.Meses != 213 {
		t.Errorf("atingiu %v meses %d, quer true/213", got.Atingiu, got.Meses)
	}
}

func TestSimularFIREJaLigado(t *testing.T) {
	got, err := domain.SimularFIRE(300_000, 90_000_000, 0, 0, 400)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if !got.Atingiu || got.Meses != 0 {
		t.Errorf("já no alvo: atingiu %v meses %d", got.Atingiu, got.Meses)
	}
}

// Sem rendimento e sem aporte o saldo não cresce: responde na hora.
func TestSimularFIRENaoAtinge(t *testing.T) {
	got, err := domain.SimularFIRE(300_000, 5_000_000, 0, 0, 400)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if got.Atingiu {
		t.Error("não devia atingir sem crescimento")
	}
}

func TestSimularFIREEntradasInvalidas(t *testing.T) {
	if _, err := domain.SimularFIRE(300_000, 0, 0, 0, 99); !errors.Is(err, domain.ErrRetiradaInvalida) {
		t.Errorf("retirada 99: err %v", err)
	}
	if _, err := domain.SimularFIRE(300_000, 0, 0, 0, 1001); !errors.Is(err, domain.ErrRetiradaInvalida) {
		t.Errorf("retirada 1001: err %v", err)
	}
	if _, err := domain.SimularFIRE(-1, 0, 0, 0, 400); !errors.Is(err, domain.ErrInvalidAmount) {
		t.Errorf("gasto negativo: err %v", err)
	}
}
