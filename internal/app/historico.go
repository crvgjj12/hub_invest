package app

import (
	"context"
	"fmt"
	"sort"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// Histórico mensal e resumo com insights locais (HX12-07).
//
// Nada sai da máquina: as frases saem de regras e estatística simples sobre os
// próprios lançamentos. Dinheiro continua inteiro (centavos) do banco ao JSON.

// TotalCategoria é o gasto de uma categoria num mês.
type TotalCategoria struct {
	ID    uuid.UUID
	Nome  *string
	Cor   *string
	Valor int64
}

// MesHistorico é uma linha da linha do tempo.
type MesHistorico struct {
	Competencia   string
	Receitas      int64
	Despesas      int64
	Saldo         int64
	TopCategorias []TotalCategoria
}

// Comparacao é a variação percentual (basis points) contra o mês anterior.
type Comparacao struct {
	ReceitasBp int
	DespesasBp int
}

// MediaMeses é a média dos três meses anteriores.
type MediaMeses struct {
	Receitas int64
	Despesas int64
}

// Insight é uma frase pronta, com código estável da regra que a gerou.
type Insight struct {
	Code  string
	Texto string
	Tipo  string
}

// ResumoMes é a resposta de GET /history/months/{competencia}/summary.
type ResumoMes struct {
	Competencia  string
	Receitas     int64
	Despesas     int64
	Sobra        int64
	Comparacao   Comparacao
	Media        MediaMeses
	PorCategoria []TotalCategoria
	Insights     []Insight
}

// HistoricoService lê o histórico mensal do usuário.
type HistoricoService struct {
	pool *pgxpool.Pool
}

// NovoHistoricoService cria o serviço.
func NovoHistoricoService(pool *pgxpool.Pool) *HistoricoService {
	return &HistoricoService{pool: pool}
}

// LinhaDoTempo devolve os meses com movimento entre `de` e `ate`, inclusive.
func (s *HistoricoService) LinhaDoTempo(ctx context.Context, userID, de, ate string, contaID, cartaoID *uuid.UUID) ([]MesHistorico, error) {
	if !competenciaValida(de) || !competenciaValida(ate) {
		return nil, fmt.Errorf("%w: competencia deve ser YYYY-MM", ErrCampoInvalido)
	}
	if de > ate {
		return nil, fmt.Errorf("%w: from deve ser anterior a to", ErrCampoInvalido)
	}
	saida := []MesHistorico{}
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		totais, err := sqldb.New(tx).HistoryMonthTotals(ctx, sqldb.HistoryMonthTotalsParams{
			De: de, Ate: ate, AccountID: uuidOpcional(contaID), CardID: uuidOpcional(cartaoID),
		})
		if err != nil {
			return err
		}
		categorias, err := sqldb.New(tx).HistoryCategoryTotals(ctx, sqldb.HistoryCategoryTotalsParams{
			De: de, Ate: ate, AccountID: uuidOpcional(contaID), CardID: uuidOpcional(cartaoID),
		})
		if err != nil {
			return err
		}
		porMes := map[string][]TotalCategoria{}
		for _, c := range categorias {
			porMes[c.Competencia] = append(porMes[c.Competencia], TotalCategoria{
				ID: c.CategoryID.Bytes, Nome: textoOpcional(c.Name), Cor: textoOpcional(c.Color), Valor: c.Total,
			})
		}
		for _, t := range totais {
			saida = append(saida, MesHistorico{
				Competencia:   t.Competencia,
				Receitas:      t.Receitas,
				Despesas:      t.Despesas,
				Saldo:         t.Receitas - t.Despesas,
				TopCategorias: topCategorias(porMes[t.Competencia], 3),
			})
		}
		return nil
	})
	return saida, err
}

