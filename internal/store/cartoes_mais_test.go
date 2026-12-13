package store_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Cartoes+ (HX5-02): adicional com FK composta, profundidade maxima 1,
// exclusao LGPD dos adicionais e up/down da 00019 em Postgres real.

// inserirCartaoFilho grava um adicional do usuario apontando para o titular.
func inserirCartaoFilho(t *testing.T, ctx context.Context, amb *ambiente, userID, titularID, nome string) string {
	t.Helper()
	var id string
	if err := amb.pool.QueryRow(ctx, `
		insert into app.cards (user_id, parent_card_id, name, holder_name, closing_day, due_day)
		values ($1, $2, $3, $4, 5, 15)
		returning id`, userID, titularID, nome, nome).Scan(&id); err != nil {
		t.Fatalf("inserir adicional %q: %v", nome, err)
	}
	return id
}

// executarComoErro roda o comando como o usuario (RLS ativo) e devolve o erro
// do banco, sem falhar o teste: o erro e o que se quer medir.
func executarComoErro(t *testing.T, ctx context.Context, pool *pgxpool.Pool, userID, comando string, args ...any) error {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, "select set_config('app.user_id', $1, true)", userID); err != nil {
		t.Fatalf("set_config: %v", err)
	}
	_, err = tx.Exec(ctx, comando, args...)
	return err
}

// exigirCodigoPg confere o SQLSTATE do erro esperado.
func exigirCodigoPg(t *testing.T, err error, codigo string) {
	t.Helper()
	if err == nil {
		t.Fatalf("o banco aceitou o comando; esperava erro %s", codigo)
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != codigo {
		t.Fatalf("erro inesperado: %v (esperava SQLSTATE %s)", err, codigo)
	}
}

// TestCartoesMaisAdicionalDeOutroUsuarioEBloqueado prova a FK composta: B nao
// cria adicional em cima do titular de A.
func TestCartoesMaisAdicionalDeOutroUsuarioEBloqueado(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)
	amb.definirSenha(t, ctx)

	titularA := inserirCartao(t, ctx, amb, userA, "Titular A")
	pool := abrirApp(t, ctx, amb)

	err := executarComoErro(t, ctx, pool, userB, `
		insert into app.cards (user_id, parent_card_id, name, closing_day, due_day)
		values ($1, $2, 'Adicional do B', 5, 15)`, userB, titularA)
	// Pela API (RLS ativo) o titular de A nem e visivel: o trigger barra antes.
	exigirCodigoPg(t, err, "23514")

	// Sem RLS (pool administrativo), o trigger veria o titular de A e dejaria
	// passar: quem barra o vinculo cruzado e a FK composta (parent_card_id,
	// user_id).
	if _, err := amb.pool.Exec(ctx, `
		insert into app.cards (user_id, parent_card_id, name, closing_day, due_day)
		values ($1, $2, 'Adicional do B', 5, 15)`, userB, titularA); err == nil {
		t.Fatal("a FK composta aceitou adicional de B sob o titular de A")
	}

	// Controle: o mesmo B cria adicional do proprio titular.
	titularB := inserirCartao(t, ctx, amb, userB, "Titular B")
	if n := executarComo(t, ctx, pool, userB, `
		insert into app.cards (user_id, parent_card_id, name, closing_day, due_day)
		values ($1, $2, 'Adicional do B', 5, 15)`, userB, titularB); n != 1 {
		t.Fatalf("B criou %d adicional proprio, quer 1", n)
	}
	if n := contarComo(t, ctx, pool, userB,
		"select id from app.cards where parent_card_id = $1", titularA); n != 0 {
		t.Errorf("B enxergou %d adicional(is) sob o titular de A", n)
	}
}

// TestCartoesMaisProfundidadeMaxima prova o trigger de profundidade 1 e o
// check do nome do portador.
func TestCartoesMaisProfundidadeMaxima(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)
	amb.definirSenha(t, ctx)

	titular := inserirCartao(t, ctx, amb, userA, "Titular")
	filho := inserirCartaoFilho(t, ctx, amb, userA, titular, "Filho")

	// Neto: filho de filho nao entra.
	if _, err := amb.pool.Exec(ctx, `
		insert into app.cards (user_id, parent_card_id, name, closing_day, due_day)
		values ($1, $2, 'Neto', 5, 15)`, userA, filho); err == nil {
		t.Fatal("o banco aceitou um cartao neto (profundidade 2)")
	}

	// Titular que ja tem filho nao pode virar adicional (o neto apareceria).
	if _, err := amb.pool.Exec(ctx,
		"update app.cards set parent_card_id = $1 where id = $2", filho, titular); err == nil {
		t.Fatal("o banco aceitou promover um titular com filhos a adicional")
	}

	// Portador acima de 80 caracteres e barrado pelo check.
	if _, err := amb.pool.Exec(ctx, `
		insert into app.cards (user_id, parent_card_id, name, holder_name, closing_day, due_day)
		values ($1, $2, 'Nome longo', $3, 5, 15)`,
		userA, titular, strings.Repeat("a", 81)); err == nil {
		t.Fatal("o banco aceitou holder_name com 81 caracteres")
	}

	// Padrao do alerta: 3 dias.
	var alerta int
	if err := amb.pool.QueryRow(ctx,
		"select closing_alert_days from app.cards where id = $1", filho).Scan(&alerta); err != nil {
		t.Fatalf("ler closing_alert_days: %v", err)
	}
	if alerta != 3 {
		t.Fatalf("closing_alert_days padrao = %d, quer 3", alerta)
	}
}

