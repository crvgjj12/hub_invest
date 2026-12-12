package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// LotePatch é o que o `op: update` do lote pode mudar (R6). Campo ausente não
// muda nada; Centro e Necessidade presentes e nulos limpam o campo.
type LotePatch struct {
	CategoriaID  *uuid.UUID
	CentroID     Opcional[uuid.UUID]
	Necessidade  Opcional[string]
	AdicionaTags []string
	RemoveTags   []string
}

// Lote é a edição ou exclusão de vários lançamentos, tudo ou nada.
type Lote struct {
	IDs     []uuid.UUID
	Excluir bool
	Patch   *LotePatch
}

// ErroDeLote diz quais ids reprovaram o lote. Ausentes junta "não existe" e
// "é de outra pessoa", de propósito: a API não é oráculo de existência.
type ErroDeLote struct {
	Ausentes []uuid.UUID
	Regra    []uuid.UUID
}

func (e *ErroDeLote) Error() string { return "lote recusado" }

// AlterarEmLote aplica o lote em uma única transação: qualquer id com problema
// desfaz tudo.
func (s *TransacoesService) AlterarEmLote(ctx context.Context, userID string, lote Lote) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("%w: user_id", ErrCampoInvalido)
	}
	if err := domain.ValidarLote(lote.IDs); err != nil {
		return errValidacao("lote_invalido", "ids", "informe de 1 a 200 ids, sem repetir")
	}
	if lote.Excluir && lote.Patch != nil {
		return errValidacao("lote_invalido", "patch", "exclusão não aceita patch")
	}

	var patch LotePatch
	var adiciona, remove []string
	if lote.Patch != nil {
		patch = *lote.Patch
		if patch.Necessidade.Presente {
			if _, err := validarNecessidadeApp(patch.Necessidade.Valor); err != nil {
				return err
			}
		}
		if adiciona, err = normalizarTagsApp(patch.AdicionaTags); err != nil {
			return err
		}
		if remove, err = normalizarTagsApp(patch.RemoveTags); err != nil {
			return err
		}
	}

	// A ordem fixa das travas evita que dois lotes se travem mutuamente.
	ids := slices.Clone(lote.IDs)
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })

	return store.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		q := sqldb.New(tx)

		var ausentes, divididos []uuid.UUID
		atuais := make([]sqldb.GetTransactionForUpdateRow, 0, len(ids))
		for _, id := range ids {
			atual, err := q.GetTransactionForUpdate(ctx, id)
			if errors.Is(err, pgx.ErrNoRows) {
				ausentes = append(ausentes, id)
				continue
			}
			if err != nil {
				return err
			}
			atuais = append(atuais, atual)
			if patch.CategoriaID != nil {
				partes, err := q.ListTransactionSplits(ctx, id)
				if err != nil {
					return err
				}
				if len(partes) > 0 {
					divididos = append(divididos, id)
				}
			}
		}
		if len(ausentes) > 0 {
			return &ErroDeLote{Ausentes: ausentes}
		}
		if len(divididos) > 0 {
			return &ErroDeLote{Regra: divididos}
		}

		if lote.Excluir {
			for _, id := range ids {
				if _, err := q.SoftDeleteTransaction(ctx, id); err != nil {
					return err
				}
			}
			return nil
		}

		if patch.CentroID.Presente {
			if err := validarCentroAtivo(ctx, q, patch.CentroID.Valor); err != nil {
				return err
			}
		}
		for _, atual := range atuais {
			if err := aplicarPatchDoLote(ctx, q, uid, atual, patch, adiciona, remove); err != nil {
				return err
			}
		}
		return nil
	})
}

func aplicarPatchDoLote(ctx context.Context, q *sqldb.Queries, uid uuid.UUID, atual sqldb.GetTransactionForUpdateRow, patch LotePatch, adiciona, remove []string) error {
	id := atual.ID
	if patch.CategoriaID != nil {
		// R5: trocar a categoria registra a correção, como na edição simples.
		antiga := ptrUUID(atual.CategoryID)
		if (antiga == nil || *antiga != *patch.CategoriaID) && atual.Description.Valid {
			if padrao := padraoDeDescricao(atual.Description.String); len([]rune(padrao)) >= 3 {
				if _, err := q.UpsertCategoryCorrection(ctx, sqldb.UpsertCategoryCorrectionParams{
					UserID: uid, PatternNorm: padrao, ToCategoryID: *patch.CategoriaID,
				}); err != nil {
					return classificarErroDoLote(err, id)
				}
			}
		}
		if _, err := q.UpdateTransaction(ctx, sqldb.UpdateTransactionParams{
			ID: id, CategoryID: uuidPg(patch.CategoriaID),
		}); err != nil {
			return classificarErroDoLote(err, id)
		}
	}

	if patch.Necessidade.Presente || patch.CentroID.Presente {
		campos, err := q.ListLancamentoCampos(ctx, []uuid.UUID{id})
		if err != nil {
			return err
		}
		params := sqldb.SetTransactionLancamentosParams{ID: id}
		if len(campos) > 0 {
			params.Notes = campos[0].Notes
			params.Necessity = campos[0].Necessity
			params.CostCenterID = campos[0].CostCenterID
		}
		if patch.Necessidade.Presente {
			params.Necessity = textoPgLimpo(patch.Necessidade.Valor)
		}
		if patch.CentroID.Presente {
			params.CostCenterID = uuidPg(patch.CentroID.Valor)
		}
		if _, err := q.SetTransactionLancamentos(ctx, params); err != nil {
			return classificarErroDoLote(err, id)
		}
	}

	if len(adiciona) == 0 && len(remove) == 0 {
		return nil
	}
	linhas, err := q.ListTagsDeLancamentos(ctx, []uuid.UUID{id})
	if err != nil {
		return err
	}
	tags := make([]string, 0, len(linhas)+len(adiciona))
	for _, l := range linhas {
		if !slices.Contains(remove, l.Name) {
			tags = append(tags, l.Name)
		}
	}
	tags = append(tags, adiciona...)
	tags, err = domain.NormalizarTags(tags)
	if err != nil {
		// O lançamento passaria do limite de tags.
		return &ErroDeLote{Regra: []uuid.UUID{id}}
	}
	return gravarTagsTx(ctx, q, uid, id, tags)
}

// classificarErroDoLote aponta o id quando o banco recusa o valor por regra.
func classificarErroDoLote(err error, id uuid.UUID) error {
	classificado := classificarErroBanco(err, camposDeTransacao())
	if errors.Is(classificado, ErrRegraDeNegocio) {
		return &ErroDeLote{Regra: []uuid.UUID{id}}
	}
	return classificado
}
