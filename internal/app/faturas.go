package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// FaturasService implementa listar e pagar faturas de cartão (B08, ADR-003).
//
// A fatura nasce sob demanda ao listar. O total nunca é gravado: sai dos
// lançamentos do cartão pelas funções puras do domínio.
type FaturasService struct {
	pool  *pgxpool.Pool
	agora func() time.Time
}

// NovoFaturasService cria o serviço com o pool do banco.
func NovoFaturasService(pool *pgxpool.Pool) *FaturasService {
	return &FaturasService{pool: pool, agora: time.Now}
}

// ComRelogio troca o relógio (testes). O serviço usa o relógio só para saber
// se a fatura já fechou.
func (s *FaturasService) ComRelogio(agora func() time.Time) *FaturasService {
	s.agora = agora
	return s
}

// Fatura é a fatura de um cartão numa competência, com valores derivados.
type Fatura struct {
	ID          uuid.UUID
	CartaoID    uuid.UUID
	Competencia string
	Status      string
	Fechamento  time.Time
	Vencimento  time.Time
	Total       int64
	Pago        int64
	EmAberto    int64
}

// PagamentoFatura é a entrada de um pagamento (total ou parcial).
type PagamentoFatura struct {
	ContaID uuid.UUID
	Valor   int64
	Data    string // YYYY-MM-DD
}

// FiltroFaturas é o filtro opcional da listagem.
type FiltroFaturas struct {
	Status string // "", "open", "closed" ou "paid"
}

func camposDeFatura() map[string]string {
	return map[string]string{"account": "accountId"}
}

