package app

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// MetaExport representa uma meta, cofrinho ou reserva de emergência.
type MetaExport struct {
	ID              uuid.UUID
	ContaID         *uuid.UUID
	Tipo            string
	Nome            string
	ValorAlvo       int64
	ValorAtual      int64
	Prazo           *time.Time
	MesesEmergencia *int
	PassoArredondar int
	CriadaEm        time.Time
	AtualizadaEm    time.Time
	ExcluidaEm      *time.Time
}

// ContribuicaoMetaExport representa um depósito, resgate ou arredondamento.
type ContribuicaoMetaExport struct {
	ID         uuid.UUID
	MetaID     uuid.UUID
	Tipo       string
	Valor      int64
	OcorridaEm time.Time
	Nota       *string
	CriadaEm   time.Time
}

// FaturaExport representa a fatura de um cartão numa competência.
type FaturaExport struct {
	ID           uuid.UUID
	CartaoID     uuid.UUID
	Competencia  string
	Status       string
	Fechamento   time.Time
	Vencimento   time.Time
	CriadaEm     time.Time
	AtualizadaEm time.Time
}

// ParcelamentoExport representa um plano parcelado do cartão.
type ParcelamentoExport struct {
	ID              uuid.UUID
	CartaoID        uuid.UUID
	CategoriaID     *uuid.UUID
	Total           int64
	Parcelas        int
	PrimeiraParcela int
	Descricao       *string
	CriadaEm        time.Time
	AtualizadaEm    time.Time
	ExcluidaEm      *time.Time
}

func listarMetasExport(ctx context.Context, tx pgx.Tx) ([]MetaExport, error) {
	rows, err := tx.Query(ctx, `
		select id, account_id, kind, name, target_amount, current_amount, deadline,
		       emergency_months, rounding_step_cents, created_at, updated_at, deleted_at
		from app.goals
		order by created_at, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]MetaExport, 0)
	for rows.Next() {
		var m MetaExport
		if err := rows.Scan(&m.ID, &m.ContaID, &m.Tipo, &m.Nome, &m.ValorAlvo,
			&m.ValorAtual, &m.Prazo, &m.MesesEmergencia, &m.PassoArredondar,
			&m.CriadaEm, &m.AtualizadaEm, &m.ExcluidaEm); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func listarContribuicoesMetaExport(ctx context.Context, tx pgx.Tx) ([]ContribuicaoMetaExport, error) {
	rows, err := tx.Query(ctx, `
		select id, goal_id, kind, amount, occurred_on, note, created_at
		from app.goal_contributions
		order by created_at, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ContribuicaoMetaExport, 0)
	for rows.Next() {
		var c ContribuicaoMetaExport
		if err := rows.Scan(&c.ID, &c.MetaID, &c.Tipo, &c.Valor, &c.OcorridaEm,
			&c.Nota, &c.CriadaEm); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func listarFaturasExport(ctx context.Context, tx pgx.Tx) ([]FaturaExport, error) {
	rows, err := tx.Query(ctx, `
		select id, card_id, competencia, status, closing_date, due_date, created_at, updated_at
		from app.invoices
		order by created_at, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]FaturaExport, 0)
	for rows.Next() {
		var f FaturaExport
		if err := rows.Scan(&f.ID, &f.CartaoID, &f.Competencia, &f.Status,
			&f.Fechamento, &f.Vencimento, &f.CriadaEm, &f.AtualizadaEm); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func listarParcelamentosExport(ctx context.Context, tx pgx.Tx) ([]ParcelamentoExport, error) {
	rows, err := tx.Query(ctx, `
		select id, card_id, category_id, total, count, start_number, description,
		       created_at, updated_at, deleted_at
		from app.installment_plans
		order by created_at, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ParcelamentoExport, 0)
	for rows.Next() {
		var p ParcelamentoExport
		if err := rows.Scan(&p.ID, &p.CartaoID, &p.CategoriaID, &p.Total, &p.Parcelas,
			&p.PrimeiraParcela, &p.Descricao, &p.CriadaEm, &p.AtualizadaEm,
			&p.ExcluidaEm); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
