package app

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// MarcaAssinaturaExport e "sem uso"/"nao e assinatura" marcado pela pessoa.
type MarcaAssinaturaExport struct {
	PadraoNorm   string
	Status       string
	AtualizadoEm time.Time
}

func listarMarcasAssinaturaExport(ctx context.Context, tx pgx.Tx) ([]MarcaAssinaturaExport, error) {
	rows, err := tx.Query(ctx, `
		select pattern_norm, status, updated_at
		from app.subscription_marks
		order by pattern_norm`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	marcas := make([]MarcaAssinaturaExport, 0)
	for rows.Next() {
		var m MarcaAssinaturaExport
		if err := rows.Scan(&m.PadraoNorm, &m.Status, &m.AtualizadoEm); err != nil {
			return nil, err
		}
		marcas = append(marcas, m)
	}
	return marcas, rows.Err()
}
