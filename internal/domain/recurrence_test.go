package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

func cal(y int, m time.Month) domain.Calendar { return domain.Calendar{Year: y, Month: m} }

func recorrenciaBase() domain.Recurrence {
	return domain.Recurrence{
		Kind:    domain.KindExpense,
		Valor:   10000,
		Dia:     1,
		ContaID: "conta-1",
		Inicio:  cal(2026, time.January),
	}
}

func TestRecurrenceValidate(t *testing.T) {
	casos := []struct {
		nome string
		muta func(*domain.Recurrence)
		quer error
	}{
		{"tipo desconhecido", func(r *domain.Recurrence) { r.Kind = "semanal" }, domain.ErrRecurrenceKind},
		// fixa/variável é natureza de categoria, não tipo de recorrência.
		{"fixa nao e tipo", func(r *domain.Recurrence) { r.Kind = "fixa" }, domain.ErrRecurrenceKind},
		{"valor zero", func(r *domain.Recurrence) { r.Valor = 0 }, domain.ErrRecurrenceAmount},
		{"valor negativo", func(r *domain.Recurrence) { r.Valor = -1 }, domain.ErrRecurrenceAmount},
		{"dia zero", func(r *domain.Recurrence) { r.Dia = 0 }, domain.ErrInvalidDay},
		{"dia 32", func(r *domain.Recurrence) { r.Dia = 32 }, domain.ErrInvalidDay},
		{"sem conta nem cartão", func(r *domain.Recurrence) { r.ContaID = "" }, domain.ErrRecurrenceAccount},
		{"conta e cartão", func(r *domain.Recurrence) { r.CartaoID = "cartao-9" }, domain.ErrRecurrenceAccount},
		{"fim antes do início", func(r *domain.Recurrence) {
			r.Inicio = cal(2026, time.June)
			r.Fim = cal(2026, time.May)
		}, domain.ErrRecurrenceEnd},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			r := recorrenciaBase()
			c.muta(&r)
			if err := r.Validate(); !errors.Is(err, c.quer) {
				t.Fatalf("esperava %v, veio %v", c.quer, err)
			}
		})
	}

	if err := recorrenciaBase().Validate(); err != nil {
		t.Fatalf("válida recusada: %v", err)
	}
	// Fim igual ao início é permitido.
	r := recorrenciaBase()
	r.Fim = r.Inicio
	if err := r.Validate(); err != nil {
		t.Fatalf("fim == início deveria valer: %v", err)
	}
}

func TestCompetenciasDoInicioAoHorizonte(t *testing.T) {
	r := recorrenciaBase() // início 2026-01
	hoje := cal(2026, time.January)

	got, err := r.Competencias(hoje, domain.Calendar{}, 0)
	if err != nil {
		t.Fatalf("competencias: %v", err)
	}
	if len(got) != domain.HorizonteMeses+1 {
		t.Fatalf("esperava %d competências (12 meses + a de hoje), veio %d", domain.HorizonteMeses+1, len(got))
	}
	if got[0] != cal(2026, time.January) {
		t.Fatalf("primeira competência deveria ser 2026-01, veio %v", got[0])
	}
	if got[len(got)-1] != cal(2027, time.January) {
		t.Fatalf("última deveria ser 2027-01, veio %v", got[len(got)-1])
	}
}

func TestCompetenciasRespeitaFim(t *testing.T) {
	r := recorrenciaBase()
	r.Fim = cal(2026, time.April)

	got, err := r.Competencias(cal(2026, time.January), domain.Calendar{}, 0)
	if err != nil {
		t.Fatalf("competencias: %v", err)
	}
	if len(got) != 4 {
		t.Fatalf("esperava 4 competências até abril, veio %d: %v", len(got), got)
	}
	if got[3] != cal(2026, time.April) {
		t.Fatalf("última deveria ser 2026-04, veio %v", got[3])
	}
}

func TestCompetenciasRetomaDepoisDaUltima(t *testing.T) {
	r := recorrenciaBase()
	got, err := r.Competencias(cal(2026, time.January), cal(2026, time.March), 3)
	if err != nil {
		t.Fatalf("competencias: %v", err)
	}
	if len(got) == 0 || got[0] != cal(2026, time.April) {
		t.Fatalf("retomada deveria começar em 2026-04, veio %v", got)
	}
}

