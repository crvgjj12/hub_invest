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

// ParcelamentosService agrupa as operações do plano parcelado (B09).
//
// Um plano é uma linha em app.installment_plans e N transações `planned`, uma
// por fatura consecutiva. A soma das parcelas é sempre o total: a divisão é do
// domínio (SplitInstallments), a mesma que o resto do sistema usa.
type ParcelamentosService struct {
	pool *pgxpool.Pool
}

// NovoParcelamentosService cria o serviço com o pool do banco.
func NovoParcelamentosService(pool *pgxpool.Pool) *ParcelamentosService {
	return &ParcelamentosService{pool: pool}
}

// Parcela é uma parcela calculada na prévia: número, valor e competência.
type Parcela struct {
	Number      int
	Amount      int64
	Competencia string
}

// ParcelamentoEntrada são os campos aceitos na criação.
type ParcelamentoEntrada struct {
	CartaoID     uuid.UUID
	CategoriaID  *uuid.UUID
	Descricao    *string
	Total        int64
	Count        int
	StartNumber  int
	PrimeiraData time.Time
}

// Parcelamento é o plano criado, com as transações geradas.
type Parcelamento struct {
	ID          uuid.UUID
	CartaoID    uuid.UUID
	Total       int64
	Count       int
	StartNumber int
	Transacoes  []Transacao
}

// Previa calcula as parcelas sem tocar no banco.
//
// A competência da parcela inicial (startNumber) é o mês de firstDate; as
// seguintes avançam um mês. Não há cartão aqui: o fechamento e o vencimento só
// entram na criação, quando a fatura é conhecida.
func (s *ParcelamentosService) Previa(total int64, count, startNumber int, firstDate time.Time) ([]Parcela, error) {
	if count < 1 || count > 48 {
		return nil, fmt.Errorf("%w: count deve estar entre 1 e 48", ErrCampoInvalido)
	}
	if startNumber < 1 || startNumber > count {
		return nil, fmt.Errorf("%w: startNumber deve estar entre 1 e count", ErrCampoInvalido)
	}
	if firstDate.IsZero() {
		return nil, fmt.Errorf("%w: firstDate obrigatória", ErrCampoInvalido)
	}
	parts, err := domain.SplitInstallments(domain.Cents(total), count)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRegraDeNegocio, err)
	}
	inicio := firstDate.Format("2006-01")
	saida := make([]Parcela, 0, count-startNumber+1)
	for _, p := range parts[startNumber-1:] {
		saida = append(saida, Parcela{
			Number:      p.Number,
			Amount:      int64(p.Amount),
			Competencia: competenciaDeslocada(inicio, p.Number-startNumber),
		})
	}
	return saida, nil
}

