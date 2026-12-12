package app

import (
	"context"
	"errors"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

const maxObservacaoRunes = 2000

// Opcional diferencia campo ausente de presente-nulo na edição (HX1-04b).
type Opcional[T any] struct {
	Presente bool
	Valor    *T
}

// ParteDivisao representa uma fatia de divisão por categoria na camada de app.
type ParteDivisao struct {
	CategoriaID uuid.UUID
	Valor       int64
}

// ErroDeValidacao representa erro de regra de lançamentos+ com código e campo
// fixos, sem repetir texto do usuário (R8).
type ErroDeValidacao struct {
	Codigo   string
	Campo    string
	Mensagem string
}

func (e *ErroDeValidacao) Error() string {
	return e.Mensagem
}

func errValidacao(codigo, campo, msg string) error {
	return &ErroDeValidacao{Codigo: codigo, Campo: campo, Mensagem: msg}
}

func validarObservacao(obs *string) (*string, error) {
	if obs == nil {
		return nil, nil
	}
	if utf8.RuneCountInString(*obs) > maxObservacaoRunes {
		return nil, errValidacao("observacao_longa", "notes", "observação excede o limite de 2000 caracteres")
	}
	if *obs == "" {
		return nil, nil
	}
	v := *obs
	return &v, nil
}

func validarNecessidadeApp(nec *string) (*string, error) {
	if err := domain.ValidarNecessidade(nec); err != nil {
		return nil, errValidacao("necessidade_invalida", "necessity", "necessidade deve ser essencial ou superfluo")
	}
	return nec, nil
}

func normalizarTagsApp(tags []string) ([]string, error) {
	if len(tags) == 0 {
		return []string{}, nil
	}
	norm, err := domain.NormalizarTags(tags)
	if err != nil {
		return nil, errValidacao("tag_invalida", "tags", "tags inválidas ou acima do limite permitido")
	}
	return norm, nil
}

func validarDivisaoApp(tipo string, total int64, temCategoria bool, partes []ParteDivisao) error {
	if tipo == "transfer" {
		return errValidacao("divisao_soma_diferente", "splits", "transferência não pode ser dividida")
	}
	if temCategoria {
		return errValidacao("divisao_soma_diferente", "splits", "não informe categoria junto com divisão")
	}
	domPartes := make([]domain.Parte, len(partes))
	for i, p := range partes {
		domPartes[i] = domain.Parte{CategoriaID: p.CategoriaID, Valor: domain.Cents(p.Valor)}
	}
	if err := domain.ValidarDivisao(domain.Cents(total), domPartes); err != nil {
		return errValidacao("divisao_soma_diferente", "splits", "divisão inválida ou soma diferente do total")
	}
	return nil
}

func validarCentroAtivo(ctx context.Context, q *sqldb.Queries, centroID *uuid.UUID) error {
	if centroID == nil {
		return nil
	}
	if _, err := q.GetActiveCostCenter(ctx, *centroID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		}
		return err
	}
	return nil
}

func gravarTagsTx(ctx context.Context, q *sqldb.Queries, uid, txID uuid.UUID, tags []string) error {
	if _, err := q.DeleteTransactionTags(ctx, txID); err != nil {
		return err
	}
	for _, nome := range tags {
		tagRow, err := q.EnsureTag(ctx, sqldb.EnsureTagParams{
			UserID: uid,
			Name:   nome,
		})
		if err != nil {
			return err
		}
		if err := q.InsertTransactionTag(ctx, sqldb.InsertTransactionTagParams{
			TransactionID: txID,
			TagID:         tagRow.ID,
			UserID:        uid,
		}); err != nil {
			return err
		}
	}
	return nil
}

func gravarSplitsTx(ctx context.Context, q *sqldb.Queries, uid, txID uuid.UUID, partes []ParteDivisao) error {
	if _, err := q.ClearTransactionCategory(ctx, txID); err != nil {
		return err
	}
	if _, err := q.DeleteTransactionSplits(ctx, txID); err != nil {
		return err
	}
	for _, p := range partes {
		if _, err := q.GetCategory(ctx, p.CategoriaID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNaoEncontrado
			}
			return err
		}
		if err := q.InsertTransactionSplit(ctx, sqldb.InsertTransactionSplitParams{
			TransactionID: txID,
			UserID:        uid,
			CategoryID:    p.CategoriaID,
			Amount:        p.Valor,
		}); err != nil {
			return classificarErroBanco(err, camposDeTransacao())
		}
	}
	return nil
}

func completarLancamentos(ctx context.Context, q *sqldb.Queries, lista []*Transacao) error {
	if len(lista) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(lista))
	porID := make(map[uuid.UUID]*Transacao, len(lista))
	for i, t := range lista {
		ids[i] = t.ID
		porID[t.ID] = t
	}

	campos, err := q.ListLancamentoCampos(ctx, ids)
	if err != nil {
		return err
	}
	for _, c := range campos {
		t := porID[c.ID]
		if t == nil {
			continue
		}
		if c.Notes.Valid {
			v := c.Notes.String
			t.Observacao = &v
		}
		if c.Necessity.Valid {
			v := c.Necessity.String
			t.Necessidade = &v
		}
		t.CentroID = ptrUUID(c.CostCenterID)
	}

	tags, err := q.ListTagsDeLancamentos(ctx, ids)
	if err != nil {
		return err
	}
	for _, row := range tags {
		if t := porID[row.TransactionID]; t != nil {
			t.Tags = append(t.Tags, row.Name)
			t.TagsDetalhe = append(t.TagsDetalhe, TagLancamento{ID: row.ID, Nome: row.Name})
		}
	}

	splits, err := q.ListSplitsDeLancamentos(ctx, ids)
	if err != nil {
		return err
	}
	for _, row := range splits {
		if t := porID[row.TransactionID]; t != nil {
			t.Divisao = append(t.Divisao, ParteDivisao{
				CategoriaID: row.CategoryID,
				Valor:       row.Amount,
			})
		}
	}
	return nil
}

func textoPgLimpo(s *string) pgtype.Text {
	if s == nil || *s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}
