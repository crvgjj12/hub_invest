package store_test

import (
	"context"
	"strings"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/store"
)

// semearLoteConta cria um lote de extrato apontando para uma conta.
func semearLoteConta(t *testing.T, ctx context.Context, amb *ambiente, userID, contaID string) string {
	t.Helper()
	var id string
	if err := amb.pool.QueryRow(ctx, `
		insert into app.import_batches (user_id, target_kind, account_id, format, file_name)
		values ($1, 'account', $2, 'ofx', 'extrato.ofx') returning id`,
		userID, contaID).Scan(&id); err != nil {
		t.Fatalf("semear lote: %v", err)
	}
	return id
}

// semearPerfil cria um perfil de CSV do usuario.
func semearPerfil(t *testing.T, ctx context.Context, amb *ambiente, userID, nome string) string {
	t.Helper()
	var id string
	if err := amb.pool.QueryRow(ctx, `
		insert into app.import_profiles
		       (user_id, name, delimiter, encoding, decimal_sep, date_nome, desc_nome, amount_nome)
		values ($1, $2, ';', 'utf-8', ',', 'Data', 'Historico', 'Valor') returning id`,
		userID, nome).Scan(&id); err != nil {
		t.Fatalf("semear perfil: %v", err)
	}
	return id
}

// TestExtratosRlsDoisUsuarios: B nao le, nao desfaz e nao apaga o extrato de A.
func TestExtratosRlsDoisUsuarios(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	contaA := inserirConta(t, ctx, amb, userA, "Conta A")
	contaB := inserirConta(t, ctx, amb, userB, "Conta B")
	loteA := semearLoteConta(t, ctx, amb, userA, contaA)
	loteB := semearLoteConta(t, ctx, amb, userB, contaB)
	semearPerfil(t, ctx, amb, userA, "Perfil A")
	semearPerfil(t, ctx, amb, userB, "Perfil B")

	itemA := "aaaaaaaaaaaaaaaaaaaa"
	itemB := "bbbbbbbbbbbbbbbbbbbb"
	for _, par := range []struct{ user, lote, hash string }{
		{userA, loteA, itemA}, {userB, loteB, itemB},
	} {
		if _, err := amb.pool.Exec(ctx, `
			insert into app.imported_items (user_id, origem, item_hash, batch_id)
			values ($1, 'ofx', $2, $3)`, par.user, par.hash, par.lote); err != nil {
			t.Fatalf("semear item: %v", err)
		}
	}

	pool := abrirApp(t, ctx, amb)
	for _, tab := range []string{"import_batches", "import_profiles"} {
		q := "select id from app." + tab
		if n := contarComo(t, ctx, pool, userB, q); n != 1 {
			t.Errorf("B viu %d linhas de %s, quer 1 (so a dele)", n, tab)
		}
		if n := contarComo(t, ctx, pool, userA, q); n != 1 {
			t.Errorf("A viu %d linhas de %s, quer 1", n, tab)
		}
	}
	if n := contarComo(t, ctx, pool, userB,
		"select id from app.import_batches where id = $1", loteA); n != 0 {
		t.Errorf("B leu o lote de A, quer 0")
	}

	// Desfazer: B nao mexe no lote de A; o lote dele desfaz uma vez so.
	if n := executarComo(t, ctx, pool, userB,
		"update app.import_batches set undone_at = now() where id = $1", loteA); n != 0 {
		t.Fatalf("B desfez %d lotes de A, quer 0", n)
	}
	if n := executarComo(t, ctx, pool, userB,
		"update app.import_batches set undone_at = now() where id = $1", loteB); n != 1 {
		t.Fatalf("B desfez %d lotes proprios, quer 1", n)
	}

	// Delete fisico so no item de lote; item de A continua invisivel para B.
	if n := executarComo(t, ctx, pool, userB,
		"delete from app.imported_items where batch_id = $1", loteA); n != 0 {
		t.Fatalf("B apagou %d itens do lote de A, quer 0", n)
	}
	if n := contarComo(t, ctx, pool, userA,
		"select id from app.imported_items where batch_id = $1", loteA); n != 1 {
		t.Fatalf("item de A sumiu depois do delete de B")
	}
	if n := executarComo(t, ctx, pool, userB,
		"delete from app.imported_items where batch_id = $1", loteB); n != 1 {
		t.Fatalf("B apagou %d itens do proprio lote, quer 1", n)
	}
}

