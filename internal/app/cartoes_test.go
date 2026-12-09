package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/domain"
)

func strRef(s string) *string        { return &s }
func intRef(i int) *int              { return &i }
func uuidRef(u uuid.UUID) *uuid.UUID { return &u }

// entradaCartao é uma entrada válida, para os testes mudarem só o que importa.
func entradaCartao(nome string) app.CartaoEntrada {
	return app.CartaoEntrada{Nome: nome, LimiteCredito: 500000, DiaFechamento: 5, DiaVencimento: 15}
}

func TestCriarEListarCartao(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoCartoesService(amb.app)

	criado, err := svc.CriarCartao(ctx, userA, entradaCartao("Nubank"))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	lista, _, err := svc.ListarCartoes(ctx, userA, app.Pagina{})
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(lista) != 1 || lista[0].ID != criado.ID {
		t.Fatalf("listou %d, quer 1 com o id criado", len(lista))
	}
	if lista[0].LimiteCredito != 500000 || lista[0].DiaFechamento != 5 {
		t.Errorf("campos gravados = %+v", lista[0])
	}
}

func TestObterCartaoInexistente(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoCartoesService(amb.app)

	_, err := svc.ObterCartao(ctx, userA, uuid.New())
	if !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("erro = %v, quer ErrNaoEncontrado", err)
	}
}

// TestEditarCartaoAplicaSoOEnviado: mudar o fechamento não toca no nome.
func TestEditarCartaoAplicaSoOEnviado(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoCartoesService(amb.app)

	criado, err := svc.CriarCartao(ctx, userA, entradaCartao("Inter"))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	editado, err := svc.EditarCartao(ctx, userA, criado.ID, app.CartaoEdicao{DiaFechamento: intRef(10)})
	if err != nil {
		t.Fatalf("editar: %v", err)
	}
	if editado.DiaFechamento != 10 {
		t.Errorf("fechamento = %d, quer 10", editado.DiaFechamento)
	}
	if editado.Nome != "Inter" {
		t.Errorf("nome mudou para %q", editado.Nome)
	}
}

// TestEditarCartaoDesvinculaContaDePagamento cobre o null do contrato.
func TestEditarCartaoDesvinculaContaDePagamento(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	conta, err := amb.servico().CriarConta(ctx, userA, app.ContaEntrada{Nome: "Corrente", Tipo: "checking"})
	if err != nil {
		t.Fatalf("criar conta: %v", err)
	}
	svc := app.NovoCartoesService(amb.app)

	entrada := entradaCartao("Itaú")
	entrada.ContaPagamentoID = uuidRef(conta.ID)
	criado, err := svc.CriarCartao(ctx, userA, entrada)
	if err != nil {
		t.Fatalf("criar cartão: %v", err)
	}
	if criado.ContaPagamentoID == nil || *criado.ContaPagamentoID != conta.ID {
		t.Fatalf("conta de pagamento não gravou")
	}

	semConta, err := svc.EditarCartao(ctx, userA, criado.ID, app.CartaoEdicao{LimparContaPagamento: true})
	if err != nil {
		t.Fatalf("desvincular: %v", err)
	}
	if semConta.ContaPagamentoID != nil {
		t.Errorf("conta ainda vinculada: %v", *semConta.ContaPagamentoID)
	}
}