// TestCartoesMaisExclusaoLgpdApagaAdicionais prova que a exclusao LGPD apaga
// titular e adicionais sem sobra, e nao toca no outro usuario.
func TestCartoesMaisExclusaoLgpdApagaAdicionais(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)
	amb.definirSenha(t, ctx)
	tornarTabelasDoMigrator(t, ctx, amb)

	titularA := inserirCartao(t, ctx, amb, userA, "Titular A")
	inserirCartaoFilho(t, ctx, amb, userA, titularA, "Adicional A1")
	inserirCartaoFilho(t, ctx, amb, userA, titularA, "Adicional A2")
	titularB := inserirCartao(t, ctx, amb, userB, "Titular B")
	inserirCartaoFilho(t, ctx, amb, userB, titularB, "Adicional B1")

	pool := abrirApp(t, ctx, amb)
	contagens := executarExclusao(t, ctx, pool, userA)
	if !strings.Contains(contagens, "cards_additional") {
		t.Errorf("contagens da exclusao sem cards_additional: %s", contagens)
	}
	if n := contarDoUsuario(t, ctx, amb, "cards", userA); n != 0 {
		t.Errorf("apos LGPD, userA ainda tem %d cartao(oes)", n)
	}
	if n := contarDoUsuario(t, ctx, amb, "cards", userB); n != 2 {
		t.Errorf("LGPD de A alterou cartoes de B (%d, quer 2)", n)
	}
}

// TestCartoesMaisMigrationUpDownUp prova que a 00019 desce e sobe limpa.
func TestCartoesMaisMigrationUpDownUp(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)

	colunas := func() map[string]bool {
		t.Helper()
		rows, err := amb.pool.Query(ctx, `
			select column_name from information_schema.columns
			where table_schema = 'app' and table_name = 'cards'
			  and column_name in ('parent_card_id','holder_name','closing_alert_days')`)
		if err != nil {
			t.Fatalf("listar colunas: %v", err)
		}
		defer rows.Close()
		achadas := map[string]bool{}
		for rows.Next() {
			var n string
			if err := rows.Scan(&n); err != nil {
				t.Fatalf("scan: %v", err)
			}
			achadas[n] = true
		}
		return achadas
	}

	if got := colunas(); len(got) != 3 {
		t.Fatalf("up inicial: colunas %v, quer as 3 da 00019", got)
	}

	desfazer(t, ctx, amb, "migrations/00023_marcas_ir.sql", 23)
	desfazer(t, ctx, amb, "migrations/00022_assinaturas_marcas.sql", 22)
	desfazer(t, ctx, amb, "migrations/00021_importacao_legado.sql", 21)

	// A 00020 veio depois da 00019; o goose recusa reaplicar a 19 com a 20 no
	// banco ("out-of-order"). Desce a 20 primeiro e deixa o Migrate refazer as
	// duas em ordem.
	down20, err := store.LerDownDaMigration("migrations/00020_import_profiles_colunas.sql")
	if err != nil {
		t.Fatalf("ler Down da 00020: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, down20); err != nil {
		t.Fatalf("Down da 00020: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, "delete from goose_db_version where version_id = 20"); err != nil {
		t.Fatalf("reset da versao 20: %v", err)
	}
	down, err := store.LerDownDaMigration("migrations/00019_cartoes_mais.sql")
	if err != nil {
		t.Fatalf("ler Down da 00019: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, down); err != nil {
		t.Fatalf("Down da 00019: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, "delete from goose_db_version where version_id = 19"); err != nil {
		t.Fatalf("reset da versao 19: %v", err)
	}
	if got := colunas(); len(got) != 0 {
		t.Fatalf("down: sobraram colunas %v", got)
	}

	if err := store.Migrate(ctx, store.Config{
		ConnectionString: amb.dsn,
		RootCertPEM:      amb.rootPEM,
	}); err != nil {
		t.Fatalf("reapply da 00019: %v", err)
	}
	if got := colunas(); len(got) != 3 {
		t.Fatalf("up reaplicado: colunas %v, quer as 3 da 00019", got)
	}

	titular := inserirCartao(t, ctx, amb, userA, "Titular reaplicado")
	inserirCartaoFilho(t, ctx, amb, userA, titular, "Filho reaplicado")
}
