package app_test

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// TestDashboardSeparaRealizadoDePrevisto e isola dois usuários no Postgres real.
func TestDashboardSeparaRealizadoDePrevisto(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoDashboardService(amb.app).ComRelogio(func() time.Time {
		return time.Date(2026, time.March, 25, 12, 0, 0, 0, time.UTC)
	})
	contasSvc := amb.servico()
	transSvc := amb.transacoes()

	contaA, err := contasSvc.CriarConta(ctx, userA, app.ContaEntrada{Nome: "Corrente", Tipo: "checking", SaldoInicial: 10000})
	if err != nil {
		t.Fatalf("criar conta A: %v", err)
	}
	contaB, err := contasSvc.CriarConta(ctx, userA, app.ContaEntrada{Nome: "Poupança", Tipo: "savings"})
	if err != nil {
		t.Fatalf("criar conta B: %v", err)
	}
	categoria, err := amb.categorias().CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: "Mercado", Tipo: "expense", Natureza: "variable",
	})
	if err != nil {
		t.Fatalf("criar categoria: %v", err)
	}
	cartao := cartaoComLimite(t, ctx, amb, userA, "Cartão do mês", 100000)

	// Realizado: salário, despesa na conta, estorno e transferência (que não
	// entra no resultado).
	if _, err := transSvc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "income", Valor: 500000, Data: "2026-03-05", Competencia: "2026-03",
		ContaID: &contaA.ID, Descricao: strRef("Salário"),
	}); err != nil {
		t.Fatalf("receita: %v", err)
	}
	if _, err := transSvc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 120000, Data: "2026-03-08", Competencia: "2026-03",
		ContaID: &contaA.ID, CategoriaID: &categoria.ID,
	}); err != nil {
		t.Fatalf("despesa: %v", err)
	}
	if _, err := transSvc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "refund", Valor: 20000, Data: "2026-03-09", Competencia: "2026-03",
		ContaID: &contaA.ID,
	}); err != nil {
		t.Fatalf("estorno: %v", err)
	}
	if _, err := transSvc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "transfer", Valor: 50000, Data: "2026-03-10", Competencia: "2026-03",
		ContaID: &contaA.ID, ContaDestinoID: &contaB.ID,
	}); err != nil {
		t.Fatalf("transferência: %v", err)
	}
	// Compra paga no cartão (40.000) e prevista (9.000).
	if _, err := transSvc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 40000, Data: "2026-03-06", Competencia: "2026-03",
		CartaoID: &cartao, CategoriaID: &categoria.ID,
	}); err != nil {
		t.Fatalf("compra no cartão: %v", err)
	}
	if _, err := transSvc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 9000, Data: "2026-03-07", Competencia: "2026-03", Status: "planned",
		CartaoID: &cartao,
	}); err != nil {
		t.Fatalf("compra prevista: %v", err)
	}
	// Previsto: despesa na conta e receita extra.
	if _, err := transSvc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 30000, Data: "2026-03-15", Competencia: "2026-03", Status: "planned",
		ContaID: &contaA.ID,
	}); err != nil {
		t.Fatalf("despesa prevista: %v", err)
	}
	if _, err := transSvc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "income", Valor: 10000, Data: "2026-03-20", Competencia: "2026-03", Status: "planned",
		ContaID: &contaA.ID,
	}); err != nil {
		t.Fatalf("receita prevista: %v", err)
	}

	resumo, err := svc.Resumo(ctx, userA, "2026-03")
	if err != nil {
		t.Fatalf("resumo: %v", err)
	}

	// Realizado não mistura planned; transferência não entra.
	querR := app.TotaisResumo{Income: 500000, Expense: 160000, Refund: 20000, Net: 360000}
	if resumo.Realizado != querR {
		t.Fatalf("realizado = %+v, quer %+v", resumo.Realizado, querR)
	}
	querP := app.TotaisResumo{Income: 10000, Expense: 39000, Net: -29000}
	if resumo.Previsto != querP {
		t.Fatalf("previsto = %+v, quer %+v", resumo.Previsto, querP)
	}
	if resumo.Salario != 510000 {
		t.Fatalf("salário = %d, quer 510000", resumo.Salario)
	}
	if resumo.PercentualComprometido == nil || *resumo.PercentualComprometido <= 0 {
		t.Fatalf("percentual comprometido = %v", resumo.PercentualComprometido)
	}

	if len(resumo.Categorias) != 1 || resumo.Categorias[0].Amount != 160000 {
		t.Fatalf("categorias = %+v, quer só a de 160000", resumo.Categorias)
	}
	if len(resumo.Cartoes) != 1 || resumo.Cartoes[0].Limite != 100000 || resumo.Cartoes[0].Disponivel != 60000 {
		t.Fatalf("cartões = %+v, quer limite 100000 e disponível 60000", resumo.Cartoes)
	}
	if len(resumo.Faturas) != 1 || resumo.Faturas[0].Total != 40000 || resumo.Faturas[0].EmAberto != 40000 {
		t.Fatalf("faturas = %+v, quer total/em aberto 40000", resumo.Faturas)
	}
	if resumo.Faturas[0].ID == uuid.Nil {
		t.Fatal("fatura sem id real: a linha precisa nascer sob demanda")
	}
	if resumo.Faturas[0].Status != "closed" {
		t.Fatalf("status da fatura = %q, quer closed", resumo.Faturas[0].Status)
	}
	if len(resumo.Contas) != 2 {
		t.Fatalf("contas = %+v, quer 2", resumo.Contas)
	}
	for _, c := range resumo.Contas {
		switch c.ContaID {
		case contaA.ID:
			if c.Saldo != 360000 {
				t.Fatalf("saldo da conta A = %d, quer 360000", c.Saldo)
			}
		case contaB.ID:
			if c.Saldo != 50000 {
				t.Fatalf("saldo da conta B = %d, quer 50000", c.Saldo)
			}
		default:
			t.Fatalf("conta inesperada: %+v", c)
		}
	}

	// RLS: o resumo de B não vê nada de A.
	resumoB, err := svc.Resumo(ctx, userB, "2026-03")
	if err != nil {
		t.Fatalf("resumo B: %v", err)
	}
	if resumoB.Realizado != (app.TotaisResumo{}) || len(resumoB.Contas) != 0 ||
		len(resumoB.Cartoes) != 0 || len(resumoB.Faturas) != 0 || len(resumoB.Categorias) != 0 {
		t.Fatalf("resumo de B vazou: %+v", resumoB)
	}
}