// ListarFaturas devolve uma página de faturas do cartão, da mais nova para a
// mais antiga, criando antes a linha de cada competência que tem lançamento.
func (s *FaturasService) ListarFaturas(ctx context.Context, userID string, cartaoID uuid.UUID, pagina Pagina, filtro FiltroFaturas) ([]Fatura, *ProximoCursor, error) {
	if err := validarLimiteExplicito(pagina.Limite); err != nil {
		return nil, nil, err
	}
	switch filtro.Status {
	case "", "open", "closed", "paid":
	default:
		return nil, nil, fmt.Errorf("%w: status inválido", ErrCampoInvalido)
	}
	limite := normalizarLimite(pagina.Limite)
	cursorComp, cursorID, err := decodificarCursor(pagina.Cursor)
	if err != nil {
		return nil, nil, err
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}

	var saida []Fatura
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		cartao, err := q.GetCard(ctx, cartaoID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}
		txs, err := lancamentosDoCartao(ctx, q, cartaoID)
		if err != nil {
			return err
		}
		if err := s.garantirFaturas(ctx, q, uid, cartaoID, domain.Card{ClosingDay: int(cartao.ClosingDay), DueDay: int(cartao.DueDay)}, txs); err != nil {
			return err
		}

		params := sqldb.ListInvoicesByCardParams{
			CardID:            cartaoID,
			CursorCompetencia: cursorComp,
			CursorID:          cursorID,
			Limite:            int32(limite) + 1, // uma a mais revela a próxima página
		}
		if filtro.Status != "" {
			params.Status = pgtype.Text{String: filtro.Status, Valid: true}
		}
		linhas, err := q.ListInvoicesByCard(ctx, params)
		if err != nil {
			return err
		}
		saida = make([]Fatura, 0, len(linhas))
		for _, l := range linhas {
			f, err := faturaDeLinha(l, txs, s.agora())
			if err != nil {
				return err
			}
			saida = append(saida, f)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	var proximo *ProximoCursor
	if len(saida) > limite {
		saida = saida[:limite]
		ultima := saida[len(saida)-1]
		proximo = &ProximoCursor{Cursor: codificarCursor(ultima.Competencia, ultima.ID), TemMais: true}
	}
	return saida, proximo, nil
}

// PagarFatura registra um pagamento (transfer conta -> cartão) numa única
// transação. A linha da fatura é travada (`for update`): dois pagamentos
// simultâneos se enfileiram, e o segundo enxerga o pago do primeiro.
func (s *FaturasService) PagarFatura(ctx context.Context, userID string, cartaoID uuid.UUID, competencia string, in PagamentoFatura) (*Fatura, error) {
	cal, err := lerCompetencia(competencia)
	if err != nil {
		return nil, err
	}
	if in.Valor <= 0 || in.Valor > limiarJSSeguro {
		return nil, fmt.Errorf("%w: valor deve ser maior que zero", ErrCampoInvalido)
	}
	data, err := time.Parse("2006-01-02", in.Data)
	if err != nil {
		return nil, fmt.Errorf("%w: data deve ser YYYY-MM-DD", ErrCampoInvalido)
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}

	var saida *Fatura
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if _, err := q.GetCard(ctx, cartaoID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}
		linha, err := q.GetInvoiceForUpdate(ctx, sqldb.GetInvoiceForUpdateParams{
			CardID: cartaoID, Competencia: cal.String(),
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}

		// Lido DEPOIS da trava: em READ COMMITTED cada comando enxerga o que
		// o pagamento anterior já commitou.
		txs, err := lancamentosDoCartao(ctx, q, cartaoID)
		if err != nil {
			return err
		}
		atual, err := faturaDeLinha(linha, txs, s.agora())
		if err != nil {
			return err
		}
		if in.Valor > atual.EmAberto {
			return fmt.Errorf("%w: pagamento de %d passa do valor em aberto (%d)",
				ErrRegraDeNegocio, in.Valor, atual.EmAberto)
		}

		pago, err := q.CreateInvoicePayment(ctx, sqldb.CreateInvoicePaymentParams{
			UserID:      uid,
			AccountID:   pgtype.UUID{Bytes: in.ContaID, Valid: true},
			CardID:      pgtype.UUID{Bytes: cartaoID, Valid: true},
			InvoiceID:   pgtype.UUID{Bytes: linha.ID, Valid: true},
			Amount:      in.Valor,
			Description: pgtype.Text{String: "Pagamento de fatura " + cal.String(), Valid: true},
			OccurredOn:  data,
			Competencia: cal.String(),
		})
		if err != nil {
			// FK composta (account_id, user_id): mesma resposta para conta
			// inexistente e conta de outro usuário.
			return classificarErroBanco(err, camposDeFatura())
		}
		txs = append(txs, sqldb.ListCardTransactionsRow{
			ID: pago.ID, AccountID: pago.AccountID, CardID: pago.CardID, InvoiceID: pago.InvoiceID,
			Kind: pago.Kind, Status: pago.Status, Amount: pago.Amount, Competencia: pago.Competencia,
		})

		nova, err := faturaDeLinha(linha, txs, s.agora())
		if err != nil {
			return err
		}
		if err := q.UpdateInvoiceStatus(ctx, sqldb.UpdateInvoiceStatusParams{ID: linha.ID, Status: nova.Status}); err != nil {
			return err
		}
		saida = &nova
		return nil
	})
	return saida, err
}

// garantirFaturas cria a linha de cada competência que tem lançamento no
// cartão e sincroniza o status derivado, para o filtro por status valer.
func (s *FaturasService) garantirFaturas(ctx context.Context, q *sqldb.Queries, uid, cartaoID uuid.UUID, dc domain.Card, txs []sqldb.ListCardTransactionsRow) error {
	vistas := map[string]bool{}
	for _, t := range txs {
		if vistas[t.Competencia] {
			continue
		}
		vistas[t.Competencia] = true

		cal, err := lerCompetencia(t.Competencia)
		if err != nil {
			return fmt.Errorf("competência gravada inválida: %w", err)
		}
		fechamento, vencimento, err := datasDaFatura(dc, cal)
		if err != nil {
			return err
		}
		linha, err := q.UpsertInvoice(ctx, sqldb.UpsertInvoiceParams{
			UserID: uid, CardID: cartaoID, Competencia: t.Competencia,
			ClosingDate: fechamento, DueDate: vencimento,
		})
		if err != nil {
			return err
		}
		f, err := faturaDeLinha(linha, txs, s.agora())
		if err != nil {
			return err
		}
		f.Status = statusDerivado(f, s.agora())
		if f.Status != linha.Status {
			if err := q.UpdateInvoiceStatus(ctx, sqldb.UpdateInvoiceStatusParams{ID: linha.ID, Status: f.Status}); err != nil {
				return err
			}
		}
	}
	return nil
}

