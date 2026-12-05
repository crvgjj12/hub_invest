package store_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// contarComoSessao conta, na sessão do usuário `sessao` (hub_app, RLS ativa),
// todas as linhas visíveis da tabela e quantas delas pertencem a `alvo`.
func contarComoSessao(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tabela, sessao, alvo string) (visiveis, doAlvo int) {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, "select set_config('app.user_id', $1, true)", sessao); err != nil {
		t.Fatalf("set_config: %v", err)
	}
	if err := tx.QueryRow(ctx, "select count(*) from app."+tabela).Scan(&visiveis); err != nil {
		t.Fatalf("contar visíveis %s: %v", tabela, err)
	}
	q := "select count(*) from app." + tabela + " where user_id = $1"
	if err := tx.QueryRow(ctx, q, alvo).Scan(&doAlvo); err != nil {
		t.Fatalf("contar do alvo %s: %v", tabela, err)
	}
	return visiveis, doAlvo
}

// TestRLSUsuarioBNaoLeDadoDeA prova isolamento de leitura por RLS, com DB real:
// na sessão de B, nenhuma tabela do SEG-1 mostra linha de A, e B vê exatamente
// as próprias linhas.
func TestRLSUsuarioBNaoLeDadoDeA(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)
	tornarTabelasDoMigrator(t, ctx, amb)

	pool := abrirApp(t, ctx, amb)

	semearContaCompleta(t, ctx, amb, userA)
	semearContaCompleta(t, ctx, amb, userB)

	for _, tab := range tabelasDoUsuario {
		esperadoB := contarDoUsuario(t, ctx, amb, tab, userB)
		if esperadoB == 0 {
			t.Fatalf("semeadura falhou: %s vazia para userB", tab)
		}
		visiveis, doA := contarComoSessao(t, ctx, pool, tab, userB, userA)
		if doA != 0 {
			t.Errorf("RLS: sessão de userB leu %d linha(s) de userA em %s", doA, tab)
		}
		if visiveis != esperadoB {
			t.Errorf("RLS: sessão de userB vê %d linha(s) em %s, esperado %d (só as próprias)", visiveis, tab, esperadoB)
		}
	}
}
