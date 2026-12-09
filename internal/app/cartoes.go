package app

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// CartoesService implementa os casos de uso de cartões (B08).
//
// Usa o tipo Cartao de privacidade.go, o mesmo da exportação LGPD: uma forma
// só para cartão, sem duplicar a conversão.
type CartoesService struct {
	pool *pgxpool.Pool
}

// NovoCartoesService cria o serviço com o pool do banco.
func NovoCartoesService(pool *pgxpool.Pool) *CartoesService {
	return &CartoesService{pool: pool}
}

// CartaoEntrada são os campos aceitos na criação.
type CartaoEntrada struct {
	Nome             string
	Bandeira         *string
	LimiteCredito    int64
	DiaFechamento    int
	DiaVencimento    int
	ContaPagamentoID *uuid.UUID
}

// CartaoEdicao são os campos aceitos na edição. Nil significa "não mexer".
//
// Desvincular a conta de pagamento é `LimparContaPagamento`: nil sozinho não
// dá para distinguir de "não enviado".
type CartaoEdicao struct {
	Nome                 *string
	Bandeira             *string
	LimiteCredito        *int64
	DiaFechamento        *int
	DiaVencimento        *int
	ContaPagamentoID     *uuid.UUID
	LimparContaPagamento bool
}

// MelhorDia é o dia de compra com maior prazo e a fatura que ele cai.
type MelhorDia struct {
	Dia         int
	Competencia domain.Calendar
}

// ListarCartoes devolve uma página de cartões, ordenada por (nome, id).
func (s *CartoesService) ListarCartoes(ctx context.Context, userID string, pagina Pagina) ([]Cartao, *ProximoCursor, error) {
	if err := validarLimiteExplicito(pagina.Limite); err != nil {
		return nil, nil, err
	}
	limite := normalizarLimite(pagina.Limite)

	cursorNome, cursorID, err := decodificarCursor(pagina.Cursor)
	if err != nil {
		return nil, nil, err
	}

	params := sqldb.ListCardsParams{
		CursorName: cursorNome,
		CursorID:   cursorID,
		Limite:     int32(limite) + 1, // uma a mais revela se há próxima página
	}

	var saida []Cartao
	var proximo *ProximoCursor
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		linhas, err := sqldb.New(tx).ListCards(ctx, params)
		if err != nil {
			return err
		}
		saida = make([]Cartao, 0, len(linhas))
		ids := make([]uuid.UUID, 0, len(linhas))
		for _, l := range linhas {
			saida = append(saida, *cartaoDe(l.ID, l.PaymentAccountID, l.Name, l.Brand,
				l.CreditLimit, l.ClosingDay, l.DueDay, l.CreatedAt, l.UpdatedAt, nil))
			ids = append(ids, l.ID)
		}
		// Uma consulta para todos os cartões da página.
		txs, err := lancamentosDoCartao(ctx, sqldb.New(tx), ids...)
		if err != nil {
			return err
		}
		for i := range saida {
			if err := preencherLimiteDisponivel(&saida[i], txs); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	if len(saida) > limite {
		saida = saida[:limite]
		ultimo := saida[len(saida)-1]
		proximo = &ProximoCursor{
			Cursor:  codificarCursor(ultimo.Nome, ultimo.ID),
			TemMais: true,
		}
	}
	return saida, proximo, nil
}

// ObterCartao devolve um cartão pelo id. Excluído ou de outro usuário: 404.
func (s *CartoesService) ObterCartao(ctx context.Context, userID string, id uuid.UUID) (*Cartao, error) {
	var saida *Cartao
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		l, err := sqldb.New(tx).GetCard(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}
		saida = cartaoDe(l.ID, l.PaymentAccountID, l.Name, l.Brand,
			l.CreditLimit, l.ClosingDay, l.DueDay, l.CreatedAt, l.UpdatedAt, nil)
		txs, err := lancamentosDoCartao(ctx, sqldb.New(tx), id)
		if err != nil {
			return err
		}
		return preencherLimiteDisponivel(saida, txs)
	})
	return saida, err
}