// TestDashboardCategoriasIncluiDivisao prova que despesa dividida entra em
// categoryTotals pela parte de cada categoria e que a divisão de outro usuário
// não vaza (H09-FIX/#1832).
func TestDashboardCategoriasIncluiDivisao(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoDashboardService(amb.app).ComRelogio(func() time.Time {
		return time.Date(2026, time.March, 25, 12, 0, 0, 0, time.UTC)
	})
	contasSvc := amb.servico()
	transSvc := amb.transacoes()
	catsSvc := amb.categorias()

	conta, err := contasSvc.CriarConta(ctx, userA, app.ContaEntrada{Nome: "Corrente", Tipo: "checking"})
	if err != nil {
		t.Fatalf("criar conta A: %v", err)
	}
	mercado, err := catsSvc.CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: "Mercado", Tipo: "expense", Natureza: "variable",
	})
	if err != nil {
		t.Fatalf("criar mercado: %v", err)
	}
	lazer, err := catsSvc.CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: "Lazer", Tipo: "expense", Natureza: "variable",
	})
	if err != nil {
		t.Fatalf("criar lazer: %v", err)
	}

	// 1000 dividido em 600 mercado + 400 lazer.
	if _, err := transSvc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 1000, Data: "2026-03-05", Competencia: "2026-03",
		ContaID: &conta.ID,
		Divisao: []app.ParteDivisao{
			{CategoriaID: mercado.ID, Valor: 600},
			{CategoriaID: lazer.ID, Valor: 400},
		},
	}); err != nil {
		t.Fatalf("despesa dividida: %v", err)
	}
	// Mais 500 direto no mercado.
	if _, err := transSvc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 500, Data: "2026-03-08", Competencia: "2026-03",
		ContaID: &conta.ID, CategoriaID: &mercado.ID,
	}); err != nil {
		t.Fatalf("despesa simples: %v", err)
	}
	// UserB: 700 no mercado dele, que não pode aparecer para A.
	contaB, err := contasSvc.CriarConta(ctx, userB, app.ContaEntrada{Nome: "Conta B", Tipo: "checking"})
	if err != nil {
		t.Fatalf("criar conta B: %v", err)
	}
	mercadoB, err := catsSvc.CriarCategoria(ctx, userB, app.CategoriaEntrada{
		Nome: "Mercado", Tipo: "expense", Natureza: "variable",
	})
	if err != nil {
		t.Fatalf("criar mercado B: %v", err)
	}
	if _, err := transSvc.CriarTransacao(ctx, userB, app.TransacaoEntrada{
		Tipo: "expense", Valor: 700, Data: "2026-03-06", Competencia: "2026-03",
		ContaID: &contaB.ID, CategoriaID: &mercadoB.ID,
	}); err != nil {
		t.Fatalf("despesa B: %v", err)
	}

	resumo, err := svc.Resumo(ctx, userA, "2026-03")
	if err != nil {
		t.Fatalf("resumo: %v", err)
	}
	totais := make(map[uuid.UUID]int64, len(resumo.Categorias))
	for _, c := range resumo.Categorias {
		totais[c.CategoriaID] = c.Amount
	}
	if len(resumo.Categorias) != 2 {
		t.Fatalf("categorias = %+v, quer 2", resumo.Categorias)
	}
	if totais[mercado.ID] != 1100 {
		t.Fatalf("mercado = %d, quer 1100 (600 dividido + 500 simples)", totais[mercado.ID])
	}
	if totais[lazer.ID] != 400 {
		t.Fatalf("lazer = %d, quer 400", totais[lazer.ID])
	}

	// RLS: B só vê a própria despesa, e o split de A não aparece.
	resumoB, err := svc.Resumo(ctx, userB, "2026-03")
	if err != nil {
		t.Fatalf("resumo B: %v", err)
	}
	if len(resumoB.Categorias) != 1 || resumoB.Categorias[0].CategoriaID != mercadoB.ID ||
		resumoB.Categorias[0].Amount != 700 {
		t.Fatalf("categorias de B = %+v, quer só mercado 700", resumoB.Categorias)
	}
}

