package app_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// novaCategoria cria categoria (com pai opcional) e devolve o id.
func novaCategoria(t *testing.T, ctx context.Context, amb *ambiente, nome, tipo string, pai *uuid.UUID) uuid.UUID {
	t.Helper()
	c, err := amb.categorias().CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: nome, Tipo: tipo, Natureza: "variable", PaiID: pai,
	})
	if err != nil {
		t.Fatalf("categoria %q: %v", nome, err)
	}
	return c.ID
}

// lancar grava uma transaÃ§Ã£o direto no banco (superusuÃ¡rio), sem passar pelas
// regras do serviÃ§o de transaÃ§Ãµes: o teste mira sÃ³ a leitura do orÃ§amento.
func lancar(t *testing.T, ctx context.Context, amb *ambiente, conta string, cat *uuid.UUID, kind, status string, valor int64, comp string) {
	t.Helper()
	_, err := amb.super.Exec(ctx, `
		insert into app.transactions (user_id, account_id, category_id, kind, status, amount, occurred_on, competencia)
		values ($1, $2, $3, $4, $5, $6, ($7 || '-10')::date, $7)`,
		userA, conta, cat, kind, status, valor, comp)
	if err != nil {
		t.Fatalf("lancar %s/%s %d: %v", kind, status, valor, err)
	}
}

func orcamentos(amb *ambiente) *app.OrcamentoService { return app.NovoOrcamentoService(amb.app) }

func itemDe(t *testing.T, m *app.OrcamentoMes, cat uuid.UUID) app.OrcamentoItem {
	t.Helper()
	for _, it := range m.Itens {
		if it.CategoriaID == cat {
			return it
		}
	}
	t.Fatalf("categoria %s nÃ£o estÃ¡ nos itens: %+v", cat, m.Itens)
	return app.OrcamentoItem{}
}

func TestOrcamentoMesAplicaRegrasDeGastoRendaESazonal(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := orcamentos(amb)

	conta := criarConta(t, ctx, amb, "Corrente")
	destino := criarConta(t, ctx, amb, "PoupanÃ§a")
	mercado := novaCategoria(t, ctx, amb, "Mercado", "expense", nil)
	feira := novaCategoria(t, ctx, amb, "Feira", "expense", &mercado)
	salario := novaCategoria(t, ctx, amb, "SalÃ¡rio", "income", nil)

	const jun = "2026-06"
	lancar(t, ctx, amb, conta, &mercado, "expense", "posted", 10000, jun)
	lancar(t, ctx, amb, conta, &feira, "expense", "posted", 5000, jun)    // filha conta na mÃ£e
	lancar(t, ctx, amb, conta, &mercado, "refund", "posted", 2000, jun)   // estorno reduz
	lancar(t, ctx, amb, conta, &mercado, "expense", "planned", 7000, jun) // planned nÃ£o Ã© gasto
	lancar(t, ctx, amb, conta, &salario, "income", "posted", 300000, jun)
	lancar(t, ctx, amb, conta, &salario, "income", "planned", 50000, jun) // planned conta na renda
	// transferÃªncia (e o pagamento de fatura, que tambÃ©m Ã© transferÃªncia) nÃ£o conta
	if _, err := amb.super.Exec(ctx, `
		insert into app.transactions (user_id, account_id, transfer_account_id, kind, status, amount, occurred_on, competencia)
		values ($1, $2, $3, 'transfer', 'posted', 99000, '2026-06-11', '2026-06')`,
		userA, conta, destino); err != nil {
		t.Fatalf("transferÃªncia: %v", err)
	}

	if err := svc.Gravar(ctx, userA, jun, mercado, 20000, false); err != nil {
		t.Fatalf("gravar: %v", err)
	}

	m, err := svc.Mes(ctx, userA, jun)
	if err != nil {
		t.Fatalf("mÃªs: %v", err)
	}
	it := itemDe(t, m, mercado)
	if it.Gasto != 13000 {
		t.Errorf("gasto = %d, quer 13000 (10000+5000-2000, sem planned nem transferÃªncia)", it.Gasto)
	}
	if it.Disponivel != 7000 || it.Percentual != 65 || it.LimiarAtual != 0 {
		t.Errorf("item = %+v, quer disponÃ­vel 7000, 65%%, limiar 0", it)
	}
	if m.Renda != 350000 || m.OrcadoTotal != 20000 || m.FaltaDistribuir != 330000 {
		t.Errorf("renda/total/falta = %d/%d/%d, quer 350000/20000/330000", m.Renda, m.OrcadoTotal, m.FaltaDistribuir)
	}

	// Piso 0: estorno maior que a compra nÃ£o gera gasto negativo.
	lancar(t, ctx, amb, conta, &feira, "refund", "posted", 90000, jun)
	m, err = svc.Mes(ctx, userA, jun)
	if err != nil {
		t.Fatalf("mÃªs: %v", err)
	}
	if g := itemDe(t, m, mercado).Gasto; g != 0 {
		t.Errorf("gasto com estorno gigante = %d, quer piso 0", g)
	}

	// Sazonal: 1200,00 de 2026-05 a 2026-08 â†’ 300,00 por mÃªs; fora do intervalo, nada.
	if _, err := amb.super.Exec(ctx, `
		insert into app.seasonal_expenses (user_id, category_id, name, amount, inicio, vencimento)
		values ($1, $2, 'IPTU', 120000, '2026-05', '2026-08')`, userA, mercado); err != nil {
		t.Fatalf("sazonal: %v", err)
	}
	m, _ = svc.Mes(ctx, userA, jun)
	if len(m.Provisoes) != 1 || m.Provisoes[0].Valor != 30000 || m.Provisoes[0].Nome != "IPTU" {
		t.Errorf("provisÃµes = %+v, quer IPTU 30000", m.Provisoes)
	}
	if m.OrcadoTotal != 20000 {
		t.Errorf("a provisÃ£o nÃ£o pode somar no orÃ§ado: %d", m.OrcadoTotal)
	}
	m, _ = svc.Mes(ctx, userA, "2026-09")
	if len(m.Provisoes) != 0 {
		t.Errorf("fora do intervalo deveria ter 0 provisÃµes: %+v", m.Provisoes)
	}
}

