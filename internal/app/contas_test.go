package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// TestCriarEListarConta é o fluxo básico contra Postgres real, com o papel
// `hub_app` e RLS ativo.
func TestCriarEListarConta(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.servico()

	criada, err := svc.CriarConta(ctx, userA, app.ContaEntrada{
		Nome: "Conta corrente", Tipo: "checking", SaldoInicial: 250000,
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if criada.Nome != "Conta corrente" {
		t.Errorf("nome = %q", criada.Nome)
	}
	if criada.SaldoInicial != 250000 {
		t.Errorf("saldo = %d", criada.SaldoInicial)
	}

	lista, _, err := svc.ListarContas(ctx, userA, app.Pagina{}, app.FiltrosConta{})
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(lista) != 1 {
		t.Fatalf("listou %d, quer 1", len(lista))
	}
	if lista[0].ID != criada.ID {
		t.Errorf("id diferente")
	}
}

func TestObterConta(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.servico()

	criada, err := svc.CriarConta(ctx, userA, app.ContaEntrada{Nome: "Poupança", Tipo: "savings"})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	obtida, err := svc.ObterConta(ctx, userA, criada.ID)
	if err != nil {
		t.Fatalf("obter: %v", err)
	}
	if obtida.Nome != "Poupança" {
		t.Errorf("nome = %q", obtida.Nome)
	}
}

func TestObterContaInexistente(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.servico()

	_, err := svc.ObterConta(ctx, userA, uuid.New())
	if !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("erro = %v, quer ErrNaoEncontrado", err)
	}
}

// TestEditarContaAplicaSoOEnviado prova que campo nil não é tocado.
func TestEditarContaAplicaSoOEnviado(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.servico()

	criada, err := svc.CriarConta(ctx, userA, app.ContaEntrada{
		Nome: "Antiga", Tipo: "checking", SaldoInicial: 1000,
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	novoNome := "Nova"
	editada, err := svc.EditarConta(ctx, userA, criada.ID, app.ContaEdicao{Nome: &novoNome})
	if err != nil {
		t.Fatalf("editar: %v", err)
	}
	if editada.Nome != "Nova" {
		t.Errorf("nome = %q", editada.Nome)
	}
	// Tipo e saldo não foram enviados: continuam iguais.
	if editada.Tipo != "checking" {
		t.Errorf("tipo mudou para %q", editada.Tipo)
	}
	if editada.SaldoInicial != 1000 {
		t.Errorf("saldo mudou para %d", editada.SaldoInicial)
	}
}

// TestExcluirContaSomeDasListasMasPreservaHistorico é o critério do B05:
// excluído sai da lista sem quebrar o histórico.
func TestExcluirContaSomeDasListasMasPreservaHistorico(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.servico()

	criada, err := svc.CriarConta(ctx, userA, app.ContaEntrada{Nome: "Some", Tipo: "cash"})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	// Uma transação na conta, antes da exclusão.
	if _, err := amb.super.Exec(ctx, `
		insert into app.transactions (user_id, account_id, kind, amount, occurred_on, competencia)
		values ($1, $2, 'expense', 5000, '2026-03-10', '2026-03')`,
		userA, criada.ID); err != nil {
		t.Fatalf("inserir transação: %v", err)
	}

	if err := svc.ExcluirConta(ctx, userA, criada.ID); err != nil {
		t.Fatalf("excluir: %v", err)
	}

	// Saiu da lista.
	lista, _, err := svc.ListarContas(ctx, userA, app.Pagina{}, app.FiltrosConta{})
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(lista) != 0 {
		t.Fatalf("lista tem %d contas, quer 0", len(lista))
	}

	// Não é encontrada.
	if _, err := svc.ObterConta(ctx, userA, criada.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("obter após exclusão = %v, quer ErrNaoEncontrado", err)
	}

	// Mas a transação continua existindo: histórico preservado.
	var n int
	if err := amb.super.QueryRow(ctx,
		`select count(*) from app.transactions where account_id = $1`, criada.ID).Scan(&n); err != nil {
		t.Fatalf("contar transações: %v", err)
	}
	if n != 1 {
		t.Fatalf("transações após exclusão = %d, quer 1 (histórico preservado)", n)
	}
}

// TestExcluirDuasVezesNaoEncontra é o comportamento de idempotência do soft
// delete: a segunda chamada avisa que não há mais o que excluir.
func TestExcluirDuasVezesNaoEncontra(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.servico()

	criada, err := svc.CriarConta(ctx, userA, app.ContaEntrada{Nome: "X", Tipo: "other"})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if err := svc.ExcluirConta(ctx, userA, criada.ID); err != nil {
		t.Fatalf("primeira exclusão: %v", err)
	}
	if err := svc.ExcluirConta(ctx, userA, criada.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("segunda exclusão = %v, quer ErrNaoEncontrado", err)
	}
}

// TestValidacaoDeEntrada prova que o serviço valida antes do banco.
func TestValidacaoDeEntrada(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.servico()

	casos := []struct {
		nome string
		in   app.ContaEntrada
	}{
		{"nome vazio", app.ContaEntrada{Nome: "", Tipo: "checking"}},
		{"tipo inválido", app.ContaEntrada{Nome: "X", Tipo: "inexistente"}},
		{"saldo fora do inteiro seguro", app.ContaEntrada{Nome: "X", Tipo: "checking", SaldoInicial: 9007199254740992}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if _, err := svc.CriarConta(ctx, userA, c.in); !errors.Is(err, app.ErrCampoInvalido) {
				t.Fatalf("erro = %v, quer ErrCampoInvalido", err)
			}
		})
	}
}

// TestSaldoDaContaCalculado prova que o saldo é calculado, nunca gravado.
func TestSaldoDaContaCalculado(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.servico()

	criada, err := svc.CriarConta(ctx, userA, app.ContaEntrada{
		Nome: "Com saldo", Tipo: "checking", SaldoInicial: 100000,
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	// Receita e despesa.
	for _, tx := range []struct {
		kind   string
		amount int64
	}{
		{"income", 50000},
		{"expense", 20000},
	} {
		if _, err := amb.super.Exec(ctx, `
			insert into app.transactions (user_id, account_id, kind, amount, occurred_on, competencia)
			values ($1, $2, $3, $4, '2026-03-10', '2026-03')`,
			userA, criada.ID, tx.kind, tx.amount); err != nil {
			t.Fatalf("inserir %s: %v", tx.kind, err)
		}
	}

	saldo, err := svc.SaldoDaConta(ctx, userA, criada.ID)
	if err != nil {
		t.Fatalf("saldo: %v", err)
	}
	// 100000 + 50000 - 20000
	if saldo != 130000 {
		t.Fatalf("saldo = %d, quer 130000", saldo)
	}
}

// TestContaDeOutroUsuarioNaoEhAcessivel é o isolamento no nível de serviço.
func TestContaDeOutroUsuarioNaoEhAcessivel(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.servico()

	criada, err := svc.CriarConta(ctx, userA, app.ContaEntrada{Nome: "Da A", Tipo: "checking"})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	// B tenta acessar a conta de A.
	const userB = "22222222-2222-2222-2222-222222222222"
	if _, err := svc.ObterConta(ctx, userB, criada.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B obteve conta de A: %v", err)
	}
	if _, err := svc.EditarConta(ctx, userB, criada.ID, app.ContaEdicao{}); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B editou conta de A: %v", err)
	}
	if err := svc.ExcluirConta(ctx, userB, criada.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B excluiu conta de A: %v", err)
	}

	// A conta continua intacta para A.
	if _, err := svc.ObterConta(ctx, userA, criada.ID); err != nil {
		t.Fatalf("conta de A sumiu: %v", err)
	}
}