// CriarCartao valida e cria o cartão.
func (s *CartoesService) CriarCartao(ctx context.Context, userID string, in CartaoEntrada) (*Cartao, error) {
	if err := validarCartaoEntrada(in); err != nil {
		return nil, err
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}

	var saida *Cartao
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		l, err := sqldb.New(tx).CreateCard(ctx, sqldb.CreateCardParams{
			UserID:           uid,
			PaymentAccountID: uuidParaPgtype(in.ContaPagamentoID),
			Name:             in.Nome,
			Brand:            ptrParaTexto(in.Bandeira),
			CreditLimit:      in.LimiteCredito,
			ClosingDay:       int32(in.DiaFechamento),
			DueDay:           int32(in.DiaVencimento),
		})
		if err != nil {
			// FK cards_payment_account_same_user: mesma resposta para
			// "não existe" e "é de outro usuário" (ver erros_banco.go).
			return classificarErroBanco(err, camposDeConta())
		}
		saida = cartaoDe(l.ID, l.PaymentAccountID, l.Name, l.Brand,
			l.CreditLimit, l.ClosingDay, l.DueDay, l.CreatedAt, l.UpdatedAt, nil)
		// Cartão novo não tem lançamento: todo o limite está disponível.
		return preencherLimiteDisponivel(saida, nil)
	})
	return saida, err
}

// EditarCartao aplica só os campos enviados. Não mexe em faturas: mudar o
// fechamento não move fatura já fechada ou paga (contrato).
func (s *CartoesService) EditarCartao(ctx context.Context, userID string, id uuid.UUID, in CartaoEdicao) (*Cartao, error) {
	if err := validarCartaoEdicao(in); err != nil {
		return nil, err
	}

	var saida *Cartao
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		params := sqldb.UpdateCardParams{ID: id, LimparConta: in.LimparContaPagamento}
		if in.Nome != nil {
			params.Name = pgtype.Text{String: *in.Nome, Valid: true}
		}
		if in.Bandeira != nil {
			params.Brand = pgtype.Text{String: *in.Bandeira, Valid: true}
		}
		if in.LimiteCredito != nil {
			params.CreditLimit = pgtype.Int8{Int64: *in.LimiteCredito, Valid: true}
		}
		if in.DiaFechamento != nil {
			params.ClosingDay = pgtype.Int4{Int32: int32(*in.DiaFechamento), Valid: true}
		}
		if in.DiaVencimento != nil {
			params.DueDay = pgtype.Int4{Int32: int32(*in.DiaVencimento), Valid: true}
		}
		params.PaymentAccountID = uuidParaPgtype(in.ContaPagamentoID)

		l, err := sqldb.New(tx).UpdateCard(ctx, params)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return classificarErroBanco(err, camposDeConta())
		}
		saida = cartaoDe(l.ID, l.PaymentAccountID, l.Name, l.Brand,
			l.CreditLimit, l.ClosingDay, l.DueDay, l.CreatedAt, l.UpdatedAt, nil)
		txs, err := lancamentosDoCartao(ctx, sqldb.New(tx), id)
		if err != nil {
			return err
		}
		return preencherLimiteDisponivel(saida, txs)
	})
	return saida, err
}

// ExcluirCartao faz soft delete. Faturas e transações antigas continuam.
func (s *CartoesService) ExcluirCartao(ctx context.Context, userID string, id uuid.UUID) error {
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		n, err := sqldb.New(tx).SoftDeleteCard(ctx, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNaoEncontrado
		}
		return nil
	})
}

// MelhorDiaDeCompra devolve o melhor dia de compra do cartão, para o mês
// `hoje` informado pelo chamador (o serviço não lê o relógio).
func (s *CartoesService) MelhorDiaDeCompra(ctx context.Context, userID string, id uuid.UUID, hoje domain.Calendar) (MelhorDia, error) {
	cartao, err := s.ObterCartao(ctx, userID, id)
	if err != nil {
		return MelhorDia{}, err
	}
	dia, competencia, err := domain.BestPurchaseDay(domain.Card{
		ClosingDay: cartao.DiaFechamento,
		DueDay:     cartao.DiaVencimento,
	}, hoje)
	if err != nil {
		// Dado já validado pelo banco: chegar aqui é inconsistência, não
		// erro do cliente.
		return MelhorDia{}, fmt.Errorf("melhor dia do cartão: %w", err)
	}
	return MelhorDia{Dia: dia, Competencia: competencia}, nil
}

