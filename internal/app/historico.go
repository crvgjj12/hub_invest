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
		doMes    MesHistorico
		anterior *MesHistorico
		tres     []MesHistorico
		porCat   []TotalCategoria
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
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return montarResumo(competencia, doMes, anterior, tres, porCat), nil
}

// montarResumo é a parte pura: nada de banco, dá para testar sem Docker.
func montarResumo(competencia string, doMes MesHistorico, anterior *MesHistorico, tres []MesHistorico, porCategoria []TotalCategoria) *ResumoMes {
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
	return resumo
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
