package app_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// TestImportCategorizacao cobre o HX12-06: a previa sugere a categoria das
// regras do HX2 e a confirmacao com "lembrar" ensina a regra para a proxima.
func TestImportCategorizacao(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	conta := contaDaA(t, ctx, amb)
	svc := amb.lotes()
	categorias := app.NovoCategoriasService(amb.app)
	regras := app.NovoRegrasCategoriaService(amb.app)

	criarCategoria := func(nome string) uuid.UUID {
		t.Helper()
		cat, err := categorias.CriarCategoria(ctx, userA, app.CategoriaEntrada{
			Nome: nome, Tipo: "expense", Natureza: "variable",
		})
		if err != nil {
			t.Fatalf("categoria %s: %v", nome, err)
		}
		return cat.ID
	}
	mercado := criarCategoria("Mercado")
	lazer := criarCategoria("Lazer")

	// 1) Usuario sem regras: a previa funciona e nao sugere nada.
	previa, err := svc.Previa(ctx, userA, entradaOFX(conta.ID))
	if err != nil {
		t.Fatalf("previa sem regra: %v", err)
	}
	if previa.Linhas[2].CategoriaSugeridaID != nil {
		t.Fatalf("sem regra deveria nao sugerir, veio %v", *previa.Linhas[2].CategoriaSugeridaID)
	}

	// 2) Regra "mercado" -> Mercado: a previa ja sugere para a linha do mercado.
	if _, err := regras.Criar(ctx, userA, app.RegraEntrada{
		Padrao: "mercado", CategoriaID: mercado,
	}); err != nil {
		t.Fatalf("criar regra: %v", err)
	}
	previa, err = svc.Previa(ctx, userA, entradaOFX(conta.ID))
	if err != nil {
		t.Fatalf("previa com regra: %v", err)
	}
	sugerida := previa.Linhas[2].CategoriaSugeridaID
	if sugerida == nil || *sugerida != mercado {
		t.Fatalf("previa deveria sugerir Mercado, veio %v", sugerida)
	}

	// 3) O usuario corrige para Lazer e pede para lembrar na confirmacao.
	confirmacao := confirmacaoDaPrevia(conta.ID, previa)
	confirmacao.Itens[2].CategoriaID = &lazer
	confirmacao.Itens[2].LembrarRegra = true
	if _, err := svc.Confirmar(ctx, userA, confirmacao); err != nil {
		t.Fatalf("confirmar: %v", err)
	}

	// 4) A proxima previa ja sugere a categoria aprendida para o mesmo padrao
	// (as linhas estao duplicadas, mas a sugestao e do casamento das regras).
	previa, err = svc.Previa(ctx, userA, entradaOFX(conta.ID))
	if err != nil {
		t.Fatalf("previa depois de aprender: %v", err)
	}
	aprendida := previa.Linhas[2].CategoriaSugeridaID
	if aprendida == nil || *aprendida != lazer {
		t.Fatalf("previa deveria sugerir Lazer (aprendida), veio %v", aprendida)
	}
}
