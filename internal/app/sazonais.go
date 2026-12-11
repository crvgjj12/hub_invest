package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// DespesaSazonal é uma despesa esporádica dividida em provisões mensais (HX3).
type DespesaSazonal struct {
	ID          uuid.UUID
	Nome        string
	CategoriaID uuid.UUID
	Valor       int64
	Inicio      string
	Vencimento  string
}

// DespesaSazonalEntrada é o corpo aceito na criação.
type DespesaSazonalEntrada struct {
	Nome        string
	CategoriaID uuid.UUID
	Valor       int64
	Inicio      string
	Vencimento  string
}

// DespesaSazonalEdicao são os campos aceitos na edição (nil não mexe).
type DespesaSazonalEdicao struct {
	Nome        *string
	CategoriaID *uuid.UUID
	Valor       *int64
	Inicio      *string
	Vencimento  *string
}

// SazonaisService implementa o CRUD das despesas sazonais (HX3-05).
type SazonaisService struct {
	pool *pgxpool.Pool
}

// NovoSazonaisService cria o serviço com o pool do banco.
func NovoSazonaisService(pool *pgxpool.Pool) *SazonaisService {
	return &SazonaisService{pool: pool}
}

// ListarSazonais devolve uma página ordenada por (nome, id).
func (s *SazonaisService) ListarSazonais(ctx context.Context, userID string, pagina Pagina) ([]DespesaSazonal, *ProximoCursor, error) {
	if err := validarLimiteExplicito(pagina.Limite); err != nil {
		return nil, nil, err
	}
	limite := normalizarLimite(pagina.Limite)
	cursorNome, cursorID, err := decodificarCursor(pagina.Cursor)
	if err != nil {
		return nil, nil, err
	}

	var saida []DespesaSazonal
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		linhas, err := sqldb.New(tx).ListSeasonalExpenses(ctx, sqldb.ListSeasonalExpensesParams{
			CursorName: cursorNome,
			CursorID:   cursorID,
			Limite:     int32(limite) + 1,
		})
		if err != nil {
			return err
		}
		saida = make([]DespesaSazonal, 0, len(linhas))
		for _, l := range linhas {
			saida = append(saida, despesaDeLinha(l.ID, l.Name, l.CategoryID, l.Amount, l.Inicio, l.Vencimento))
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	var proximo *ProximoCursor
	if len(saida) > limite {
		saida = saida[:limite]
		ultimo := saida[len(saida)-1]
		proximo = &ProximoCursor{Cursor: codificarCursor(ultimo.Nome, ultimo.ID), TemMais: true}
	}
	return saida, proximo, nil
}

// ObterSazonal devolve uma despesa sazonal pelo id.
func (s *SazonaisService) ObterSazonal(ctx context.Context, userID string, id uuid.UUID) (*DespesaSazonal, error) {
	var saida *DespesaSazonal
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		l, err := sqldb.New(tx).GetSeasonalExpense(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		}
		if err != nil {
			return err
		}
		d := despesaDeLinha(l.ID, l.Name, l.CategoryID, l.Amount, l.Inicio, l.Vencimento)
		saida = &d
		return nil
	})
	return saida, err
}

// CriarSazonal cria uma despesa sazonal (R7 da HX3-00).
func (s *SazonaisService) CriarSazonal(ctx context.Context, userID string, in DespesaSazonalEntrada) (*DespesaSazonal, error) {
	nome, err := validarNomeSazonal(in.Nome)
	if err != nil {
		return nil, err
	}
	if err := validarSazonal(in.Valor, in.Inicio, in.Vencimento); err != nil {
		return nil, err
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}

	var saida *DespesaSazonal
	err = store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if err := exigirCategoriaDeDespesa(ctx, q, in.CategoriaID); err != nil {
			return err
		}
		l, err := q.CreateSeasonalExpense(ctx, sqldb.CreateSeasonalExpenseParams{
			UserID: uid, Name: nome, CategoryID: in.CategoriaID,
			Amount: in.Valor, Inicio: in.Inicio, Vencimento: in.Vencimento,
		})
		if err != nil {
			return classificarErroBanco(err, map[string]string{"category": "categoryId"})
		}
		d := despesaDeLinha(l.ID, l.Name, l.CategoryID, l.Amount, l.Inicio, l.Vencimento)
		saida = &d
		return nil
	})
	return saida, err
}

