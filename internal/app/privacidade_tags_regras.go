package app

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// TagExport representa uma tag do usuario.
type TagExport struct {
	ID       uuid.UUID
	Nome     string
	CriadaEm time.Time
}

// EtiquetaTransacaoExport liga uma tag a uma transacao (sem id proprio).
type EtiquetaTransacaoExport struct {
	TransacaoID uuid.UUID
	TagID       uuid.UUID
	CriadaEm    time.Time
}

// DivisaoTransacaoExport e uma parte do valor da transacao numa categoria.
type DivisaoTransacaoExport struct {
	ID          uuid.UUID
	TransacaoID uuid.UUID
	CategoriaID uuid.UUID
	Valor       int64
	CriadaEm    time.Time
}

// CentroCustoExport representa um centro de custo, inclusive na lixeira.
type CentroCustoExport struct {
	ID           uuid.UUID
	Nome         string
	CriadoEm     time.Time
	AtualizadoEm time.Time
	ExcluidoEm   *time.Time
}

// RegraCategoriaExport e uma regra aprendida de categorizacao.
type RegraCategoriaExport struct {
	ID          uuid.UUID
	PadraoNorm  string
	CategoriaID uuid.UUID
	CriadaEm    time.Time
}

// CorrecaoCategoriaExport e o acerto manual que a tela aprende (sem id proprio).
type CorrecaoCategoriaExport struct {
	PadraoNorm      string
	ParaCategoriaID uuid.UUID
	Contagem        int
	Dispensada      bool
	AtualizadaEm    time.Time
}

func listarTagsExport(ctx context.Context, tx pgx.Tx) ([]TagExport, error) {
	rows, err := tx.Query(ctx, `
		select id, name, created_at
		from app.tags
		order by created_at, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]TagExport, 0)
	for rows.Next() {
		var t TagExport
		if err := rows.Scan(&t.ID, &t.Nome, &t.CriadaEm); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func listarEtiquetasTransacaoExport(ctx context.Context, tx pgx.Tx) ([]EtiquetaTransacaoExport, error) {
	rows, err := tx.Query(ctx, `
		select transaction_id, tag_id, created_at
		from app.transaction_tags
		order by transaction_id, tag_id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]EtiquetaTransacaoExport, 0)
	for rows.Next() {
		var e EtiquetaTransacaoExport
		if err := rows.Scan(&e.TransacaoID, &e.TagID, &e.CriadaEm); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func listarDivisoesTransacaoExport(ctx context.Context, tx pgx.Tx) ([]DivisaoTransacaoExport, error) {
	rows, err := tx.Query(ctx, `
		select id, transaction_id, category_id, amount, created_at
		from app.transaction_splits
		order by created_at, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]DivisaoTransacaoExport, 0)
	for rows.Next() {
		var d DivisaoTransacaoExport
		if err := rows.Scan(&d.ID, &d.TransacaoID, &d.CategoriaID, &d.Valor, &d.CriadaEm); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func listarCentrosCustoExport(ctx context.Context, tx pgx.Tx) ([]CentroCustoExport, error) {
	rows, err := tx.Query(ctx, `
		select id, name, created_at, updated_at, deleted_at
		from app.cost_centers
		order by created_at, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]CentroCustoExport, 0)
	for rows.Next() {
		var c CentroCustoExport
		if err := rows.Scan(&c.ID, &c.Nome, &c.CriadoEm, &c.AtualizadoEm,
			&c.ExcluidoEm); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func listarRegrasCategoriaExport(ctx context.Context, tx pgx.Tx) ([]RegraCategoriaExport, error) {
	rows, err := tx.Query(ctx, `
		select id, pattern_norm, category_id, created_at
		from app.category_rules
		order by created_at, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]RegraCategoriaExport, 0)
	for rows.Next() {
		var r RegraCategoriaExport
		if err := rows.Scan(&r.ID, &r.PadraoNorm, &r.CategoriaID, &r.CriadaEm); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func listarCorrecoesCategoriaExport(ctx context.Context, tx pgx.Tx) ([]CorrecaoCategoriaExport, error) {
	rows, err := tx.Query(ctx, `
		select pattern_norm, to_category_id, count, dismissed, updated_at
		from app.category_corrections
		order by pattern_norm, to_category_id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]CorrecaoCategoriaExport, 0)
	for rows.Next() {
		var c CorrecaoCategoriaExport
		if err := rows.Scan(&c.PadraoNorm, &c.ParaCategoriaID, &c.Contagem,
			&c.Dispensada, &c.AtualizadaEm); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