// ResumoDoMes monta o resumo de uma competência com comparação e insights.
func (s *HistoricoService) ResumoDoMes(ctx context.Context, userID, competencia string) (*ResumoMes, error) {
	if !competenciaValida(competencia) {
		return nil, fmt.Errorf("%w: competencia deve ser YYYY-MM", ErrCampoInvalido)
	}
	de := competenciaDeslocada(competencia, -3)
	var (
		doMes      MesHistorico
		anterior   *MesHistorico
		tres       []MesHistorico
		porCat     []TotalCategoria
		catValores = map[uuid.UUID][]int64{}
	)
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		totais, err := sqldb.New(tx).HistoryMonthTotals(ctx, sqldb.HistoryMonthTotalsParams{De: de, Ate: competencia})
		if err != nil {
			return err
		}
		categorias, err := sqldb.New(tx).HistoryCategoryTotals(ctx, sqldb.HistoryCategoryTotalsParams{De: de, Ate: competencia})
		if err != nil {
			return err
		}
		for _, t := range totais {
			m := MesHistorico{Competencia: t.Competencia, Receitas: t.Receitas, Despesas: t.Despesas, Saldo: t.Receitas - t.Despesas}
			switch {
			case t.Competencia == competencia:
				doMes = m
			default:
				if t.Competencia == competenciaDeslocada(competencia, -1) {
					copia := m
					anterior = &copia
				}
				// A média é dos 3 meses ANTERIORES, então o mês imediatamente
				// anterior conta nela além de servir de comparação.
				tres = append(tres, m)
			}
		}
		for _, c := range categorias {
			if c.Competencia == competencia {
				porCat = append(porCat, TotalCategoria{ID: c.CategoryID.Bytes, Nome: textoOpcional(c.Name), Cor: textoOpcional(c.Color), Valor: c.Total})
				continue
			}
			// Cada valor mensal guardado: a recorrência olha mês a mês, não a média.
			catValores[c.CategoryID.Bytes] = append(catValores[c.CategoryID.Bytes], c.Total)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return montarResumo(competencia, doMes, anterior, tres, porCat, catValores), nil
}

// montarResumo é a parte pura: nada de banco, dá para testar sem Docker.
func montarResumo(competencia string, doMes MesHistorico, anterior *MesHistorico, tres []MesHistorico, porCategoria []TotalCategoria, catValores map[uuid.UUID][]int64) *ResumoMes {
	porCategoria = ordenarCategorias(porCategoria)
	media := MediaMeses{}
	for _, m := range tres {
		media.Receitas += m.Receitas
		media.Despesas += m.Despesas
	}
	if len(tres) > 0 {
		media.Receitas /= int64(len(tres))
		media.Despesas /= int64(len(tres))
	}
	comparacao := Comparacao{}
	if anterior != nil {
		comparacao = Comparacao{
			ReceitasBp: variacaoBp(doMes.Receitas, anterior.Receitas),
			DespesasBp: variacaoBp(doMes.Despesas, anterior.Despesas),
		}
	}
	resumo := &ResumoMes{
		Competencia:  competencia,
		Receitas:     doMes.Receitas,
		Despesas:     doMes.Despesas,
		Sobra:        doMes.Receitas - doMes.Despesas,
		Comparacao:   comparacao,
		Media:        media,
		PorCategoria: porCategoria,
		Insights:     []Insight{},
	}
	resumo.Insights = montarInsights(doMes, tres, porCategoria, catValores)
	return resumo
}

// montarInsights aplica as regras locais, nesta ordem: variação por categoria,
// gasto acima do padrão e recorrência provável. Tudo inteiro (centavos).
func montarInsights(doMes MesHistorico, tres []MesHistorico, porCategoria []TotalCategoria, catValores map[uuid.UUID][]int64) []Insight {
	saida := []Insight{}
	const minimoParaFalar = int64(500) // R$ 5,00: abaixo disso o percentual engana.
	meses := int64(len(tres))
	if meses == 0 {
		return saida
	}
	somaMeses := func(id uuid.UUID) int64 {
		var soma int64
		for _, v := range catValores[id] {
			soma += v
		}
		return soma
	}

	// 1) Categoria que subiu ou caiu pelo menos 30% contra a média do trimestre.
	var variacoes []Insight
	for _, c := range porCategoria {
		media := somaMeses(c.ID) / meses
		if media < minimoParaFalar || c.Valor == 0 {
			continue
		}
		bp := variacaoBp(c.Valor, media)
		if bp >= 3000 || bp <= -3000 {
			verbo, tipo := "subiu", "negativo"
			if bp < 0 {
				verbo, tipo = "caiu", "positivo"
				bp = -bp
			}
			variacoes = append(variacoes, Insight{
				Code:  "categoria_variacao",
				Texto: fmt.Sprintf("%s %s %d%% vs média dos últimos 3 meses", nomeDaCategoria(c), verbo, (bp+50)/100),
				Tipo:  tipo,
			})
		}
		if len(variacoes) == 2 {
			break
		}
	}
	saida = append(saida, variacoes...)

	// 2) Despesa total acima da média + 2 desvios do trimestre. Inteiro: com a
	// despesa acima da média, (d-média)^2 > 4*variancia equivale a d > média+2s.
	if len(tres) >= 2 {
		var soma, somaQuadrados int64
		for _, m := range tres {
			soma += m.Despesas
			somaQuadrados += m.Despesas * m.Despesas
		}
		n := int64(len(tres))
		media := soma / n
		variancia := somaQuadrados/n - media*media
		if variancia > 0 && doMes.Despesas > media {
			d := doMes.Despesas - media
			if d*d > 4*variancia {
				acima := variacaoBp(doMes.Despesas, media)
				saida = append(saida, Insight{
					Code:  "despesa_acima_do_padrao",
					Texto: fmt.Sprintf("Seus gastos ficaram %d%% acima da média dos últimos 3 meses", (acima+50)/100),
					Tipo:  "negativo",
				})
			}
		}
	}

	// 3) Categoria presente nos 3 meses anteriores com CADA valor a no máximo
	// 25% do mês atual. Contar meses (ou olhar a média) não basta: R$ 30000 num
	// mês e zero nos outros dá a média de R$ 10000 todo mês e não é recorrência.
	if meses >= 3 {
		for _, c := range porCategoria {
			valores := catValores[c.ID]
			if len(valores) < 3 || c.Valor <= 0 {
				continue
			}
			parecido := true
			for _, v := range valores {
				d := v - c.Valor
				if d < 0 {
					d = -d
				}
				if d*4 > c.Valor {
					parecido = false
					break
				}
			}
			if !parecido {
				continue
			}
			saida = append(saida, Insight{
				Code:  "recorrencia_provavel",
				Texto: fmt.Sprintf("%s parece recorrente: aparece todos os meses com valor parecido", nomeDaCategoria(c)),
				Tipo:  "neutro",
			})
			break
		}
	}
	return saida
}

func nomeDaCategoria(c TotalCategoria) string {
	if c.Nome != nil && *c.Nome != "" {
		return *c.Nome
	}
	return "Sem categoria"
}

// variacaoBp devolve a variação em basis points, arredondada. Base zero (ou
// negativa) não tem percentual: devolve 0 em vez de inventar.
func variacaoBp(atual, base int64) int {
	if base <= 0 {
		return 0
	}
	d := (atual - base) * 10000
	if d >= 0 {
		return int((d + base/2) / base)
	}
	return int((d - base/2) / base)
}

func ordenarCategorias(itens []TotalCategoria) []TotalCategoria {
	saida := make([]TotalCategoria, len(itens))
	copy(saida, itens)
	sort.SliceStable(saida, func(i, j int) bool {
		if saida[i].Valor != saida[j].Valor {
			return saida[i].Valor > saida[j].Valor
		}
		return saida[i].ID.String() < saida[j].ID.String()
	})
	return saida
}

func topCategorias(itens []TotalCategoria, n int) []TotalCategoria {
	ordenadas := ordenarCategorias(itens)
	if len(ordenadas) > n {
		ordenadas = ordenadas[:n]
	}
	return ordenadas
}
