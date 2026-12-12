package store_test

import (
	"context"
	"strings"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/store"
)

// lancamentosSeed é o mínimo de lancamentos+ de um usuário: conta, categoria,
// transação e uma linha em cada tabela nova. Devolve os ids úteis.
type lancamentosSeed struct {
	conta      string
	categoria  string
	transacao  string
	centro     string
	tag        string
}

func semearLancamentos(t *testing.T, ctx context.Context, amb *ambiente, userID, sufixo string) lancamentosSeed {
	t.Helper()
	var s lancamentosSeed
	s.conta = inserirConta(t, ctx, amb, userID, "Conta "+sufixo)
	if err := amb.pool.QueryRow(ctx, `
		insert into app.categories (user_id, name, kind, nature)
		values ($1, $2, 'expense', 'variable') returning id`,
		userID, "Mercado "+sufixo).Scan(&s.categoria); err != nil {
		t.Fatalf("semear categoria: %v", err)
	}
	if err := amb.pool.QueryRow(ctx, `
		insert into app.transactions (user_id, account_id, kind, amount, occurred_on, competencia,
		                              notes, necessity)
		values ($1, $2, 'expense', 1000, current_date, to_char(current_date,'YYYY-MM'),
		        'observação', 'essencial') returning id`,
		userID, s.conta).Scan(&s.transacao); err != nil {
		t.Fatalf("semear transação: %v", err)
	}
	if err := amb.pool.QueryRow(ctx, `
		insert into app.cost_centers (user_id, name)
		values ($1, $2) returning id`, userID, "Centro "+sufixo).Scan(&s.centro); err != nil {
		t.Fatalf("semear centro: %v", err)
	}
	if err := amb.pool.QueryRow(ctx, `
		insert into app.tags (user_id, name)
		values ($1, $2) returning id`, userID, "tag-"+strings.ToLower(sufixo)).Scan(&s.tag); err != nil {
		t.Fatalf("semear tag: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, `
		insert into app.transaction_tags (transaction_id, tag_id, user_id)
		values ($1, $2, $3)`, s.transacao, s.tag, userID); err != nil {
		t.Fatalf("semear transaction_tags: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, `
		insert into app.transaction_splits (transaction_id, user_id, category_id, amount)
		values ($1, $2, $3, 1000)`, s.transacao, userID, s.categoria); err != nil {
		t.Fatalf("semear transaction_splits: %v", err)
	}
	return s
}

// TestLancamentosUserBNaoVeNemEditaDeA: RLS nas quatro tabelas novas.
func TestLancamentosUserBNaoVeNemEditaDeA(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)
	amb.definirSenha(t, ctx)

	semearLancamentos(t, ctx, amb, userA, "A")
	semearLancamentos(t, ctx, amb, userB, "B")
	pool := abrirApp(t, ctx, amb)

	for _, tab := range []string{"cost_centers", "tags", "transaction_tags", "transaction_splits"} {
		q := "select user_id from app." + tab
		if n := contarComo(t, ctx, pool, userB, q); n != 1 {
			t.Errorf("B viu %d linhas de %s, quer 1 (só a dele)", n, tab)
		}
		if n := contarComo(t, ctx, pool, userA, q); n != 1 {
			t.Errorf("A viu %d linhas de %s, quer 1", n, tab)
		}
	}

	centroA := semearLancamentos(t, ctx, amb, userA, "A2").centro
	if n := executarComo(t, ctx, pool, userB,
		"update app.cost_centers set name = 'invadido' where id = $1", centroA); n != 0 {
		t.Fatalf("B alterou %d centros de A, quer 0", n)
	}
	// R2/R3: o hub_app recebe DELETE nas tabelas de junção, mas a política
	// limita ao usuário da sessão.
	if n := executarComo(t, ctx, pool, userB,
		"delete from app.transaction_tags where user_id = $1", userA); n != 0 {
		t.Fatalf("B apagou %d tags de A, quer 0", n)
	}
}

// TestCustoCentroDeOutroUsuarioNaoPassa: a FK composta barra mesmo sem RLS
// (a semeadura usa o pool administrativo, que ignora as políticas).
func TestCustoCentroDeOutroUsuarioNaoPassa(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)

	seedA := semearLancamentos(t, ctx, amb, userA, "A")
	seedB := semearLancamentos(t, ctx, amb, userB, "B")

	if _, err := amb.pool.Exec(ctx, `
		update app.transactions set cost_center_id = $1 where id = $2`,
		seedB.centro, seedA.transacao); err == nil {
		t.Fatal("transação de A aceitou centro de custo de B")
	}
}

// TestCentroETagUnicosPorUsuario: R4 (nome de centro, sem caixa, entre ativos)
// e R3 (tag normalizada única).
func TestCentroETagUnicosPorUsuario(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)

	if _, err := amb.pool.Exec(ctx, `
		insert into app.cost_centers (user_id, name) values ($1, 'Mercado')`, userA); err != nil {
		t.Fatalf("criar centro: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, `
		insert into app.cost_centers (user_id, name) values ($1, 'mercado')`, userA); err == nil {
		t.Fatal("centro com mesmo nome e outra caixa deveria ser recusado")
	}
	// Mesmo nome para outro usuário é permitido.
	if _, err := amb.pool.Exec(ctx, `
		insert into app.cost_centers (user_id, name) values ($1, 'Mercado')`, userB); err != nil {
		t.Fatalf("mesmo nome para B deveria passar: %v", err)
	}
	// Arquivar libera o nome.
	if _, err := amb.pool.Exec(ctx, `
		update app.cost_centers set deleted_at = now() where user_id = $1 and name = 'Mercado'`, userA); err != nil {
		t.Fatalf("arquivar centro: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, `
		insert into app.cost_centers (user_id, name) values ($1, 'MERCADO')`, userA); err != nil {
		t.Fatalf("nome liberado após arquivar deveria passar: %v", err)
	}

	if _, err := amb.pool.Exec(ctx, `
		insert into app.tags (user_id, name) values ($1, 'viagem')`, userA); err != nil {
		t.Fatalf("criar tag: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, `
		insert into app.tags (user_id, name) values ($1, 'viagem')`, userA); err == nil {
		t.Fatal("tag repetida do mesmo usuário deveria ser recusada")
	}
	if _, err := amb.pool.Exec(ctx, `
		insert into app.tags (user_id, name) values ($1, 'Viagem')`, userA); err == nil {
		t.Fatal("tag fora do padrão normalizado deveria ser recusada")
	}
}

// TestMigration00017UpDownUp prova o ciclo da migration no banco real.
func TestMigration00017UpDownUp(t *testing.T) {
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
	existeColuna := func(tabela, coluna string) bool {
		var ok bool
		if err := amb.pool.QueryRow(ctx, `
			select exists(select 1 from information_schema.columns
			              where table_schema = 'app' and table_name = $1 and column_name = $2)`,
			tabela, coluna).Scan(&ok); err != nil {
			t.Fatalf("consultar coluna %s.%s: %v", tabela, coluna, err)
		}
		return ok
	}
	tabelas := []string{"cost_centers", "tags", "transaction_tags", "transaction_splits"}
	for _, tab := range tabelas {
		if !existeTabela(tab) {
			t.Fatalf("up: app.%s nao existe", tab)
		}
	}
	for _, col := range []string{"notes", "necessity", "cost_center_id"} {
		if !existeColuna("transactions", col) {
			t.Fatalf("up: app.transactions sem a coluna %s", col)
		}
	}

	down, err := store.LerDownDaMigration("migrations/00017_lancamentos_mais.sql")
	if err != nil {
		t.Fatalf("ler Down da 00017: %v", err)
	}
	desfazerMigrationsRecentes(t, ctx, amb)
	if _, err := amb.pool.Exec(ctx, down); err != nil {
		t.Fatalf("Down da 00017 falhou: %v", err)
	}
	for _, tab := range tabelas {
		if existeTabela(tab) {
			t.Errorf("down: app.%s continuou existindo", tab)
		}
	}
	for _, col := range []string{"notes", "necessity", "cost_center_id"} {
		if existeColuna("transactions", col) {
			t.Errorf("down: app.transactions ainda tem a coluna %s", col)
		}
	}

	if _, err := amb.pool.Exec(ctx,
		"delete from goose_db_version where version_id = 17"); err != nil {
		t.Fatalf("reset da versao 17: %v", err)
	}
	if err := store.Migrate(ctx, store.Config{ConnectionString: amb.dsn, RootCertPEM: amb.rootPEM}); err != nil {
		t.Fatalf("reapply da 00017: %v", err)
	}
	for _, tab := range tabelas {
		if !existeTabela(tab) {
			t.Errorf("up reaplicado: app.%s nao voltou", tab)
		}
	}
}

// desfazerLancamentos00017 remove a 00017 (a migration mais nova) antes de um
// teste reaplicar versões anteriores: sem isso o goose recusa 13/14 como fora
// de ordem, porque a versão 17 já está gravada.
func desfazerLancamentos00017(t *testing.T, ctx context.Context, amb *ambiente) {
	t.Helper()
	down, err := store.LerDownDaMigration("migrations/00017_lancamentos_mais.sql")
	if err != nil {
		t.Fatalf("ler Down da 00017: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, down); err != nil {
		t.Fatalf("Down da 00017: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, "delete from goose_db_version where version_id = 17"); err != nil {
		t.Fatalf("reset da versao 17: %v", err)
	}
}
