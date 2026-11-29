// Package app contém os casos de uso: orquestra domínio, banco e regras de
// negócio, sem saber de HTTP nem de SQL concreto.
//
// A camada existe para uma coisa: um handler não decide nada além de
// "traduzir HTTP para chamada". Toda regra vive aqui, para ser testável sem
// subir servidor.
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

	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// Erros de aplicação. Os handlers traduzem para HTTP; o domínio não conhece
// código de status.
var (
	ErrNaoEncontrado = errors.New("não encontrado")
	ErrCampoInvalido = errors.New("campo inválido")
	ErrConflito      = errors.New("conflito")
)

// limiarJSSeguro é o maior inteiro que o JavaScript representa sem perder
// precisão (2^53-1). O banco aplica o mesmo limite.
const limiarJSSeguro int64 = 9007199254740991

// ContasService implementa os casos de uso de contas.
type ContasService struct {
	pool *pgxpool.Pool
}

// NovoContasService cria o serviço com o pool do banco.
func NovoContasService(pool *pgxpool.Pool) *ContasService {
	return &ContasService{pool: pool}
}

// Conta é a visão de conta usada pela API.
type Conta struct {
	ID           uuid.UUID
	Nome         string
	Tipo         string
	Instituicao  *string
	SaldoInicial int64
	Arquivada    bool
	CriadaEm     time.Time
	AtualizadaEm time.Time
}

// ContaEntrada são os campos aceitos na criação.
//
// Tipo próprio e explícito: nunca aceitar a struct do banco no handler, que
// abriria a porta para mass assignment.
type ContaEntrada struct {
	Nome         string
	Tipo         string
	Instituicao  *string
	SaldoInicial int64
}

// ContaEdicao são os campos aceitos na edição. Nil significa "não mexer".
type ContaEdicao struct {
	Nome         *string
	Tipo         *string
	Instituicao  *string
	SaldoInicial *int64
	Arquivada    *bool
}

// ListarContas devolve uma página de contas.
//
// Mesma paginação de categorias: cursor sobre (nome, id), ordem estável.
func (s *ContasService) ListarContas(ctx context.Context, userID string, pagina Pagina, filtros FiltrosConta) ([]Conta, *ProximoCursor, error) {
	if err := validarLimiteExplicito(pagina.Limite); err != nil {
		return nil, nil, err
	}
	limite := normalizarLimite(pagina.Limite)

	cursorNome, cursorID, err := decodificarCursor(pagina.Cursor)
	if err != nil {
		return nil, nil, err
	}

	params := sqldb.ListAccountsParams{
		CursorName: cursorNome,
		CursorID:   cursorID,
		Limite:     int32(limite) + 1, // uma a mais revela se há próxima página
	}
	if filtros.Arquivada != nil {
		params.Archived = pgtype.Bool{Bool: *filtros.Arquivada, Valid: true}
	}

	var saida []Conta
	var proximo *ProximoCursor
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		linhas, err := sqldb.New(tx).ListAccounts(ctx, params)
		if err != nil {
			return err
		}
		saida = make([]Conta, 0, len(linhas))
		for _, l := range linhas {
			saida = append(saida, Conta{
				ID:           l.ID,
				Nome:         l.Name,
				Tipo:         l.Kind,
				Instituicao:  textoParaPtr(l.Institution),
				SaldoInicial: l.OpeningBalance,
				Arquivada:    l.Archived,
				CriadaEm:     l.CreatedAt,
				AtualizadaEm: l.UpdatedAt,
			})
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

// ObterConta devolve uma conta pelo id.
func (s *ContasService) ObterConta(ctx context.Context, userID string, id uuid.UUID) (*Conta, error) {
	var saida *Conta
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		l, err := sqldb.New(tx).GetAccount(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}
		c := Conta{
			ID:           l.ID,
			Nome:         l.Name,
			Tipo:         l.Kind,
			Instituicao:  textoParaPtr(l.Institution),
			SaldoInicial: l.OpeningBalance,
			Arquivada:    l.Archived,
			CriadaEm:     l.CreatedAt,
			AtualizadaEm: l.UpdatedAt,
		}
		saida = &c
		return nil
	})
	return saida, err
}

// CriarConta valida e cria a conta.
func (s *ContasService) CriarConta(ctx context.Context, userID string, in ContaEntrada) (*Conta, error) {
	if err := validarContaEntrada(in); err != nil {
		return nil, err
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}

	var saida *Conta
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		l, err := sqldb.New(tx).CreateAccount(ctx, sqldb.CreateAccountParams{
			UserID:         uid,
			Name:           in.Nome,
			Kind:           in.Tipo,
			Institution:    ptrParaTexto(in.Instituicao),
			OpeningBalance: in.SaldoInicial,
		})
		if err != nil {
			return classificarErroBanco(err, camposDeConta())
		}
		c := Conta{
			ID:           l.ID,
			Nome:         l.Name,
			Tipo:         l.Kind,
			Instituicao:  textoParaPtr(l.Institution),
			SaldoInicial: l.OpeningBalance,
			Arquivada:    l.Archived,
			CriadaEm:     l.CreatedAt,
			AtualizadaEm: l.UpdatedAt,
		}
		saida = &c
		return nil
	})
	return saida, err
}

