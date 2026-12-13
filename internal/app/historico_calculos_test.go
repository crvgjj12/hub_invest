package app

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// TestVariacaoBp: percentual em basis points, sem inventar quando a base é zero.
func TestVariacaoBp(t *testing.T) {
	casos := []struct {
		atual, base int64
		quer        int
	}{
		{130, 100, 3000},
		{70, 100, -3000},
		{100, 100, 0},
		{100, 0, 0},
		{0, 0, 0},
		{150, 200, -2500},
	}
	for _, c := range casos {
		if got := variacaoBp(c.atual, c.base); got != c.quer {
			t.Errorf("variacaoBp(%d, %d) = %d, quer %d", c.atual, c.base, got, c.quer)
		}
	}
}

// TestMontarResumoInsights cobre as três regras locais sem tocar no banco.
func TestMontarResumoInsights(t *testing.T) {
	cat := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	nome := "Mercado"

	resumo := montarResumo("2026-03",
		MesHistorico{Competencia: "2026-03", Receitas: 500000, Despesas: 200000},
		&MesHistorico{Competencia: "2026-02", Receitas: 400000, Despesas: 100000},
		[]MesHistorico{
			{Competencia: "2025-12", Despesas: 100000},
			{Competencia: "2026-01", Despesas: 100000},
			{Competencia: "2026-02", Despesas: 140000},
		},
		[]TotalCategoria{{ID: cat, Nome: &nome, Valor: 13000}},
		map[uuid.UUID]int64{cat: 30000},
		map[uuid.UUID]int{cat: 3},
	)

	if resumo.Sobra != 300000 {
		t.Errorf("sobra = %d, quer 300000", resumo.Sobra)
	}
	if resumo.Media.Despesas != 113333 {
		t.Errorf("media = %d, quer 113333", resumo.Media.Despesas)
	}
	if resumo.Comparacao.DespesasBp != 10000 {
		t.Errorf("comparacao = %d bp, quer 10000", resumo.Comparacao.DespesasBp)
	}
	achouVariacao, achouAcima := false, false
	for _, i := range resumo.Insights {
		switch i.Code {
		case "categoria_variacao":
			achouVariacao = true
			if !strings.Contains(i.Texto, "subiu 30%") {
				t.Errorf("texto da variação = %q", i.Texto)
			}
			if i.Tipo != "negativo" {
				t.Errorf("tipo da variação = %q", i.Tipo)
			}
		case "despesa_acima_do_padrao":
			achouAcima = true
		}
	}
	if !achouVariacao {
		t.Errorf("faltou insight de variação: %+v", resumo.Insights)
	}
	if !achouAcima {
		t.Errorf("faltou insight de gasto acima do padrão: %+v", resumo.Insights)
	}
}

// TestMontarInsightsRecorrencia: valor parecido todo mês vira "recorrente".
func TestMontarInsightsRecorrencia(t *testing.T) {
	cat := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	nome := "Assinatura"
	insights := montarInsights(
		MesHistorico{Despesas: 11000},
		[]MesHistorico{{Despesas: 100}, {Despesas: 100}, {Despesas: 100}},
		[]TotalCategoria{{ID: cat, Nome: &nome, Valor: 11000}},
		map[uuid.UUID]int64{cat: 30000},
		map[uuid.UUID]int{cat: 3},
	)
	if len(insights) != 1 || insights[0].Code != "recorrencia_provavel" {
		t.Fatalf("insights = %+v, quer só recorrencia_provavel", insights)
	}
}

// TestMontarInsightsRecorrenciaExigeCadaMes: valor concentrado num mês só não
// é recorrência, mesmo com a média igual (retrabalho #1471).
func TestMontarInsightsRecorrenciaExigeCadaMes(t *testing.T) {
	cat := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	nome := "Viagem"
	insights := montarInsights(
		MesHistorico{Despesas: 10000},
		[]MesHistorico{{Despesas: 100}, {Despesas: 100}, {Despesas: 100}},
		[]TotalCategoria{{ID: cat, Nome: &nome, Valor: 10000}},
		map[uuid.UUID]int64{cat: 30000}, // 30000 em 2026-01, nada em dez/fev
		map[uuid.UUID]int{cat: 1},
	)
	for _, i := range insights {
		if i.Code == "recorrencia_provavel" {
			t.Fatalf("insight de recorrência indevido: %+v", insights)
		}
	}
}

// TestMontarResumoMesVazio: mês sem movimento não quebra e não inventa frase.
func TestMontarResumoMesVazio(t *testing.T) {
	resumo := montarResumo("2026-03", MesHistorico{Competencia: "2026-03"}, nil, nil, nil, nil, nil)
	if resumo.Receitas != 0 || resumo.Despesas != 0 || resumo.Sobra != 0 {
		t.Errorf("resumo vazio = %+v", resumo)
	}
	if len(resumo.Insights) != 0 {
		t.Errorf("insights = %+v, quer nenhum", resumo.Insights)
	}
}
