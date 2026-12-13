package app_test

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// relogioRelatorios fixa "hoje" em 25/03/2026: primeiro mês = 2026-03.
func relogioRelatorios() func() time.Time {
	return func() time.Time { return time.Date(2026, time.March, 25, 12, 0, 0, 0, time.UTC) }
}

// TestRelatorioFluxoProjetadoBateComAPlanejado cobre o critério do épico: a
// projeção é o saldo posted mais as planned futuras e as faturas em aberto,
// centavo a centavo (R1 a R3), com atrasada, fatura paga em parte, estorno,
// parcela futura e transferência (R5).
func TestRelatorioFluxoProjetadoBateComAPlanejado(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoRelatoriosServiceComRelogio(amb.app, relogioRelatorios())
	trans := amb.transacoes()

	conta, err := amb.servico().CriarConta(ctx, userA, app.ContaEntrada{Nome: "Corrente", Tipo: "checking", SaldoInicial: 100000})
	if err != nil {
		t.Fatalf("conta: %v", err)
	}
	// Saldo posted = 100.000 - 20.000 = 80.000.
	if _, err := trans.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 20000, Data: "2026-03-02", Competencia: "2026-03", ContaID: &conta.ID,
	}); err != nil {
		t.Fatalf("despesa posted: %v", err)
	}
	// Planned de conta: atrasada (02), deste mês (03), futuras (04 e 06).
	planejadas := []struct {
		tipo       string
		valor      int64
		comp, data string
	}{
		{"expense", 7000, "2026-02", "2026-02-10"},
		{"expense", 10000, "2026-03", "2026-03-15"},
		{"income", 300000, "2026-04", "2026-04-05"},
		{"expense", 50000, "2026-04", "2026-04-20"},
		{"expense", 8000, "2026-06", "2026-06-10"}, // parcela futura
	}
	for _, p := range planejadas {
		if _, err := trans.CriarTransacao(ctx, userA, app.TransacaoEntrada{
			Tipo: p.tipo, Valor: p.valor, Data: p.data, Competencia: p.comp, Status: "planned", ContaID: &conta.ID,
		}); err != nil {
			t.Fatalf("planejada %s: %v", p.comp, err)
		}
	}
	// Transferência entre contas próprias não é receita nem despesa (R5).
	outra, err := amb.servico().CriarConta(ctx, userA, app.ContaEntrada{Nome: "Poupança", Tipo: "savings"})
	if err != nil {
		t.Fatalf("conta 2: %v", err)
	}
	if _, err := trans.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "transfer", Valor: 40000, Data: "2026-03-10", Competencia: "2026-03",
		ContaID: &conta.ID, ContaDestinoID: &outra.ID,
	}); err != nil {
		t.Fatalf("transferência: %v", err)
	}

	// Cartão 1 (vencimento em 04): 40.000 posted + 10.000 planned - 5.000 de
	// estorno - 20.000 já pagos = 25.000 em aberto.
	card1 := cartaoComLimite(t, ctx, amb, userA, "Cartão 1", 500000)
	for _, e := range []struct {
		tipo  string
		valor int64
		st    string
	}{{"expense", 40000, "posted"}, {"expense", 10000, "planned"}, {"refund", 5000, "posted"}} {
		if _, err := trans.CriarTransacao(ctx, userA, app.TransacaoEntrada{
			Tipo: e.tipo, Valor: e.valor, Data: "2026-03-06", Competencia: "2026-04",
			Status: e.st, CartaoID: &card1,
		}); err != nil {
			t.Fatalf("lançamento do cartão 1: %v", err)
		}
	}
	pagarFatura(t, ctx, amb, userA, conta.ID, card1, 20000, "2026-04")

	// Cartão 2 (vencimento em 05): 30.000, nada pago.
	card2 := cartaoComLimite(t, ctx, amb, userA, "Cartão 2", 500000)
	if _, err := trans.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 30000, Data: "2026-03-08", Competencia: "2026-05", CartaoID: &card2,
	}); err != nil {
		t.Fatalf("lançamento do cartão 2: %v", err)
	}

	fluxo, err := svc.FluxoProjetado(ctx, userA, 6)
	if err != nil {
		t.Fatalf("fluxo: %v", err)
	}
	// Saldo posted = 100.000 - 20.000 da despesa - 20.000 do pagamento da fatura.
	if fluxo.SaldoInicial != 60000 {
		t.Fatalf("saldo inicial = %d, quer 60000", fluxo.SaldoInicial)
	}
	quer := []struct {
		comp                             string
		entradas, saidas, faturas, final int64
	}{
		{"2026-03", 0, 17000, 0, 43000},
		{"2026-04", 300000, 50000, 25000, 268000},
		{"2026-05", 0, 0, 30000, 238000},
		{"2026-06", 0, 8000, 0, 230000},
		{"2026-07", 0, 0, 0, 230000},
		{"2026-08", 0, 0, 0, 230000},
	}
	for i, q := range quer {
		if i >= len(fluxo.Meses) {
			t.Fatalf("faltou o mês %s", q.comp)
		}
		m := fluxo.Meses[i]
		if m.Competencia.String() != q.comp || int64(m.Entradas) != q.entradas ||
			int64(m.SaidasConta) != q.saidas || int64(m.Faturas) != q.faturas || int64(m.SaldoFinal) != q.final {
			t.Fatalf("mês %s = %+v, quer entradas %d, saídas %d, faturas %d, final %d",
				q.comp, m, q.entradas, q.saidas, q.faturas, q.final)
		}
	}

	// Critério do épico: o último saldo é o inicial mais o planejado e as
	// faturas em aberto do horizonte, centavo a centavo.
	planejado := int64(300000 - 7000 - 10000 - 50000 - 8000)
	faturas := int64(25000 + 30000)
	if quer[len(quer)-1].final != fluxo.SaldoInicial+planejado-faturas {
		t.Fatalf("saldo final %d não bate com planejado + faturas", quer[len(quer)-1].final)
	}
}

