package app_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// relogioDeTeste fixa "hoje" depois do fechamento de 2026-03 (20/02).
func relogioDeTeste() time.Time { return time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC) }

// compraNoCartao grava uma compra posted na competência 2026-03.
func compraNoCartao(t *testing.T, ctx context.Context, amb *ambiente, cartaoID string, valor int64) {
	t.Helper()
	id := parseUUID(t, cartaoID)
	_, err := amb.transacoes().CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: valor, Data: "2026-02-10", Competencia: "2026-03",
		Status: "posted", CartaoID: &id,
	})
	if err != nil {
		t.Fatalf("compra no cartão: %v", err)
	}
}

func faturasSvc(amb *ambiente) *app.FaturasService {
	return app.NovoFaturasService(amb.app).ComRelogio(relogioDeTeste)
}

// TestFaturasListaTotalPagoEAberto: compra de 100, pagamento de 40 → 100/40/60.
func TestFaturasListaTotalPagoEAberto(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := faturasSvc(amb)
	cartao, _ := criarCartao(t, ctx, amb, "Nubank")
	conta := criarConta(t, ctx, amb, "Corrente")
	compraNoCartao(t, ctx, amb, cartao, 10000)

	lista, _, err := svc.ListarFaturas(ctx, userA, parseUUID(t, cartao), app.Pagina{}, app.FiltroFaturas{})
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(lista) != 1 || lista[0].Competencia != "2026-03" || lista[0].Total != 10000 || lista[0].EmAberto != 10000 {
		t.Fatalf("lista inicial = %+v", lista)
	}
	if lista[0].Fechamento.Format("2006-01-02") != "2026-02-20" || lista[0].Vencimento.Format("2006-01-02") != "2026-03-10" {
		t.Errorf("datas = %s / %s, quer 2026-02-20 / 2026-03-10", lista[0].Fechamento, lista[0].Vencimento)
	}

	pago, err := svc.PagarFatura(ctx, userA, parseUUID(t, cartao), "2026-03",
		app.PagamentoFatura{ContaID: parseUUID(t, conta), Valor: 4000, Data: "2026-03-01"})
	if err != nil {
		t.Fatalf("pagar: %v", err)
	}
	if pago.Total != 10000 || pago.Pago != 4000 || pago.EmAberto != 6000 || pago.Status != "closed" {
		t.Fatalf("depois de pagar = %+v, quer 100/40/60 fechada", pago)
	}

	lista, _, err = svc.ListarFaturas(ctx, userA, parseUUID(t, cartao), app.Pagina{}, app.FiltroFaturas{})
	if err != nil {
		t.Fatalf("listar de novo: %v", err)
	}
	if lista[0].Total != 10000 || lista[0].Pago != 4000 || lista[0].EmAberto != 6000 {
		t.Fatalf("lista = %+v, quer total 100, pago 40, aberto 60", lista[0])
	}

	// Pagar o resto fecha a conta: status paid e filtro enxerga.
	if _, err := svc.PagarFatura(ctx, userA, parseUUID(t, cartao), "2026-03",
		app.PagamentoFatura{ContaID: parseUUID(t, conta), Valor: 6000, Data: "2026-03-02"}); err != nil {
		t.Fatalf("pagar o resto: %v", err)
	}
	pagas, _, err := svc.ListarFaturas(ctx, userA, parseUUID(t, cartao), app.Pagina{}, app.FiltroFaturas{Status: "paid"})
	if err != nil || len(pagas) != 1 || pagas[0].EmAberto != 0 {
		t.Fatalf("filtro paid = %+v, %v", pagas, err)
	}

	// Pagamento além do em aberto: regra violada.
	_, err = svc.PagarFatura(ctx, userA, parseUUID(t, cartao), "2026-03",
		app.PagamentoFatura{ContaID: parseUUID(t, conta), Valor: 1, Data: "2026-03-03"})
	if !errors.Is(err, app.ErrRegraDeNegocio) {
		t.Fatalf("pagar sem aberto = %v, quer ErrRegraDeNegocio", err)
	}
}

