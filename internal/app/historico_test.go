package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// TestHistoricoLinhaDoTempo e TestHistoricoResumoDoMes provam, em Postgres
// real, que o histórico bate com a soma das transações e respeita a lixeira,
// a transferência interna e a RLS. Sem Docker o teste não roda (SKIP).

func TestHistoricoLinhaDoTempoESumario(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	hist := app.NovoHistoricoService(amb.app)

	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))
	outra := parseUUID(t, criarConta(t, ctx, amb, "Poupança"))
	cat := parseUUID(t, criarCategoria(t, ctx, amb, "Mercado"))

	type lanc struct {
		tipo   string
		valor  int64
		data   string
		cartao bool
	}
	lancamentos := []lanc{
		{"expense", 10000, "2026-01-10", false},
		{"expense", 12000, "2026-02-10", false},
		{"expense", 15000, "2026-03-10", false},
		{"refund", 3000, "2026-03-15", false},   // estorno: abate despesa
		{"income", 100000, "2026-03-05", false}, // receita
	}
	for _, l := range lancamentos {
		entrada := app.TransacaoEntrada{Tipo: l.tipo, Valor: l.valor, Data: l.data, ContaID: &conta, CategoriaID: &cat}
		if l.tipo == "income" {
			entrada.CategoriaID = nil
		}
		if _, err := svc.CriarTransacao(ctx, userA, entrada); err != nil {
			t.Fatalf("criar %s %d: %v", l.tipo, l.valor, err)
		}
	}
	// Transferência entre contas próprias não é receita nem despesa.
	if _, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "transfer", Valor: 50000, Data: "2026-03-20", ContaID: &conta, ContaDestinoID: &outra,
	}); err != nil {
		t.Fatalf("criar transferencia: %v", err)
	}
	// Lançamento excluído continua no banco, mas não entra no histórico.
	excluida, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 99900, Data: "2026-03-21", ContaID: &conta, CategoriaID: &cat,
	})
	if err != nil {
		t.Fatalf("criar despesa a excluir: %v", err)
	}
	if err := svc.ExcluirTransacao(ctx, userA, excluida.ID); err != nil {
		t.Fatalf("excluir: %v", err)
	}
	// Usuário B não pode aparecer no histórico de A.
	contaB := parseUUID(t, criarContaPara(t, ctx, amb, userB, "Conta B"))
	if _, err := svc.CriarTransacao(ctx, userB, app.TransacaoEntrada{
		Tipo: "expense", Valor: 77700, Data: "2026-03-11", ContaID: &contaB,
	}); err != nil {
		t.Fatalf("criar despesa de B: %v", err)
	}

	meses, err := hist.LinhaDoTempo(ctx, userA, "2026-01", "2026-03", nil, nil)
	if err != nil {
		t.Fatalf("linha do tempo: %v", err)
	}
	if len(meses) != 3 {
		t.Fatalf("meses = %d, quer 3: %+v", len(meses), meses)
	}
	if meses[0].Competencia != "2026-01" || meses[2].Competencia != "2026-03" {
		t.Errorf("ordem dos meses = %q..%q", meses[0].Competencia, meses[2].Competencia)
	}
	marco := meses[2]
	if marco.Receitas != 100000 {
		t.Errorf("receitas de março = %d, quer 100000", marco.Receitas)
	}
	if marco.Despesas != 12000 {
		t.Errorf("despesas de março = %d, quer 12000 (estorno abate, transferência e lixeira ficam fora)", marco.Despesas)
	}
	if marco.Saldo != 88000 {
		t.Errorf("saldo de março = %d, quer 88000", marco.Saldo)
	}
	if len(marco.TopCategorias) != 1 || marco.TopCategorias[0].Valor != 12000 {
		t.Errorf("top categorias = %+v, quer Mercado 12000", marco.TopCategorias)
	}

	resumo, err := hist.ResumoDoMes(ctx, userA, "2026-03")
	if err != nil {
		t.Fatalf("resumo: %v", err)
	}
	if resumo.Receitas != 100000 || resumo.Despesas != 12000 || resumo.Sobra != 88000 {
		t.Errorf("resumo = %+v", resumo)
	}
	// Média dos meses anteriores que têm movimento: (10000 + 12000) / 2.
	if resumo.Media.Despesas != 11000 {
		t.Errorf("média de despesas = %d, quer 11000", resumo.Media.Despesas)
	}
	if resumo.Comparacao.DespesasBp != 0 {
		t.Errorf("comparação de despesas = %d bp, quer 0 (fev=mar=12000)", resumo.Comparacao.DespesasBp)
	}
	if len(resumo.PorCategoria) != 1 || resumo.PorCategoria[0].Valor != 12000 {
		t.Errorf("por categoria = %+v", resumo.PorCategoria)
	}
	// Só há 2 meses anteriores: não dá para afirmar recorrência "todo mês".
	for _, i := range resumo.Insights {
		if i.Code == "recorrencia_provavel" {
			t.Errorf("recorrência sem 3 meses anteriores: %+v", resumo.Insights)
		}
	}

	// B vê só o próprio mês e valor.
	mesesB, err := hist.LinhaDoTempo(ctx, userB, "2026-01", "2026-03", nil, nil)
	if err != nil {
		t.Fatalf("linha do tempo de B: %v", err)
	}
	if len(mesesB) != 1 || mesesB[0].Competencia != "2026-03" || mesesB[0].Despesas != 77700 {
		t.Errorf("histórico de B = %+v", mesesB)
	}
}

