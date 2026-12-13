package app

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// LoteImportacaoExport e um lote de importacao de extrato, inclusive desfeito.
type LoteImportacaoExport struct {
	ID            uuid.UUID
	TipoAlvo      string
	ContaID       *uuid.UUID
	CartaoID      *uuid.UUID
	Formato       string
	NomeArquivo   *string
	InicioPeriodo *time.Time
	FimPeriodo    *time.Time
	Importados    int
	Ignorados     int
	DesfeitoEm    *time.Time
	CriadoEm      time.Time
}

// PerfilImportacaoExport e um perfil de leitura de CSV, inclusive excluido.
type PerfilImportacaoExport struct {
	ID              uuid.UUID
	Nome            string
	Delimitador     string
	Codificacao     string
	FormatoData     *string
	SeparadorDec    string
	ColunaData      *string
	ColunaDescricao *string
	ColunaValor     *string
	ColunaDebito    *string
	ColunaCredito   *string
	LinhasPuladas   int
	CriadoEm        time.Time
	AtualizadoEm    time.Time
	ExcluidoEm      *time.Time
}

// ItemImportadoExport e a marca de um item ja importado.
type ItemImportadoExport struct {
	ID          uuid.UUID
	Origem      string
	TransacaoID *uuid.UUID
	LoteID      *uuid.UUID
	CriadoEm    time.Time
}

// AnexoExport traz so os metadados do comprovante; o binario sai pela rota de
// download.
type AnexoExport struct {
	ID          uuid.UUID
	TransacaoID uuid.UUID
	TipoMime    string
	Tamanho     int64
	Sha256      string
	// CaminhoDownload e relativo; fica vazio quando o lancamento esta na
	// lixeira, porque a rota de download responde 404.
	CaminhoDownload string
	CriadoEm        time.Time
}

func listarLotesImportacaoExport(ctx context.Context, tx pgx.Tx) ([]LoteImportacaoExport, error) {
	rows, err := tx.Query(ctx, `
		select id, target_kind, account_id, card_id, format, file_name,
		       period_start, period_end, imported_count, skipped_count, undone_at, created_at
		from app.import_batches
		order by created_at, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]LoteImportacaoExport, 0)
	for rows.Next() {
		var l LoteImportacaoExport
		if err := rows.Scan(&l.ID, &l.TipoAlvo, &l.ContaID, &l.CartaoID, &l.Formato, &l.NomeArquivo,
			&l.InicioPeriodo, &l.FimPeriodo, &l.Importados, &l.Ignorados, &l.DesfeitoEm, &l.CriadoEm); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func listarPerfisImportacaoExport(ctx context.Context, tx pgx.Tx) ([]PerfilImportacaoExport, error) {
	rows, err := tx.Query(ctx, `
		select id, name, delimiter, encoding, date_format, decimal_sep, date_nome, desc_nome,
		       amount_nome, debit_nome, credit_nome, skip_rows, created_at, updated_at, deleted_at
		from app.import_profiles
		order by created_at, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]PerfilImportacaoExport, 0)
	for rows.Next() {
		var p PerfilImportacaoExport
		if err := rows.Scan(&p.ID, &p.Nome, &p.Delimitador, &p.Codificacao, &p.FormatoData, &p.SeparadorDec,
			&p.ColunaData, &p.ColunaDescricao, &p.ColunaValor, &p.ColunaDebito, &p.ColunaCredito,
			&p.LinhasPuladas, &p.CriadoEm, &p.AtualizadoEm, &p.ExcluidoEm); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func listarItensImportadosExport(ctx context.Context, tx pgx.Tx) ([]ItemImportadoExport, error) {
	rows, err := tx.Query(ctx, `
		select id, origem, transaction_id, batch_id, created_at
		from app.imported_items
		order by created_at, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ItemImportadoExport, 0)
	for rows.Next() {
		var i ItemImportadoExport
		if err := rows.Scan(&i.ID, &i.Origem, &i.TransacaoID, &i.LoteID, &i.CriadoEm); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

// listarAnexosExport nunca seleciona `content`: cada arquivo tem ate 5 MB.
func listarAnexosExport(ctx context.Context, tx pgx.Tx) ([]AnexoExport, error) {
	rows, err := tx.Query(ctx, `
		select a.id, a.transaction_id, a.mime, a.size_bytes, a.sha256, a.created_at,
		       t.deleted_at is not null
		from app.transaction_attachments a
		join app.transactions t on t.id = a.transaction_id
		order by a.created_at, a.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]AnexoExport, 0)
	for rows.Next() {
		var a AnexoExport
		var naLixeira bool
		if err := rows.Scan(&a.ID, &a.TransacaoID, &a.TipoMime, &a.Tamanho, &a.Sha256, &a.CriadoEm, &naLixeira); err != nil {
			return nil, err
		}
		if !naLixeira {
			a.CaminhoDownload = fmt.Sprintf("/api/v1/transactions/%s/attachments/%s", a.TransacaoID, a.ID)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
