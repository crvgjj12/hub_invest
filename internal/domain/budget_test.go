package domain_test

import (
	"fmt"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

func TestEnvelopeCasosDoPlano(t *testing.T) {
	mes := func(c string, orcado, gasto int64, rollover bool) domain.BudgetMonth {
		return domain.BudgetMonth{Competencia: c, Orcado: orcado, Gasto: gasto, Rollover: rollover}
	}
	casos := []struct {
		nome  string
		meses []domain.BudgetMonth
		want  []domain.EnvelopeResult
	}{
		{
			"sem rollover",
			[]domain.BudgetMonth{mes("2026-01", 100, 30, false), mes("2026-02", 100, 30, false)},
			[]domain.EnvelopeResult{
				{Competencia: "2026-01", SobraAnterior: 0, Disponivel: 70},
				{Competencia: "2026-02", SobraAnterior: 0, Disponivel: 70},
			},
		},
		{
			"sobra positiva",
			[]domain.BudgetMonth{mes("2026-01", 100, 30, true), mes("2026-02", 100, 30, false)},
			[]domain.EnvelopeResult{
				{Competencia: "2026-01", SobraAnterior: 0, Disponivel: 70},
				{Competencia: "2026-02", SobraAnterior: 70, Disponivel: 140},
			},
		},
		{
			"estouro nao carrega",
			[]domain.BudgetMonth{mes("2026-01", 100, 250, true), mes("2026-02", 100, 0, false)},
			[]domain.EnvelopeResult{
				{Competencia: "2026-01", SobraAnterior: 0, Disponivel: -150},
				{Competencia: "2026-02", SobraAnterior: 0, Disponivel: 100},
			},
		},
		{
			"buraco de mes zera a cadeia",
			[]domain.BudgetMonth{mes("2026-01", 100, 30, true), mes("2026-03", 100, 30, false)},
			[]domain.EnvelopeResult{
				{Competencia: "2026-01", SobraAnterior: 0, Disponivel: 70},
				{Competencia: "2026-03", SobraAnterior: 0, Disponivel: 70},
			},
		},
		{
			"ordena e atravessa o ano",
			[]domain.BudgetMonth{mes("2026-01", 100, 10, false), mes("2025-12", 100, 10, true)},
			[]domain.EnvelopeResult{
				{Competencia: "2025-12", SobraAnterior: 0, Disponivel: 90},
				{Competencia: "2026-01", SobraAnterior: 90, Disponivel: 180},
			},
		},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got, err := domain.Envelope(c.meses)
			if err != nil {
				t.Fatalf("erro: %v", err)
			}
			if len(got) != len(c.want) {
				t.Fatalf("len = %d, quer %d", len(got), len(c.want))
			}
			for i := range c.want {
				if got[i] != c.want[i] {
					t.Errorf("mes %d = %+v, quer %+v", i, got[i], c.want[i])
				}
			}
		})
	}
}

// TestEnvelopeTetoDe13Meses: com 15 meses seguidos de rollover e sobra, só os
// 13 mais recentes entram; a sobra do mês mais antigo não é carregada.
func TestEnvelopeTetoDe13Meses(t *testing.T) {
	meses := make([]domain.BudgetMonth, 0, 15)
	for i := 0; i < 15; i++ {
		ano, mes := 2025, 10+i
		ano += (mes - 1) / 12
		mes = (mes-1)%12 + 1
		meses = append(meses, domain.BudgetMonth{
			Competencia: fmt.Sprintf("%04d-%02d", ano, mes),
			Orcado:      10000,
			Gasto:       4000,
			Rollover:    true,
		})
	}
	got, err := domain.Envelope(meses)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if len(got) != 13 {
		t.Fatalf("len = %d, quer 13 (teto do envelope)", len(got))
	}
	if got[0].Competencia != "2025-12" || got[0].SobraAnterior != 0 || got[0].Disponivel != 6000 {
		t.Errorf("primeiro = %+v, quer 2025-12 com sobra 0 e disponível 6000", got[0])
	}
	if ultimo := got[12]; ultimo.Competencia != "2026-12" || ultimo.SobraAnterior != 72000 || ultimo.Disponivel != 78000 {
		t.Errorf("último = %+v, quer 2026-12 com sobra 72000 e disponível 78000", ultimo)
	}
}

