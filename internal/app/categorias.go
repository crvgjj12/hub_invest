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

// TetoDePagina é o máximo de itens por página. O contrato publica 200 e a
// aplicação impõe o mesmo: contrato sem imposição é sugestão.
const TetoDePagina = 200

// Categoria é a visão de categoria usada pela API.
type Categoria struct {
	ID           uuid.UUID
	PaiID        *uuid.UUID
	Nome         string
	Tipo         string
	Natureza     string
	Cor          *string
	CriadaEm     time.Time
	AtualizadaEm time.Time
	// ExcluidaEm: lixeira. Só a exportação LGPD preenche.
	ExcluidaEm *time.Time
}

// CategoriaEntrada são os campos aceitos na criação.
type CategoriaEntrada struct {
	Nome     string
	Tipo     string
	Natureza string
	Cor      *string
	PaiID    *uuid.UUID
}

// CategoriaEdicao são os campos aceitos na edição.
//
// `LimparPai` existe porque `PaiID == nil` é ambíguo: não dá para distinguir
// "não mexer no pai" de "tirar o pai" só com ponteiro.
type CategoriaEdicao struct {
	Nome      *string
	Tipo      *string
	Natureza  *string
	Cor       *string
	PaiID     *uuid.UUID
	LimparPai bool
}

// CategoriasService implementa os casos de uso de categorias.
type CategoriasService struct {
	pool *pgxpool.Pool
}

// NovoCategoriasService cria o serviço.
func NovoCategoriasService(pool *pgxpool.Pool) *CategoriasService {
	return &CategoriasService{pool: pool}
}

// ListarCategorias devolve uma página de categorias.
//
// O cursor é opaco para o cliente: aqui ele é o par (nome, id) do último item.
// Ordenar por nome e desempatar por id dá ordem estável mesmo com nomes iguais,
// sem o salto que `offset` provoca quando algo é inserido no meio.
func (s *CategoriasService) ListarCategorias(ctx context.Context, userID string, pagina Pagina, filtros FiltrosCategoria) ([]Categoria, *ProximoCursor, error) {
	if err := validarLimiteExplicito(pagina.Limite); err != nil {
		return nil, nil, err
	}
	limite := normalizarLimite(pagina.Limite)

	cursorNome, cursorID, err := decodificarCursor(pagina.Cursor)
	if err != nil {
		return nil, nil, err
	}

	params := sqldb.ListCategoriesParams{
		CursorName: cursorNome,
		CursorID:   cursorID,
		Kind:       textoDe(filtros.Tipo),
		ParentID:   uuidDe(filtros.PaiID),
		// Uma linha a mais que o limite: se vier, é porque existe próxima página.
		Limite: int32(limite) + 1,
	}

	var saida []Categoria
	var proximo *ProximoCursor
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		linhas, err := sqldb.New(tx).ListCategories(ctx, params)
		if err != nil {
			return err
		}
		saida = make([]Categoria, 0, len(linhas))
		for _, l := range linhas {
			saida = append(saida, categoriaDeCampos(l.ID, l.ParentID, l.Name, l.Kind, l.Nature, l.Color, l.CreatedAt, l.UpdatedAt))
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	if len(saida) > limite {
		saida = saida[:limite]
		ultimo := saida[len(saida)-1]
		c := codificarCursor(ultimo.Nome, ultimo.ID)
		proximo = &ProximoCursor{Cursor: c, TemMais: true}
	}
	return saida, proximo, nil
}

// ObterCategoria devolve uma categoria pelo id.
func (s *CategoriasService) ObterCategoria(ctx context.Context, userID string, id uuid.UUID) (*Categoria, error) {
	var saida *Categoria
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		l, err := sqldb.New(tx).GetCategory(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}
		c := categoriaDeCampos(l.ID, l.ParentID, l.Name, l.Kind, l.Nature, l.Color, l.CreatedAt, l.UpdatedAt)
		saida = &c
		return nil
	})
	return saida, err
}

// CriarCategoria valida e cria a categoria.
func (s *CategoriasService) CriarCategoria(ctx context.Context, userID string, in CategoriaEntrada) (*Categoria, error) {
	if err := validarCategoriaEntrada(in); err != nil {
		return nil, err
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}

	var saida *Categoria
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		// Pai tem que existir e ser do mesmo usuário (a FK composta garante o
		// segundo; a mensagem melhor vem daqui).
		if in.PaiID != nil {
			if _, err := q.GetCategory(ctx, *in.PaiID); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return fmt.Errorf("%w: categoria pai não encontrada", ErrCampoInvalido)
				}
				return err
			}
		}

		l, err := q.CreateCategory(ctx, sqldb.CreateCategoryParams{
			UserID:   uid,
			ParentID: uuidDe(in.PaiID),
			Name:     in.Nome,
			Kind:     in.Tipo,
			Nature:   in.Natureza,
			Color:    textoDe(in.Cor),
		})
		if err != nil {
			return classificarErroBanco(err, camposDeCategoria())
		}
		c := categoriaDeCampos(l.ID, l.ParentID, l.Name, l.Kind, l.Nature, l.Color, l.CreatedAt, l.UpdatedAt)
		saida = &c
		return nil
	})
	return saida, err
}

