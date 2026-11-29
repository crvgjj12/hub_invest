package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

func (a *ambiente) transacoes() *app.TransacoesService {
	return app.NovoTransacoesService(a.app)
}

// TestCriarDespesaEReceita cobre os dois tipos básicos.
func TestCriarDespesaEReceita(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	idConta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	despesa, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 15000, Data: "2026-03-10", ContaID: &idConta,
	})
	if err != nil {
		t.Fatalf("criar despesa: %v", err)
	}
	if despesa.Competencia != "2026-03" {
		t.Errorf("competência derivada = %q, quer 2026-03", despesa.Competencia)
	}
	if despesa.Status != "posted" {
		t.Errorf("status padrão = %q, quer posted", despesa.Status)
	}

	receita, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "income", Valor: 500000, Data: "2026-03-05", ContaID: &idConta,
	})
	if err != nil {
		t.Fatalf("criar receita: %v", err)
	}
	if receita.Valor != 500000 {
		t.Errorf("valor = %d", receita.Valor)
	}
}

// TestContaOuCartaoNuncaOsDois é a regra do domínio aplicada na criação.
func TestTransacaoContaOuCartaoNuncaOsDois(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	conta := criarConta(t, ctx, amb, "Conta")
	_, cartao := criarCartao(t, ctx, amb, "Cartão")

	casos := []struct {
		nome   string
		conta  *string
		cartao *string
	}{
		{"os dois", &conta, &cartao},
		{"nenhum", nil, nil},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			entrada := app.TransacaoEntrada{Tipo: "expense", Valor: 1000, Data: "2026-03-10"}
			if c.conta != nil {
				id := parseUUID(t, *c.conta)
				entrada.ContaID = &id
			}
			if c.cartao != nil {
				id := parseUUID(t, *c.cartao)
				entrada.CartaoID = &id
			}
			_, err := svc.CriarTransacao(ctx, userA, entrada)
			if !errors.Is(err, app.ErrRegraDeNegocio) {
				t.Fatalf("erro = %v, quer ErrRegraDeNegocio", err)
			}
		})
	}
}

// TestTransferenciaExigeContasDiferentes cobre a regra de origem != destino.
func TestTransferenciaExigeContasDiferentes(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	a := criarConta(t, ctx, amb, "Conta A")
	b := criarConta(t, ctx, amb, "Conta B")

	// Mesma conta: recusa.
	idA := parseUUID(t, a)
	_, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "transfer", Valor: 5000, Data: "2026-03-10", ContaID: &idA, ContaDestinoID: &idA,
	})
	if !errors.Is(err, app.ErrRegraDeNegocio) {
		t.Fatalf("mesma conta: erro = %v", err)
	}

	// Contas diferentes: aceita.
	idB := parseUUID(t, b)
	tx, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "transfer", Valor: 5000, Data: "2026-03-10", ContaID: &idA, ContaDestinoID: &idB,
	})
	if err != nil {
		t.Fatalf("contas diferentes: %v", err)
	}
	if tx.ContaDestinoID == nil || *tx.ContaDestinoID != idB {
		t.Errorf("destino = %v", tx.ContaDestinoID)
	}
}

// TestEstornoNaoPassaDoOriginal é o critério do plano.
func TestEstornoNaoPassaDoOriginal(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	conta := criarConta(t, ctx, amb, "Conta")
	idConta := parseUUID(t, conta)

	original, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 10000, Data: "2026-03-10", ContaID: &idConta,
	})
	if err != nil {
		t.Fatalf("criar original: %v", err)
	}

	// Estorno parcial válido.
	_, err = svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "refund", Valor: 4000, Data: "2026-03-11", ContaID: &idConta, EstornoDeID: &original.ID,
	})
	if err != nil {
		t.Fatalf("estorno parcial: %v", err)
	}

	// Segundo estorno de 7000 estouraria (4000 + 7000 > 10000).
	_, err = svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "refund", Valor: 7000, Data: "2026-03-12", ContaID: &idConta, EstornoDeID: &original.ID,
	})
	if !errors.Is(err, app.ErrRegraDeNegocio) {
		t.Fatalf("estorno acima do original: erro = %v", err)
	}

	// O restante exato passa.
	_, err = svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "refund", Valor: 6000, Data: "2026-03-12", ContaID: &idConta, EstornoDeID: &original.ID,
	})
	if err != nil {
		t.Fatalf("estorno do restante: %v", err)
	}
}

// TestEstornoDeTransacaoInexistenteFalha cobre id inventado.
func TestEstornoDeTransacaoInexistenteFalha(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	conta := criarConta(t, ctx, amb, "Conta")
	idConta := parseUUID(t, conta)
	inexistente := parseUUID(t, "33333333-3333-3333-3333-333333333333")

	_, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "refund", Valor: 1000, Data: "2026-03-10", ContaID: &idConta, EstornoDeID: &inexistente,
	})
	if !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("erro = %v, quer ErrCampoInvalido", err)
	}
}

