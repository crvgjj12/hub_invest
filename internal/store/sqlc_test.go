package store_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// usuarioUUID converte o UUID de teste, falhando se for inválido.
func usuarioUUID(t *testing.T, s string) uuid.UUID {
	t.Helper()
	id, err := uuid.Parse(s)
	if err != nil {
		t.Fatalf("uuid %q: %v", s, err)
	}
	return id
}

// TestSqlcFuncionaSobR com o código gerado pelo sqlc, dentro da transação com
// app.user_id. Prova que a camada gerada respeita o RLS: não é só SQL avulso.
func TestSqlcFuncionaSobR(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	inserirConta(t, ctx, amb, userA, "Conta da A")
	inserirConta(t, ctx, amb, userB, "Conta da B")

	pool := abrirApp(t, ctx, amb)

	var vistasA, vistasB int
	err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		contas, err := q.ListAccounts(ctx, sqldb.ListAccountsParams{Limite: 100})
		if err != nil {
			return err
		}
		vistasA = len(contas)
		for _, c := range contas {
			if c.Name == "Conta da B" {
				t.Errorf("A recebeu conta de B via sqlc: %s", c.Name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("consulta como A: %v", err)
	}
	if vistasA != 1 {
		t.Fatalf("A viu %d contas via sqlc, quer 1", vistasA)
	}

	err = store.WithUser(ctx, pool, userB, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		contas, err := q.ListAccounts(ctx, sqldb.ListAccountsParams{Limite: 100})
		if err != nil {
			return err
		}
		vistasB = len(contas)
		return nil
	})
	if err != nil {
		t.Fatalf("consulta como B: %v", err)
	}
	if vistasB != 1 {
		t.Fatalf("B viu %d contas via sqlc, quer 1", vistasB)
	}
}

// TestSqlcCriaContaDoProprioUsuario prova que INSERT via sqlc grava com o
// user_id certo e que a política de insert não deixa gravar para outro.
func TestSqlcCriaContaDoProprioUsuario(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	pool := abrirApp(t, ctx, amb)

	err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		conta, err := q.CreateAccount(ctx, sqldb.CreateAccountParams{
			UserID: usuarioUUID(t, userA),
			Name:   "Nova conta da A",
			Kind:   "checking",
		})
		if err != nil {
			return err
		}
		if conta.Name != "Nova conta da A" {
			t.Errorf("nome = %q", conta.Name)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("criar conta como A: %v", err)
	}

	// A vê 1; B vê 0.
	var nA, nB int
	_ = store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		c, err := sqldb.New(tx).ListAccounts(ctx, sqldb.ListAccountsParams{Limite: 100})
		nA = len(c)
		return err
	})
	_ = store.WithUser(ctx, pool, userB, func(tx pgx.Tx) error {
		c, err := sqldb.New(tx).ListAccounts(ctx, sqldb.ListAccountsParams{Limite: 100})
		nB = len(c)
		return err
	})
	if nA != 1 || nB != 0 {
		t.Fatalf("A=%d B=%d, quer A=1 B=0", nA, nB)
	}
}

// TestSqlcTentarGravarParaOutroUsuarioFalha prova a política de INSERT: mesmo
// mandando user_id de B, a política recusa quando a sessão é de A.
func TestSqlcTentarGravarParaOutroUsuarioFalha(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	pool := abrirApp(t, ctx, amb)

	err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		// user_id de B, sessão de A: WITH CHECK da política recusa.
		_, err := q.CreateAccount(ctx, sqldb.CreateAccountParams{
			UserID: usuarioUUID(t, userB),
			Name:   "Conta forjada",
			Kind:   "checking",
		})
		return err
	})
	if err == nil {
		t.Fatal("A gravou conta com user_id de B: a política de INSERT não barrou")
	}
}
