package app

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// DashboardService monta o resumo do mês (B10).
//
// O custo é constante: uma consulta por bloco (totais, categorias, cartões,
// contas, faturas), nunca uma por conta ou cartão. Os valores derivados usam as
// mesmas funções do domínio que o resto do sistema.
type DashboardService struct {
	pool  *pgxpool.Pool
	agora func() time.Time
}

// NovoDashboardService cria o serviço com o relógio do sistema.
func NovoDashboardService(pool *pgxpool.Pool) *DashboardService {
	return &DashboardService{pool: pool, agora: time.Now}
}

// ComRelogio troca o relógio (testes). Ele decide o status derivado da fatura.
func (s *DashboardService) ComRelogio(agora func() time.Time) *DashboardService {
	s.agora = agora
	return s
}

// TotaisResumo são os totais de um bloco (realizado ou previsto), em centavos.
type TotaisResumo struct {
	Income  int64
	Expense int64
	Refund  int64
	Net     int64
}

// CategoriaResumo é o total de despesa de uma categoria no mês.
type CategoriaResumo struct {
	CategoriaID uuid.UUID
	Nome        string
	Cor         *string
	Amount      int64
}

// ResumoCartao é o cartão com limite e disponível do mês.
type ResumoCartao struct {
	CartaoID   uuid.UUID
	Nome       string
	Limite     int64
	Disponivel int64
}

// ResumoConta é a conta com o saldo efetivado.
type ResumoConta struct {
	ContaID uuid.UUID
	Nome    string
	Saldo   int64
}

// ResumoDashboard é a resposta do GET /api/v1/dashboard.
type ResumoDashboard struct {
	Competencia            string
	Realizado              TotaisResumo
	Previsto               TotaisResumo
	PercentualComprometido *float64
	Salario                int64
	Categorias             []CategoriaResumo
	Faturas                []Fatura
	Cartoes                []ResumoCartao
	Contas                 []ResumoConta
}