// TestFaturasUsuarioBRecebe404: a fatura e o cartão de A não existem para B.
func TestFaturasUsuarioBRecebe404(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := faturasSvc(amb)
	cartao, _ := criarCartao(t, ctx, amb, "Inter")
	conta := criarConta(t, ctx, amb, "Corrente")
	compraNoCartao(t, ctx, amb, cartao, 10000)
	if _, _, err := svc.ListarFaturas(ctx, userA, parseUUID(t, cartao), app.Pagina{}, app.FiltroFaturas{}); err != nil {
		t.Fatalf("A lista: %v", err)
	}

	_, _, err := svc.ListarFaturas(ctx, userB, parseUUID(t, cartao), app.Pagina{}, app.FiltroFaturas{})
	if !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B lista = %v, quer ErrNaoEncontrado", err)
	}
	_, err = svc.PagarFatura(ctx, userB, parseUUID(t, cartao), "2026-03",
		app.PagamentoFatura{ContaID: parseUUID(t, conta), Valor: 100, Data: "2026-03-01"})
	if !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B paga = %v, quer ErrNaoEncontrado", err)
	}

	// A paga com conta de B: mesma resposta de "conta inexistente" (400).
	contaDeB, err := amb.servico().CriarConta(ctx, userB, app.ContaEntrada{Nome: "Da B", Tipo: "checking"})
	if err != nil {
		t.Fatalf("conta de B: %v", err)
	}
	_, err = svc.PagarFatura(ctx, userA, parseUUID(t, cartao), "2026-03",
		app.PagamentoFatura{ContaID: contaDeB.ID, Valor: 100, Data: "2026-03-01"})
	var ref *app.ErroDeReferencia
	if !errors.As(err, &ref) || ref.Campo != "accountId" {
		t.Fatalf("A paga com conta de B = %v, quer ErroDeReferencia(accountId)", err)
	}
}

// TestFaturasConcorrenciaPagamentoNaoPassaDoAberto: em aberto 100, várias
// goroutines pagam 60 ao mesmo tempo → exatamente uma passa.
func TestFaturasConcorrenciaPagamentoNaoPassaDoAberto(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := faturasSvc(amb)
	cartao, _ := criarCartao(t, ctx, amb, "Concorrente")
	conta := criarConta(t, ctx, amb, "Corrente")
	compraNoCartao(t, ctx, amb, cartao, 10000)
	if _, _, err := svc.ListarFaturas(ctx, userA, parseUUID(t, cartao), app.Pagina{}, app.FiltroFaturas{}); err != nil {
		t.Fatalf("listar: %v", err)
	}

	// Aquece o pool: sem conexões prontas, a primeira goroutine termina antes
	// de a segunda conectar e a corrida some.
	const n = 6
	var conns []*pgxpool.Conn
	for i := 0; i < n; i++ {
		c, err := amb.app.Acquire(ctx)
		if err != nil {
			t.Fatalf("aquecer pool: %v", err)
		}
		conns = append(conns, c)
	}
	for _, c := range conns {
		c.Release()
	}

	erros := make([]error, n)
	largada := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-largada
			_, erros[i] = svc.PagarFatura(ctx, userA, parseUUID(t, cartao), "2026-03",
				app.PagamentoFatura{ContaID: parseUUID(t, conta), Valor: 6000, Data: "2026-03-01"})
		}(i)
	}
	close(largada)
	wg.Wait()

	ok, violadas := 0, 0
	for _, err := range erros {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, app.ErrRegraDeNegocio):
			violadas++
		default:
			t.Fatalf("erro inesperado: %v", err)
		}
	}
	if ok != 1 || violadas != n-1 {
		t.Fatalf("passaram %d, regra_violada %d; quer exatamente 1 e %d", ok, violadas, n-1)
	}

	var pago int64
	err := amb.super.QueryRow(ctx, `
		select coalesce(sum(amount),0) from app.transactions
		where card_id = $1 and kind = 'transfer' and deleted_at is null`, cartao).Scan(&pago)
	if err != nil || pago != 6000 {
		t.Fatalf("pago no banco = %d (%v), quer 6000", pago, err)
	}
}

