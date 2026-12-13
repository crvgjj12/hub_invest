package app

import (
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

// TestMontarResumo cobre sobra, média e comparação sem tocar no banco.
func TestMontarResumo(t *testing.T) {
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
	if len(resumo.PorCategoria) != 1 || resumo.PorCategoria[0].Valor != 13000 {
		t.Errorf("por categoria = %+v, quer só Mercado 13000", resumo.PorCategoria)
	}
	if len(resumo.Insights) != 0 {
		t.Errorf("insights = %+v, quer lista vazia", resumo.Insights)
	}
}

// TestMontarResumoMesVazio: mês sem movimento não quebra e não inventa frase.
func TestMontarResumoMesVazio(t *testing.T) {
	resumo := montarResumo("2026-03", MesHistorico{Competencia: "2026-03"}, nil, nil, nil)
	if resumo.Receitas != 0 || resumo.Despesas != 0 || resumo.Sobra != 0 {
		t.Errorf("resumo vazio = %+v", resumo)
	}
	if len(resumo.Insights) != 0 {
		t.Errorf("insights = %+v, quer nenhum", resumo.Insights)
	}
}
