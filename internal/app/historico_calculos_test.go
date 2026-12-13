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
		nil,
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
	if len(resumo.Insights) != 1 || resumo.Insights[0].Code != "despesa_acima_do_padrao" {
		t.Errorf("insights = %+v, quer só despesa_acima_do_padrao", resumo.Insights)
	}
}

// TestMontarResumoMesVazio: mês sem movimento não quebra e não inventa frase.
func TestMontarResumoMesVazio(t *testing.T) {
	resumo := montarResumo("2026-03", MesHistorico{Competencia: "2026-03"}, nil, nil, nil, nil)
	if resumo.Receitas != 0 || resumo.Despesas != 0 || resumo.Sobra != 0 {
		t.Errorf("resumo vazio = %+v", resumo)
	}
	if len(resumo.Insights) != 0 {
		t.Errorf("insights = %+v, quer nenhum", resumo.Insights)
	}
}

func temInsight(insights []Insight, code string) bool {
	for _, i := range insights {
		if i.Code == code {
			return true
		}
	}
	return false
}

// TestMontarInsightsRecorrencia: tabela da seção 4 da aula HX12-07b. Cada mês
// anterior precisa estar presente e parecido com o atual: a média sozinha
// transformava um gasto único de R$ 300,00 num mês em "recorrente" de R$ 100,00.
func TestMontarInsightsRecorrencia(t *testing.T) {
	cat := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	nome := "Luz"
	tres := []MesHistorico{{Despesas: 100}, {Despesas: 100}, {Despesas: 100}}
	casos := []struct {
		rotulo     string
		anteriores []int64
		atual      int64
		quer       bool
	}{
		{"mesmo valor todo mês", []int64{10000, 10000, 10000}, 11000, true},
		{"concentrado num mês só", []int64{30000, 0, 0}, 10000, false},
		{"média igual, meses diferentes", []int64{5000, 10000, 15000}, 10000, false},
		{"só dois meses anteriores", []int64{10000, 10000}, 10000, false},
	}
	for _, c := range casos {
		insights := montarInsights(
			MesHistorico{Competencia: "2026-03", Despesas: c.atual},
			tres,
			[]TotalCategoria{{ID: cat, Nome: &nome, Valor: c.atual}},
			map[uuid.UUID][]int64{cat: c.anteriores},
		)
		if got := temInsight(insights, "recorrencia_provavel"); got != c.quer {
			t.Errorf("%s: recorrencia = %v, quer %v (%+v)", c.rotulo, got, c.quer, insights)
		}
	}
}

// TestMontarInsightsDespesaAcimaDoPadrao: média 11000 e 2 desvios perto de
// 1633; 12600 fica dentro, 12700 passa. Sem raiz e sem float.
func TestMontarInsightsDespesaAcimaDoPadrao(t *testing.T) {
	tres := []MesHistorico{{Despesas: 10000}, {Despesas: 11000}, {Despesas: 12000}}
	for _, c := range []struct {
		atual int64
		quer  bool
	}{{12600, false}, {12700, true}} {
		insights := montarInsights(MesHistorico{Despesas: c.atual}, tres, nil, nil)
		if got := temInsight(insights, "despesa_acima_do_padrao"); got != c.quer {
			t.Errorf("atual %d: acima do padrão = %v, quer %v", c.atual, got, c.quer)
		}
	}
}

// TestMontarInsightsVariacaoECategoriaSemNome cobre a regra 1 e o rótulo.
func TestMontarInsightsVariacaoECategoriaSemNome(t *testing.T) {
	cat := uuid.MustParse("44444444-4444-4444-4444-444444444444")
	tres := []MesHistorico{{Despesas: 10000}, {Despesas: 10000}, {Despesas: 10000}}
	insights := montarInsights(
		MesHistorico{Despesas: 13000},
		tres,
		[]TotalCategoria{{ID: cat, Valor: 13000}},
		map[uuid.UUID][]int64{cat: {10000, 10000, 10000}},
	)
	var achou bool
	for _, i := range insights {
		if i.Code == "categoria_variacao" {
			achou = true
			if i.Texto != "Sem categoria subiu 30% vs média dos últimos 3 meses" {
				t.Errorf("texto = %q", i.Texto)
			}
		}
	}
	if !achou {
		t.Errorf("sem categoria_variacao: %+v", insights)
	}
}