// cartaoDe monta o Cartao a partir das colunas do banco. As linhas de cada
// consulta têm tipos iguais, então o helper evita repetir a conversão.
func cartaoDe(id uuid.UUID, conta pgtype.UUID, nome string, bandeira pgtype.Text,
	limite int64, fechamento, vencimento int32, criado, atualizado time.Time, excluido *time.Time) *Cartao {
	c := &Cartao{
		ID:            id,
		Nome:          nome,
		Bandeira:      textoParaPtr(bandeira),
		LimiteCredito: limite,
		DiaFechamento: int(fechamento),
		DiaVencimento: int(vencimento),
		CriadoEm:      criado,
		AtualizadoEm:  atualizado,
		ExcluidoEm:    excluido,
	}
	if conta.Valid {
		v := uuid.UUID(conta.Bytes)
		c.ContaPagamentoID = &v
	}
	return c
}

// preencherLimiteDisponivel calcula o limite disponível com a função pura do
// domínio (limite menos compras, mais estornos e pagamentos de fatura).
func preencherLimiteDisponivel(c *Cartao, linhas []sqldb.ListCardTransactionsRow) error {
	disp, err := domain.AvailableLimit(domain.Cents(c.LimiteCredito), c.ID.String(), transacoesDeDominio(linhas))
	if err != nil {
		return fmt.Errorf("limite disponível do cartão: %w", err)
	}
	v := int64(disp)
	c.LimiteDisponivel = &v
	return nil
}

func uuidParaPgtype(u *uuid.UUID) pgtype.UUID {
	if u == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *u, Valid: true}
}

func validarCartaoEntrada(in CartaoEntrada) error {
	if err := validarNomeCartao(in.Nome); err != nil {
		return err
	}
	if in.Bandeira != nil && utf8.RuneCountInString(*in.Bandeira) > 40 {
		return fmt.Errorf("%w: bandeira com mais de 40 caracteres", ErrCampoInvalido)
	}
	if err := validarLimiteCartao(in.LimiteCredito); err != nil {
		return err
	}
	if err := validarDiaCartao("fechamento", in.DiaFechamento); err != nil {
		return err
	}
	return validarDiaCartao("vencimento", in.DiaVencimento)
}

func validarCartaoEdicao(in CartaoEdicao) error {
	if in.Nome != nil {
		if err := validarNomeCartao(*in.Nome); err != nil {
			return err
		}
	}
	if in.Bandeira != nil && utf8.RuneCountInString(*in.Bandeira) > 40 {
		return fmt.Errorf("%w: bandeira com mais de 40 caracteres", ErrCampoInvalido)
	}
	if in.LimiteCredito != nil {
		if err := validarLimiteCartao(*in.LimiteCredito); err != nil {
			return err
		}
	}
	if in.DiaFechamento != nil {
		if err := validarDiaCartao("fechamento", *in.DiaFechamento); err != nil {
			return err
		}
	}
	if in.DiaVencimento != nil {
		return validarDiaCartao("vencimento", *in.DiaVencimento)
	}
	return nil
}

func validarNomeCartao(nome string) error {
	n := utf8.RuneCountInString(nome)
	if n < 1 || n > 80 {
		return fmt.Errorf("%w: nome deve ter de 1 a 80 caracteres", ErrCampoInvalido)
	}
	return nil
}

func validarLimiteCartao(limite int64) error {
	if limite < 0 || limite > limiarJSSeguro {
		return fmt.Errorf("%w: limite fora de 0 a 2^53-1", ErrCampoInvalido)
	}
	return nil
}

func validarDiaCartao(qual string, dia int) error {
	if dia < 1 || dia > 31 {
		return fmt.Errorf("%w: dia de %s deve estar entre 1 e 31", ErrCampoInvalido, qual)
	}
	return nil
}
