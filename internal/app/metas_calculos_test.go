package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// relogioDoCalculo fixa o mes corrente em dezembro/2026.
func relogioDoCalculo() time.Time { return time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC) }

func lancarPelaApi(t *testing.T, ctx context.Context, amb *ambiente, entrada app.TransacaoEntrada) {
	t.Helper()
	if _, err := amb.transacoes().CriarTransacao(ctx, userA, entrada); err != nil {
		t.Fatalf("lançar %s %s: %v", entrada.Tipo, entrada.Data, err)
	}
}

// TestReservaMediaDosSeisMesesPostados: so despesa posted dos 6 meses completos
// anteriores entra na media. Planned, transferencia, receita, estorno e o mes
// corrente ficam de fora.
func TestReservaMediaDosSeisMesesPostados(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := metasDe(amb).ComRelogio(relogioDoCalculo)
	conta := contaDo(t, ctx, amb, userA)
	outra := contaDo(t, ctx, amb, userA)

	// Seis meses completos: soma 2100 -> media 350.
	for i, valor := range []int64{100, 200, 300, 400, 500, 600} {
		mes := time.Date(2026, time.June+time.Month(i), 10, 0, 0, 0, 0, time.UTC)
		lancarPelaApi(t, ctx, amb, app.TransacaoEntrada{
			Tipo: "expense", Valor: valor, Data: mes.Format("2006-01-02"), ContaID: &conta,
		})
	}

	lancarPelaApi(t, ctx, amb, app.TransacaoEntrada{
		Tipo: "expense", Valor: 999900, Data: "2026-07-15", Status: "planned", ContaID: &conta,
	})
	lancarPelaApi(t, ctx, amb, app.TransacaoEntrada{
		Tipo: "transfer", Valor: 5000, Data: "2026-08-15", ContaID: &conta, ContaDestinoID: &outra,
	})
	lancarPelaApi(t, ctx, amb, app.TransacaoEntrada{
		Tipo: "income", Valor: 999, Data: "2026-09-15", ContaID: &conta,
	})

	// Estorno no mes corrente, junto com a despesa que ele estorna.
	original, err := amb.transacoes().CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 8888, Data: "2026-12-05", ContaID: &conta,
	})
	if err != nil {
		t.Fatalf("despesa original: %v", err)
	}
	lancarPelaApi(t, ctx, amb, app.TransacaoEntrada{
		Tipo: "refund", Valor: 7777, Data: "2026-12-06", ContaID: &conta, EstornoDeID: &original.ID,
	})
	lancarPelaApi(t, ctx, amb, app.TransacaoEntrada{
		Tipo: "expense", Valor: 50000, Data: "2026-12-07", ContaID: &conta,
	})

	v, err := svc.ObterReserva(ctx, userA)
	if err != nil {
		t.Fatalf("obter reserva: %v", err)
	}
	if v.MediaMensal != 350 {
		t.Errorf("média = %d, quer 350 (só despesa posted dos 6 meses)", v.MediaMensal)
	}
	if v.MesesComDados != 6 {
		t.Errorf("mesesComDados = %d, quer 6", v.MesesComDados)
	}
	if v.ValorAlvo != 2100 {
		t.Errorf("alvo = %d, quer 2100 (6 × 350)", v.ValorAlvo)
	}
	if v.Meta != nil || v.ValorAtual != 0 {
		t.Errorf("sem reserva configurada, meta = %v e atual = %d, quer nil e 0", v.Meta, v.ValorAtual)
	}
}

// TestReservaMesesComDadosParciais: com 2 meses de histórico a ficha manda
// dividir por 6 e informar monthsWithData = 2 para a tela avisar.
func TestReservaMesesComDadosParciais(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := metasDe(amb).ComRelogio(relogioDoCalculo)
	conta := contaDo(t, ctx, amb, userA)

	lancarPelaApi(t, ctx, amb, app.TransacaoEntrada{
		Tipo: "expense", Valor: 30000, Data: "2026-10-10", ContaID: &conta,
	})
	lancarPelaApi(t, ctx, amb, app.TransacaoEntrada{
		Tipo: "expense", Valor: 60000, Data: "2026-11-10", ContaID: &conta,
	})

	v, err := svc.ObterReserva(ctx, userA)
	if err != nil {
		t.Fatalf("obter reserva: %v", err)
	}
	if v.MesesComDados != 2 {
		t.Errorf("mesesComDados = %d, quer 2", v.MesesComDados)
	}
	if v.MediaMensal != 15000 {
		t.Errorf("média = %d, quer 15000 (90000 / 6)", v.MediaMensal)
	}
}

