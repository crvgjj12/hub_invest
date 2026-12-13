package app_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// TestExportImportacoesDoisUsuarios: cada um so ve os proprios lotes, perfis,
// itens e anexos; anexo de lancamento na lixeira sai sem downloadPath.
func TestExportImportacoesDoisUsuarios(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := amb.super.Exec(ctx, q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	const sha = "0000000000000000000000000000000000000000000000000000000000000000"

	semear := func(userID, apelido string) {
		conta := criarContaPara(t, ctx, amb, userID, "Conta "+apelido)
		var lote, transacao uuid.UUID
		if err := amb.super.QueryRow(ctx,
			`insert into app.import_batches (user_id, target_kind, account_id, format, file_name, period_start, imported_count)
			 values ($1, 'account', $2, 'csv', $3, '2026-06-01', 1) returning id`,
			userID, conta, apelido+".csv").Scan(&lote); err != nil {
			t.Fatalf("lote: %v", err)
		}
		if err := amb.super.QueryRow(ctx,
			`insert into app.transactions (user_id, account_id, kind, status, amount, occurred_on, competencia, deleted_at)
			 values ($1, $2, 'income', 'posted', 100, '2026-06-01', '2026-06', now()) returning id`,
			userID, conta).Scan(&transacao); err != nil {
			t.Fatalf("transacao: %v", err)
		}
		exec(`insert into app.import_profiles (user_id, name, delimiter, encoding, decimal_sep, date_nome)
		      values ($1, $2, ';', 'utf-8', ',', 'Data')`, userID, "Perfil "+apelido)
		exec(`insert into app.imported_items (user_id, origem, item_hash, batch_id)
		      values ($1, 'geral', $2, $3)`, userID, "hash-ficticio-"+apelido+"-0001", lote)
		exec(`insert into app.transaction_attachments (user_id, transaction_id, mime, size_bytes, sha256, content)
		      values ($1, $2, 'image/png', 1, $3, '\x00')`, userID, transacao, sha)
	}
	semear(userA, "a")
	semear(userB, "b")

	dados, err := app.NovoPrivacidadeService(amb.app).ExportarDados(ctx, userA)
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if dados.Versao != "2" {
		t.Fatalf("versao = %q", dados.Versao)
	}
	if len(dados.LotesImportacao) != 1 || len(dados.PerfisImportacao) != 1 ||
		len(dados.ItensImportados) != 1 || len(dados.Anexos) != 1 {
		t.Fatalf("lotes=%d perfis=%d itens=%d anexos=%d; esperado 1 de cada",
			len(dados.LotesImportacao), len(dados.PerfisImportacao),
			len(dados.ItensImportados), len(dados.Anexos))
	}
	if n := dados.LotesImportacao[0].NomeArquivo; n == nil || *n != "a.csv" {
		t.Fatalf("arquivo do lote: %v", n)
	}
	if dados.PerfisImportacao[0].Nome != "Perfil a" {
		t.Fatalf("perfil = %q", dados.PerfisImportacao[0].Nome)
	}
	if p := dados.Anexos[0].CaminhoDownload; p != "" {
		t.Fatalf("anexo na lixeira com downloadPath %q", p)
	}
}