func TestOrcamentoEnvelopeCarregaSobraSoComRollover(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := orcamentos(amb)

	conta := criarConta(t, ctx, amb, "Corrente")
	lazer := novaCategoria(t, ctx, amb, "Lazer", "expense", nil)
	cinema := novaCategoria(t, ctx, amb, "Cinema", "expense", nil)

	// Lazer: maio com rollover (gasta 4000 de 10000), junho sem gasto.
	for _, c := range []uuid.UUID{lazer, cinema} {
		if err := svc.Gravar(ctx, userA, "2026-05", c, 10000, c == lazer); err != nil {
			t.Fatalf("gravar maio: %v", err)
		}
		if err := svc.Gravar(ctx, userA, "2026-06", c, 10000, false); err != nil {
			t.Fatalf("gravar junho: %v", err)
		}
		lancar(t, ctx, amb, conta, &c, "expense", "posted", 4000, "2026-05")
	}

	m, err := svc.Mes(ctx, userA, "2026-06")
	if err != nil {
		t.Fatalf("mÃªs: %v", err)
	}
	if it := itemDe(t, m, lazer); it.SobraAnterior != 6000 {
		t.Errorf("lazer sobra = %d, quer 6000 (rollover ligado)", it.SobraAnterior)
	}
	if it := itemDe(t, m, cinema); it.SobraAnterior != 0 {
		t.Errorf("cinema sobra = %d, quer 0 (rollover desligado)", it.SobraAnterior)
	}
}

// TestOrcamentoCadeiaParaNoTetoDe13Meses: 15 meses seguidos com rollover; a
// cadeia para nos 13 mais recentes e a sobra do mês mais antigo não entra.
func TestOrcamentoCadeiaParaNoTetoDe13Meses(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := orcamentos(amb)

	conta := criarConta(t, ctx, amb, "Corrente")
	cat := novaCategoria(t, ctx, amb, "Mercado", "expense", nil)
	// Cada mês orça 10000, gasta 4000 e carrega a sobra: 6000 por mês.
	for i := 0; i < 15; i++ {
		ano, mes := 2025, 10+i
		ano += (mes - 1) / 12
		mes = (mes-1)%12 + 1
		comp := fmt.Sprintf("%04d-%02d", ano, mes)
		if err := svc.Gravar(ctx, userA, comp, cat, 10000, true); err != nil {
			t.Fatalf("gravar %s: %v", comp, err)
		}
		lancar(t, ctx, amb, conta, &cat, "expense", "posted", 4000, comp)
	}

	m, err := svc.Mes(ctx, userA, "2026-12")
	if err != nil {
		t.Fatalf("mês: %v", err)
	}
	it := itemDe(t, m, cat)
	if it.SobraAnterior != 72000 || it.Disponivel != 78000 {
		t.Errorf("item = %+v, quer sobra 72000 (12 meses de 6000) e disponível 78000", it)
	}
}

