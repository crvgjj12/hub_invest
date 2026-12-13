package app_test

import (
	"context"
	"strings"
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

	// 5) O aprendizado foi upsert, nao insert: continua uma regra "mercado",
	// agora apontando para Lazer.
	lista, err := regras.Listar(ctx, userA)
	if err != nil {
		t.Fatalf("listar regras: %v", err)
	}
	var doMercado []app.RegraCategoria
	for _, r := range lista {
		if r.Padrao == "mercado" {
			doMercado = append(doMercado, r)
		}
	}
	if len(doMercado) != 1 {
		t.Fatalf("regras para 'mercado' = %d, quero 1 (upsert)", len(doMercado))
	}
	if doMercado[0].CategoriaID != lazer {
		t.Fatalf("regra 'mercado' deveria apontar para Lazer, veio %v", doMercado[0].CategoriaID)
	}
}

// TestImportCategorizacaoDescricaoCurta cobre a devolucao #2317: padrao com
// menos de 3 letras nao pode virar regra nem desfazer a importacao (00016).
func TestImportCategorizacaoDescricaoCurta(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	conta := contaDaA(t, ctx, amb)
	svc := amb.lotes()
	categorias := app.NovoCategoriasService(amb.app)
	regras := app.NovoRegrasCategoriaService(amb.app)

	mercado, err := categorias.CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: "Mercado", Tipo: "expense", Natureza: "variable",
	})
	if err != nil {
		t.Fatalf("categoria: %v", err)
	}

	// A 1a linha do extrato ganha descricao de 2 letras e "lembrar" ligado.
	curto := strings.ReplaceAll(ofxSintetico, "<NAME>Padaria", "<NAME>PA")
	entrada := app.EntradaPrevia{
		AlvoTipo: "account", AlvoID: conta.ID, Formato: "ofx",
		NomeArquivo: "curto.ofx", Conteudo: curto,
	}
	previa, err := svc.Previa(ctx, userA, entrada)
	if err != nil {
		t.Fatalf("previa: %v", err)
	}
	if previa.Novas != 3 {
		t.Fatalf("previa = %d novas, quero 3", previa.Novas)
	}

	confirmacao := confirmacaoDaPrevia(conta.ID, previa)
	confirmacao.Itens[0].CategoriaID = &mercado.ID
	confirmacao.Itens[0].LembrarRegra = true
	if _, err := svc.Confirmar(ctx, userA, confirmacao); err != nil {
		t.Fatalf("confirmar com descricao curta: %v", err)
	}

	lista, err := regras.Listar(ctx, userA)
	if err != nil {
		t.Fatalf("listar regras: %v", err)
	}
	if len(lista) != 0 {
		t.Fatalf("descricao curta nao deveria virar regra, veio %v", lista)
	}
}
