package app

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// maxOrcamento é o teto seguro de JS, o mesmo do CHECK da tabela (R2).
const maxOrcamento int64 = 9007199254740991

// mesesDeCadeia é quantos meses antes do pedido entram no cálculo do envelope (R3).
const mesesDeCadeia = 12

var competenciaRe = regexp.MustCompile(`^[0-9]{4}-(0[1-9]|1[0-2])$`)

// OrcamentoItem é a linha de uma categoria no mês (schema BudgetItem).
type OrcamentoItem struct {
	CategoriaID   uuid.UUID
	CategoriaNome string
	Orcado        int64
	Rollover      bool
	SobraAnterior int64
	Gasto         int64
	Disponivel    int64
	Percentual    int
	LimiarAtual   int
	LimiarAvisado int
}

// ProvisaoSazonalMes é a parcela do mês de uma despesa sazonal (schema SeasonalProvision).
type ProvisaoSazonalMes struct {
	DespesaID   uuid.UUID
	Nome        string
	CategoriaID uuid.UUID
	Valor       int64
}

// OrcamentoMes é o orçamento de uma competência (schema BudgetMonth).
type OrcamentoMes struct {
	Competencia     string
	Renda           int64
	OrcadoTotal     int64
	FaltaDistribuir int64
	Itens           []OrcamentoItem
	Provisoes       []ProvisaoSazonalMes
}

// OrcamentoService monta o orçamento do mês e grava/exclui orçamentos (HX3-03).
//
// Segue o padrão dos outros serviços: pool do papel `hub_app` e transação com
// `app.user_id`, para a RLS filtrar. A conta é do pacote domain (R1-R7); o SQL
// só soma e filtra.
type OrcamentoService struct {
	pool *pgxpool.Pool
}

// NovoOrcamentoService cria o serviço com o pool do banco.
func NovoOrcamentoService(pool *pgxpool.Pool) *OrcamentoService {
	return &OrcamentoService{pool: pool}
}

func validarCompetencia(c string) error {
	if !competenciaRe.MatchString(c) {
		return fmt.Errorf("%w: competencia deve ser YYYY-MM", ErrCampoInvalido)
	}
	return nil
}

// competenciaDeslocada soma n meses (n pode ser negativo) a uma competência válida.
func competenciaDeslocada(c string, n int) string {
	var ano, mes int
	_, _ = fmt.Sscanf(c, "%d-%d", &ano, &mes)
	idx := ano*12 + (mes - 1) + n
	return fmt.Sprintf("%04d-%02d", idx/12, idx%12+1)
}