// Criar grava o plano e as parcelas numa transação só.
//
// Cartão e categoria são validados antes: ausente ou de outro usuário respondem
// "não encontrado", sem revelar qual dos dois é. As faturas das competências são
// criadas sob demanda (UpsertInvoice), como em FaturasService.
func (s *ParcelamentosService) Criar(ctx context.Context, userID string, in ParcelamentoEntrada) (*Parcelamento, error) {
	if in.Count < 1 || in.Count > 48 {
		return nil, fmt.Errorf("%w: count deve estar entre 1 e 48", ErrCampoInvalido)
	}
	startNumber := in.StartNumber
	if startNumber == 0 {
		startNumber = 1
	}
	if startNumber < 1 || startNumber > in.Count {
		return nil, fmt.Errorf("%w: startNumber deve estar entre 1 e count", ErrCampoInvalido)
	}
	if in.PrimeiraData.IsZero() {
		return nil, fmt.Errorf("%w: firstDate obrigatória", ErrCampoInvalido)
	}
	parts, err := domain.SplitInstallments(domain.Cents(in.Total), in.Count)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRegraDeNegocio, err)
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}

	var saida *Parcelamento
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)

		cartao, err := lerCartao(ctx, tx, in.CartaoID)
		if err != nil {
			return err
		}
		// Adicional não tem fatura própria (R6): a fatura é sempre do titular.
		cartaoFatura := cartao
		if cartao.parent.Valid {
			cartaoFatura, err = lerCartao(ctx, tx, uuid.UUID(cartao.parent.Bytes))
			if err != nil {
				return err
			}
		}
		if in.CategoriaID != nil {
			if _, err := q.GetCategory(ctx, *in.CategoriaID); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return ErrNaoEncontrado
				}
				return err
			}
		}

		plano, err := q.CreateInstallmentPlan(ctx, sqldb.CreateInstallmentPlanParams{
			UserID:      uid,
			CardID:      in.CartaoID,
			CategoryID:  uuidPg(in.CategoriaID),
			Total:       in.Total,
			Count:       int32(in.Count),
			StartNumber: int32(startNumber),
			Description: textoPg(in.Descricao),
		})
		if err != nil {
			return classificarErroBanco(err, camposDeTransacao())
		}

		dc := domain.Card{ClosingDay: int(cartaoFatura.fechamento), DueDay: int(cartaoFatura.vencimento)}
		inicial, err := domain.InvoiceFor(dc, domain.Purchase{Date: in.PrimeiraData})
		if err != nil {
			return fmt.Errorf("%w: %v", ErrRegraDeNegocio, err)
		}

		base := ""
		if in.Descricao != nil {
			base = *in.Descricao
		}

		transacoes := make([]Transacao, 0, in.Count-startNumber+1)
		for _, p := range parts[startNumber-1:] {
			comp := competenciaDeslocada(inicial.Competencia.String(), p.Number-startNumber)
			cal, err := lerCompetencia(comp)
			if err != nil {
				return err
			}
			fechamento, vencimento, err := datasDaFatura(dc, cal)
			if err != nil {
				return err
			}
			if _, err := q.UpsertInvoice(ctx, sqldb.UpsertInvoiceParams{
				UserID: uid, CardID: cartaoFatura.id, Competencia: comp,
				ClosingDate: fechamento, DueDate: vencimento,
			}); err != nil {
				return err
			}

			descricao := fmt.Sprintf("(%d/%d)", p.Number, in.Count)
			if base != "" {
				descricao = fmt.Sprintf("%s (%d/%d)", base, p.Number, in.Count)
			}
			l, err := q.CreateTransaction(ctx, sqldb.CreateTransactionParams{
				UserID:            uid,
				CardID:            pgtype.UUID{Bytes: in.CartaoID, Valid: true},
				CategoryID:        uuidPg(in.CategoriaID),
				InstallmentPlanID: pgtype.UUID{Bytes: plano.ID, Valid: true},
				Kind:              string(domain.KindExpense),
				Status:            string(domain.StatusPlanned),
				Amount:            int64(p.Amount),
				Description:       pgtype.Text{String: descricao, Valid: true},
				OccurredOn:        in.PrimeiraData,
				Competencia:       comp,
			})
			if err != nil {
				return classificarErroBanco(err, camposDeTransacao())
			}
			transacoes = append(transacoes, transacaoDeCampos(
				l.ID, l.Kind, l.Status, l.Amount, l.Description, l.OccurredOn, l.Competencia,
				l.AccountID, l.CardID, l.CategoryID, l.TransferAccountID,
				l.InvoiceID, l.RefundOfID, l.RecurrenceID, l.InstallmentPlanID,
				l.CreatedAt, l.UpdatedAt,
			))
		}

		saida = &Parcelamento{
			ID:          plano.ID,
			CartaoID:    plano.CardID,
			Total:       plano.Total,
			Count:       int(plano.Count),
			StartNumber: int(plano.StartNumber),
			Transacoes:  transacoes,
		}
		return nil
	})
	return saida, err
}

// Cancelar apaga o plano e só as parcelas ainda previstas.
//
// Parcelas já pagas (`posted`) ficam: são histórico e mexem em saldo e fatura.
func (s *ParcelamentosService) Cancelar(ctx context.Context, userID string, planID uuid.UUID) error {
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if _, err := q.GetInstallmentPlan(ctx, planID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}
		n, err := q.SoftDeleteInstallmentPlan(ctx, planID)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNaoEncontrado
		}
		_, err = q.SoftDeleteUnpaidInstallmentTransactions(ctx, pgtype.UUID{Bytes: planID, Valid: true})
		return err
	})
}
