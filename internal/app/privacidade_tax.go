package app

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// MarcaCategoriaIRExport e o grupo de IR marcado pela pessoa numa categoria.
type MarcaCategoriaIRExport struct {
	CategoriaID  uuid.UUID
	Grupo        string
	AtualizadoEm time.Time
}

// DocumentoIRExport e o ano de IR marcado num lancamento.
type DocumentoIRExport struct {
	TransacaoID  uuid.UUID
	Ano          int
	AtualizadoEm time.Time
}

func listarMarcasCategoriaIRExport(ctx context.Context, tx pgx.Tx) ([]MarcaCategoriaIRExport, error) {
	rows, err := tx.Query(ctx, `
		select category_id, tax_group, updated_at
		from app.tax_category_marks
		order by category_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	marcas := make([]MarcaCategoriaIRExport, 0)
	for rows.Next() {
		var m MarcaCategoriaIRExport
		if err := rows.Scan(&m.CategoriaID, &m.Grupo, &m.AtualizadoEm); err != nil {
			return nil, err
		}
		marcas = append(marcas, m)
	}
	return marcas, rows.Err()
}

func listarDocumentosIRExport(ctx context.Context, tx pgx.Tx) ([]DocumentoIRExport, error) {
	rows, err := tx.Query(ctx, `
		select transaction_id, tax_year, updated_at
		from app.tax_documents
		order by tax_year, transaction_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	documentos := make([]DocumentoIRExport, 0)
	for rows.Next() {
		var d DocumentoIRExport
		if err := rows.Scan(&d.TransacaoID, &d.Ano, &d.AtualizadoEm); err != nil {
			return nil, err
		}
		documentos = append(documentos, d)
	}
	return documentos, rows.Err()
}