// TestRelatorioFluxoProjetadoCompletaRecorrenciaSemGravar cobre R4: as
// competências que faltam entram na conta sem virar linha no banco.
func TestRelatorioFluxoProjetadoCompletaRecorrenciaSemGravar(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoRelatoriosServiceComRelogio(amb.app, relogioRelatorios())

	conta, err := amb.servico().CriarConta(ctx, userA, app.ContaEntrada{Nome: "Corrente", Tipo: "checking"})
	if err != nil {
		t.Fatalf("conta: %v", err)
	}
	// Série ativa sem nenhuma ocorrência gerada: tudo vem da memória.
	if _, err := amb.super.Exec(ctx, `
		insert into app.recurrences (user_id, account_id, kind, amount, day_of_month, start_comp)
		values ($1, $2, 'expense', 12000, 5, '2026-03')`, userA, conta.ID); err != nil {
		t.Fatalf("recorrência: %v", err)
	}
	antes := contarLinhas(t, ctx, amb)

	fluxo, err := svc.FluxoProjetado(ctx, userA, 3)
	if err != nil {
		t.Fatalf("fluxo: %v", err)
	}
	for _, m := range fluxo.Meses {
		if int64(m.SaidasConta) != 12000 {
			t.Fatalf("mês %s: saídas = %d, quer 12000 da recorrência", m.Competencia, m.SaidasConta)
		}
	}
	if depois := contarLinhas(t, ctx, amb); depois != antes {
		t.Fatalf("GET gravou: %d linhas antes, %d depois", antes, depois)
	}
}

// TestRelatorioFluxoProjetadoIsolaUsuarios: RLS — o vizinho não entra na conta.
func TestRelatorioFluxoProjetadoIsolaUsuarios(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoRelatoriosServiceComRelogio(amb.app, relogioRelatorios())

	const userB = "22222222-2222-2222-2222-222222222222"
	contaB, err := amb.servico().CriarConta(ctx, userB, app.ContaEntrada{Nome: "Corrente de B", Tipo: "checking", SaldoInicial: 5000000})
	if err != nil {
		t.Fatalf("conta de B: %v", err)
	}
	if _, err := amb.transacoes().CriarTransacao(ctx, userB, app.TransacaoEntrada{
		Tipo: "income", Valor: 900000, Data: "2026-04-01", Competencia: "2026-04",
		Status: "planned", ContaID: &contaB.ID,
	}); err != nil {
		t.Fatalf("receita prevista de B: %v", err)
	}

	fluxoA, err := svc.FluxoProjetado(ctx, userA, 3)
	if err != nil {
		t.Fatalf("fluxo de A: %v", err)
	}
	if fluxoA.SaldoInicial != 0 {
		t.Fatalf("A viu saldo de B: %d", fluxoA.SaldoInicial)
	}
	for _, m := range fluxoA.Meses {
		if m.Entradas != 0 || m.SaidasConta != 0 || m.Faturas != 0 {
			t.Fatalf("A viu movimento de B em %s: %+v", m.Competencia, m)
		}
	}

	fluxoB, err := svc.FluxoProjetado(ctx, userB, 3)
	if err != nil {
		t.Fatalf("fluxo de B: %v", err)
	}
	if fluxoB.SaldoInicial != 5000000 || int64(fluxoB.Meses[1].Entradas) != 900000 {
		t.Fatalf("projeção de B errada: %+v", fluxoB)
	}
}