// Resumo devolve previsto e realizado separados, com categorias, faturas,
// cartões e contas da competência.
func (s *DashboardService) Resumo(ctx context.Context, userID, competencia string) (*ResumoDashboard, error) {
	cal, err := lerCompetencia(competencia)
	if err != nil {
		return nil, err
	}
	comp := cal.String()
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}

	saida := &ResumoDashboard{Competencia: comp}
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)

		// Realizado e previsto saem de duas chamadas agregadas, nunca uma por
		// lançamento. Transferência não entra no resultado (D3).
		realizadas, err := q.SumByCompetencia(ctx, sqldb.SumByCompetenciaParams{Competencia: comp, Status: string(domain.StatusPosted)})
		if err != nil {
			return err
		}
		previstas, err := q.SumByCompetencia(ctx, sqldb.SumByCompetenciaParams{Competencia: comp, Status: string(domain.StatusPlanned)})
		if err != nil {
			return err
		}
		saida.Realizado = totaisDeLinhas(realizadas)
		saida.Previsto = totaisDeLinhas(previstas)

		// Salário = receita realizada + prevista. O percentual comprometido é
		// só indicador: as somas financeiras continuam em centavos inteiros.
		saida.Salario = saida.Realizado.Income + saida.Previsto.Income
		if saida.Salario > 0 {
			pct := float64(saida.Realizado.Expense+saida.Previsto.Expense) * 100 / float64(saida.Salario)
			saida.PercentualComprometido = &pct
		}

		categorias, err := q.DashboardCategorias(ctx, sqldb.DashboardCategoriasParams{
			Competencia: comp, Status: string(domain.StatusPosted),
		})
		if err != nil {
			return err
		}
		saida.Categorias = make([]CategoriaResumo, 0, len(categorias))
		for _, c := range categorias {
			saida.Categorias = append(saida.Categorias, CategoriaResumo{
				CategoriaID: uuid.UUID(c.CategoryID.Bytes),
				Nome:        c.Name,
				Cor:         textoDePg(c.Color),
				Amount:      c.Total,
			})
		}

		// Cartões: uma lista e uma consulta de lançamentos para todos. O
		// disponível segue a regra do limite compartilhado (R5), repartida na
		// memória: nenhuma consulta por cartão.
		linhasCartao, err := q.DashboardCartoes(ctx)
		if err != nil {
			return err
		}
		idsCartao := make([]uuid.UUID, 0, len(linhasCartao))
		for _, c := range linhasCartao {
			idsCartao = append(idsCartao, c.ID)
		}
		var linhasTx []sqldb.ListCardTransactionsRow
		if len(idsCartao) > 0 {
			linhasTx, err = q.ListCardTransactions(ctx, idsCartao)
			if err != nil {
				return err
			}
		}
		txs := transacoesDeDominio(linhasTx)
		disponiveis, err := disponiveisDosCartoes(linhasCartao, txs)
		if err != nil {
			return err
		}
		saida.Cartoes = make([]ResumoCartao, 0, len(linhasCartao))
		for _, c := range linhasCartao {
			saida.Cartoes = append(saida.Cartoes, ResumoCartao{
				CartaoID:   c.ID,
				Nome:       c.Name,
				Limite:     c.CreditLimit,
				Disponivel: disponiveis[c.ID],
			})
		}

		contas, err := q.DashboardSaldoPorConta(ctx)
		if err != nil {
			return err
		}
		saida.Contas = make([]ResumoConta, 0, len(contas))
		for _, c := range contas {
			saida.Contas = append(saida.Contas, ResumoConta{ContaID: c.AccountID, Nome: c.Name, Saldo: c.Saldo})
		}

		// Adicional não tem fatura própria (R6): garante a fatura da
		// competência para cada titular com movimento numa consulta só e lê o
		// que já existe — quem nunca abriu a tela de faturas também vê o mês.
		if err := garantirFaturasDoMes(ctx, tx, uid, cal, linhasCartao, linhasTx); err != nil {
			return err
		}
		idsPorTitular := idsConsolidadosDeCartao(linhasCartao)

		faturas, err := q.DashboardFaturas(ctx, comp)
		if err != nil {
			return err
		}
		saida.Faturas = make([]Fatura, 0, len(faturas))
		for _, f := range faturas {
			fatura, err := faturaDeLinha(f, linhasTx, s.agora(), idsPorTitular[f.CardID])
			if err != nil {
				return err
			}
			saida.Faturas = append(saida.Faturas, fatura)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return saida, nil
}

// totaisDeLinhas soma as linhas de SumByCompetencia por tipo.
func totaisDeLinhas(linhas []sqldb.SumByCompetenciaRow) TotaisResumo {
	var t TotaisResumo
	for _, l := range linhas {
		switch domain.Kind(l.Kind) {
		case domain.KindIncome:
			t.Income += l.Total
		case domain.KindExpense:
			t.Expense += l.Total
		case domain.KindRefund:
			t.Refund += l.Total
		}
	}
	// Net = receitas + estornos - despesas (mesma regra de MonthBalance).
	t.Net = t.Income + t.Refund - t.Expense
	return t
}

// idsConsolidadosDeCartao mapeia cada titular para a fatura consolidada: ele
// mesmo (primeiro) seguido dos adicionais ativos (R6).
func idsConsolidadosDeCartao(linhas []sqldb.DashboardCartoesRow) map[uuid.UUID][]uuid.UUID {
	out := make(map[uuid.UUID][]uuid.UUID, len(linhas))
	for _, c := range linhas {
		if !c.ParentCardID.Valid {
			out[c.ID] = append(out[c.ID], c.ID)
		}
	}
	for _, c := range linhas {
		if !c.ParentCardID.Valid {
			continue
		}
		titular := uuid.UUID(c.ParentCardID.Bytes)
		out[titular] = append(out[titular], c.ID)
	}
	return out
}

