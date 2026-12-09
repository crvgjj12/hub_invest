package app_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/app"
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