// EditarCategoria aplica só os campos enviados e recusa ciclo.
func (s *CategoriasService) EditarCategoria(ctx context.Context, userID string, id uuid.UUID, in CategoriaEdicao) (*Categoria, error) {
	if err := validarCategoriaEdicao(in); err != nil {
		return nil, err
	}

	var saida *Categoria
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)

		// Se está trocando o pai, confere que o novo pai não é descendente
		// desta categoria — senão a cadeia vira laço e a listagem não termina.
		if in.PaiID != nil {
			if *in.PaiID == id {
				return fmt.Errorf("%w: categoria não pode ser pai de si mesma", ErrCampoInvalido)
			}
			if _, err := q.GetCategory(ctx, *in.PaiID); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return fmt.Errorf("%w: categoria pai não encontrada", ErrCampoInvalido)
				}
				return err
			}
			temCiclo, err := q.CategoryTemCiclo(ctx, sqldb.CategoryTemCicloParams{
				Filha:   id,
				NovoPai: *in.PaiID,
			})
			if err != nil {
				return err
			}
			if temCiclo {
				return fmt.Errorf("%w: o novo pai é descendente desta categoria", ErrCampoInvalido)
			}
		}

		params := sqldb.UpdateCategoryParams{
			ID:        id,
			LimparPai: pgtype.Bool{Bool: in.LimparPai, Valid: true},
		}
		if in.Nome != nil {
			params.Name = pgtype.Text{String: *in.Nome, Valid: true}
		}
		if in.Tipo != nil {
			params.Kind = pgtype.Text{String: *in.Tipo, Valid: true}
		}
		if in.Natureza != nil {
			params.Nature = pgtype.Text{String: *in.Natureza, Valid: true}
		}
		if in.Cor != nil {
			params.Color = pgtype.Text{String: *in.Cor, Valid: true}
		}
		if in.PaiID != nil && !in.LimparPai {
			params.ParentID = uuidDe(in.PaiID)
		}

		l, err := q.UpdateCategory(ctx, params)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return classificarErroBanco(err, camposDeCategoria())
		}
		c := categoriaDeCampos(l.ID, l.ParentID, l.Name, l.Kind, l.Nature, l.Color, l.CreatedAt, l.UpdatedAt)
		saida = &c
		return nil
	})
	return saida, err
}

// ExcluirCategoria faz soft delete, recusando se houver filha ativa: filha
// órfã de pai visível quebra o relatório por categoria.
func (s *CategoriasService) ExcluirCategoria(ctx context.Context, userID string, id uuid.UUID) error {
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)

		filhas, err := q.ContarFilhasDaCategoria(ctx, uuidDe(&id))
		if err != nil {
			return err
		}
		if filhas > 0 {
			return fmt.Errorf("%w: categoria tem subcategoria ativa", ErrConflito)
		}

		n, err := q.SoftDeleteCategory(ctx, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNaoEncontrado
		}
		return nil
	})
}

// validarCategoriaEntrada aplica as regras antes do banco.
func validarCategoriaEntrada(in CategoriaEntrada) error {
	if len(in.Nome) == 0 || len(in.Nome) > 80 {
		return fmt.Errorf("%w: nome deve ter de 1 a 80 caracteres", ErrCampoInvalido)
	}
	if in.Tipo != "income" && in.Tipo != "expense" {
		return fmt.Errorf("%w: tipo deve ser income ou expense", ErrCampoInvalido)
	}
	if in.Natureza != "fixed" && in.Natureza != "variable" {
		return fmt.Errorf("%w: natureza deve ser fixed ou variable", ErrCampoInvalido)
	}
	if in.Cor != nil && !corValida(*in.Cor) {
		return fmt.Errorf("%w: cor deve ser #RRGGBB", ErrCampoInvalido)
	}
	return nil
}

func validarCategoriaEdicao(in CategoriaEdicao) error {
	if in.Nome != nil && (*in.Nome == "" || len(*in.Nome) > 80) {
		return fmt.Errorf("%w: nome deve ter de 1 a 80 caracteres", ErrCampoInvalido)
	}
	if in.Tipo != nil && *in.Tipo != "income" && *in.Tipo != "expense" {
		return fmt.Errorf("%w: tipo deve ser income ou expense", ErrCampoInvalido)
	}
	if in.Natureza != nil && *in.Natureza != "fixed" && *in.Natureza != "variable" {
		return fmt.Errorf("%w: natureza deve ser fixed ou variable", ErrCampoInvalido)
	}
	if in.Cor != nil && *in.Cor != "" && !corValida(*in.Cor) {
		return fmt.Errorf("%w: cor deve ser #RRGGBB", ErrCampoInvalido)
	}
	return nil
}

func corValida(c string) bool {
	if len(c) != 7 || c[0] != '#' {
		return false
	}
	for i := 1; i < 7; i++ {
		ch := c[i]
		ehHex := (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
		if !ehHex {
			return false
		}
	}
	return true
}

// categoriaDeCampos converte os campos comuns das três linhas de categoria
// (list, get, create, update). As linhas do sqlc têm os mesmos campos, mas
// tipos distintos; converter por campo evita quatro funções iguais.
func categoriaDeCampos(
	id uuid.UUID,
	paiID pgtype.UUID,
	nome, tipo, natureza string,
	cor pgtype.Text,
	criada, atualizada time.Time,
) Categoria {
	c := Categoria{
		ID:           id,
		Nome:         nome,
		Tipo:         tipo,
		Natureza:     natureza,
		Cor:          textoParaPtr(cor),
		CriadaEm:     criada,
		AtualizadaEm: atualizada,
	}
	if paiID.Valid {
		pai := uuid.UUID(paiID.Bytes)
		c.PaiID = &pai
	}
	return c
}

func uuidDe(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func textoDe(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}
