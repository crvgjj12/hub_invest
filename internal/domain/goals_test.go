package domain_test

import (
	"errors"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

func TestGoalMensalNecessario(t *testing.T) {
	casos := []struct {
		nome   string
		target domain.Cents
		atual  domain.Cents
		meses  int
		want   domain.Cents
	}{
		{"arredonda para cima", 10000, 0, 3, 3334},
		{"divisao exata", 9000, 0, 3, 3000},
		{"falta um centavo", 1, 0, 1, 1},
		{"alvo batido", 5000, 5000, 3, 0},
		{"acima do alvo", 5000, 6000, 3, 0},
		{"sem meses", 5000, 1000, 0, 4000},
		{"meses negativos", 5000, 1000, -2, 4000},
	}
	for _, c := range casos {
		if got := domain.MensalNecessario(c.target, c.atual, c.meses); got != c.want {
			t.Errorf("%s: MensalNecessario(%d,%d,%d) = %d, quer %d", c.nome, c.target, c.atual, c.meses, got, c.want)
		}
	}
}

func TestGoalMesesRestantes(t *testing.T) {
	hoje := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	casos := []struct {
		nome     string
		deadline time.Time
		want     int
	}{
		{"mesmo mes dia depois", time.Date(2026, 3, 20, 0, 0, 0, 0, time.UTC), 1},
		{"mesmo mes dia antes", time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), -1},
		{"tres meses exatos", time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC), 3},
		{"tres meses e um dia", time.Date(2026, 6, 11, 0, 0, 0, 0, time.UTC), 4},
		{"vira o ano", time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC), 10},
		{"prazo passado", time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), -1},
	}
	for _, c := range casos {
		if got := domain.MesesRestantes(hoje, c.deadline); got != c.want {
			t.Errorf("%s: MesesRestantes = %d, quer %d", c.nome, got, c.want)
		}
	}
}

func TestReservaAlvo(t *testing.T) {
	t.Run("media e alvo", func(t *testing.T) {
		media, alvo, err := domain.ReservaAlvo([]domain.Cents{100, 100, 100, 100, 100, 100}, 6)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if media != 100 || alvo != 600 {
			t.Fatalf("media=%d alvo=%d, quer 100 e 600", media, alvo)
		}
	})

	t.Run("teto inteiro da media", func(t *testing.T) {
		media, alvo, err := domain.ReservaAlvo([]domain.Cents{100, 100, 100, 100, 100, 101}, 1)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if media != 101 || alvo != 101 {
			t.Fatalf("media=%d alvo=%d, quer 101 e 101", media, alvo)
		}
	})

	t.Run("sem despesas em 6 meses", func(t *testing.T) {
		media, alvo, err := domain.ReservaAlvo(nil, 6)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if media != 0 || alvo != 0 {
			t.Fatalf("media=%d alvo=%d, quer 0 e 0", media, alvo)
		}
	})

	t.Run("meses fora do intervalo", func(t *testing.T) {
		if _, _, err := domain.ReservaAlvo([]domain.Cents{100}, 0); !errors.Is(err, domain.ErrInvalidAmount) {
			t.Fatalf("esperava ErrInvalidAmount para 0 meses, veio %v", err)
		}
		if _, _, err := domain.ReservaAlvo([]domain.Cents{100}, 37); !errors.Is(err, domain.ErrInvalidAmount) {
			t.Fatalf("esperava ErrInvalidAmount para 37 meses, veio %v", err)
		}
	})

	t.Run("estouro na soma", func(t *testing.T) {
		quaseMaximo := domain.Cents(math.MaxInt64 - 10)
		if _, _, err := domain.ReservaAlvo([]domain.Cents{quaseMaximo, quaseMaximo}, 1); !errors.Is(err, domain.ErrOverflow) {
			t.Fatalf("esperava ErrOverflow, veio %v", err)
		}
	})

	t.Run("alvo acima do limite do JS", func(t *testing.T) {
		// Seis meses cabem em int64, mas o alvo de 6 meses passa de 2^53-1.
		media := domain.Cents(9223372036854775800 / 6)
		totais := []domain.Cents{media, media, media, media, media, media}
		if _, _, err := domain.ReservaAlvo(totais, 6); !errors.Is(err, domain.ErrOverflow) {
			t.Fatalf("esperava ErrOverflow para alvo > MaxSafeCents, veio %v", err)
		}
	})
}

