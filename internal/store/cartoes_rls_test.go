package store_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// executarComo roda um comando de escrita como o usuário (RLS ativo) e devolve
// quantas linhas o banco aceitou. Commita: o efeito precisa ficar gravado.
func executarComo(t *testing.T, ctx context.Context, pool *pgxpool.Pool, userID, comando string, args ...any) int64 {
	t.Helper()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, "select set_config('app.user_id', $1, true)", userID); err != nil {
		t.Fatalf("set_config: %v", err)
	}
	tag, err := tx.Exec(ctx, comando, args...)
	if err != nil {
		t.Fatalf("exec: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}
	return tag.RowsAffected()
}

// TestUserBNaoLeCartaoDeA: o cartão de A não aparece para B, e aparece para A.
func TestUserBNaoLeCartaoDeA(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	inserirCartao(t, ctx, amb, userA, "Cartão da A")
	pool := abrirApp(t, ctx, amb)

	if n := contarComo(t, ctx, pool, userB, "select id from app.cards where name = $1", "Cartão da A"); n != 0 {
		t.Fatalf("B leu %d cartões de A, quer 0", n)
	}
	if n := contarComo(t, ctx, pool, userA, "select id from app.cards where name = $1", "Cartão da A"); n != 1 {
		t.Fatalf("A viu %d dos próprios cartões, quer 1", n)
	}
}

// TestUserBNaoEditaCartaoDeA: UPDATE de B sobre o id de A não altera nada.
func TestUserBNaoEditaCartaoDeA(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	id := inserirCartao(t, ctx, amb, userA, "Intacto")
	pool := abrirApp(t, ctx, amb)

	n := executarComo(t, ctx, pool, userB,
		"update app.cards set name = 'Invadido' where id = $1", id)
	if n != 0 {
		t.Fatalf("B alterou %d cartões de A, quer 0", n)
	}
	if got := contarComo(t, ctx, pool, userA, "select id from app.cards where name = $1", "Intacto"); got != 1 {
		t.Fatalf("nome de A foi alterado por B")
	}
}

// TestUserBNaoExcluiCartaoDeA: o soft delete de B sobre o id de A não acha linha.
func TestUserBNaoExcluiCartaoDeA(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	id := inserirCartao(t, ctx, amb, userA, "Permanece")
	pool := abrirApp(t, ctx, amb)

	n := executarComo(t, ctx, pool, userB,
		"update app.cards set deleted_at = now() where id = $1 and deleted_at is null", id)
	if n != 0 {
		t.Fatalf("B excluiu %d cartões de A, quer 0", n)
	}
	if got := contarComo(t, ctx, pool, userA, "select id from app.cards where name = $1", "Permanece"); got != 1 {
		t.Fatalf("A perdeu o cartão excluído por B")
	}
}