// datasDaFatura devolve fechamento e vencimento da fatura de uma competência
// (competência = mês de vencimento, D2).
func datasDaFatura(c domain.Card, competencia domain.Calendar) (fechamento, vencimento time.Time, err error) {
	vencimento, err = domain.InvoiceRef{Competencia: competencia}.DueDate(c)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	mesFechamento := competencia
	if c.DueDay <= c.ClosingDay {
		mesFechamento = competencia.Prev()
	}
	dia, err := mesFechamento.ClampDay(c.ClosingDay)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	fechamento = time.Date(mesFechamento.Year, mesFechamento.Month, dia, 0, 0, 0, 0, time.UTC)
	return fechamento, vencimento, nil
}

// lancamentosDoCartao lê os lançamentos do cartão, a base de todo cálculo.
func lancamentosDoCartao(ctx context.Context, q *sqldb.Queries, cartaoIDs ...uuid.UUID) ([]sqldb.ListCardTransactionsRow, error) {
	return q.ListCardTransactions(ctx, cartaoIDs)
}

// faturaDeLinha monta a Fatura com total, pago e em aberto derivados. O status
// devolvido é o derivado (aberta, fechada ou paga), não o que está gravado.
func faturaDeLinha(l sqldb.AppInvoice, linhas []sqldb.ListCardTransactionsRow, agora time.Time) (Fatura, error) {
	cal, err := lerCompetencia(l.Competencia)
	if err != nil {
		return Fatura{}, err
	}
	txs := transacoesDeDominio(linhas)
	cartao := l.CardID.String()
	total, err := domain.InvoiceTotal(cartao, cal, txs)
	if err != nil {
		return Fatura{}, err
	}
	pago, err := domain.InvoicePaid(cartao, cal, txs)
	if err != nil {
		return Fatura{}, err
	}
	aberto := total - pago
	if aberto < 0 {
		aberto = 0
	}
	f := Fatura{
		ID: l.ID, CartaoID: l.CardID, Competencia: l.Competencia,
		Fechamento: l.ClosingDate, Vencimento: l.DueDate,
		Total: int64(total), Pago: int64(pago), EmAberto: int64(aberto),
	}
	f.Status = statusDerivado(f, agora)
	return f, nil
}

// statusDerivado: paga quando nada resta e a fatura fechou; fechada quando já
// passou do fechamento; senão aberta (ADR-003).
func statusDerivado(f Fatura, agora time.Time) string {
	hoje := time.Date(agora.Year(), agora.Month(), agora.Day(), 0, 0, 0, 0, time.UTC)
	fechada := !f.Fechamento.After(hoje)
	switch {
	case fechada && f.EmAberto == 0:
		return "paid"
	case fechada:
		return "closed"
	default:
		return "open"
	}
}

func transacoesDeDominio(linhas []sqldb.ListCardTransactionsRow) []domain.Transaction {
	out := make([]domain.Transaction, 0, len(linhas))
	for _, l := range linhas {
		t := domain.Transaction{
			Kind:   domain.Kind(l.Kind),
			Amount: domain.Cents(l.Amount),
			Status: domain.Status(l.Status),
		}
		if cal, err := lerCompetencia(l.Competencia); err == nil {
			t.Competencia = cal
		}
		if l.AccountID.Valid {
			t.AccountID = uuid.UUID(l.AccountID.Bytes).String()
		}
		if l.CardID.Valid {
			t.CardID = uuid.UUID(l.CardID.Bytes).String()
		}
		if l.InvoiceID.Valid {
			t.InvoiceID = uuid.UUID(l.InvoiceID.Bytes).String()
		}
		out = append(out, t)
	}
	return out
}

// lerCompetencia lê "YYYY-MM".
func lerCompetencia(s string) (domain.Calendar, error) {
	t, err := time.Parse("2006-01", s)
	if err != nil || len(s) != 7 {
		return domain.Calendar{}, fmt.Errorf("%w: competência deve ser YYYY-MM", ErrCampoInvalido)
	}
	return domain.Calendar{Year: t.Year(), Month: t.Month()}, nil
}