func TestEnvelopeRecusaCompetenciaInvalida(t *testing.T) {
	if _, err := domain.Envelope([]domain.BudgetMonth{{Competencia: "2026-13", Orcado: 1}}); err == nil {
		t.Fatal("competência 2026-13 deveria ser recusada")
	}
}

func TestLimiarCasosDoPlano(t *testing.T) {
	casos := []struct {
		nome                 string
		orcado, sobra, gasto int64
		wantPercentual       int
		wantLimiar           int
	}{
		{"base zero sem gasto", 0, 0, 0, 0, 0},
		{"100% do orcado", 100, 0, 70, 70, 70},
		{"base zero com gasto", 0, 0, 1, 100, 100},
		{"estouro", 100, 0, 250, 250, 100},
		{"limiar 90", 100, 50, 135, 90, 90},
		{"exatamente 100", 100, 0, 100, 100, 100},
		{"sobrou envelope", 100, 20, 100, 83, 70},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			percentual, limiar := domain.Limiar(c.orcado, c.sobra, c.gasto)
			if percentual != c.wantPercentual || limiar != c.wantLimiar {
				t.Errorf("Limiar(%d,%d,%d) = %d,%d, quer %d,%d",
					c.orcado, c.sobra, c.gasto, percentual, limiar, c.wantPercentual, c.wantLimiar)
			}
		})
	}
}

func TestModelo503020CasosDoPlano(t *testing.T) {
	casos := []struct {
		renda                          int64
		necessidades, desejos, guardar int64
	}{
		{1001, 500, 300, 201},
		{100, 50, 30, 20},
		{9999, 4999, 2999, 2001},
		{0, 0, 0, 0},
	}
	for _, c := range casos {
		t.Run("renda", func(t *testing.T) {
			n, d, g := domain.Modelo503020(c.renda)
			if n != c.necessidades || d != c.desejos || g != c.guardar {
				t.Errorf("Modelo503020(%d) = %d,%d,%d, quer %d,%d,%d",
					c.renda, n, d, g, c.necessidades, c.desejos, c.guardar)
			}
			if n+d+g != c.renda {
				t.Errorf("soma = %d, quer %d", n+d+g, c.renda)
			}
		})
	}
}

func TestProvisaoSazonalCasosDoPlano(t *testing.T) {
	casos := []struct {
		nome       string
		amount     int64
		inicio     string
		vencimento string
		mes        string
		want       int64
	}{
		{"1200 em 12 meses", 1200, "2026-01", "2026-12", "2026-06", 100},
		{"1000 em 3: primeiro leva o resto", 1000, "2026-01", "2026-03", "2026-01", 334},
		{"1000 em 3: segundo", 1000, "2026-01", "2026-03", "2026-02", 333},
		{"1000 em 3: terceiro", 1000, "2026-01", "2026-03", "2026-03", 333},
		{"mes fora: antes", 1200, "2026-01", "2026-12", "2025-12", 0},
		{"mes fora: depois", 1200, "2026-01", "2026-12", "2027-01", 0},
		{"um mes", 1200, "2026-05", "2026-05", "2026-05", 1200},
		{"atravessa o ano", 1200, "2025-11", "2026-02", "2026-01", 300},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got, err := domain.ProvisaoSazonal(c.amount, c.inicio, c.vencimento, c.mes)
			if err != nil {
				t.Fatalf("erro: %v", err)
			}
			if got != c.want {
				t.Errorf("ProvisaoSazonal(%d,%s,%s,%s) = %d, quer %d",
					c.amount, c.inicio, c.vencimento, c.mes, got, c.want)
			}
		})
	}
}

func TestProvisaoSazonalRecusa(t *testing.T) {
	if _, err := domain.ProvisaoSazonal(1200, "2026-03", "2026-02", "2026-02"); err == nil {
		t.Fatal("início depois do vencimento deveria ser recusado")
	}
	if _, err := domain.ProvisaoSazonal(1200, "2026-01", "2026-12", "2026-13"); err == nil {
		t.Fatal("competência 2026-13 deveria ser recusada")
	}
}