func TestTrocoVirtual(t *testing.T) {
	casos := []struct {
		nome     string
		despesas []domain.Cents
		step     domain.Cents
		want     domain.Cents
	}{
		{"despesa multipla exata do passo", []domain.Cents{1000}, 500, 0},
		{"soma os trocos", []domain.Cents{1234, 500}, 500, 266},
		{"passo zero", []domain.Cents{1234}, 0, 0},
		{"passo mil", []domain.Cents{1234}, 1000, 766},
		{"sem despesas", nil, 100, 0},
	}
	for _, c := range casos {
		got, err := domain.TrocoVirtual(c.despesas, c.step)
		if err != nil {
			t.Errorf("%s: erro inesperado: %v", c.nome, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s: TrocoVirtual = %d, quer %d", c.nome, got, c.want)
		}
	}

	t.Run("passo invalido", func(t *testing.T) {
		if _, err := domain.TrocoVirtual([]domain.Cents{100}, 250); !errors.Is(err, domain.ErrInvalidAmount) {
			t.Fatalf("esperava ErrInvalidAmount, veio %v", err)
		}
	})
}

func TestSugerirAportes(t *testing.T) {
	t.Run("cobre reserva primeiro e rateia por peso", func(t *testing.T) {
		metas := []domain.MetaPrazo{{ID: "a", Peso: 3}, {ID: "b", Peso: 1}}
		got := domain.SugerirAportes(10000, 3000, metas)
		if len(got) != 3 {
			t.Fatalf("esperava 3 sugestoes, veio %d: %+v", len(got), got)
		}
		if got[0].Destino != "emergency_fund" || got[0].Valor != 3000 {
			t.Fatalf("reserva = %+v, quer 3000", got[0])
		}
		if got[1].Destino != "a" || got[1].Valor != 5250 {
			t.Fatalf("meta a = %+v, quer 5250", got[1])
		}
		if got[2].Destino != "b" || got[2].Valor != 1750 {
			t.Fatalf("meta b = %+v, quer 1750", got[2])
		}
	})

	t.Run("soma exata dos centavos restantes", func(t *testing.T) {
		metas := []domain.MetaPrazo{{ID: "a", Peso: 1}, {ID: "b", Peso: 1}, {ID: "c", Peso: 1}}
		got := domain.SugerirAportes(101, 0, metas)
		var soma domain.Cents
		for _, s := range got {
			soma += s.Valor
		}
		if soma != 101 {
			t.Fatalf("soma = %d, quer 101 (%+v)", soma, got)
		}
	})

	t.Run("sem sobra", func(t *testing.T) {
		got := domain.SugerirAportes(0, 500, []domain.MetaPrazo{{ID: "a", Peso: 1}})
		if len(got) != 0 {
			t.Fatalf("esperava nada, veio %+v", got)
		}
	})

	t.Run("reserva maior que a sobra", func(t *testing.T) {
		got := domain.SugerirAportes(200, 500, []domain.MetaPrazo{{ID: "a", Peso: 1}})
		if len(got) != 1 || got[0].Valor != 200 {
			t.Fatalf("esperava so a reserva com 200, veio %+v", got)
		}
	})

	t.Run("rateio no teto do JS nao estoura nem trava", func(t *testing.T) {
		metas := []domain.MetaPrazo{{ID: "a", Peso: 2000}, {ID: "b", Peso: 1}}
		got := domain.SugerirAportes(domain.MaxSafeCents, 0, metas)
		var soma domain.Cents
		for _, s := range got {
			soma += s.Valor
		}
		if soma != domain.MaxSafeCents {
			t.Fatalf("soma = %d, quer %d (%+v)", soma, domain.MaxSafeCents, got)
		}
	})
}

func TestMarcosProgresso(t *testing.T) {
	casos := []struct {
		nome        string
		current     domain.Cents
		target      domain.Cents
		wantBp      int64
		wantMarcos  []int
		wantProximo *int
	}{
		{"zerado", 0, 10000, 0, nil, intp(25)},
		{"um quarto", 2500, 10000, 2500, []int{25}, intp(50)},
		{"setenta e cinco", 7500, 10000, 7500, []int{25, 50, 75}, intp(100)},
		{"alvo batido", 10000, 10000, 10000, []int{25, 50, 75, 100}, nil},
		{"acima do alvo", 20000, 10000, 10000, []int{25, 50, 75, 100}, nil},
		{"alvo invalido", 100, 0, 0, nil, nil},
		// (2^53-2)*10000 estoura int64: so o math/big de goals.go:205 devolve 9999.
		{"teto do JS menos um centavo", domain.MaxSafeCents - 1, domain.MaxSafeCents, 9999, []int{25, 50, 75}, intp(100)},
	}
	for _, c := range casos {
		bp, marcos, proximo := domain.MarcosProgresso(c.current, c.target)
		if bp != c.wantBp {
			t.Errorf("%s: progressBp = %d, quer %d", c.nome, bp, c.wantBp)
		}
		if !slices.Equal(marcos, c.wantMarcos) {
			t.Errorf("%s: marcos = %v, quer %v", c.nome, marcos, c.wantMarcos)
		}
		if (proximo == nil) != (c.wantProximo == nil) {
			t.Errorf("%s: proximo = %v, quer %v", c.nome, proximo, c.wantProximo)
		} else if proximo != nil && *proximo != *c.wantProximo {
			t.Errorf("%s: proximo = %d, quer %d", c.nome, *proximo, *c.wantProximo)
		}
	}

	t.Run("sem estouro no limite do JS", func(t *testing.T) {
		bp, _, _ := domain.MarcosProgresso(domain.MaxSafeCents, 1)
		if bp != 10000 {
			t.Fatalf("progressBp = %d, quer 10000", bp)
		}
	})
}

func TestPurityGoalsSemFloat(t *testing.T) {
	src, err := os.ReadFile("goals.go")
	if err != nil {
		t.Fatalf("ler goals.go: %v", err)
	}
	if strings.Contains(string(src), "float64") {
		t.Fatal("goals.go usa float64: metas e reserva sao sempre em centavos inteiros")
	}
	if strings.Contains(string(src), "time.Now(") {
		t.Fatal("goals.go usa time.Now(): o dominio recebe a data")
	}
}

func intp(v int) *int { return &v }