// TestSaldoRefleteTransacoes é o critério de que o saldo muda com as operações.
func TestSaldoRefleteTransacoes(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	contasSvc := amb.servico()

	conta, err := contasSvc.CriarConta(ctx, userA, app.ContaEntrada{
		Nome: "Com saldo", Tipo: "checking", SaldoInicial: 100000,
	})
	if err != nil {
		t.Fatalf("criar conta: %v", err)
	}

	// Receita, despesa e transferência.
	if _, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "income", Valor: 50000, Data: "2026-03-05", ContaID: &conta.ID,
	}); err != nil {
		t.Fatalf("receita: %v", err)
	}
	if _, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 20000, Data: "2026-03-10", ContaID: &conta.ID,
	}); err != nil {
		t.Fatalf("despesa: %v", err)
	}

	destino, err := contasSvc.CriarConta(ctx, userA, app.ContaEntrada{Nome: "Destino", Tipo: "savings"})
	if err != nil {
		t.Fatalf("criar destino: %v", err)
	}
	if _, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "transfer", Valor: 30000, Data: "2026-03-15",
		ContaID: &conta.ID, ContaDestinoID: &destino.ID,
	}); err != nil {
		t.Fatalf("transferência: %v", err)
	}

	// 100000 + 50000 - 20000 - 30000
	saldo, err := contasSvc.SaldoDaConta(ctx, userA, conta.ID)
	if err != nil {
		t.Fatalf("saldo: %v", err)
	}
	if saldo != 100000 {
		t.Fatalf("saldo = %d, quer 100000", saldo)
	}

	// O destino recebe os 30000.
	saldoDestino, err := contasSvc.SaldoDaConta(ctx, userA, destino.ID)
	if err != nil {
		t.Fatalf("saldo destino: %v", err)
	}
	if saldoDestino != 30000 {
		t.Fatalf("saldo destino = %d, quer 30000", saldoDestino)
	}
}

// TestFiltrosDeTransacao prova os filtros do critério.
func TestFiltrosDeTransacaoApp(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	conta := criarConta(t, ctx, amb, "Conta")
	idConta := parseUUID(t, conta)
	outra := criarConta(t, ctx, amb, "Outra")
	idOutra := parseUUID(t, outra)
	cat := criarCategoria(t, ctx, amb, "Mercado")
	idCat := parseUUID(t, cat)

	if _, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 1000, Data: "2026-03-10", ContaID: &idConta, CategoriaID: &idCat,
	}); err != nil {
		t.Fatalf("tx 1: %v", err)
	}
	if _, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "income", Valor: 5000, Data: "2026-04-01", ContaID: &idOutra,
	}); err != nil {
		t.Fatalf("tx 2: %v", err)
	}

	casos := []struct {
		nome     string
		filtros  app.FiltrosTransacao
		esperado int
	}{
		{"por competência", app.FiltrosTransacao{Competencia: strPtr("2026-03")}, 1},
		{"por conta", app.FiltrosTransacao{ContaID: &idConta}, 1},
		{"por categoria", app.FiltrosTransacao{CategoriaID: &idCat}, 1},
		{"por tipo", app.FiltrosTransacao{Tipo: strPtr("income")}, 1},
		{"competência vazia", app.FiltrosTransacao{Competencia: strPtr("2027-01")}, 0},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			lista, _, err := svc.ListarTransacoes(ctx, userA, app.Pagina{}, c.filtros)
			if err != nil {
				t.Fatalf("listar: %v", err)
			}
			if len(lista) != c.esperado {
				t.Fatalf("devolveu %d, quer %d", len(lista), c.esperado)
			}
		})
	}
}

// TestPaginaçãoDeTransacoesPorCursor cobre a paginação com ordem estável.
func TestPaginacaoDeTransacoesPorCursor(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	conta := criarConta(t, ctx, amb, "Conta")
	idConta := parseUUID(t, conta)

	// Todas na mesma data: o desempate por criada/id é que sustenta a ordem.
	for i := 0; i < 5; i++ {
		if _, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
			Tipo: "expense", Valor: int64(1000 + i), Data: "2026-03-10", ContaID: &idConta,
		}); err != nil {
			t.Fatalf("criar %d: %v", i, err)
		}
	}

	vistos := map[string]bool{}
	cursor := ""
	paginas := 0
	for {
		pagina, prox, err := svc.ListarTransacoes(ctx, userA,
			app.Pagina{Limite: 2, Cursor: cursor}, app.FiltrosTransacao{})
		if err != nil {
			t.Fatalf("listar: %v", err)
		}
		paginas++
		for _, tx := range pagina {
			if vistos[tx.ID.String()] {
				t.Fatalf("transação repetida: %s", tx.ID)
			}
			vistos[tx.ID.String()] = true
		}
		if prox == nil {
			break
		}
		cursor = prox.Cursor
		if paginas > 10 {
			t.Fatal("paginação não terminou")
		}
	}

	if len(vistos) != 5 {
		t.Fatalf("viu %d transações, quer 5", len(vistos))
	}
	if paginas != 3 {
		t.Fatalf("usou %d páginas, quer 3", paginas)
	}
}