// disponiveisDosCartoes aplica a regra do limite compartilhado (R5) na memória,
// sem consulta extra: o titular reparte com os adicionais.
func disponiveisDosCartoes(linhas []sqldb.DashboardCartoesRow, txs []domain.Transaction) (map[uuid.UUID]int64, error) {
	out := make(map[uuid.UUID]int64, len(linhas))
	gasto := make(map[uuid.UUID]domain.Cents, len(linhas))
	for _, c := range linhas {
		disp, err := domain.AvailableLimit(domain.Cents(c.CreditLimit), c.ID.String(), txs)
		if err != nil {
			return nil, fmt.Errorf("limite do cartão: %w", err)
		}
		gasto[c.ID] = domain.Cents(c.CreditLimit) - disp
	}
	filhos := make(map[uuid.UUID][]domain.ChildUsage)
	for _, c := range linhas {
		if !c.ParentCardID.Valid {
			continue
		}
		pid := uuid.UUID(c.ParentCardID.Bytes)
		filhos[pid] = append(filhos[pid], domain.ChildUsage{
			ID:       c.ID.String(),
			Spent:    gasto[c.ID],
			Sublimit: domain.Cents(c.CreditLimit),
		})
	}
	for _, c := range linhas {
		if c.ParentCardID.Valid {
			continue
		}
		disp, dispFilhos, err := domain.SharedAvailableLimit(
			domain.Cents(c.CreditLimit), gasto[c.ID], filhos[c.ID])
		if err != nil {
			return nil, fmt.Errorf("limite compartilhado: %w", err)
		}
		out[c.ID] = int64(disp)
		for idStr, v := range dispFilhos {
			if id, err := uuid.Parse(idStr); err == nil {
				out[id] = int64(v)
			}
		}
	}
	// Adicional cujo titular não apareceu: vale o próprio saldo.
	for _, c := range linhas {
		if _, ok := out[c.ID]; !ok {
			out[c.ID] = int64(domain.Cents(c.CreditLimit) - gasto[c.ID])
		}
	}
	return out, nil
}

// garantirFaturasDoMes cria numa consulta só a fatura da competência de cada
// titular com movimento no mês. Adicional não tem fatura própria (R6).
func garantirFaturasDoMes(ctx context.Context, tx pgx.Tx, uid uuid.UUID, cal domain.Calendar, linhasCartao []sqldb.DashboardCartoesRow, linhasTx []sqldb.ListCardTransactionsRow) error {
	comMovimento := make(map[uuid.UUID]bool)
	porID := make(map[uuid.UUID]sqldb.DashboardCartoesRow, len(linhasCartao))
	for _, c := range linhasCartao {
		porID[c.ID] = c
	}
	for _, l := range linhasTx {
		if l.Competencia != cal.String() || !l.CardID.Valid {
			continue
		}
		id := uuid.UUID(l.CardID.Bytes)
		titular := id
		if c, ok := porID[id]; ok && c.ParentCardID.Valid {
			titular = uuid.UUID(c.ParentCardID.Bytes)
		}
		comMovimento[titular] = true
	}

	cardIDs := make([]uuid.UUID, 0, len(comMovimento))
	fechamentos := make([]time.Time, 0, len(comMovimento))
	vencimentos := make([]time.Time, 0, len(comMovimento))
	for _, c := range linhasCartao {
		if c.ParentCardID.Valid || !comMovimento[c.ID] {
			continue
		}
		fechamento, vencimento, err := datasDaFatura(
			domain.Card{ClosingDay: int(c.ClosingDay), DueDay: int(c.DueDay)}, cal)
		if err != nil {
			return err
		}
		cardIDs = append(cardIDs, c.ID)
		fechamentos = append(fechamentos, fechamento)
		vencimentos = append(vencimentos, vencimento)
	}
	if len(cardIDs) == 0 {
		return nil
	}
	// sqlc não tipa o alias do unnest; a aula permite o mesmo comando em UMA
	// chamada (nunca UpsertInvoice em loop, que seria N+1).
	_, err := tx.Exec(ctx, `
		insert into app.invoices (user_id, card_id, competencia, closing_date, due_date)
		select $1::uuid, t.card_id, $2::text, t.closing_date, t.due_date
		from unnest($3::uuid[], $4::date[], $5::date[]) as t(card_id, closing_date, due_date)
		on conflict (card_id, competencia, user_id) do update
		set closing_date = excluded.closing_date,
		    due_date = excluded.due_date,
		    updated_at = now()`,
		uid, cal.String(), cardIDs, fechamentos, vencimentos)
	return err
}
