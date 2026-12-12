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
func int64Ref(i int64) *int64        { return &i }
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

// entradaAdicional monta a entrada de um cartão adicional.
func entradaAdicional(nome string, pai uuid.UUID, limite int64) app.CartaoEntrada {
	e := entradaCartao(nome)
	e.ParentCardID = uuidRef(pai)
	e.LimiteCredito = limite
	return e
}

// TestAdicionalHerdaFechamentoEAlerta: adicional herda dia de fechamento e
// vencimento do titular, ignora os enviados e nasce com alerta padrão 3.
func TestAdicionalHerdaFechamentoEAlerta(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoCartoesService(amb.app)
	titular, err := svc.CriarCartao(ctx, userA, entradaCartao("Titular"))
	if err != nil {
		t.Fatalf("criar titular: %v", err)
	}
	entrada := entradaAdicional("Adicional", titular.ID, 100000)
	entrada.DiaFechamento = 10 // divergente: deve ser ignorado
	entrada.DiaVencimento = 20
	entrada.HolderName = strRef("Maria")
	filho, err := svc.CriarCartao(ctx, userA, entrada)
	if err != nil {
		t.Fatalf("criar adicional: %v", err)
	}
	if filho.ParentCardID == nil || *filho.ParentCardID != titular.ID {
		t.Errorf("parentCardId = %v, quer %s", filho.ParentCardID, titular.ID)
	}
	if filho.DiaFechamento != 5 || filho.DiaVencimento != 15 {
		t.Errorf("agenda = %d/%d, quer herdada 5/15", filho.DiaFechamento, filho.DiaVencimento)
	}
	if filho.HolderName == nil || *filho.HolderName != "Maria" {
		t.Errorf("portador = %v, quer Maria", filho.HolderName)
	}
	if filho.ClosingAlertDays == nil || *filho.ClosingAlertDays != 3 {
		t.Errorf("alerta = %v, quer padrão 3", filho.ClosingAlertDays)
	}
	if filho.LimiteDisponivel == nil || *filho.LimiteDisponivel != 100000 {
		t.Errorf("disponível = %v, quer 100000 (sublimite)", filho.LimiteDisponivel)
	}
}

// TestAdicionalDeAdicionalEhRecusado: profundidade máxima 1 (R4).
func TestAdicionalDeAdicionalEhRecusado(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoCartoesService(amb.app)
	titular, err := svc.CriarCartao(ctx, userA, entradaCartao("Titular"))
	if err != nil {
		t.Fatalf("criar titular: %v", err)
	}
	filho, err := svc.CriarCartao(ctx, userA, entradaAdicional("Filho", titular.ID, 10000))
	if err != nil {
		t.Fatalf("criar filho: %v", err)
	}
	_, err = svc.CriarCartao(ctx, userA, entradaAdicional("Neto", filho.ID, 5000))
	if !errors.Is(err, app.ErrProfundidadeAdicional) {
		t.Fatalf("neto = %v, quer ErrProfundidadeAdicional", err)
	}
}

// TestSublimiteAcimaDoTitularEhRecusado e o adicional de outro usuário é
// invisível (404, sem oráculo de existência).
func TestSublimiteAcimaDoTitularEhRecusado(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoCartoesService(amb.app)
	titular, err := svc.CriarCartao(ctx, userA, entradaCartao("Titular")) // 500000
	if err != nil {
		t.Fatalf("criar titular: %v", err)
	}
	if _, err := svc.CriarCartao(ctx, userA, entradaAdicional("Gordo", titular.ID, 500001)); !errors.Is(err, app.ErrSublimiteExcedido) {
		t.Fatalf("sublimite alto = %v, quer ErrSublimiteExcedido", err)
	}
	if _, err := svc.CriarCartao(ctx, userB, entradaAdicional("Alheio", titular.ID, 1000)); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("adicional de B no titular de A = %v, quer ErrNaoEncontrado", err)
	}
}

// TestTitularComAdicionalNaoEhExcluido: 409 do contrato; some o filho, pode.
func TestTitularComAdicionalNaoEhExcluido(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoCartoesService(amb.app)
	titular, err := svc.CriarCartao(ctx, userA, entradaCartao("Titular"))
	if err != nil {
		t.Fatalf("criar titular: %v", err)
	}
	filho, err := svc.CriarCartao(ctx, userA, entradaAdicional("Filho", titular.ID, 10000))
	if err != nil {
		t.Fatalf("criar filho: %v", err)
	}
	if err := svc.ExcluirCartao(ctx, userA, titular.ID); !errors.Is(err, app.ErrCartaoPossuiAdicionais) {
		t.Fatalf("excluir titular = %v, quer ErrCartaoPossuiAdicionais", err)
	}
	if err := svc.ExcluirCartao(ctx, userA, filho.ID); err != nil {
		t.Fatalf("excluir filho: %v", err)
	}
	if err := svc.ExcluirCartao(ctx, userA, titular.ID); err != nil {
		t.Fatalf("excluir titular sem filho: %v", err)
	}
}

