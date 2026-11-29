package store_test

import (
	"context"
	"strings"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

// abrirApp abre um pool como `hub_app` com a CA de teste, igual à API fará.
func abrirApp(t *testing.T, ctx context.Context, amb *ambiente) *pgxpool.Pool {
	t.Helper()
	pool, err := store.NewPool(ctx, store.Config{
		ConnectionString: amb.dsnComPapel(t, "hub_app", senhaApp),
		RootCertPEM:      amb.rootPEM,
		MaxConns:         2,
	})
	if err != nil {
		t.Fatalf("abrir pool hub_app: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// contarComo roda um select numa transação com app.user_id e devolve a
// contagem de linhas. userID vazio simula requisição sem sujeito.
func contarComo(t *testing.T, ctx context.Context, pool *pgxpool.Pool, userID, consulta string, args ...any) int {
	t.Helper()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if userID != "" {
		if _, err := tx.Exec(ctx, "select set_config('app.user_id', $1, true)", userID); err != nil {
			t.Fatalf("set_config: %v", err)
		}
	}

	rows, err := tx.Query(ctx, consulta, args...)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()

	n := 0
	for rows.Next() {
		n++
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	return n
}

// TestUserANaoLeDadoDeUserB é o critério central: com app.user_id = A, o RLS
// devolve zero linhas das contas de B.
func TestUserANaoLeDadoDeUserB(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	inserirConta(t, ctx, amb, userA, "Conta da A")
	inserirConta(t, ctx, amb, userB, "Conta da B")

	pool := abrirApp(t, ctx, amb)

	if n := contarComo(t, ctx, pool, userA, "select id from app.accounts"); n != 1 {
		t.Fatalf("A viu %d contas, quer 1", n)
	}
	if n := contarComo(t, ctx, pool, userB, "select id from app.accounts"); n != 1 {
		t.Fatalf("B viu %d contas, quer 1", n)
	}
	if n := contarComo(t, ctx, pool, userA, "select id from app.accounts where name = $1", "Conta da B"); n != 0 {
		t.Fatalf("A viu %d contas de B, quer 0", n)
	}
}

// TestSemUserIdNenhumaLinha é o "nega por padrão".
func TestSemUserIdNenhumaLinha(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	inserirConta(t, ctx, amb, userA, "Conta da A")
	pool := abrirApp(t, ctx, amb)

	if n := contarComo(t, ctx, pool, "", "select id from app.accounts"); n != 0 {
		t.Fatalf("sem app.user_id, viu %d linhas, quer 0", n)
	}
}

// TestUserIdVoltaAoAnteriorProximaRequisicao prova que o set_config(...,true)
// não vaza para a conexão seguinte do pool — o risco clássico de vazar dado
// entre requisições numa conexão reutilizada.
func TestUserIdVoltaAoAnteriorProximaRequisicao(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	inserirConta(t, ctx, amb, userA, "Conta da A")
	inserirConta(t, ctx, amb, userB, "Conta da B")

	// Pool de UMA conexão: força reutilização.
	pool, err := store.NewPool(ctx, store.Config{
		ConnectionString: amb.dsnComPapel(t, "hub_app", senhaApp),
		RootCertPEM:      amb.rootPEM,
		MaxConns:         1,
	})
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	// Requisição de A.
	if n := contarComo(t, ctx, pool, userA, "select id from app.accounts"); n != 1 {
		t.Fatalf("A viu %d, quer 1", n)
	}
	// Requisição seguinte SEM user_id, na mesma conexão reutilizada.
	if n := contarComo(t, ctx, pool, "", "select id from app.accounts"); n != 0 {
		t.Fatalf("user_id vazou para a próxima requisição: viu %d linhas, quer 0", n)
	}
	// E a de B vê só a de B.
	if n := contarComo(t, ctx, pool, userB, "select id from app.accounts"); n != 1 {
		t.Fatalf("B viu %d, quer 1", n)
	}
}

// TestUserANaoAlteraDadoDeB prova que UPDATE também é filtrado.
func TestUserANaoAlteraDadoDeB(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	idB := inserirConta(t, ctx, amb, userB, "Conta da B")
	pool := abrirApp(t, ctx, amb)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	if _, err := tx.Exec(ctx, "select set_config('app.user_id', $1, true)", userA); err != nil {
		t.Fatalf("set_config: %v", err)
	}
	res, err := tx.Exec(ctx, "update app.accounts set name = $1 where id = $2", "HACK", idB)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	linhas := res.RowsAffected()
	_ = tx.Rollback(ctx)

	if linhas != 0 {
		t.Fatalf("A alterou %d linhas de B, quer 0", linhas)
	}

	var nome string
	if err := amb.pool.QueryRow(ctx, "select name from app.accounts where id = $1", idB).Scan(&nome); err != nil {
		t.Fatalf("ler nome de B: %v", err)
	}
	if nome != "Conta da B" {
		t.Fatalf("nome de B virou %q", nome)
	}
}

// TestUserANaoReferenciaContaDeB prova P7: a FK composta impede gravar
// transação apontando para conta de outro usuário.
func TestUserANaoReferenciaContaDeB(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	idB := inserirConta(t, ctx, amb, userB, "Conta da B")
	pool := abrirApp(t, ctx, amb)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "select set_config('app.user_id', $1, true)", userA); err != nil {
		t.Fatalf("set_config: %v", err)
	}

	_, err = tx.Exec(ctx, `
		insert into app.transactions (user_id, account_id, kind, amount, occurred_on, competencia)
		values ($1, $2, 'expense', 1000, current_date, '2026-03')`, userA, idB)
	if err == nil {
		t.Fatal("gravou transação de A apontando conta de B: a FK composta não barrou")
	}
	if !strings.Contains(err.Error(), "foreign key") {
		t.Fatalf("erro inesperado (esperava violação de FK): %v", err)
	}
}

// TestContaOuCartaoNuncaOsDois prova a constraint do domínio no banco.
func TestContaOuCartaoNuncaOsDois(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	idA := inserirConta(t, ctx, amb, userA, "Conta da A")
	idCartao := inserirCartao(t, ctx, amb, userA, "Cartão da A")

	casos := []struct {
		nome    string
		conta   any
		cartao  any
		queroOK bool
	}{
		{"só conta", idA, nil, true},
		{"só cartão", nil, idCartao, true},
		{"os dois", idA, idCartao, false},
		{"nenhum", nil, nil, false},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := amb.pool.Exec(ctx, `
				insert into app.transactions (user_id, account_id, card_id, kind, amount, occurred_on, competencia)
				values ($1, $2, $3, 'expense', 1000, current_date, '2026-03')`,
				userA, c.conta, c.cartao)
			if c.queroOK && err != nil {
				t.Fatalf("deveria aceitar: %v", err)
			}
			if !c.queroOK && err == nil {
				t.Fatal("deveria recusar")
			}
		})
	}
}

// TestTransferenciaExigeContasDiferentes prova a regra de origem != destino.
func TestTransferenciaExigeContasDiferentes(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	idA := inserirConta(t, ctx, amb, userA, "Conta da A")
	idB := inserirConta(t, ctx, amb, userA, "Outra conta da A")

	// Origem == destino: recusa.
	_, err := amb.pool.Exec(ctx, `
		insert into app.transactions (user_id, account_id, transfer_account_id, kind, amount, occurred_on, competencia)
		values ($1, $2, $2, 'transfer', 5000, current_date, '2026-03')`, userA, idA)
	if err == nil {
		t.Fatal("aceitou transferência para a mesma conta")
	}

	// Contas diferentes: aceita.
	_, err = amb.pool.Exec(ctx, `
		insert into app.transactions (user_id, account_id, transfer_account_id, kind, amount, occurred_on, competencia)
		values ($1, $2, $3, 'transfer', 5000, current_date, '2026-03')`, userA, idA, idB)
	if err != nil {
		t.Fatalf("recusou transferência entre contas diferentes: %v", err)
	}
}

// TestDinheiroForaDoInteiroSeguroRecusado prova o limite de 2^53-1 no banco.
func TestDinheiroForaDoInteiroSeguroRecusado(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	idA := inserirConta(t, ctx, amb, userA, "Conta da A")

	_, err := amb.pool.Exec(ctx, `
		insert into app.transactions (user_id, account_id, kind, amount, occurred_on, competencia)
		values ($1, $2, 'expense', $3, current_date, '2026-03')`,
		userA, idA, int64(9007199254740992))
	if err == nil {
		t.Fatal("aceitou valor acima do inteiro seguro do JavaScript")
	}
}

func inserirConta(t *testing.T, ctx context.Context, amb *ambiente, userID, nome string) string {
	t.Helper()
	var id string
	err := amb.pool.QueryRow(ctx,
		`insert into app.accounts (user_id, name, kind) values ($1, $2, 'checking') returning id`,
		userID, nome).Scan(&id)
	if err != nil {
		t.Fatalf("inserir conta %q: %v", nome, err)
	}
	return id
}

func inserirCartao(t *testing.T, ctx context.Context, amb *ambiente, userID, nome string) string {
	t.Helper()
	var id string
	err := amb.pool.QueryRow(ctx,
		`insert into app.cards (user_id, name, closing_day, due_day) values ($1, $2, 20, 10) returning id`,
		userID, nome).Scan(&id)
	if err != nil {
		t.Fatalf("inserir cartão %q: %v", nome, err)
	}
	return id
}