func TestOrcamentoAckSoSobe(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := orcamentos(amb)

	conta := criarConta(t, ctx, amb, "Corrente")
	cat := novaCategoria(t, ctx, amb, "Transporte", "expense", nil)
	if err := svc.Gravar(ctx, userA, "2026-06", cat, 10000, false); err != nil {
		t.Fatalf("gravar: %v", err)
	}
	lancar(t, ctx, amb, conta, &cat, "expense", "posted", 9500, "2026-06")

	m, _ := svc.Mes(ctx, userA, "2026-06")
	if it := itemDe(t, m, cat); it.LimiarAtual != 90 || it.LimiarAvisado != 0 {
		t.Fatalf("item = %+v, quer limiar atual 90 e avisado 0", it)
	}
	if err := svc.Ack(ctx, userA, "2026-06", cat, 90); err != nil {
		t.Fatalf("ack 90: %v", err)
	}
	if err := svc.Ack(ctx, userA, "2026-06", cat, 70); err != nil {
		t.Fatalf("ack 70: %v", err)
	}
	m, _ = svc.Mes(ctx, userA, "2026-06")
	if it := itemDe(t, m, cat); it.LimiarAvisado != 90 {
		t.Errorf("avisado = %d, quer 90 (ack menor nÃ£o desce)", it.LimiarAvisado)
	}
	if err := svc.Ack(ctx, userA, "2026-06", cat, 50); !errors.Is(err, app.ErrCampoInvalido) {
		t.Errorf("ack 50 = %v, quer ErrCampoInvalido", err)
	}
	if err := svc.Ack(ctx, userA, "2026-07", cat, 70); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Errorf("ack sem orÃ§amento = %v, quer ErrNaoEncontrado", err)
	}
}

func TestOrcamentoGravarValidaEExclui(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := orcamentos(amb)

	despesa := novaCategoria(t, ctx, amb, "Moradia", "expense", nil)
	receita := novaCategoria(t, ctx, amb, "SalÃ¡rio", "income", nil)
	excluida := novaCategoria(t, ctx, amb, "Antiga", "expense", nil)
	if err := amb.categorias().ExcluirCategoria(ctx, userA, excluida); err != nil {
		t.Fatalf("excluir categoria: %v", err)
	}

	for nome, cat := range map[string]uuid.UUID{"receita": receita, "excluÃ­da": excluida, "inexistente": uuid.New()} {
		err := svc.Gravar(ctx, userA, "2026-06", cat, 100, false)
		var ref *app.ErroDeReferencia
		if !errors.As(err, &ref) {
			t.Errorf("categoria %s: erro = %v, quer ErroDeReferencia", nome, err)
		}
	}
	if err := svc.Gravar(ctx, userA, "2026-13", despesa, 100, false); !errors.Is(err, app.ErrCampoInvalido) {
		t.Errorf("competÃªncia invÃ¡lida = %v", err)
	}
	if err := svc.Gravar(ctx, userA, "2026-06", despesa, -1, false); !errors.Is(err, app.ErrCampoInvalido) {
		t.Errorf("valor negativo = %v", err)
	}

	// Base zero vale; regravar troca o valor sem duplicar.
	if err := svc.Gravar(ctx, userA, "2026-06", despesa, 0, false); err != nil {
		t.Fatalf("gravar zero: %v", err)
	}
	if err := svc.Gravar(ctx, userA, "2026-06", despesa, 55000, true); err != nil {
		t.Fatalf("regravar: %v", err)
	}
	m, _ := svc.Mes(ctx, userA, "2026-06")
	if len(m.Itens) != 1 || m.Itens[0].Orcado != 55000 || !m.Itens[0].Rollover {
		t.Fatalf("itens = %+v, quer 1 com 55000 e rollover", m.Itens)
	}

	if err := svc.Excluir(ctx, userA, "2026-06", despesa); err != nil {
		t.Fatalf("excluir: %v", err)
	}
	if err := svc.Excluir(ctx, userA, "2026-06", despesa); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Errorf("excluir de novo = %v, quer ErrNaoEncontrado", err)
	}
	m, _ = svc.Mes(ctx, userA, "2026-06")
	if len(m.Itens) != 0 {
		t.Errorf("apÃ³s excluir ainda hÃ¡ itens: %+v", m.Itens)
	}
	// Soft delete: a linha segue na tabela (R8) e uma nova pode ser gravada.
	var n int
	if err := amb.super.QueryRow(ctx,
		"select count(*) from app.budgets where deleted_at is not null").Scan(&n); err != nil || n != 1 {
		t.Errorf("linhas excluÃ­das = %d (%v), quer 1", n, err)
	}
	if err := svc.Gravar(ctx, userA, "2026-06", despesa, 100, false); err != nil {
		t.Errorf("regravar apÃ³s excluir: %v", err)
	}
}