// EditarSazonal aplica só os campos enviados (nil não mexe).
func (s *SazonaisService) EditarSazonal(ctx context.Context, userID string, id uuid.UUID, in DespesaSazonalEdicao) (*DespesaSazonal, error) {
	var saida *DespesaSazonal
	err := store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		atual, err := q.GetSeasonalExpense(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		}
		if err != nil {
			return err
		}

		// Valida o estado final, não só o campo enviado.
		params := sqldb.UpdateSeasonalExpenseParams{ID: id}
		nome := atual.Name
		if in.Nome != nil {
			if nome, err = validarNomeSazonal(*in.Nome); err != nil {
				return err
			}
			params.Name = textoPg(&nome)
		}
		categoria := atual.CategoryID
		if in.CategoriaID != nil {
			categoria = *in.CategoriaID
			params.CategoryID = uuidPg(&categoria)
		}
		valor := atual.Amount
		if in.Valor != nil {
			valor = *in.Valor
			params.Amount = pgtype.Int8{Int64: valor, Valid: true}
		}
		inicio, vencimento := atual.Inicio, atual.Vencimento
		if in.Inicio != nil {
			inicio = *in.Inicio
			params.Inicio = textoPg(&inicio)
		}
		if in.Vencimento != nil {
			vencimento = *in.Vencimento
			params.Vencimento = textoPg(&vencimento)
		}
		if err := validarSazonal(valor, inicio, vencimento); err != nil {
			return err
		}
		if err := exigirCategoriaDeDespesa(ctx, q, categoria); err != nil {
			return err
		}

		l, err := q.UpdateSeasonalExpense(ctx, params)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		}
		if err != nil {
			return classificarErroBanco(err, map[string]string{"category": "categoryId"})
		}
		d := despesaDeLinha(l.ID, l.Name, l.CategoryID, l.Amount, l.Inicio, l.Vencimento)
		saida = &d
		return nil
	})
	return saida, err
}

// ExcluirSazonal faz o soft delete (R8); a despesa some das listas e do mês.
func (s *SazonaisService) ExcluirSazonal(ctx context.Context, userID string, id uuid.UUID) error {
	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		n, err := sqldb.New(tx).SoftDeleteSeasonalExpense(ctx, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNaoEncontrado
		}
		return nil
	})
}

func despesaDeLinha(id uuid.UUID, nome string, categoria uuid.UUID, valor int64, inicio, vencimento string) DespesaSazonal {
	return DespesaSazonal{
		ID: id, Nome: nome, CategoriaID: categoria,
		Valor: valor, Inicio: inicio, Vencimento: vencimento,
	}
}

func validarNomeSazonal(nome string) (string, error) {
	nome = strings.TrimSpace(nome)
	if n := utf8.RuneCountInString(nome); n < 1 || n > 80 {
		return "", fmt.Errorf("%w: nome deve ter de 1 a 80 caracteres", ErrCampoInvalido)
	}
	return nome, nil
}

func validarSazonal(valor int64, inicio, vencimento string) error {
	if valor < 1 || valor > maxOrcamento {
		return fmt.Errorf("%w: valor fora de 1..%d", ErrCampoInvalido, maxOrcamento)
	}
	if err := validarCompetencia(inicio); err != nil {
		return err
	}
	if err := validarCompetencia(vencimento); err != nil {
		return err
	}
	if inicio > vencimento {
		return fmt.Errorf("%w: início depois do vencimento", ErrCampoInvalido)
	}
	return nil
}
