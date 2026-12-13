package store_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/store"
)

// Anexos (HX1-03): tabela no Postgres (D116), RLS por usuario e cota de 5 MB.

// semearAnexo cria conta, lancamento e um anexo do usuario. Devolve os ids.
func semearAnexo(t *testing.T, ctx context.Context, amb *ambiente, userID, sufixo string) (transacaoID, anexoID string) {
	t.Helper()
	conta := inserirConta(t, ctx, amb, userID, "Conta "+sufixo)
	if err := amb.pool.QueryRow(ctx, `
		insert into app.transactions (user_id, account_id, kind, amount, occurred_on, competencia)
		values ($1, $2, 'expense', 1000, current_date, to_char(current_date,'YYYY-MM'))
		returning id`, userID, conta).Scan(&transacaoID); err != nil {
		t.Fatalf("semear transacao: %v", err)
	}
	conteudo := []byte("comprovante-" + sufixo)
	if err := amb.pool.QueryRow(ctx, `
		insert into app.transaction_attachments (user_id, transaction_id, mime, size_bytes, sha256, content)
		values ($1, $2, 'application/pdf', $3, repeat('a', 64), $4)
		returning id`, userID, transacaoID, len(conteudo), conteudo).Scan(&anexoID); err != nil {
		t.Fatalf("semear anexo: %v", err)
	}
	return transacaoID, anexoID
}

// desfazerMigrationsRecentes desfaz, da mais nova para a mais antiga, as
// migrations que vieram depois das que o teste vai reaplicar: sem isso o goose
// recusa versao fora de ordem e o reapply bate em "already exists".
//
// Ao acrescentar uma migration, some mais um par Down + delete aqui.
func desfazerMigrationsRecentes(t *testing.T, ctx context.Context, amb *ambiente) {
	t.Helper()
	desfazer(t, ctx, amb, "migrations/00023_marcas_ir.sql", 23)
	desfazer(t, ctx, amb, "migrations/00022_assinaturas_marcas.sql", 22)
	desfazer(t, ctx, amb, "migrations/00021_importacao_legado.sql", 21)
	desfazer(t, ctx, amb, "migrations/00020_import_profiles_colunas.sql", 20)
	desfazer(t, ctx, amb, "migrations/00019_cartoes_mais.sql", 19)
	desfazer(t, ctx, amb, "migrations/00018_anexos.sql", 18)
}

func desfazer(t *testing.T, ctx context.Context, amb *ambiente, arquivo string, versao int) {
	t.Helper()
	down, err := store.LerDownDaMigration(arquivo)
	if err != nil {
		t.Fatalf("ler Down de %s: %v", arquivo, err)
	}
	if _, err := amb.pool.Exec(ctx, down); err != nil {
		t.Fatalf("Down de %s: %v", arquivo, err)
	}
	if _, err := amb.pool.Exec(ctx,
		"delete from goose_db_version where version_id = $1", versao); err != nil {
		t.Fatalf("reset da versao %d: %v", versao, err)
	}
}

// TestAnexosUserBNaoLeNemApagaDeA prova a RLS com dois usuarios: B nao ve, nao
// le o conteudo e nao apaga o anexo de A.
func TestAnexosUserBNaoLeNemApagaDeA(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)
	amb.definirSenha(t, ctx)

	_, anexoA := semearAnexo(t, ctx, amb, userA, "A")
	_, anexoB := semearAnexo(t, ctx, amb, userB, "B")
	pool := abrirApp(t, ctx, amb)

	if n := contarComo(t, ctx, pool, userB, "select 1 from app.transaction_attachments"); n != 1 {
		t.Errorf("B viu %d anexo(s), quer 1 (so o dele)", n)
	}
	if n := contarComo(t, ctx, pool, userB,
		"select content from app.transaction_attachments where id = $1", anexoA); n != 0 {
		t.Errorf("B leu o conteudo do anexo de A")
	}
	if n := executarComo(t, ctx, pool, userB,
		"delete from app.transaction_attachments where id = $1", anexoA); n != 0 {
		t.Errorf("B apagou %d anexo(s) de A, quer 0", n)
	}
	if n := contarComo(t, ctx, pool, userA,
		"select content from app.transaction_attachments where id = $1", anexoB); n != 0 {
		t.Errorf("A leu o anexo de B")
	}
}

// TestAnexosLimitesDeCotaEContentSize prova os checks do banco (5 MB, tipo,
// tamanho declarado) e a exclusao LGPD da tabela.
func TestAnexosLimitesDeCotaEContentSize(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)
	tornarTabelasDoMigrator(t, ctx, amb)

	transacaoA, _ := semearAnexo(t, ctx, amb, userA, "A")
	semearAnexo(t, ctx, amb, userB, "B")
	sha := strings.Repeat("a", 64)

	// Tamanho declarado diferente do conteudo real: o check barra.
	if _, err := amb.pool.Exec(ctx, `
		insert into app.transaction_attachments (user_id, transaction_id, mime, size_bytes, sha256, content)
		values ($1, $2, 'application/pdf', 10, $3, convert_to('abc', 'UTF8'))`,
		userA, transacaoA, sha); err == nil {
		t.Error("anexo com size_bytes diferente do conteudo foi aceito")
	}

	// 5 MB + 1 byte: acima do limite de 5 MB (5242880).
	acima := bytes.Repeat([]byte{'a'}, 5242881)
	if _, err := amb.pool.Exec(ctx, `
		insert into app.transaction_attachments (user_id, transaction_id, mime, size_bytes, sha256, content)
		values ($1, $2, 'application/pdf', $3, $4, $5)`,
		userA, transacaoA, len(acima), sha, acima); err == nil {
		t.Error("anexo de 5 MB + 1 byte foi aceito")
	}

	// Tipo fora de PDF/JPEG/PNG: o check barra.
	if _, err := amb.pool.Exec(ctx, `
		insert into app.transaction_attachments (user_id, transaction_id, mime, size_bytes, sha256, content)
		values ($1, $2, 'text/plain', 3, $3, convert_to('abc', 'UTF8'))`,
		userA, transacaoA, sha); err == nil {
		t.Error("anexo text/plain foi aceito")
	}

	// LGPD: a exclusao apaga os anexos de A e preserva os de B.
	pool := abrirApp(t, ctx, amb)
	contagens := executarExclusao(t, ctx, pool, userA)
	if !strings.Contains(contagens, "transaction_attachments") {
		t.Errorf("contagens da exclusao sem anexos: %s", contagens)
	}
	if n := contarDoUsuario(t, ctx, amb, "transaction_attachments", userA); n != 0 {
		t.Errorf("apos LGPD, userA ainda tem %d anexo(s)", n)
	}
	if n := contarDoUsuario(t, ctx, amb, "transaction_attachments", userB); n != 1 {
		t.Errorf("LGPD de A alterou anexos de B (%d, quer 1)", n)
	}
}