func TestDashboardRecusaCompetenciaInvalida(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoDashboardService(amb.app)

	if _, err := svc.Resumo(ctx, userA, "2026-3"); err == nil {
		t.Fatal("competência fora de YYYY-MM deveria falhar")
	}
}

// TestDashboardFaturaDoAdicionalVaiParaOTitular: R6 — a compra no adicional
// entra consolidada na fatura do titular e não cria fatura para o adicional.
func TestDashboardFaturaDoAdicionalVaiParaOTitular(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoDashboardService(amb.app).ComRelogio(func() time.Time {
		return time.Date(2026, time.March, 25, 12, 0, 0, 0, time.UTC)
	})
	titular := cartaoComLimite(t, ctx, amb, userA, "Titular", 100000)
	var adicional string
	if err := amb.super.QueryRow(ctx, `
		insert into app.cards (user_id, name, parent_card_id, credit_limit, closing_day, due_day)
		values ($1, $2, $3, 50000, 20, 10) returning id::text`, userA, "Adicional", titular).Scan(&adicional); err != nil {
		t.Fatalf("criar adicional: %v", err)
	}
	adicionalID := parseUUID(t, adicional)
	if _, err := amb.transacoes().CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 30000, Data: "2026-03-06", Competencia: "2026-03",
		CartaoID: &adicionalID,
	}); err != nil {
		t.Fatalf("compra no adicional: %v", err)
	}

	resumo, err := svc.Resumo(ctx, userA, "2026-03")
	if err != nil {
		t.Fatalf("resumo: %v", err)
	}
	if len(resumo.Faturas) != 1 || resumo.Faturas[0].CartaoID != titular {
		t.Fatalf("faturas = %+v, quer só a do titular", resumo.Faturas)
	}
	if resumo.Faturas[0].Total != 30000 || resumo.Faturas[0].TotalAdicionais != 30000 {
		t.Fatalf("fatura = %+v, quer total/adicionais 30000", resumo.Faturas[0])
	}
	if resumo.Faturas[0].ID == uuid.Nil {
		t.Fatal("fatura sem id real")
	}
	var faturasAdicional int
	if err := amb.super.QueryRow(ctx,
		`select count(*) from app.invoices where card_id = $1`, adicionalID).Scan(&faturasAdicional); err != nil {
		t.Fatalf("contar faturas do adicional: %v", err)
	}
	if faturasAdicional != 0 {
		t.Fatalf("faturas do adicional = %d, quer 0", faturasAdicional)
	}

	disponiveis := make(map[uuid.UUID]int64, len(resumo.Cartoes))
	for _, c := range resumo.Cartoes {
		disponiveis[c.CartaoID] = c.Disponivel
	}
	if disponiveis[titular] != 70000 || disponiveis[adicionalID] != 20000 {
		t.Fatalf("disponíveis = %v, quer titular 70000 e adicional 20000", disponiveis)
	}
}