// TestReservaConfigurarCriaEAtualiza: a primeira configuração cria a reserva;
// a segunda atualiza alvo e meses sem criar outra.
func TestReservaConfigurarCriaEAtualiza(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := metasDe(amb).ComRelogio(relogioDoCalculo)
	conta := contaDo(t, ctx, amb, userA)

	for i := 0; i < 6; i++ {
		mes := time.Date(2026, time.June+time.Month(i), 10, 0, 0, 0, 0, time.UTC)
		lancarPelaApi(t, ctx, amb, app.TransacaoEntrada{
			Tipo: "expense", Valor: 60000, Data: mes.Format("2006-01-02"), ContaID: &conta,
		})
	}

	v, err := svc.ConfigurarReserva(ctx, userA, 6, nil)
	if err != nil {
		t.Fatalf("configurar 6 meses: %v", err)
	}
	if v.Meta == nil {
		t.Fatal("reserva não foi criada")
	}
	if v.ValorAlvo != 360000 || v.Meta.ValorAlvo != 360000 {
		t.Errorf("alvo = %d (meta %d), quer 360000", v.ValorAlvo, v.Meta.ValorAlvo)
	}
	if v.Meta.MesesReserva == nil || *v.Meta.MesesReserva != 6 {
		t.Errorf("mesesReserva = %v, quer 6", v.Meta.MesesReserva)
	}

	v, err = svc.ConfigurarReserva(ctx, userA, 12, nil)
	if err != nil {
		t.Fatalf("configurar 12 meses: %v", err)
	}
	if v.ValorAlvo != 720000 {
		t.Errorf("alvo = %d depois de 12 meses, quer 720000", v.ValorAlvo)
	}
	lista, err := svc.Listar(ctx, userA)
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(lista) != 1 {
		t.Fatalf("tem %d reservas, quer 1", len(lista))
	}
	if lista[0].ValorAlvo != 720000 || lista[0].MesesReserva == nil || *lista[0].MesesReserva != 12 {
		t.Errorf("meta gravada = alvo %d meses %v, quer 720000 e 12",
			lista[0].ValorAlvo, lista[0].MesesReserva)
	}
}

// TestSugestoesMetasTrocoERateio: troco virtual so das metas com passo, sobra
// do mes e rateio que cobre a reserva primeiro.
func TestSugestoesMetasTrocoERateio(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := metasDe(amb).ComRelogio(relogioDoCalculo)
	conta := contaDo(t, ctx, amb, userA)

	lancarPelaApi(t, ctx, amb, app.TransacaoEntrada{
		Tipo: "income", Valor: 100000, Data: "2026-12-01", ContaID: &conta,
	})
	lancarPelaApi(t, ctx, amb, app.TransacaoEntrada{
		Tipo: "expense", Valor: 1234, Data: "2026-12-03", ContaID: &conta,
	})
	lancarPelaApi(t, ctx, amb, app.TransacaoEntrada{
		Tipo: "expense", Valor: 4321, Data: "2026-12-04", ContaID: &conta,
	})
	// Despesa planejada nao entra na sobra.
	lancarPelaApi(t, ctx, amb, app.TransacaoEntrada{
		Tipo: "expense", Valor: 50000, Data: "2026-12-20", Status: "planned", ContaID: &conta,
	})

	meta, err := svc.Criar(ctx, userA, app.MetaEntrada{
		Tipo: "goal", Nome: "Viagem", ValorAlvo: 100000,
		Prazo: stringPtr("2027-01-31"), PassoArredondamento: 100,
	})
	if err != nil {
		t.Fatalf("criar meta: %v", err)
	}
	reserva, err := svc.Criar(ctx, userA, app.MetaEntrada{
		Tipo: "emergency_fund", Nome: "Reserva", ValorAlvo: 10000, MesesReserva: intPtr(6),
	})
	if err != nil {
		t.Fatalf("criar reserva: %v", err)
	}

	sug, err := svc.SugestoesMes(ctx, userA, "2026-12")
	if err != nil {
		t.Fatalf("sugestões: %v", err)
	}
	if sug.SobraDisponivel != 94445 {
		t.Errorf("sobra = %d, quer 94445 (100000 - 5555)", sug.SobraDisponivel)
	}
	// 1234 -> 66 e 4321 -> 79 de troco no passo de 100 centavos.
	if sug.TrocoTotal != 145 {
		t.Errorf("troco total = %d, quer 145", sug.TrocoTotal)
	}
	if len(sug.TrocoPorMeta) != 1 || sug.TrocoPorMeta[0].MetaID != meta.ID {
		t.Fatalf("troco por meta = %v, quer só a Viagem", sug.TrocoPorMeta)
	}
	if sug.TrocoPorMeta[0].Troco != 145 || sug.TrocoPorMeta[0].Passo != 100 {
		t.Errorf("troco da meta = %+v, quer 145 no passo 100", sug.TrocoPorMeta[0])
	}

	if len(sug.Aportes) != 2 {
		t.Fatalf("aportes = %v, quer 2 (reserva e Viagem)", sug.Aportes)
	}
	primeiro := sug.Aportes[0]
	if primeiro.MetaID != reserva.ID || primeiro.Valor != 10000 || primeiro.Motivo != "reserva" {
		t.Errorf("primeiro aporte = %+v, quer a reserva com 10000", primeiro)
	}
	segundo := sug.Aportes[1]
	if segundo.MetaID != meta.ID || segundo.Valor != 84445 || segundo.Motivo != "prazo" {
		t.Errorf("segundo aporte = %+v, quer a Viagem com 84445", segundo)
	}
}

// TestSugestoesMetasSemDados: competencia sem despesa e sem sobra devolve
// listas vazias, nao nil.
func TestSugestoesMetasSemDados(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := metasDe(amb).ComRelogio(relogioDoCalculo)

	sug, err := svc.SugestoesMes(ctx, userA, "2026-12")
	if err != nil {
		t.Fatalf("sugestões: %v", err)
	}
	if sug.SobraDisponivel != 0 || sug.TrocoTotal != 0 {
		t.Errorf("sobra/troco = %d/%d, quer 0/0", sug.SobraDisponivel, sug.TrocoTotal)
	}
	if sug.TrocoPorMeta == nil || sug.Aportes == nil {
		t.Error("listas vieram nil; a API precisa de []")
	}
	if _, err := svc.SugestoesMes(ctx, userA, "2026-13"); !errors.Is(err, app.ErrCampoInvalido) {
		t.Errorf("competencia inválida = %v, quer ErrCampoInvalido", err)
	}
}

func stringPtr(v string) *string { return &v }