// EditarConta aplica só os campos enviados.
func (s *ContasService) EditarConta(ctx context.Context, userID string, id uuid.UUID, in ContaEdicao) (*Conta, error) {
	if err := validarContaEdicao(in); err != nil {
		return nil, err
	}

	var saida *Conta
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		params := sqldb.UpdateAccountParams{ID: id}
		if in.Nome != nil {
			params.Name = pgtype.Text{String: *in.Nome, Valid: true}
		}
		if in.Tipo != nil {
			params.Kind = pgtype.Text{String: *in.Tipo, Valid: true}
		}
		if in.Instituicao != nil {
			params.Institution = pgtype.Text{String: *in.Instituicao, Valid: true}
		}
		if in.SaldoInicial != nil {
			params.OpeningBalance = pgtype.Int8{Int64: *in.SaldoInicial, Valid: true}
		}
		if in.Arquivada != nil {
			params.Archived = pgtype.Bool{Bool: *in.Arquivada, Valid: true}
		}

		l, err := sqldb.New(tx).UpdateAccount(ctx, params)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return classificarErroBanco(err, camposDeConta())
		}
		c := Conta{
			ID:           l.ID,
			Nome:         l.Name,
			Tipo:         l.Kind,
			Instituicao:  textoParaPtr(l.Institution),
			SaldoInicial: l.OpeningBalance,
			Arquivada:    l.Archived,
			CriadaEm:     l.CreatedAt,
			AtualizadaEm: l.UpdatedAt,
		}
		saida = &c
		return nil
	})
	return saida, err
}

// ExcluirConta faz soft delete. O histórico continua vivo: transações que
// apontam para ela permanecem e o relatório do passado não muda.
func (s *ContasService) ExcluirConta(ctx context.Context, userID string, id uuid.UUID) error {
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		n, err := sqldb.New(tx).SoftDeleteAccount(ctx, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNaoEncontrado
		}
		return nil
	})
}

// SaldoDaConta devolve o saldo calculado, nunca gravado.
func (s *ContasService) SaldoDaConta(ctx context.Context, userID string, id uuid.UUID) (int64, error) {
	var saldo int64
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		l, err := sqldb.New(tx).GetAccount(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}
		// O saldo parte do inicial e recebe o efeito das transações.
		v, err := sqldb.New(tx).AccountBalance(ctx, pgtype.UUID{Bytes: l.ID, Valid: true})
		if err != nil {
			return err
		}
		saldo = l.OpeningBalance + v
		return nil
	})
	return saldo, err
}

// validarContaEntrada aplica as regras que o banco também aplica, mas com
// mensagem melhor. O banco é a última defesa, não a primeira.
func validarContaEntrada(in ContaEntrada) error {
	if len(in.Nome) == 0 || len(in.Nome) > 120 {
		return fmt.Errorf("%w: nome deve ter de 1 a 120 caracteres", ErrCampoInvalido)
	}
	if !tipoDeContaValido(in.Tipo) {
		return fmt.Errorf("%w: tipo %q", ErrCampoInvalido, in.Tipo)
	}
	if in.Instituicao != nil && len(*in.Instituicao) > 120 {
		return fmt.Errorf("%w: instituição com mais de 120 caracteres", ErrCampoInvalido)
	}
	if in.SaldoInicial < -limiarJSSeguro || in.SaldoInicial > limiarJSSeguro {
		return fmt.Errorf("%w: saldo fora do inteiro seguro", ErrCampoInvalido)
	}
	return nil
}

func validarContaEdicao(in ContaEdicao) error {
	if in.Nome != nil && (*in.Nome == "" || len(*in.Nome) > 120) {
		return fmt.Errorf("%w: nome deve ter de 1 a 120 caracteres", ErrCampoInvalido)
	}
	if in.Tipo != nil && !tipoDeContaValido(*in.Tipo) {
		return fmt.Errorf("%w: tipo %q", ErrCampoInvalido, *in.Tipo)
	}
	if in.Instituicao != nil && len(*in.Instituicao) > 120 {
		return fmt.Errorf("%w: instituição com mais de 120 caracteres", ErrCampoInvalido)
	}
	if in.SaldoInicial != nil && (*in.SaldoInicial < -limiarJSSeguro || *in.SaldoInicial > limiarJSSeguro) {
		return fmt.Errorf("%w: saldo fora do inteiro seguro", ErrCampoInvalido)
	}
	return nil
}

func tipoDeContaValido(t string) bool {
	switch t {
	case "checking", "savings", "cash", "investment", "other":
		return true
	}
	return false
}

func textoParaPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	v := t.String
	return &v
}

func ptrParaTexto(s *string) pgtype.Text {
	if s == nil || *s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}
