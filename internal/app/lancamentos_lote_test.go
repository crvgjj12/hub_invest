package app_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

func criarDespesaDoLote(t *testing.T, ctx context.Context, svc *app.TransacoesService, user string, conta uuid.UUID) uuid.UUID {
	t.Helper()
	tx, err := svc.CriarTransacao(ctx, user, app.TransacaoEntrada{
		Tipo: "expense", Valor: 1000, Data: "2026-03-15", ContaID: &conta,
	})
	if err != nil {
		t.Fatalf("criar despesa: %v", err)
	}
	return tx.ID
}

func TestLote(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	const userB = "22222222-2222-2222-2222-222222222222"
	contaA := parseUUID(t, criarContaPara(t, ctx, amb, userA, "Conta A"))
	contaB := parseUUID(t, criarContaPara(t, ctx, amb, userB, "Conta B"))
	cat := parseUUID(t, criarCategoriaPara(t, ctx, amb, userA, "Mercado"))

	a1 := criarDespesaDoLote(t, ctx, svc, userA, contaA)
	a2 := criarDespesaDoLote(t, ctx, svc, userA, contaA)
	// O id alheio e o maior possivel, para ser o ultimo a ser carregado.
	alheio := criarDespesaDoLote(t, ctx, svc, userB, contaB)
	ultimo := uuid.MustParse("ffffffff-ffff-ffff-ffff-ffffffffffff")
	if _, err := amb.super.Exec(ctx, "update app.transactions set id=$1 where id=$2", ultimo, alheio); err != nil {
		t.Fatal(err)
	}

	intactos := func(t *testing.T) {
		t.Helper()
		for _, id := range []uuid.UUID{a1, a2} {
			got, err := svc.ObterTransacao(ctx, userA, id)
			if err != nil {
				t.Fatalf("lancamento sumiu: %v", err)
			}
			if got.CategoriaID != nil || len(got.Tags) != 0 || got.Necessidade != nil {
				t.Errorf("lancamento mudou: categoria=%v tags=%v", got.CategoriaID, got.Tags)
			}
		}
	}
	patch := &app.LotePatch{CategoriaID: &cat, AdicionaTags: []string{"viagem"}}

	for _, excluir := range []bool{false, true} {
		lote := app.Lote{IDs: []uuid.UUID{a1, a2, ultimo}, Excluir: excluir}
		if !excluir {
			lote.Patch = patch
		}
		var le *app.ErroDeLote
		err := svc.AlterarEmLote(ctx, userA, lote)
		if !errors.As(err, &le) || len(le.Ausentes) != 1 || le.Ausentes[0] != ultimo {
			t.Fatalf("excluir=%v: erro = %#v, quer ausente %s", excluir, err, ultimo)
		}
		intactos(t)
	}

	// Falha no meio das escritas: o segundo passa do limite de tags e desfaz o primeiro.
	primeiro, segundo := a1, a2
	if segundo.String() < primeiro.String() {
		primeiro, segundo = segundo, primeiro
	}
	dez := []string{"t0", "t1", "t2", "t3", "t4", "t5", "t6", "t7", "t8", "t9"}
	if _, err := svc.EditarTransacao(ctx, userA, segundo, app.TransacaoEdicao{Tags: &dez}); err != nil {
		t.Fatal(err)
	}
	var le *app.ErroDeLote
	err := svc.AlterarEmLote(ctx, userA, app.Lote{IDs: []uuid.UUID{a1, a2}, Patch: patch})
	if !errors.As(err, &le) || len(le.Regra) != 1 || le.Regra[0] != segundo {
		t.Fatalf("limite de tags: erro = %#v", err)
	}
	got, err := svc.ObterTransacao(ctx, userA, primeiro)
	if err != nil {
		t.Fatal(err)
	}
	if got.CategoriaID != nil || len(got.Tags) != 0 {
		t.Errorf("primeiro mudou apesar do 422: %v %v", got.CategoriaID, got.Tags)
	}

	for nome, ids := range map[string][]uuid.UUID{"vazio": {}, "201": novosIDs(201), "repetido": {a1, a1}} {
		var ve *app.ErroDeValidacao
		if err := svc.AlterarEmLote(ctx, userA, app.Lote{IDs: ids, Excluir: true}); !errors.As(err, &ve) {
			t.Errorf("%s: erro = %v, quer validacao", nome, err)
		}
	}

	// Caminho feliz: aplica, adiciona e remove tags, depois apaga.
	essencial := "essencial"
	if err := svc.AlterarEmLote(ctx, userA, app.Lote{IDs: []uuid.UUID{a1, a2}, Patch: &app.LotePatch{
		CategoriaID: &cat, RemoveTags: []string{"T0"}, AdicionaTags: []string{"Viagem"},
		Necessidade: app.Opcional[string]{Presente: true, Valor: &essencial},
	}}); err != nil {
		t.Fatalf("lote valido: %v", err)
	}
	for _, id := range []uuid.UUID{a1, a2} {
		got, err := svc.ObterTransacao(ctx, userA, id)
		if err != nil {
			t.Fatal(err)
		}
		if got.CategoriaID == nil || *got.CategoriaID != cat || got.Necessidade == nil {
			t.Errorf("patch nao aplicado em %s", id)
		}
		if !slices.Contains(got.Tags, "viagem") || slices.Contains(got.Tags, "t0") {
			t.Errorf("tags = %v", got.Tags)
		}
	}
	if err := svc.AlterarEmLote(ctx, userA, app.Lote{IDs: []uuid.UUID{a1, a2}, Excluir: true}); err != nil {
		t.Fatalf("excluir em lote: %v", err)
	}
	for _, id := range []uuid.UUID{a1, a2} {
		if _, err := svc.ObterTransacao(ctx, userA, id); !errors.Is(err, app.ErrNaoEncontrado) {
			t.Errorf("apagado ainda aparece: %v", err)
		}
	}
}

func TestLoteRecusaCategoriaEmLancamentoDividido(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	conta := parseUUID(t, criarContaPara(t, ctx, amb, userA, "Conta"))
	c1 := parseUUID(t, criarCategoriaPara(t, ctx, amb, userA, "Um"))
	c2 := parseUUID(t, criarCategoriaPara(t, ctx, amb, userA, "Dois"))
	dividido, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 1000, Data: "2026-03-15", ContaID: &conta,
		Divisao: []app.ParteDivisao{{CategoriaID: c1, Valor: 400}, {CategoriaID: c2, Valor: 600}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var le *app.ErroDeLote
	err = svc.AlterarEmLote(ctx, userA, app.Lote{IDs: []uuid.UUID{dividido.ID}, Patch: &app.LotePatch{CategoriaID: &c1}})
	if !errors.As(err, &le) || len(le.Regra) != 1 || le.Regra[0] != dividido.ID {
		t.Fatalf("erro = %#v", err)
	}
}

func novosIDs(n int) []uuid.UUID {
	ids := make([]uuid.UUID, n)
	for i := range ids {
		ids[i] = uuid.New()
	}
	return ids
}
