package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// ErrCentroDuplicado: já existe centro de custo ativo com o mesmo nome (R4).
var ErrCentroDuplicado = errors.New("centro de custo duplicado")

// CentroDeCusto é a visão de centro de custo usada pela API.
type CentroDeCusto struct {
	ID           uuid.UUID
	Nome         string
	CriadoEm     time.Time
	AtualizadoEm time.Time
}

// CentrosService implementa centros de custo e a lista de tags (R3, R4).
// Quem filtra por usuário é a RLS.
type CentrosService struct {
	pool *pgxpool.Pool
}

// NovoCentrosService cria o serviço.
func NovoCentrosService(pool *pgxpool.Pool) *CentrosService {
	return &CentrosService{pool: pool}
}

// ListarCentros devolve os centros ativos, em ordem de nome.
func (s *CentrosService) ListarCentros(ctx context.Context, userID string) ([]CentroDeCusto, error) {
	saida := []CentroDeCusto{}
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		linhas, err := sqldb.New(tx).ListCostCenters(ctx)
		if err != nil {
			return err
		}
		for _, l := range linhas {
			saida = append(saida, CentroDeCusto{ID: l.ID, Nome: l.Name, CriadoEm: l.CreatedAt, AtualizadoEm: l.UpdatedAt})
		}
		return nil
	})
	return saida, err
}

// CriarCentro valida o nome e cria o centro.
func (s *CentrosService) CriarCentro(ctx context.Context, userID, nome string) (*CentroDeCusto, error) {
	nome, err := nomeDeCentro(nome)
	if err != nil {
		return nil, err
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}
	var saida *CentroDeCusto
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		l, err := sqldb.New(tx).CreateCostCenter(ctx, sqldb.CreateCostCenterParams{UserID: uid, Name: nome})
		if err != nil {
			return erroDeCentro(err)
		}
		saida = &CentroDeCusto{ID: l.ID, Nome: l.Name, CriadoEm: l.CreatedAt, AtualizadoEm: l.UpdatedAt}
		return nil
	})
	return saida, err
}

// RenomearCentro troca o nome de um centro ativo do usuário.
func (s *CentrosService) RenomearCentro(ctx context.Context, userID string, id uuid.UUID, nome string) (*CentroDeCusto, error) {
	nome, err := nomeDeCentro(nome)
	if err != nil {
		return nil, err
	}
	var saida *CentroDeCusto
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		l, err := sqldb.New(tx).UpdateCostCenter(ctx, sqldb.UpdateCostCenterParams{ID: id, Name: nome})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		}
		if err != nil {
			return erroDeCentro(err)
		}
		saida = &CentroDeCusto{ID: l.ID, Nome: l.Name, CriadoEm: l.CreatedAt, AtualizadoEm: l.UpdatedAt}
		return nil
	})
	return saida, err
}

// ArquivarCentro tira o centro da lista sem apagar os lançamentos dele.
func (s *CentrosService) ArquivarCentro(ctx context.Context, userID string, id uuid.UUID) error {
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		n, err := sqldb.New(tx).ArchiveCostCenter(ctx, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNaoEncontrado
		}
		return nil
	})
}

// ListarTags devolve as tags do usuário, já normalizadas.
func (s *CentrosService) ListarTags(ctx context.Context, userID string) ([]TagDeLancamento, error) {
	saida := []TagDeLancamento{}
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		linhas, err := sqldb.New(tx).ListTags(ctx)
		if err != nil {
			return err
		}
		for _, l := range linhas {
			saida = append(saida, TagDeLancamento{ID: l.ID, Nome: l.Name})
		}
		return nil
	})
	return saida, err
}

// TagDeLancamento é uma tag do usuário.
type TagDeLancamento struct {
	ID   uuid.UUID
	Nome string
}

func nomeDeCentro(nome string) (string, error) {
	nome = strings.TrimSpace(nome)
	if n := utf8.RuneCountInString(nome); n < 1 || n > 60 {
		return "", fmt.Errorf("%w: nome deve ter de 1 a 60 caracteres", ErrCampoInvalido)
	}
	return nome, nil
}

func erroDeCentro(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrCentroDuplicado
	}
	return classificarErroBanco(err, nil)
}