// TestLimiteCompartilhado: titular 1000, filho sublimite 600; gastos 300/200
// → disponível titular 500 e disponível filho min(500, 400) = 400.
func TestLimiteCompartilhado(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoCartoesService(amb.app)
	titular, err := svc.CriarCartao(ctx, userA, entradaCartao("Titular"))
	if err != nil {
		t.Fatalf("criar titular: %v", err)
	}
	if _, err := svc.EditarCartao(ctx, userA, titular.ID, app.CartaoEdicao{LimiteCredito: int64Ref(1000)}); err != nil {
		t.Fatalf("fixar limite: %v", err)
	}
	filho, err := svc.CriarCartao(ctx, userA, entradaAdicional("Filho", titular.ID, 600))
	if err != nil {
		t.Fatalf("criar filho: %v", err)
	}
	compraNoCartao(t, ctx, amb, titular.ID.String(), 300)
	compraNoCartao(t, ctx, amb, filho.ID.String(), 200)

	pai, err := svc.ObterCartao(ctx, userA, titular.ID)
	if err != nil || pai.LimiteDisponivel == nil || *pai.LimiteDisponivel != 500 {
		t.Fatalf("titular = %+v (%v), quer disponível 500", pai, err)
	}
	f, err := svc.ObterCartao(ctx, userA, filho.ID)
	if err != nil || f.LimiteDisponivel == nil || *f.LimiteDisponivel != 400 {
		t.Fatalf("adicional = %+v (%v), quer disponível 400", f, err)
	}
}

// TestEditarTitularSincronizaAdicionais: mudar fechamento/vencimento no
// titular arrasta os adicionais na mesma transação (R5).
func TestEditarTitularSincronizaAdicionais(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoCartoesService(amb.app)
	titular, err := svc.CriarCartao(ctx, userA, entradaCartao("Titular"))
	if err != nil {
		t.Fatalf("criar titular: %v", err)
	}
	filho, err := svc.CriarCartao(ctx, userA, entradaAdicional("Filho", titular.ID, 10000))
	if err != nil {
		t.Fatalf("criar filho: %v", err)
	}
	if _, err := svc.EditarCartao(ctx, userA, titular.ID, app.CartaoEdicao{DiaFechamento: intRef(8), DiaVencimento: intRef(18)}); err != nil {
		t.Fatalf("editar titular: %v", err)
	}
	f, err := svc.ObterCartao(ctx, userA, filho.ID)
	if err != nil || f.DiaFechamento != 8 || f.DiaVencimento != 18 {
		t.Fatalf("filho = %+v (%v), quer 8/18 herdados", f, err)
	}
}

// TestEditarAdicionalNaoMudaAgenda: a agenda do adicional vem do titular.
func TestEditarAdicionalNaoMudaAgenda(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoCartoesService(amb.app)
	titular, err := svc.CriarCartao(ctx, userA, entradaCartao("Titular"))
	if err != nil {
		t.Fatalf("criar titular: %v", err)
	}
	filho, err := svc.CriarCartao(ctx, userA, entradaAdicional("Filho", titular.ID, 10000))
	if err != nil {
		t.Fatalf("criar filho: %v", err)
	}
	if _, err := svc.EditarCartao(ctx, userA, filho.ID, app.CartaoEdicao{DiaFechamento: intRef(9)}); !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("mudar fechamento do adicional = %v, quer ErrCampoInvalido", err)
	}
	if _, err := svc.EditarCartao(ctx, userA, filho.ID, app.CartaoEdicao{LimiteCredito: int64Ref(500001)}); !errors.Is(err, app.ErrSublimiteExcedido) {
		t.Fatalf("sublimite de novo acima do titular = %v, quer ErrSublimiteExcedido", err)
	}
}

// TestListarAlertasFechamento: titular fecha em 2026-03-05, asOf 03-03, com
// compra no titular e no adicional na competência 2026-03.
func TestListarAlertasFechamento(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoCartoesService(amb.app)
	titular, err := svc.CriarCartao(ctx, userA, entradaCartao("Nubank")) // fecha 5, vence 15
	if err != nil {
		t.Fatalf("criar titular: %v", err)
	}
	filho, err := svc.CriarCartao(ctx, userA, entradaAdicional("Filho", titular.ID, 100000))
	if err != nil {
		t.Fatalf("criar filho: %v", err)
	}
	compraNoCartao(t, ctx, amb, titular.ID.String(), 10000)
	compraNoCartao(t, ctx, amb, filho.ID.String(), 20000)

	hoje := time.Date(2026, 3, 3, 12, 0, 0, 0, time.UTC)
	alertas, err := svc.ListarAlertasFechamento(ctx, userA, hoje)
	if err != nil {
		t.Fatalf("alertas: %v", err)
	}
	if len(alertas) != 1 {
		t.Fatalf("alertas = %+v, quer 1", alertas)
	}
	a := alertas[0]
	if a.CartaoID != titular.ID || a.DiasAteFechar != 2 || a.TotalFaturaAtual != 30000 {
		t.Errorf("alerta = %+v, quer titular, 2 dias e 30000", a)
	}
	// Fora da janela (faltam 13 dias, alerta 3): nada.
	longe := time.Date(2026, 2, 20, 12, 0, 0, 0, time.UTC)
	if alertas, err := svc.ListarAlertasFechamento(ctx, userA, longe); err != nil || len(alertas) != 0 {
		t.Fatalf("fora da janela = %+v (%v), quer 0", alertas, err)
	}
}