// TestEditarTransacaoAplicaSoOEnviado cobre a edição parcial.
func TestEditarTransacaoAplicaSoOEnviado(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	conta := criarConta(t, ctx, amb, "Conta")
	idConta := parseUUID(t, conta)

	criada, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 10000, Data: "2026-03-10", ContaID: &idConta,
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	novoStatus := "planned"
	editada, err := svc.EditarTransacao(ctx, userA, criada.ID, app.TransacaoEdicao{Status: &novoStatus})
	if err != nil {
		t.Fatalf("editar: %v", err)
	}
	if editada.Status != "planned" {
		t.Errorf("status = %q", editada.Status)
	}
	// Valor e data não foram enviados: continuam iguais.
	if editada.Valor != 10000 {
		t.Errorf("valor mudou para %d", editada.Valor)
	}
	if editada.Data.Format("2006-01-02") != "2026-03-10" {
		t.Errorf("data mudou para %s", editada.Data)
	}
}

// TestExcluirTransacaoESaldo cobre soft delete refletindo no saldo.
func TestExcluirTransacaoESaldo(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	contasSvc := amb.servico()

	conta, err := contasSvc.CriarConta(ctx, userA, app.ContaEntrada{Nome: "Conta", Tipo: "checking"})
	if err != nil {
		t.Fatalf("criar conta: %v", err)
	}
	tx, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 5000, Data: "2026-03-10", ContaID: &conta.ID,
	})
	if err != nil {
		t.Fatalf("criar tx: %v", err)
	}

	saldo, _ := contasSvc.SaldoDaConta(ctx, userA, conta.ID)
	if saldo != -5000 {
		t.Fatalf("saldo = %d, quer -5000", saldo)
	}

	if err := svc.ExcluirTransacao(ctx, userA, tx.ID); err != nil {
		t.Fatalf("excluir: %v", err)
	}

	saldo, _ = contasSvc.SaldoDaConta(ctx, userA, conta.ID)
	if saldo != 0 {
		t.Fatalf("saldo após exclusão = %d, quer 0", saldo)
	}
	if _, err := svc.ObterTransacao(ctx, userA, tx.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("obter após exclusão = %v", err)
	}
}

// TestTransacaoDeOutroUsuarioNaoEhAcessivel é o isolamento.
func TestTransacaoDeOutroUsuarioNaoEhAcessivel(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	conta := criarConta(t, ctx, amb, "Conta")
	idConta := parseUUID(t, conta)

	criada, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 1000, Data: "2026-03-10", ContaID: &idConta,
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	const userB = "22222222-2222-2222-2222-222222222222"
	if _, err := svc.ObterTransacao(ctx, userB, criada.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B obteve transação de A: %v", err)
	}
	if err := svc.ExcluirTransacao(ctx, userB, criada.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B excluiu transação de A: %v", err)
	}

	// A listagem de B está vazia.
	listaB, _, err := svc.ListarTransacoes(ctx, userB, app.Pagina{}, app.FiltrosTransacao{})
	if err != nil {
		t.Fatalf("listar como B: %v", err)
	}
	if len(listaB) != 0 {
		t.Fatalf("B viu %d transações, quer 0", len(listaB))
	}
}

// parseUUID converte string em uuid, falhando o teste se inválido.
func parseUUID(t *testing.T, s string) uuid.UUID {
	t.Helper()
	id, err := uuid.Parse(s)
	if err != nil {
		t.Fatalf("uuid %q: %v", s, err)
	}
	return id
}

// ---- helpers ----

func criarConta(t *testing.T, ctx context.Context, amb *ambiente, nome string) string {
	t.Helper()
	c, err := amb.servico().CriarConta(ctx, userA, app.ContaEntrada{Nome: nome, Tipo: "checking"})
	if err != nil {
		t.Fatalf("criar conta %q: %v", nome, err)
	}
	return c.ID.String()
}

func criarCartao(t *testing.T, ctx context.Context, amb *ambiente, nome string) (string, string) {
	t.Helper()
	var id string
	err := amb.super.QueryRow(ctx, `
		insert into app.cards (user_id, name, closing_day, due_day)
		values ($1, $2, 20, 10) returning id::text`, userA, nome).Scan(&id)
	if err != nil {
		t.Fatalf("criar cartão %q: %v", nome, err)
	}
	return id, id
}

func criarCategoria(t *testing.T, ctx context.Context, amb *ambiente, nome string) string {
	t.Helper()
	c, err := amb.categorias().CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: nome, Tipo: "expense", Natureza: "variable",
	})
	if err != nil {
		t.Fatalf("criar categoria %q: %v", nome, err)
	}
	return c.ID.String()
}
