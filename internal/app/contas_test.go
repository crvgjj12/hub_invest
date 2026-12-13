package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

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

// TestListarContasDevolveSaldo prova que a listagem calcula o saldo a partir
// das transações efetivadas, como ObterConta já fazia (H-BUG-03).
func TestListarContasDevolveSaldo(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.servico()
	transacoes := amb.transacoes()

	conta, err := svc.CriarConta(ctx, userA, app.ContaEntrada{
		Nome: "Corrente", Tipo: "checking", SaldoInicial: 100000,
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if _, err := transacoes.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "income", Valor: 50000, Data: "2026-03-05", ContaID: &conta.ID,
	}); err != nil {
		t.Fatalf("receita: %v", err)
	}
	if _, err := transacoes.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 20000, Data: "2026-03-10", ContaID: &conta.ID,
	}); err != nil {
		t.Fatalf("despesa: %v", err)
	}

	lista, _, err := svc.ListarContas(ctx, userA, app.Pagina{}, app.FiltrosConta{})
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(lista) != 1 {
		t.Fatalf("listou %d, quer 1", len(lista))
	}
	if lista[0].Saldo == nil {
		t.Fatal("saldo ausente na listagem")
	}
	if *lista[0].Saldo != 130000 {
		t.Fatalf("saldo = %d, quer 130000", *lista[0].Saldo)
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

// relogioDoCalendario fixa "hoje" em 2027-03-15 (cenário da HX4-03).
func relogioDoCalendario() time.Time { return time.Date(2027, 3, 15, 12, 0, 0, 0, time.UTC) }

// TestContasMes prova o calendário do mês no cenário fixo da HX4-03: aluguel
// vencido (2% + 1% a.m.), receita prevista, fatura de cartão e dois itens que
// NÃO podem aparecer (café já posted sem recorrência, conta de fevereiro).
func TestContasMes(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoContasServiceComRelogio(amb.app, relogioDoCalendario)

	conta := criarConta(t, ctx, amb, "Corrente")
	cartao, _ := criarCartao(t, ctx, amb, "Nubank")
	const userB = "22222222-2222-2222-2222-222222222222"

	sql := func(consulta string, args ...any) {
		if _, err := amb.super.Exec(ctx, consulta, args...); err != nil {
			t.Fatalf("preparar cenário: %v", err)
		}
	}

	// Conta de B no mesmo mês: o isolamento de RLS precisa esconder.
	var contaB string
	if err := amb.super.QueryRow(ctx,
		`insert into app.accounts (user_id, name, kind) values ($1, 'Da B', 'checking') returning id::text`,
		userB).Scan(&contaB); err != nil {
		t.Fatalf("conta de B: %v", err)
	}

	// 1. Recorrência de aluguel vencida dia 10, com 2% de multa e 1% a.m.
	var aluguelRec string
	if err := amb.super.QueryRow(ctx, `
		insert into app.recurrences (user_id, account_id, kind, amount, description, day_of_month, start_comp)
		values ($1, $2, 'expense', 100000, 'Aluguel', 10, '2027-01') returning id::text`,
		userA, conta).Scan(&aluguelRec); err != nil {
		t.Fatalf("recorrência de aluguel: %v", err)
	}
	sql(`insert into app.transactions
		(user_id, account_id, recurrence_id, kind, status, amount, description, occurred_on, competencia,
		 late_fee_bp, interest_month_bp)
		values ($1, $2, $3, 'expense', 'planned', 100000, 'Aluguel', '2027-03-10', '2027-03', 200, 100)`,
		userA, conta, aluguelRec)

	// 2. Receita prevista dia 20.
	sql(`insert into app.transactions
		(user_id, account_id, kind, status, amount, description, occurred_on, competencia)
		values ($1, $2, 'income', 'planned', 50000, 'Freela', '2027-03-20', '2027-03')`,
		userA, conta)

	// 3. Fatura do cartão: compra na competência 2027-03, vence dia 12.
	sql(`insert into app.transactions
		(user_id, card_id, kind, status, amount, description, occurred_on, competencia)
		values ($1, $2, 'expense', 'posted', 30000, 'Mercado', '2027-02-15', '2027-03')`,
		userA, cartao)
	sql(`insert into app.invoices
		(user_id, card_id, competencia, status, closing_date, due_date)
		values ($1, $2, '2027-03', 'open', '2027-03-05', '2027-03-12')`,
		userA, cartao)

	// 4. Café já posted sem recorrência: NÃO é conta (R1).
	sql(`insert into app.transactions
		(user_id, account_id, kind, status, amount, description, occurred_on, competencia)
		values ($1, $2, 'expense', 'posted', 1500, 'Café', '2027-03-05', '2027-03')`,
		userA, conta)
	// 5. Conta de fevereiro: fora da competência (R3).
	sql(`insert into app.transactions
		(user_id, account_id, kind, status, amount, description, occurred_on, competencia)
		values ($1, $2, 'expense', 'planned', 7000, 'Internet fev', '2027-02-25', '2027-02')`,
		userA, conta)
	// 6. Conta de B no mês: invisível para A.
	sql(`insert into app.transactions
		(user_id, account_id, kind, status, amount, description, occurred_on, competencia)
		values ($1, $2, 'expense', 'planned', 99000, 'De B', '2027-03-14', '2027-03')`,
		userB, contaB)

	mes, err := svc.Mes(ctx, userA, "2027-03")
	if err != nil {
		t.Fatalf("mes: %v", err)
	}
	if len(mes.Itens) != 3 {
		t.Fatalf("itens = %d, quer 3 (café posted e fevereiro não entram): %+v", len(mes.Itens), mes.Itens)
	}

	// Ordem por vencimento: aluguel (10), fatura (12), receita (20).
	if got := mes.Itens[0].Vencimento.Format("2006-01-02"); got != "2027-03-10" {
		t.Fatalf("primeiro item vence %s, quer 2027-03-10", got)
	}
	aluguel := mes.Itens[0]
	if aluguel.Origem != app.BillOrigemTransacao || aluguel.Tipo != app.BillTipoPagar ||
		aluguel.Status != "atrasado" || aluguel.DiasAtraso != 5 {
		t.Fatalf("aluguel = %+v, quer transação pagar atrasado com 5 dias", aluguel)
	}
	// 100000 × 200/10000 = 2000; 100000 × 100 × 5/300000 = 166 (truncado).
	if aluguel.Valor != 100000 || aluguel.Multa != 2000 || aluguel.Juros != 166 || aluguel.TotalDevido != 102166 {
		t.Fatalf("encargos do aluguel = %+v, quer 100000/2000/166/102166", aluguel)
	}

	fatura := mes.Itens[1]
	if fatura.Origem != app.BillOrigemFatura || fatura.Status != "atrasado" || fatura.TotalDevido != 30000 {
		t.Fatalf("fatura = %+v, quer 30000 em atraso", fatura)
	}
	receita := mes.Itens[2]
	if receita.Tipo != app.BillTipoReceber || receita.Status != "pendente" || receita.Valor != 50000 {
		t.Fatalf("receita = %+v, quer 50000 pendente", receita)
	}

	if mes.APagar != 132166 || mes.AReceber != 50000 || mes.Atrasado != 132166 {
		t.Fatalf("totais = aPagar %d, aReceber %d, atrasado %d; quer 132166/50000/132166",
			mes.APagar, mes.AReceber, mes.Atrasado)
	}

	// Usuário B não vê nada de A (e A não vê B, provado acima pelos 3 itens).
	mesB, err := svc.Mes(ctx, userB, "2027-03")
	if err != nil {
		t.Fatalf("mes de B: %v", err)
	}
	if len(mesB.Itens) != 1 || mesB.Itens[0].Descricao != "De B" {
		t.Fatalf("mes de B = %+v, quer só a conta de B", mesB.Itens)
	}
}