// TestContaDePagamentoDeOutroUsuarioDaReferenciaInvalida: a FK composta barra,
// e o erro é o mesmo de referência inexistente (sem oráculo de existência).
func TestContaDePagamentoDeOutroUsuarioDaReferenciaInvalida(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	contaDeB, err := amb.servico().CriarConta(ctx, userB, app.ContaEntrada{Nome: "Da B", Tipo: "checking"})
	if err != nil {
		t.Fatalf("criar conta de B: %v", err)
	}
	svc := app.NovoCartoesService(amb.app)

	entrada := entradaCartao("Roubo")
	entrada.ContaPagamentoID = uuidRef(contaDeB.ID)
	_, err = svc.CriarCartao(ctx, userA, entrada)

	var refErr *app.ErroDeReferencia
	if !errors.As(err, &refErr) {
		t.Fatalf("erro = %v, quer ErroDeReferencia", err)
	}
	if refErr.Campo != "paymentAccountId" {
		t.Errorf("campo = %q, quer paymentAccountId", refErr.Campo)
	}
	if !errors.Is(err, app.ErrCampoInvalido) {
		t.Errorf("não virou campo inválido (400)")
	}
}

// TestCartaoDeOutroUsuarioNaoEhAcessivel: B não lê, não edita e não exclui o
// cartão de A; A continua com ele.
func TestCartaoDeOutroUsuarioNaoEhAcessivel(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoCartoesService(amb.app)

	criado, err := svc.CriarCartao(ctx, userA, entradaCartao("Só da A"))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	if _, err := svc.ObterCartao(ctx, userB, criado.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Errorf("B leu cartão de A: %v", err)
	}
	if _, err := svc.EditarCartao(ctx, userB, criado.ID, app.CartaoEdicao{Nome: strRef("invadido")}); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Errorf("B editou cartão de A: %v", err)
	}
	if err := svc.ExcluirCartao(ctx, userB, criado.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Errorf("B excluiu cartão de A: %v", err)
	}

	lista, _, err := svc.ListarCartoes(ctx, userA, app.Pagina{})
	if err != nil {
		t.Fatalf("listar A: %v", err)
	}
	if len(lista) != 1 || lista[0].Nome != "Só da A" {
		t.Errorf("A perdeu ou teve alterado o próprio cartão: %+v", lista)
	}
}

// TestExcluirCartaoSomeDaListaEDoGet: soft delete; excluir de novo não acha.
func TestExcluirCartaoSomeDaListaEDoGet(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoCartoesService(amb.app)

	criado, err := svc.CriarCartao(ctx, userA, entradaCartao("Velho"))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if err := svc.ExcluirCartao(ctx, userA, criado.ID); err != nil {
		t.Fatalf("excluir: %v", err)
	}
	if _, err := svc.ObterCartao(ctx, userA, criado.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Errorf("cartão excluído ainda aparece no GET: %v", err)
	}
	if err := svc.ExcluirCartao(ctx, userA, criado.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Errorf("segunda exclusão = %v, quer ErrNaoEncontrado", err)
	}
	lista, _, err := svc.ListarCartoes(ctx, userA, app.Pagina{})
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(lista) != 0 {
		t.Errorf("excluído ainda na lista: %d", len(lista))
	}
}

// TestMelhorDiaDeCompraPeloFechamento: fechamento 5, mês de março de 2027 →
// dia 5, fatura de abril (compra no dia 5 cai na seguinte, regra D1).
func TestMelhorDiaDeCompraPeloFechamento(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoCartoesService(amb.app)

	criado, err := svc.CriarCartao(ctx, userA, entradaCartao("Nubank"))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	melhor, err := svc.MelhorDiaDeCompra(ctx, userA, criado.ID, domain.Calendar{Year: 2027, Month: time.March})
	if err != nil {
		t.Fatalf("melhor dia: %v", err)
	}
	if melhor.Dia != 5 {
		t.Errorf("dia = %d, quer 5", melhor.Dia)
	}
	if melhor.Competencia != (domain.Calendar{Year: 2027, Month: time.April}) {
		t.Errorf("competência = %s, quer 2027-04", melhor.Competencia)
	}
}