func TestPrivacidadeExportacaoIncluiOrcamentosESazonais(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)

	cat := novaCategoria(t, ctx, amb, "Moradia", "expense", nil)
	if err := orcamentos(amb).Gravar(ctx, userA, "2026-06", cat, 80000, true); err != nil {
		t.Fatalf("gravar: %v", err)
	}
	if _, err := amb.super.Exec(ctx, `
		insert into app.seasonal_expenses (user_id, category_id, name, amount, inicio, vencimento)
		values ($1, $2, 'IPVA', 60000, '2026-01', '2026-03')`, userA, cat); err != nil {
		t.Fatalf("sazonal: %v", err)
	}

	exp, err := app.NovoPrivacidadeService(amb.app).ExportarDados(ctx, userA)
	if err != nil {
		t.Fatalf("exportar: %v", err)
	}
	if len(exp.Orcamentos) != 1 || exp.Orcamentos[0].Valor != 80000 || !exp.Orcamentos[0].Rollover {
		t.Errorf("orÃ§amentos exportados = %+v", exp.Orcamentos)
	}
	if len(exp.Sazonais) != 1 || exp.Sazonais[0].Nome != "IPVA" || exp.Sazonais[0].Valor != 60000 {
		t.Errorf("sazonais exportadas = %+v", exp.Sazonais)
	}
}

// linhaDe procura a categoria na visão anual.
func linhaDe(t *testing.T, a *app.OrcamentoAno, cat uuid.UUID) app.OrcamentoAnoLinha {
	t.Helper()
	for _, l := range a.Linhas {
		if l.CategoriaID == cat {
			return l
		}
	}
	t.Fatalf("categoria %s não está nas linhas: %+v", cat, a.Linhas)
	return app.OrcamentoAnoLinha{}
}

func TestOrcamentoAnoMontaDozeMesesEValidaAno(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := orcamentos(amb)

	conta := criarConta(t, ctx, amb, "Corrente")
	moradia := novaCategoria(t, ctx, amb, "Moradia", "expense", nil)
	lazer := novaCategoria(t, ctx, amb, "Lazer", "expense", nil)
	receita := novaCategoria(t, ctx, amb, "Salário", "income", nil)

	// Preencher grava os 12 meses numa transação só.
	if err := svc.Preencher(ctx, userA, moradia, 2026, 30000, true); err != nil {
		t.Fatalf("preencher: %v", err)
	}
	var n int
	if err := amb.super.QueryRow(ctx,
		"select count(*) from app.budgets where category_id = $1 and competencia like '2026-%' and deleted_at is null",
		moradia).Scan(&n); err != nil || n != 12 {
		t.Errorf("meses gravados = %d (%v), quer 12", n, err)
	}

	lancar(t, ctx, amb, conta, &moradia, "expense", "posted", 12000, "2026-03")
	lancar(t, ctx, amb, conta, &moradia, "refund", "posted", 2000, "2026-03")
	lancar(t, ctx, amb, conta, &lazer, "expense", "posted", 5000, "2026-03")

	// Validação: ano fora de 2000..2100 (0 incluso) e categoria de receita.
	for _, ano := range []int{0, 1999, 2101} {
		if _, err := svc.Ano(ctx, userA, ano); !errors.Is(err, app.ErrCampoInvalido) {
			t.Errorf("Ano(%d) = %v, quer ErrCampoInvalido", ano, err)
		}
		if err := svc.Preencher(ctx, userA, moradia, ano, 100, false); !errors.Is(err, app.ErrCampoInvalido) {
			t.Errorf("Preencher ano %d = %v, quer ErrCampoInvalido", ano, err)
		}
	}
	if err := svc.Preencher(ctx, userA, receita, 2026, 100, false); !errors.As(err, new(*app.ErroDeReferencia)) {
		t.Errorf("preencher receita = %v, quer ErroDeReferencia", err)
	}

	a, err := svc.Ano(ctx, userA, 2026)
	if err != nil {
		t.Fatalf("ano: %v", err)
	}
	if a.Ano != 2026 || len(a.Linhas) != 2 { // 2 = só categorias de despesa com orçamento ou gasto
		t.Fatalf("ano = %+v, quer 2026 com 2 linhas", a)
	}
	m := linhaDe(t, a, moradia)
	if len(m.Meses) != 12 || m.Meses[0].Competencia != "2026-01" || m.Meses[11].Competencia != "2026-12" {
		t.Fatalf("meses de Moradia = %+v, quer 12 de 2026-01 a 2026-12", m.Meses)
	}
	if m.Meses[2].Orcado != 30000 || m.Meses[2].Gasto != 10000 {
		t.Errorf("Moradia 2026-03 = %+v, quer orçado 30000 e gasto 10000 (12000-2000)", m.Meses[2])
	}
	if m.Meses[0].Gasto != 0 {
		t.Errorf("Moradia 2026-01 gasto = %d, quer 0", m.Meses[0].Gasto)
	}
	// Categoria só com gasto, sem orçamento, também aparece.
	l := linhaDe(t, a, lazer)
	if len(l.Meses) != 12 || l.Meses[2].Gasto != 5000 || l.Meses[2].Orcado != 0 {
		t.Errorf("Lazer = %+v, quer 2026-03 gasto 5000 e orçado 0", l.Meses)
	}
}