// cartaoComLimite cria um cartão com limite conhecido para o dashboard.
func cartaoComLimite(t *testing.T, ctx context.Context, amb *ambiente, userID string, nome string, limite int64) uuid.UUID {
	t.Helper()
	var id string
	err := amb.super.QueryRow(ctx, `
		insert into app.cards (user_id, name, credit_limit, closing_day, due_day)
		values ($1, $2, $3, 20, 10) returning id::text`, userID, nome, limite).Scan(&id)
	if err != nil {
		t.Fatalf("criar cartão %q: %v", nome, err)
	}
	return parseUUID(t, id)
}

// contadorConsultas conta as consultas que passam pelo pool (pgx.QueryTracer).
type contadorConsultas struct {
	total *atomic.Int64
}

func (c *contadorConsultas) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	c.total.Add(1)
	return ctx
}

func (c *contadorConsultas) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

// TestDashboardQueriesNaoCrescemComMaisCartoes: o resumo é O(1) em cartões.
// Com 1 ou com 8 cartões com compra no mês, o número de consultas é o mesmo —
// nenhuma consulta por cartão ou por fatura.
func TestDashboardQueriesNaoCrescemComMaisCartoes(t *testing.T) {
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

	svc := app.NovoDashboardService(pool).ComRelogio(func() time.Time {
		return time.Date(2026, time.March, 25, 12, 0, 0, 0, time.UTC)
	})
	compra := func(cartao uuid.UUID) {
		t.Helper()
		if _, err := amb.transacoes().CriarTransacao(ctx, userA, app.TransacaoEntrada{
			Tipo: "expense", Valor: 1000, Data: "2026-03-06", Competencia: "2026-03",
			CartaoID: &cartao,
		}); err != nil {
			t.Fatalf("compra no cartão: %v", err)
		}
	}

	compra(cartaoComLimite(t, ctx, amb, userA, "Cartão 1", 100000))
	total.Store(0)
	r1, err := svc.Resumo(ctx, userA, "2026-03")
	if err != nil {
		t.Fatalf("resumo com 1 cartão: %v", err)
	}
	q1 := total.Load()
	if q1 == 0 {
		t.Fatal("nenhuma consulta contada: o tracer não está ligado")
	}
	if len(r1.Cartoes) != 1 || len(r1.Faturas) != 1 {
		t.Fatalf("1 cartão: %d cartões, %d faturas, quer 1 e 1", len(r1.Cartoes), len(r1.Faturas))
	}

	for i := 2; i <= 8; i++ {
		compra(cartaoComLimite(t, ctx, amb, userA, fmt.Sprintf("Cartão %d", i), 100000))
	}
	total.Store(0)
	r8, err := svc.Resumo(ctx, userA, "2026-03")
	if err != nil {
		t.Fatalf("resumo com 8 cartões: %v", err)
	}
	q8 := total.Load()
	if len(r8.Cartoes) != 8 || len(r8.Faturas) != 8 {
		t.Fatalf("8 cartões: %d cartões, %d faturas, quer 8 e 8", len(r8.Cartoes), len(r8.Faturas))
	}
	if q8 != q1 {
		t.Fatalf("consultas cresceram com os cartões: q1=%d, q8=%d (N+1)", q1, q8)
	}
}