func TestValidacaoDeEntradaCartao(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoCartoesService(amb.app)

	casos := map[string]app.CartaoEntrada{
		"nome vazio":      {Nome: "", DiaFechamento: 5, DiaVencimento: 15},
		"fechamento zero": {Nome: "X", DiaFechamento: 0, DiaVencimento: 15},
		"vencimento 32":   {Nome: "X", DiaFechamento: 5, DiaVencimento: 32},
		"limite negativo": {Nome: "X", LimiteCredito: -1, DiaFechamento: 5, DiaVencimento: 15},
		"bandeira enorme": {Nome: "X", Bandeira: strRef(longo(41)), DiaFechamento: 5, DiaVencimento: 15},
	}
	for nome, entrada := range casos {
		if _, err := svc.CriarCartao(ctx, userA, entrada); !errors.Is(err, app.ErrCampoInvalido) {
			t.Errorf("%s: erro = %v, quer ErrCampoInvalido", nome, err)
		}
	}
}

// longo devolve uma string com n letras, para testar o teto de tamanho.
func longo(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'a'
	}
	return string(b)
}

// TestListarCartoesPaginaPorCursor: 3 cartões, página de 2, segunda página
// traz o restante sem repetir.
func TestListarCartoesPaginaPorCursor(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoCartoesService(amb.app)

	for _, n := range []string{"Alfa", "Beta", "Gama"} {
		if _, err := svc.CriarCartao(ctx, userA, entradaCartao(n)); err != nil {
			t.Fatalf("criar %s: %v", n, err)
		}
	}

	primeira, proximo, err := svc.ListarCartoes(ctx, userA, app.Pagina{Limite: 2})
	if err != nil {
		t.Fatalf("página 1: %v", err)
	}
	if len(primeira) != 2 || proximo == nil || !proximo.TemMais {
		t.Fatalf("página 1 = %d itens, próximo = %v", len(primeira), proximo)
	}
	segunda, _, err := svc.ListarCartoes(ctx, userA, app.Pagina{Limite: 2, Cursor: proximo.Cursor})
	if err != nil {
		t.Fatalf("página 2: %v", err)
	}
	if len(segunda) != 1 || segunda[0].Nome != "Gama" {
		t.Errorf("página 2 = %+v, quer só Gama", segunda)
	}
}

// TestCartaoDevolveLimiteDisponivel: limite menos compras; pagamento de fatura
// devolve o limite usado (ADR-003).
func TestCartaoDevolveLimiteDisponivel(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	cartoes := app.NovoCartoesService(amb.app)
	faturas := faturasSvc(amb)

	criado, err := cartoes.CriarCartao(ctx, userA, entradaCartao("Limite")) // limite 500000
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if criado.LimiteDisponivel == nil || *criado.LimiteDisponivel != 500000 {
		t.Fatalf("limite disponível do cartão novo = %v, quer 500000", criado.LimiteDisponivel)
	}
	conta := criarConta(t, ctx, amb, "Corrente")
	compraNoCartao(t, ctx, amb, criado.ID.String(), 30000)

	obtido, err := cartoes.ObterCartao(ctx, userA, criado.ID)
	if err != nil || obtido.LimiteDisponivel == nil || *obtido.LimiteDisponivel != 470000 {
		t.Fatalf("obter = %v (%v), quer 470000", obtido, err)
	}

	if _, _, err := faturas.ListarFaturas(ctx, userA, criado.ID, app.Pagina{}, app.FiltroFaturas{}); err != nil {
		t.Fatalf("listar faturas: %v", err)
	}
	if _, err := faturas.PagarFatura(ctx, userA, criado.ID, "2026-03",
		app.PagamentoFatura{ContaID: parseUUID(t, conta), Valor: 10000, Data: "2026-03-01"}); err != nil {
		t.Fatalf("pagar: %v", err)
	}

	lista, _, err := cartoes.ListarCartoes(ctx, userA, app.Pagina{})
	if err != nil || len(lista) != 1 || lista[0].LimiteDisponivel == nil || *lista[0].LimiteDisponivel != 480000 {
		t.Fatalf("listar = %+v (%v), quer limite disponível 480000", lista, err)
	}
}