func TestHistoricoCompetenciaInvalida(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	hist := app.NovoHistoricoService(amb.app)

	if _, err := hist.LinhaDoTempo(ctx, userA, "2026-3", "2026-03", nil, nil); !errors.Is(err, app.ErrCampoInvalido) {
		t.Errorf("competencia curta: erro = %v, quer ErrCampoInvalido", err)
	}
	if _, err := hist.LinhaDoTempo(ctx, userA, "2026-04", "2026-03", nil, nil); !errors.Is(err, app.ErrCampoInvalido) {
		t.Errorf("intervalo invertido: erro = %v, quer ErrCampoInvalido", err)
	}
	if _, err := hist.ResumoDoMes(ctx, userA, "março"); !errors.Is(err, app.ErrCampoInvalido) {
		t.Errorf("resumo inválido: erro = %v, quer ErrCampoInvalido", err)
	}
}

// TestHistoricoResumoIncluiLoteEDesfazer cobre a seção 8: lote importado entra
// na soma e o lote desfeito sai (ele fica no banco, mas soft-deleted).
func TestHistoricoResumoIncluiLoteEDesfazer(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	hist := app.NovoHistoricoService(amb.app)
	lotes := amb.lotes()

	conta := contaDaA(t, ctx, amb)
	previa, err := lotes.Previa(ctx, userA, entradaOFX(conta.ID))
	if err != nil {
		t.Fatalf("previa: %v", err)
	}
	lote, err := lotes.Confirmar(ctx, userA, confirmacaoDaPrevia(conta.ID, previa))
	if err != nil {
		t.Fatalf("confirmar: %v", err)
	}

	resumo, err := hist.ResumoDoMes(ctx, userA, "2026-01")
	if err != nil {
		t.Fatalf("resumo com lote: %v", err)
	}
	if resumo.Receitas != 250000 || resumo.Despesas != 13395 {
		t.Errorf("resumo com lote = %+v, quer receitas 250000 e despesas 13395", resumo)
	}

	if _, err := lotes.DesfazerLote(ctx, userA, lote.ID); err != nil {
		t.Fatalf("desfazer: %v", err)
	}
	resumo, err = hist.ResumoDoMes(ctx, userA, "2026-01")
	if err != nil {
		t.Fatalf("resumo após desfazer: %v", err)
	}
	if resumo.Receitas != 0 || resumo.Despesas != 0 || resumo.Sobra != 0 {
		t.Errorf("resumo após desfazer = %+v, quer zeros (lote desfeito fica fora)", resumo)
	}
}