// TestExtratoChecksEFks: alvo coerente, FK de dono, perfil invalido e a
// idempotencia de origem+hash.
func TestExtratoChecksEFks(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	contaA := inserirConta(t, ctx, amb, userA, "Conta A")
	contaB := inserirConta(t, ctx, amb, userB, "Conta B")
	cartaoA := inserirCartao(t, ctx, amb, userA, "Cartao A")
	loteA := semearLoteConta(t, ctx, amb, userA, contaA)
	loteB := semearLoteConta(t, ctx, amb, userB, contaB)

	casos := map[string]string{
		"conta de outro usuario": `insert into app.import_batches
			(user_id, target_kind, account_id, format) values ($1, 'account', $2, 'ofx')`,
		"cartao com account_id": `insert into app.import_batches
			(user_id, target_kind, account_id, format) values ($1, 'card', $2, 'ofx')`,
		"account com card_id": `insert into app.import_batches
			(user_id, target_kind, card_id, format) values ($1, 'account', $2, 'ofx')`,
		"formato invalido": `insert into app.import_batches
			(user_id, target_kind, account_id, format) values ($1, 'account', $2, 'pdf')`,
	}
	for nome, sql := range casos {
		var arg string = contaA
		if nome == "conta de outro usuario" {
			arg = contaB
		}
		if nome == "cartao com account_id" || nome == "account com card_id" {
			arg = contaA
		}
		if _, err := amb.pool.Exec(ctx, sql, userA, arg); err == nil {
			t.Errorf("%s: o banco aceitou, quer erro", nome)
		}
	}

	// Lote de cartao valido continua aceito.
	if _, err := amb.pool.Exec(ctx, `
		insert into app.import_batches (user_id, target_kind, card_id, format)
		values ($1, 'card', $2, 'csv')`, userA, cartaoA); err != nil {
		t.Errorf("lote de cartao valido recusado: %v", err)
	}

	if _, err := amb.pool.Exec(ctx, `
		insert into app.import_profiles (user_id, name, delimiter, encoding, decimal_sep)
		values ($1, 'X', '|', 'utf-8', ',')`, userA); err == nil {
		t.Error("delimitador invalido foi aceito, quer erro")
	}

	// Origem repetida para o mesmo usuario colide na unique da 00007.
	hash := "cccccccccccccccccccc"
	if _, err := amb.pool.Exec(ctx, `
		insert into app.imported_items (user_id, origem, item_hash, batch_id)
		values ($1, 'ofx', $2, $3)`, userA, hash, loteA); err != nil {
		t.Fatalf("primeiro item ofx: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, `
		insert into app.imported_items (user_id, origem, item_hash, batch_id)
		values ($1, 'ofx', $2, $3)`, userA, hash, loteA); err == nil {
		t.Error("item ofx repetido foi aceito, quer erro da unique")
	}

	// Item de A no lote de B bate na FK composta (batch_id, user_id).
	if _, err := amb.pool.Exec(ctx, `
		insert into app.imported_items (user_id, origem, item_hash, batch_id)
		values ($1, 'csv', $2, $3)`, userA, "dddddddddddddddddddd", loteB); err == nil {
		t.Error("item de A no lote de B foi aceito, quer erro de FK")
	}
}

// TestMigration00015UpDownUp prova o ciclo da migration no banco real.
func TestMigration00015UpDownUp(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)

	existeTabela := func(tabela string) bool {
		var ok bool
		if err := amb.pool.QueryRow(ctx, `
			select exists(select 1 from information_schema.tables
			              where table_schema = 'app' and table_name = $1)`, tabela).Scan(&ok); err != nil {
			t.Fatalf("consultar %s: %v", tabela, err)
		}
		return ok
	}
	existeColuna := func(coluna string) bool {
		var ok bool
		if err := amb.pool.QueryRow(ctx, `
			select exists(select 1 from information_schema.columns
			              where table_schema = 'app' and table_name = 'imported_items'
			                and column_name = $1)`, coluna).Scan(&ok); err != nil {
			t.Fatalf("consultar coluna %s: %v", coluna, err)
		}
		return ok
	}
	for _, tab := range []string{"import_batches", "import_profiles"} {
		if !existeTabela(tab) {
			t.Fatalf("up: app.%s nao existe", tab)
		}
	}
	if !existeColuna("batch_id") {
		t.Fatal("up: imported_items.batch_id nao existe")
	}

	// Mais novas primeiro: a 00021 altera tabela que a 00015 cria.
	desfazerMigrationsRecentes(t, ctx, amb)

	down, err := store.LerDownDaMigration("migrations/00015_extratos_historico.sql")
	if err != nil {
		t.Fatalf("ler Down da 00015: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, down); err != nil {
		t.Fatalf("Down da 00015 falhou: %v", err)
	}
	for _, tab := range []string{"import_batches", "import_profiles"} {
		if existeTabela(tab) {
			t.Errorf("down: app.%s continuou existindo", tab)
		}
	}
	if existeColuna("batch_id") {
		t.Error("down: imported_items.batch_id continuou existindo")
	}

	desfazerLancamentos00017(t, ctx, amb)
	if _, err := amb.pool.Exec(ctx,
		"delete from goose_db_version where version_id in (15, 16)"); err != nil {
		t.Fatalf("reset da versao 15/16: %v", err)
	}
	if err := store.Migrate(ctx, store.Config{ConnectionString: amb.dsn, RootCertPEM: amb.rootPEM}); err != nil {
		t.Fatalf("reapply da 00015: %v", err)
	}
	for _, tab := range []string{"import_batches", "import_profiles"} {
		if !existeTabela(tab) {
			t.Errorf("up reaplicado: app.%s nao voltou", tab)
		}
	}
	if !existeColuna("batch_id") {
		t.Error("up reaplicado: imported_items.batch_id nao voltou")
	}
}

// TestPerfilColunaPorNome (D115): o perfil guarda o NOME da coluna, nao o
// indice; nome acima de 40 e recusado pelo check da 00015.
func TestPerfilColunaPorNome(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	if _, err := amb.pool.Exec(ctx, `
		insert into app.import_profiles
		       (user_id, name, delimiter, encoding, decimal_sep, date_nome)
		values ($1, 'BR', ';', 'utf-8', ',', $2)`, userA, strings.Repeat("A", 40)); err != nil {
		t.Fatalf("nome de 40 colunas deveria ser aceito: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, `
		insert into app.import_profiles
		       (user_id, name, delimiter, encoding, decimal_sep, date_nome)
		values ($1, 'US', ',', 'iso-8859-1', '.', $2)`, userA, strings.Repeat("B", 41)); err == nil {
		t.Fatal("nome de 41 caracteres deveria violar o check da 00015")
	}
}