// TestFaturasPagamentoEsperaATravaDaFatura prova o lock de forma
// determinística, sem depender de corrida: a transação A segura a linha da
// fatura (`for update`) e o pagamento B precisa ficar ESPERANDO por ela (o
// Postgres mostra um backend em wait_event_type=Lock). Só depois que A
// commita (e já tendo pago 60 dos 100) B prossegue, enxerga o pago de A e é
// recusado com regra_violada. Sem `for update` em GetInvoiceForUpdate, B não
// espera: termina antes do commit de A e o teste falha.
func TestFaturasPagamentoEsperaATravaDaFatura(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := faturasSvc(amb)
	cartao, _ := criarCartao(t, ctx, amb, "Trava")
	conta := criarConta(t, ctx, amb, "Corrente")
	compraNoCartao(t, ctx, amb, cartao, 10000)
	if _, _, err := svc.ListarFaturas(ctx, userA, parseUUID(t, cartao), app.Pagina{}, app.FiltroFaturas{}); err != nil {
		t.Fatalf("listar: %v", err)
	}

	travada := make(chan struct{})
	liberar := make(chan struct{})
	doneA := make(chan error, 1)
	go func() {
		doneA <- store.WithUser(ctx, amb.app, userA, func(tx pgx.Tx) error {
			q := sqldb.New(tx)
			linha, err := q.GetInvoiceForUpdate(ctx, sqldb.GetInvoiceForUpdateParams{
				CardID: parseUUID(t, cartao), Competencia: "2026-03",
			})
			if err != nil {
				return err
			}
			close(travada)
			<-liberar
			// A paga 60 antes de commitar.
			_, err = tx.Exec(ctx, `insert into app.transactions
				(user_id, account_id, card_id, invoice_id, kind, status, amount, description, occurred_on, competencia)
				values ($1, $2, $3, $4, 'transfer', 'posted', 6000, 'A', '2026-03-01', '2026-03')`,
				userA, conta, cartao, linha.ID)
			return err
		})
	}()
	select {
	case <-travada:
	case err := <-doneA:
		t.Fatalf("A terminou sem travar: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("A não conseguiu travar a fatura")
	}

	doneB := make(chan error, 1)
	go func() {
		_, err := svc.PagarFatura(ctx, userA, parseUUID(t, cartao), "2026-03",
			app.PagamentoFatura{ContaID: parseUUID(t, conta), Valor: 6000, Data: "2026-03-02"})
		doneB <- err
	}()

	// B tem de aparecer esperando um lock no Postgres, e NÃO ter terminado.
	esperando := false
	limite := time.Now().Add(10 * time.Second)
	for time.Now().Before(limite) && !esperando {
		select {
		case err := <-doneB:
			close(liberar)
			<-doneA
			t.Fatalf("B terminou (%v) enquanto A segurava a fatura: a trava não existe", err)
		default:
		}
		var n int
		if err := amb.super.QueryRow(ctx, `
			select count(*) from pg_stat_activity
			where wait_event_type = 'Lock' and datname = current_database()`).Scan(&n); err != nil {
			t.Fatalf("pg_stat_activity: %v", err)
		}
		esperando = n > 0
		if !esperando {
			time.Sleep(50 * time.Millisecond)
		}
	}
	if !esperando {
		close(liberar)
		t.Fatal("nenhum backend esperando lock: B não ficou preso na fatura de A")
	}

	close(liberar)
	if err := <-doneA; err != nil {
		t.Fatalf("A: %v", err)
	}
	select {
	case err := <-doneB:
		if !errors.Is(err, app.ErrRegraDeNegocio) {
			t.Fatalf("B depois do commit de A = %v, quer ErrRegraDeNegocio", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("B não terminou depois que A commitou")
	}
}

func TestFaturasCompetenciaEValorInvalidos(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := faturasSvc(amb)
	conta := uuid.New()

	for _, c := range []struct {
		comp  string
		valor int64
	}{{"2026-13", 100}, {"abc", 100}, {"2026-03", 0}, {"2026-03", -5}} {
		_, err := svc.PagarFatura(ctx, userA, uuid.New(), c.comp,
			app.PagamentoFatura{ContaID: conta, Valor: c.valor, Data: "2026-03-01"})
		if !errors.Is(err, app.ErrCampoInvalido) {
			t.Errorf("%q/%d = %v, quer ErrCampoInvalido", c.comp, c.valor, err)
		}
	}
	// Fatura que nunca foi listada não existe: 404.
	_, err := svc.PagarFatura(ctx, userA, uuid.New(), "2026-03",
		app.PagamentoFatura{ContaID: conta, Valor: 100, Data: "2026-03-01"})
	if !errors.Is(err, app.ErrNaoEncontrado) {
		t.Errorf("cartão inexistente = %v, quer ErrNaoEncontrado", err)
	}
}

// TestFaturaConsolidaAdicionais: a fatura do titular soma titular e adicional
// e expõe a parte dos adicionais (R6).
func TestFaturaConsolidaAdicionais(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	cartoes := app.NovoCartoesService(amb.app)
	svc := faturasSvc(amb)
	titular, err := cartoes.CriarCartao(ctx, userA, entradaCartao("Titular"))
	if err != nil {
		t.Fatalf("criar titular: %v", err)
	}
	filho, err := cartoes.CriarCartao(ctx, userA, entradaAdicional("Filho", titular.ID, 100000))
	if err != nil {
		t.Fatalf("criar filho: %v", err)
	}
	compraNoCartao(t, ctx, amb, titular.ID.String(), 10000)
	compraNoCartao(t, ctx, amb, filho.ID.String(), 20000)

	lista, _, err := svc.ListarFaturas(ctx, userA, titular.ID, app.Pagina{}, app.FiltroFaturas{})
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(lista) != 1 || lista[0].Total != 30000 || lista[0].TotalAdicionais != 20000 || lista[0].EmAberto != 30000 {
		t.Fatalf("fatura = %+v, quer total 30000 (20000 de adicionais) em aberto", lista)
	}
}

// TestFaturaDeAdicionalRejeitada: adicional não tem fatura própria (R6).
func TestFaturaDeAdicionalRejeitada(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	cartoes := app.NovoCartoesService(amb.app)
	svc := faturasSvc(amb)
	titular, err := cartoes.CriarCartao(ctx, userA, entradaCartao("Titular"))
	if err != nil {
		t.Fatalf("criar titular: %v", err)
	}
	filho, err := cartoes.CriarCartao(ctx, userA, entradaAdicional("Filho", titular.ID, 100000))
	if err != nil {
		t.Fatalf("criar filho: %v", err)
	}
	conta := criarConta(t, ctx, amb, "Corrente")
	if _, _, err := svc.ListarFaturas(ctx, userA, filho.ID, app.Pagina{}, app.FiltroFaturas{}); !errors.Is(err, app.ErrCartaoAdicionalSemFatura) {
		t.Fatalf("listar fatura do adicional = %v, quer ErrCartaoAdicionalSemFatura", err)
	}
	if _, err := svc.PagarFatura(ctx, userA, filho.ID, "2026-03",
		app.PagamentoFatura{ContaID: parseUUID(t, conta), Valor: 100, Data: "2026-03-01"}); !errors.Is(err, app.ErrCartaoAdicionalSemFatura) {
		t.Fatalf("pagar fatura do adicional = %v, quer ErrCartaoAdicionalSemFatura", err)
	}
}

// TestSimularFaturaParcelamento: 10000 em 3x sem juros; resto na 1ª parcela.
func TestSimularFaturaParcelamento(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	cartoes := app.NovoCartoesService(amb.app)
	svc := faturasSvc(amb)
	titular, err := cartoes.CriarCartao(ctx, userA, entradaCartao("Titular"))
	if err != nil {
		t.Fatalf("criar titular: %v", err)
	}
	total, parcelas := int64(10000), 3
	res, err := svc.SimularFatura(ctx, userA, titular.ID, "2026-03", app.SimulacaoFatura{
		TotalFatura: &total, Parcelas: &parcelas,
	})
	if err != nil {
		t.Fatalf("simular: %v", err)
	}
	quer := []int64{3334, 3333, 3333}
	if len(res.Parcelas) != 3 || res.TotalPago != 10000 || res.TotalJuros != 0 {
		t.Fatalf("resultado = %+v, quer 3 parcelas, pago 10000 e juros 0", res)
	}
	var soma int64
	for i, p := range res.Parcelas {
		if p.Valor != quer[i] {
			t.Errorf("parcela %d = %d, quer %d", i+1, p.Valor, quer[i])
		}
		soma += p.Valor
	}
	if soma != 10000 || res.Parcelas[2].SaldoApos != 0 {
		t.Fatalf("soma = %d e saldo final = %d, quer 10000 e 0", soma, res.Parcelas[2].SaldoApos)
	}
}

// TestSimularFaturaRotativo: total 10000, mínimo 15% (1500), juro 10% a.m.,
// um mês → saldo 9350, pago 10850, juros 850.
func TestSimularFaturaRotativo(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	cartoes := app.NovoCartoesService(amb.app)
	svc := faturasSvc(amb)
	titular, err := cartoes.CriarCartao(ctx, userA, entradaCartao("Titular"))
	if err != nil {
		t.Fatalf("criar titular: %v", err)
	}
	total, taxa := int64(10000), 1000
	res, err := svc.SimularFatura(ctx, userA, titular.ID, "2026-03", app.SimulacaoFatura{
		TotalFatura: &total, TaxaRotativoBp: &taxa,
	})
	if err != nil {
		t.Fatalf("simular: %v", err)
	}
	if len(res.Parcelas) != 1 || res.Parcelas[0].SaldoApos != 9350 ||
		res.TotalJuros != 850 || res.TotalPago != 10850 {
		t.Fatalf("resultado = %+v, quer saldo 9350, juros 850, pago 10850", res)
	}
}

// TestSimularFaturaSemTotal: sem total e sem compra não há o que simular.
func TestSimularFaturaSemTotal(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	cartoes := app.NovoCartoesService(amb.app)
	svc := faturasSvc(amb)
	titular, err := cartoes.CriarCartao(ctx, userA, entradaCartao("Titular"))
	if err != nil {
		t.Fatalf("criar titular: %v", err)
	}
	if _, err := svc.SimularFatura(ctx, userA, titular.ID, "2026-03", app.SimulacaoFatura{}); !errors.Is(err, app.ErrRegraDeNegocio) {
		t.Fatalf("simular sem total = %v, quer ErrRegraDeNegocio", err)
	}
}