// Mes monta o orçamento de uma competência: itens (R1-R4), renda e falta
// distribuir (R5) e provisões sazonais (R7).
func (s *OrcamentoService) Mes(ctx context.Context, userID, competencia string) (*OrcamentoMes, error) {
	if err := validarCompetencia(competencia); err != nil {
		return nil, err
	}
	de := competenciaDeslocada(competencia, -mesesDeCadeia)

	out := &OrcamentoMes{Competencia: competencia, Itens: []OrcamentoItem{}, Provisoes: []ProvisaoSazonalMes{}}
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)

		orcs, err := q.ListBudgetsRange(ctx, sqldb.ListBudgetsRangeParams{De: de, Ate: competencia})
		if err != nil {
			return err
		}
		gastos, err := q.GastoPorCategoria(ctx, sqldb.GastoPorCategoriaParams{De: de, Ate: competencia})
		if err != nil {
			return err
		}
		renda, err := q.RendaDoMes(ctx, competencia)
		if err != nil {
			return err
		}
		sazonais, err := q.ListSeasonalForMonth(ctx, competencia)
		if err != nil {
			return err
		}

		itens, total, err := montarItens(orcs, gastos, competencia)
		if err != nil {
			return err
		}
		out.Itens = itens
		out.OrcadoTotal = total
		out.Renda = renda
		out.FaltaDistribuir = renda - total

		for _, z := range sazonais {
			v, err := domain.ProvisaoSazonal(z.Amount, z.Inicio, z.Vencimento, competencia)
			if err != nil {
				return err
			}
			if v == 0 {
				continue
			}
			out.Provisoes = append(out.Provisoes, ProvisaoSazonalMes{
				DespesaID: z.ID, Nome: z.Name, CategoriaID: z.CategoryID, Valor: v,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ModeloOrcamento é a sugestão 50/30/20 sobre a renda do mês (schema BudgetModel503020).
type ModeloOrcamento struct {
	Renda          int64
	Necessidades   int64
	Desejos        int64
	Guardar        int64
	OrcadoFixo     int64
	OrcadoVariavel int64
}

// Modelo503020 sugere a divisão da renda (R6) e devolve o orçado por natureza.
// Não grava nada: é só a sugestão.
func (s *OrcamentoService) Modelo503020(ctx context.Context, userID, competencia string) (*ModeloOrcamento, error) {
	if err := validarCompetencia(competencia); err != nil {
		return nil, err
	}
	out := &ModeloOrcamento{}
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		renda, err := q.RendaDoMes(ctx, competencia)
		if err != nil {
			return err
		}
		porNatureza, err := q.SomaOrcadoPorNatureza(ctx, competencia)
		if err != nil {
			return err
		}
		for _, l := range porNatureza {
			switch l.Nature {
			case "fixed":
				out.OrcadoFixo = l.Total
			case "variable":
				out.OrcadoVariavel = l.Total
			}
		}
		out.Renda = renda
		out.Necessidades, out.Desejos, out.Guardar = domain.Modelo503020(renda)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// montarItens aplica envelope e limiar por categoria e devolve só o mês pedido.
func montarItens(orcs []sqldb.ListBudgetsRangeRow, gastos []sqldb.GastoPorCategoriaRow, competencia string) ([]OrcamentoItem, int64, error) {
	type chave struct {
		cat uuid.UUID
		mes string
	}
	gastoDe := make(map[chave]int64, len(gastos))
	for _, g := range gastos {
		v := g.Gasto
		if v < 0 { // piso 0 (R1): estorno maior que a compra não gera gasto negativo
			v = 0
		}
		gastoDe[chave{g.CategoryID, g.Competencia}] = v
	}

	porCategoria := make(map[uuid.UUID][]domain.BudgetMonth)
	doMes := make(map[uuid.UUID]sqldb.ListBudgetsRangeRow)
	for _, o := range orcs {
		porCategoria[o.CategoryID] = append(porCategoria[o.CategoryID], domain.BudgetMonth{
			Competencia: o.Competencia,
			Orcado:      o.Amount,
			Gasto:       gastoDe[chave{o.CategoryID, o.Competencia}],
			Rollover:    o.Rollover,
		})
		if o.Competencia == competencia {
			doMes[o.CategoryID] = o
		}
	}

	itens := make([]OrcamentoItem, 0, len(doMes))
	var total int64
	for cat, o := range doMes {
		env, err := domain.Envelope(porCategoria[cat])
		if err != nil {
			return nil, 0, err
		}
		atual := env[len(env)-1] // ordenado: o último é o mês pedido
		gasto := gastoDe[chave{cat, competencia}]
		pct, limiar := domain.Limiar(o.Amount, atual.SobraAnterior, gasto)
		itens = append(itens, OrcamentoItem{
			CategoriaID:   cat,
			CategoriaNome: o.CategoryName,
			Orcado:        o.Amount,
			Rollover:      o.Rollover,
			SobraAnterior: atual.SobraAnterior,
			Gasto:         gasto,
			Disponivel:    atual.Disponivel,
			Percentual:    pct,
			LimiarAtual:   limiar,
			LimiarAvisado: int(o.AlertedThreshold),
		})
		total += o.Amount
	}
	sort.Slice(itens, func(i, j int) bool {
		if itens[i].CategoriaNome != itens[j].CategoriaNome {
			return itens[i].CategoriaNome < itens[j].CategoriaNome
		}
		return itens[i].CategoriaID.String() < itens[j].CategoriaID.String()
	})
	return itens, total, nil
}

// Gravar cria ou troca o orçamento de uma categoria no mês (R2).
//
// Categoria inexistente, de outro usuário, excluída ou de receita dá o mesmo
// erro de referência inválida (não revela se existe).
func (s *OrcamentoService) Gravar(ctx context.Context, userID, competencia string, categoriaID uuid.UUID, valor int64, rollover bool) error {
	if err := validarCompetencia(competencia); err != nil {
		return err
	}
	if valor < 0 || valor > maxOrcamento {
		return fmt.Errorf("%w: valor fora de 0..%d", ErrCampoInvalido, maxOrcamento)
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if err := exigirCategoriaDeDespesa(ctx, q, categoriaID); err != nil {
			return err
		}
		_, err := q.UpsertBudget(ctx, sqldb.UpsertBudgetParams{
			UserID: uid, CategoryID: categoriaID, Competencia: competencia,
			Amount: valor, Rollover: rollover,
		})
		return classificarErroBanco(err, map[string]string{"category": "categoryId"})
	})
}

// Excluir apaga (soft delete, R8) o orçamento da categoria no mês.
func (s *OrcamentoService) Excluir(ctx context.Context, userID, competencia string, categoriaID uuid.UUID) error {
	if err := validarCompetencia(competencia); err != nil {
		return err
	}
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		n, err := sqldb.New(tx).SoftDeleteBudget(ctx, sqldb.SoftDeleteBudgetParams{
			CategoryID: categoriaID, Competencia: competencia,
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNaoEncontrado
		}
		return nil
	})
}

// Ack registra que o aviso do limiar foi mostrado. O limiar só sobe (R4).
func (s *OrcamentoService) Ack(ctx context.Context, userID, competencia string, categoriaID uuid.UUID, limiar int) error {
	if err := validarCompetencia(competencia); err != nil {
		return err
	}
	if limiar != 70 && limiar != 90 && limiar != 100 {
		return fmt.Errorf("%w: limiar deve ser 70, 90 ou 100", ErrCampoInvalido)
	}
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		_, err := sqldb.New(tx).AckBudget(ctx, sqldb.AckBudgetParams{
			Limiar: int32(limiar), CategoryID: categoriaID, Competencia: competencia,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		}
		return err
	})
}

// OrcamentoAnoMes é o orçado x gasto de uma competência na visão anual (schema
// BudgetYearMonth).
type OrcamentoAnoMes struct {
	Competencia string
	Orcado      int64
	Gasto       int64
}

// OrcamentoAnoLinha é uma categoria com os 12 meses do ano (schema BudgetYearLine).
type OrcamentoAnoLinha struct {
	CategoriaID   uuid.UUID
	CategoriaNome string
	Meses         []OrcamentoAnoMes
}

// OrcamentoAno é a visão anual do orçamento (schema BudgetYear).
type OrcamentoAno struct {
	Ano    int
	Linhas []OrcamentoAnoLinha
}

func validarAno(ano int) error {
	if ano < 2000 || ano > 2100 {
		return fmt.Errorf("%w: ano deve estar entre 2000 e 2100", ErrCampoInvalido)
	}
	return nil
}

// Ano monta a visão anual: uma linha por categoria com orçamento ou gasto no
// ano, sempre com os 12 meses na ordem do calendário.
func (s *OrcamentoService) Ano(ctx context.Context, userID string, ano int) (*OrcamentoAno, error) {
	if err := validarAno(ano); err != nil {
		return nil, err
	}
	de := fmt.Sprintf("%04d-01", ano)
	ate := fmt.Sprintf("%04d-12", ano)

	out := &OrcamentoAno{Ano: ano, Linhas: []OrcamentoAnoLinha{}}
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		orcs, err := q.ListBudgetsRange(ctx, sqldb.ListBudgetsRangeParams{De: de, Ate: ate})
		if err != nil {
			return err
		}
		gastos, err := q.GastoAnoPorCategoria(ctx, sqldb.GastoAnoPorCategoriaParams{De: de, Ate: ate})
		if err != nil {
			return err
		}

		type chave struct {
			cat uuid.UUID
			mes string
		}
		nomes := make(map[uuid.UUID]string)
		orcadoDe := make(map[chave]int64, len(orcs))
		for _, o := range orcs {
			nomes[o.CategoryID] = o.CategoryName
			orcadoDe[chave{o.CategoryID, o.Competencia}] = o.Amount
		}
		gastoDe := make(map[chave]int64, len(gastos))
		for _, g := range gastos {
			cat := uuid.UUID(g.CategoryID.Bytes)
			nomes[cat] = g.CategoryName
			if g.Gasto > 0 { // piso 0 (R1); o contrato não aceita gasto negativo
				gastoDe[chave{cat, g.Competencia}] = g.Gasto
			}
		}

		for cat, nome := range nomes {
			linha := OrcamentoAnoLinha{CategoriaID: cat, CategoriaNome: nome, Meses: make([]OrcamentoAnoMes, 0, 12)}
			for mes := 1; mes <= 12; mes++ {
				c := fmt.Sprintf("%04d-%02d", ano, mes)
				linha.Meses = append(linha.Meses, OrcamentoAnoMes{
					Competencia: c,
					Orcado:      orcadoDe[chave{cat, c}],
					Gasto:       gastoDe[chave{cat, c}],
				})
			}
			out.Linhas = append(out.Linhas, linha)
		}
		sort.Slice(out.Linhas, func(i, j int) bool {
			if out.Linhas[i].CategoriaNome != out.Linhas[j].CategoriaNome {
				return out.Linhas[i].CategoriaNome < out.Linhas[j].CategoriaNome
			}
			return out.Linhas[i].CategoriaID.String() < out.Linhas[j].CategoriaID.String()
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Preencher grava o mesmo orçamento nos 12 meses do ano, numa transação só.
func (s *OrcamentoService) Preencher(ctx context.Context, userID string, categoriaID uuid.UUID, ano int, valor int64, rollover bool) error {
	if err := validarAno(ano); err != nil {
		return err
	}
	if valor < 0 || valor > maxOrcamento {
		return fmt.Errorf("%w: valor fora de 0..%d", ErrCampoInvalido, maxOrcamento)
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if err := exigirCategoriaDeDespesa(ctx, q, categoriaID); err != nil {
			return err
		}
		for mes := 1; mes <= 12; mes++ {
			_, err := q.UpsertBudget(ctx, sqldb.UpsertBudgetParams{
				UserID: uid, CategoryID: categoriaID,
				Competencia: fmt.Sprintf("%04d-%02d", ano, mes),
				Amount:      valor, Rollover: rollover,
			})
			if err != nil {
				return classificarErroBanco(err, map[string]string{"category": "categoryId"})
			}
		}
		return nil
	})
}

// exigirCategoriaDeDespesa recusa categoria que não serve para orçamento (R2).
func exigirCategoriaDeDespesa(ctx context.Context, q *sqldb.Queries, id uuid.UUID) error {
	c, err := q.GetCategory(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return &ErroDeReferencia{Campo: "categoryId"}
	}
	if err != nil {
		return err
	}
	if c.Kind != "expense" {
		return &ErroDeReferencia{Campo: "categoryId"}
	}
	return nil
}
