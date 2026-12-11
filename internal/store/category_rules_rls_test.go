package store_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// semearRegra cria categoria + regra do usuario (pool admin) e devolve os ids.
func semearRegra(t *testing.T, ctx context.Context, amb *ambiente, userID, pattern string) (catID, regraID string) {
	t.Helper()
	catID = inserirCategoria(t, ctx, amb, userID, "Cat "+pattern)
	if err := amb.pool.QueryRow(ctx, `
		insert into app.category_rules (user_id, pattern_norm, category_id)
		values ($1, $2, $3) returning id`, userID, pattern, catID).Scan(&regraID); err != nil {
		t.Fatalf("semear regra: %v", err)
	}
	return catID, regraID
}

// TestUserBNaoLeNemApagaRegraDeA: RLS esconde a regra de A e o DELETE de B
// nao alcanca a linha (o grant de delete do dono nao vaza).
func TestUserBNaoLeNemApagaRegraDeA(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	_, regraA := semearRegra(t, ctx, amb, userA, "padaria")
	semearRegra(t, ctx, amb, userB, "mercado")
	pool := abrirApp(t, ctx, amb)

	if n := contarComo(t, ctx, pool, userB, "select id from app.category_rules"); n != 1 {
		t.Errorf("B viu %d regras, quer 1 (so a dele)", n)
	}
	if n := contarComo(t, ctx, pool, userB,
		"select id from app.category_rules where id = $1", regraA); n != 0 {
		t.Errorf("B leu a regra de A, quer 0")
	}
	if n := executarComo(t, ctx, pool, userB,
		"delete from app.category_rules where id = $1", regraA); n != 0 {
		t.Fatalf("B apagou %d regra(s) de A, quer 0", n)
	}
	if n := contarComo(t, ctx, pool, userA,
		"select id from app.category_rules where id = $1", regraA); n != 1 {
		t.Fatalf("regra de A sumiu depois do DELETE de B")
	}
	// O dono apaga a propria regra: grant estreito da 00016.
	if n := executarComo(t, ctx, pool, userA,
		"delete from app.category_rules where id = $1", regraA); n != 1 {
		t.Fatalf("A apagou %d regras proprias, quer 1", n)
	}
}

// TestRegraComCategoriaDeOutroUsuarioFalhaPorFK: a FK composta
// (category_id, user_id) barra categoria de B na regra de A.
func TestRegraComCategoriaDeOutroUsuarioFalhaPorFK(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	catB, _ := semearRegra(t, ctx, amb, userB, "mercado")
	_, err := amb.pool.Exec(ctx, `
		insert into app.category_rules (user_id, pattern_norm, category_id)
		values ($1, 'padaria', $2)`, userA, catB)
	if err == nil {
		t.Fatal("regra de A aceitou categoria de B; a FK composta nao barrou")
	}
}

// TestCorrecaoContaAteOLimiarEDispensa: upsert soma 1 por correcao, a consulta
// de pendentes so mostra count >= 3 e nao dispensadas, e dispensar some da lista.
func TestCorrecaoContaAteOLimiarEDispensa(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	catA, _ := semearRegra(t, ctx, amb, userA, "padaria")
	pool := abrirApp(t, ctx, amb)

	upsert := func() (int32, int) {
		t.Helper()
		var count int32
		var pendentes int
		err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
			q := sqldb.New(tx)
			c, err := q.UpsertCategoryCorrection(ctx, sqldb.UpsertCategoryCorrectionParams{
				UserID:       usuarioUUID(t, userA),
				PatternNorm:  "padaria",
				ToCategoryID: usuarioUUID(t, catA),
			})
			if err != nil {
				return err
			}
			count = c.Count
			lista, err := q.ListPendingCategoryCorrections(ctx)
			pendentes = len(lista)
			return err
		})
		if err != nil {
			t.Fatalf("upsert correcao: %v", err)
		}
		return count, pendentes
	}

	if c, p := upsert(); c != 1 || p != 0 {
		t.Fatalf("1a correcao: count=%d pendentes=%d, quer 1 e 0", c, p)
	}
	if c, p := upsert(); c != 2 || p != 0 {
		t.Fatalf("2a correcao: count=%d pendentes=%d, quer 2 e 0", c, p)
	}
	if c, p := upsert(); c != 3 || p != 1 {
		t.Fatalf("3a correcao: count=%d pendentes=%d, quer 3 e 1", c, p)
	}

	err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		n, err := q.DismissCategoryCorrection(ctx, sqldb.DismissCategoryCorrectionParams{
			PatternNorm:  "padaria",
			ToCategoryID: usuarioUUID(t, catA),
		})
		if err != nil || n != 1 {
			t.Fatalf("dispensar: n=%d err=%v", n, err)
		}
		lista, err := q.ListPendingCategoryCorrections(ctx)
		if err != nil {
			return err
		}
		if len(lista) != 0 {
			t.Errorf("depois de dispensar ainda ha %d pendente(s)", len(lista))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("dispensar correcao: %v", err)
	}
}

// TestUserBNaoVeCorrecaoDeA: a correcao de A nao aparece para B.
func TestUserBNaoVeCorrecaoDeA(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	catA, _ := semearRegra(t, ctx, amb, userA, "padaria")
	if _, err := amb.pool.Exec(ctx, `
		insert into app.category_corrections (user_id, pattern_norm, to_category_id, count)
		values ($1, 'padaria', $2, 5)`, userA, catA); err != nil {
		t.Fatalf("semear correcao: %v", err)
	}
	pool := abrirApp(t, ctx, amb)

	n := contarComo(t, ctx, pool, userB,
		"select pattern_norm from app.category_corrections")
	if n != 0 {
		t.Errorf("B viu %d correcoes de A, quer 0", n)
	}
	if n := contarComo(t, ctx, pool, userA,
		"select pattern_norm from app.category_corrections"); n != 1 {
		t.Errorf("A viu %d correcoes proprias, quer 1", n)
	}
}