func TestRelatorioFluxoProjetadoRecusaHorizonteForaDoPadrao(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoRelatoriosServiceComRelogio(amb.app, relogioRelatorios())

	if _, err := svc.FluxoProjetado(ctx, userA, 5); !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("months=5: err = %v, quer ErrCampoInvalido", err)
	}
}

// TestRelatorioFluxoProjetadoQueriesNaoCrescemComMaisCartoes: quatro consultas,
// com 1 ou com 5 cartões.
func TestRelatorioFluxoProjetadoQueriesNaoCrescemComMaisCartoes(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)

	var total atomic.Int64
	cfg := amb.app.Config().Copy()
	cfg.ConnConfig.Tracer = &contadorConsultas{total: &total}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("pool com contador: %v", err)
	}
	t.Cleanup(pool.Close)

	svc := app.NovoRelatoriosServiceComRelogio(pool, relogioRelatorios())
	if _, err := amb.servico().CriarConta(ctx, userA, app.ContaEntrada{Nome: "Corrente", Tipo: "checking", SaldoInicial: 1000}); err != nil {
		t.Fatalf("conta: %v", err)
	}
	compra := func(cartao uuid.UUID) {
		t.Helper()
		if _, err := amb.transacoes().CriarTransacao(ctx, userA, app.TransacaoEntrada{
			Tipo: "expense", Valor: 1000, Data: "2026-03-06", Competencia: "2026-04", CartaoID: &cartao,
		}); err != nil {
			t.Fatalf("compra: %v", err)
		}
	}

	compra(cartaoComLimite(t, ctx, amb, userA, "Cartão 1", 100000))
	total.Store(0)
	if _, err := svc.FluxoProjetado(ctx, userA, 3); err != nil {
		t.Fatalf("fluxo com 1 cartão: %v", err)
	}
	q1 := total.Load()
	if q1 == 0 {
		t.Fatal("nenhuma consulta contada: o tracer não está ligado")
	}

	for i := 2; i <= 5; i++ {
		compra(cartaoComLimite(t, ctx, amb, userA, fmt.Sprintf("Cartão %d", i), 100000))
	}
	total.Store(0)
	if _, err := svc.FluxoProjetado(ctx, userA, 3); err != nil {
		t.Fatalf("fluxo com 5 cartões: %v", err)
	}
	if q5 := total.Load(); q5 != q1 {
		t.Fatalf("consultas: %d com 1 cartão, %d com 5 — devia ser fixo", q1, q5)
	}
}

// pagarFatura grava o pagamento como o CreateInvoicePayment: transferência
// conta -> cartão, posted, na competência do vencimento, com a fatura criada.
func pagarFatura(t *testing.T, ctx context.Context, amb *ambiente, userID string, conta, cartao uuid.UUID, valor int64, comp string) {
	t.Helper()
	var invoiceID uuid.UUID
	if err := amb.super.QueryRow(ctx, `
		insert into app.invoices (user_id, card_id, competencia, closing_date, due_date)
		values ($1, $2, $3, ($3 || '-01')::date, ($3 || '-10')::date)
		on conflict (card_id, competencia, user_id) do update set updated_at = now()
		returning id`, userID, cartao, comp).Scan(&invoiceID); err != nil {
		t.Fatalf("fatura do pagamento: %v", err)
	}
	if _, err := amb.super.Exec(ctx, `
		insert into app.transactions (user_id, account_id, card_id, invoice_id, kind, status, amount, occurred_on, competencia)
		values ($1, $2, $3, $4, 'transfer', 'posted', $5, ($6 || '-10')::date, $6)`,
		userID, conta, cartao, invoiceID, valor, comp); err != nil {
		t.Fatalf("pagamento de fatura: %v", err)
	}
}

// contarLinhas soma as linhas de dados que a projeção nunca pode criar.
func contarLinhas(t *testing.T, ctx context.Context, amb *ambiente) int64 {
	t.Helper()
	var n int64
	if err := amb.super.QueryRow(ctx, `
		select (select count(*) from app.transactions)
		     + (select count(*) from app.invoices)
		     + (select count(*) from app.recurrences)`).Scan(&n); err != nil {
		t.Fatalf("contar linhas: %v", err)
	}
	return n
}