// Simulação de falha do Padre: série com 59 ocorrências gera exatamente 1.
func TestTetoTotalDaSerieCom59JaGeradas(t *testing.T) {
	r := recorrenciaBase()
	got, err := r.Competencias(cal(2026, time.January), domain.Calendar{}, 59)
	if err != nil {
		t.Fatalf("competencias: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("com 59 já geradas o teto de %d deve deixar criar 1, veio %d", domain.MaxOcorrenciasPorSerie, len(got))
	}
}

func TestTetoAtingidoNaoGeraNada(t *testing.T) {
	r := recorrenciaBase()
	got, err := r.Competencias(cal(2026, time.January), domain.Calendar{}, domain.MaxOcorrenciasPorSerie)
	if err != nil {
		t.Fatalf("competencias: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("com teto atingido não deve gerar nada, veio %d", len(got))
	}
}

// O teto por chamada deixou de existir: 60 < 120, então nenhuma chamada sola
// pode passar do total.
func TestNuncaPassaDoTeto(t *testing.T) {
	r := recorrenciaBase()
	r.Inicio = cal(2000, time.January) // série antiga, muito além do horizonte
	got, err := r.Competencias(cal(2026, time.January), domain.Calendar{}, 0)
	if err != nil {
		t.Fatalf("competencias: %v", err)
	}
	if len(got) > domain.MaxOcorrenciasPorSerie {
		t.Fatalf("gerou %d, acima do teto %d", len(got), domain.MaxOcorrenciasPorSerie)
	}
	if len(got) != domain.MaxOcorrenciasPorSerie {
		t.Fatalf("série antiga deveria gerar o teto inteiro (%d), veio %d", domain.MaxOcorrenciasPorSerie, len(got))
	}
}

func TestDia31EmFevereiro(t *testing.T) {
	r := recorrenciaBase()
	r.Dia = 31

	casos := []struct {
		c    domain.Calendar
		quer int
	}{
		{cal(2026, time.February), 28}, // 2026 não é bissexto
		{cal(2028, time.February), 29}, // 2028 é bissexto
		{cal(2026, time.April), 30},
		{cal(2026, time.January), 31},
	}
	for _, c := range casos {
		got, err := r.DataDaCompetencia(c.c)
		if err != nil {
			t.Fatalf("%v: %v", c.c, err)
		}
		if got != c.quer {
			t.Errorf("dia 31 em %v deveria cair em %d, veio %d", c.c, c.quer, got)
		}
	}
}

func TestCompetenciasValidaAntes(t *testing.T) {
	r := recorrenciaBase()
	r.Valor = 0
	if _, err := r.Competencias(cal(2026, time.January), domain.Calendar{}, 0); !errors.Is(err, domain.ErrRecurrenceAmount) {
		t.Fatalf("esperava ErrRecurrenceAmount, veio %v", err)
	}
}

// Portado do dominio orfao do checkout principal (Task #43). Sao cenarios que o
// 3aa5f31 nao cobria: competencia implausivel e valor acima do limite do front.
func TestRecurrenceValidateCompetenciaEValorJSSafe(t *testing.T) {
	r := recorrenciaBase()
	r.Inicio = domain.Calendar{} // ano 0
	if err := r.Validate(); !errors.Is(err, domain.ErrRecurrenceCalendar) {
		t.Fatalf("início zero deveria dar ErrRecurrenceCalendar, veio %v", err)
	}

	r = recorrenciaBase()
	r.Inicio = cal(2026, time.Month(13))
	if err := r.Validate(); !errors.Is(err, domain.ErrRecurrenceCalendar) {
		t.Fatalf("mês 13 deveria dar ErrRecurrenceCalendar, veio %v", err)
	}

	r = recorrenciaBase()
	r.Fim = domain.Calendar{Year: 2026, Month: 0}
	if err := r.Validate(); !errors.Is(err, domain.ErrRecurrenceCalendar) {
		t.Fatalf("fim com mês 0 deveria dar ErrRecurrenceCalendar, veio %v", err)
	}

	r = recorrenciaBase()
	r.Valor = domain.MaxSafeCents + 1
	if err := r.Validate(); !errors.Is(err, domain.ErrRecurrenceAmount) {
		t.Fatalf("valor acima de 2^53-1 deveria ser recusado, veio %v", err)
	}
}
