package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

const userB = "22222222-2222-2222-2222-222222222222"

func (a *ambiente) categorias() *app.CategoriasService {
	return app.NovoCategoriasService(a.app)
}

// TestCriarEListarCategoria é o fluxo básico contra Postgres real.
func TestCriarEListarCategoria(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.categorias()

	criada, err := svc.CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: "Mercado", Tipo: "expense", Natureza: "variable", Cor: strPtr("#FF0000"),
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if criada.Nome != "Mercado" {
		t.Errorf("nome = %q", criada.Nome)
	}
	if criada.Cor == nil || *criada.Cor != "#FF0000" {
		t.Errorf("cor = %v", criada.Cor)
	}

	lista, _, err := svc.ListarCategorias(ctx, userA, app.Pagina{}, app.FiltrosCategoria{})
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(lista) != 1 {
		t.Fatalf("listou %d, quer 1", len(lista))
	}
}

// TestSubcategoriaComPaiDoMesmoUsuario cobre a FK composta: o pai tem que ser
// do mesmo usuário.
func TestSubcategoriaComPaiDoMesmoUsuario(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.categorias()

	pai, err := svc.CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: "Alimentação", Tipo: "expense", Natureza: "variable",
	})
	if err != nil {
		t.Fatalf("criar pai: %v", err)
	}

	filha, err := svc.CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: "Mercado", Tipo: "expense", Natureza: "variable", PaiID: &pai.ID,
	})
	if err != nil {
		t.Fatalf("criar filha: %v", err)
	}
	if filha.PaiID == nil || *filha.PaiID != pai.ID {
		t.Errorf("pai da filha = %v, quer %v", filha.PaiID, pai.ID)
	}
}

// TestSubcategoriaComPaiDeOutroUsuarioFalha é o isolamento na criação.
func TestSubcategoriaComPaiDeOutroUsuarioFalha(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.categorias()

	paiDeA, err := svc.CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: "Alimentação", Tipo: "expense", Natureza: "variable",
	})
	if err != nil {
		t.Fatalf("criar pai de A: %v", err)
	}

	// B tenta usar o pai de A.
	_, err = svc.CriarCategoria(ctx, userB, app.CategoriaEntrada{
		Nome: "Invasora", Tipo: "expense", Natureza: "variable", PaiID: &paiDeA.ID,
	})
	if err == nil {
		t.Fatal("B criou categoria com pai de A")
	}
	if !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("erro = %v, quer ErrCampoInvalido", err)
	}
}

// TestCicloRecusado prova que A->B->A não passa.
func TestCicloRecusado(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.categorias()

	a, err := svc.CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: "A", Tipo: "expense", Natureza: "variable",
	})
	if err != nil {
		t.Fatalf("criar A: %v", err)
	}
	b, err := svc.CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: "B", Tipo: "expense", Natureza: "variable", PaiID: &a.ID,
	})
	if err != nil {
		t.Fatalf("criar B: %v", err)
	}

	// A com pai B criaria ciclo A->B->A.
	_, err = svc.EditarCategoria(ctx, userA, a.ID, app.CategoriaEdicao{PaiID: &b.ID})
	if err == nil {
		t.Fatal("aceitou ciclo A->B->A")
	}
	if !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("erro = %v, quer ErrCampoInvalido", err)
	}
}

// TestCategoriaNaoPodeSerPaiDeSiMesma cobre o caso direto.
func TestCategoriaNaoPodeSerPaiDeSiMesma(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.categorias()

	c, err := svc.CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: "Sola", Tipo: "expense", Natureza: "variable",
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	_, err = svc.EditarCategoria(ctx, userA, c.ID, app.CategoriaEdicao{PaiID: &c.ID})
	if err == nil {
		t.Fatal("aceitou categoria como pai de si mesma")
	}
}

// TestExcluirCategoriaComFilhaRecusa prova a proteção contra filha órfã.
func TestExcluirCategoriaComFilhaRecusa(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.categorias()

	pai, err := svc.CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: "Pai", Tipo: "expense", Natureza: "variable",
	})
	if err != nil {
		t.Fatalf("criar pai: %v", err)
	}
	if _, err := svc.CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: "Filha", Tipo: "expense", Natureza: "variable", PaiID: &pai.ID,
	}); err != nil {
		t.Fatalf("criar filha: %v", err)
	}

	err = svc.ExcluirCategoria(ctx, userA, pai.ID)
	if err == nil {
		t.Fatal("excluiu categoria com filha ativa")
	}
	if !errors.Is(err, app.ErrConflito) {
		t.Fatalf("erro = %v, quer ErrConflito", err)
	}
}

// TestExcluirCategoriaSemFilha prova que sem filha a exclusão passa.
func TestExcluirCategoriaSemFilha(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.categorias()

	c, err := svc.CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: "Sozinha", Tipo: "expense", Natureza: "variable",
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if err := svc.ExcluirCategoria(ctx, userA, c.ID); err != nil {
		t.Fatalf("excluir: %v", err)
	}

	// Some da lista e da leitura.
	lista, _, err := svc.ListarCategorias(ctx, userA, app.Pagina{}, app.FiltrosCategoria{})
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(lista) != 0 {
		t.Fatalf("lista tem %d, quer 0", len(lista))
	}
	if _, err := svc.ObterCategoria(ctx, userA, c.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("obter após exclusão = %v", err)
	}
}

// TestLimparPaiComEdicao prova que `LimparPai` remove o vínculo.
func TestLimparPaiComEdicao(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.categorias()

	pai, _ := svc.CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: "Pai", Tipo: "expense", Natureza: "variable",
	})
	filha, err := svc.CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: "Filha", Tipo: "expense", Natureza: "variable", PaiID: &pai.ID,
	})
	if err != nil {
		t.Fatalf("criar filha: %v", err)
	}

	editada, err := svc.EditarCategoria(ctx, userA, filha.ID, app.CategoriaEdicao{LimparPai: true})
	if err != nil {
		t.Fatalf("editar: %v", err)
	}
	if editada.PaiID != nil {
		t.Fatalf("pai continua %v", editada.PaiID)
	}
}

// TestCategoriaDeOutroUsuarioNaoEhAcessivel é o isolamento completo.
func TestCategoriaDeOutroUsuarioNaoEhAcessivel(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.categorias()

	criada, err := svc.CriarCategoria(ctx, userA, app.CategoriaEntrada{
		Nome: "Da A", Tipo: "expense", Natureza: "variable",
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	if _, err := svc.ObterCategoria(ctx, userB, criada.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B obteve categoria de A: %v", err)
	}
	novoNome := "Hackeada"
	if _, err := svc.EditarCategoria(ctx, userB, criada.ID, app.CategoriaEdicao{Nome: &novoNome}); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B editou categoria de A: %v", err)
	}
	if err := svc.ExcluirCategoria(ctx, userB, criada.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B excluiu categoria de A: %v", err)
	}

	// Lista de B está vazia.
	listaB, _, err := svc.ListarCategorias(ctx, userB, app.Pagina{}, app.FiltrosCategoria{})
	if err != nil {
		t.Fatalf("listar como B: %v", err)
	}
	if len(listaB) != 0 {
		t.Fatalf("B viu %d categorias, quer 0", len(listaB))
	}

	// A categoria de A continua intacta.
	if _, err := svc.ObterCategoria(ctx, userA, criada.ID); err != nil {
		t.Fatalf("categoria de A sumiu: %v", err)
	}
}

// TestPaginaçãoDeCategoriasPorCursor prova a paginação real, com ordem estável.
func TestPaginacaoDeCategoriasPorCursor(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.categorias()

	// Nomes em ordem alfabética conhecida.
	for _, nome := range []string{"Alfa", "Beta", "Delta", "Gama"} {
		if _, err := svc.CriarCategoria(ctx, userA, app.CategoriaEntrada{
			Nome: nome, Tipo: "expense", Natureza: "variable",
		}); err != nil {
			t.Fatalf("criar %s: %v", nome, err)
		}
	}

	// Página 1: duas categorias.
	p1, prox, err := svc.ListarCategorias(ctx, userA, app.Pagina{Limite: 2}, app.FiltrosCategoria{})
	if err != nil {
		t.Fatalf("página 1: %v", err)
	}
	if len(p1) != 2 {
		t.Fatalf("página 1 tem %d, quer 2", len(p1))
	}
	if p1[0].Nome != "Alfa" || p1[1].Nome != "Beta" {
		t.Fatalf("ordem da página 1 = %s, %s", p1[0].Nome, p1[1].Nome)
	}
	if prox == nil || !prox.TemMais {
		t.Fatal("não indicou próxima página")
	}

	// Página 2, a partir do cursor.
	p2, prox2, err := svc.ListarCategorias(ctx, userA,
		app.Pagina{Limite: 2, Cursor: prox.Cursor}, app.FiltrosCategoria{})
	if err != nil {
		t.Fatalf("página 2: %v", err)
	}
	if len(p2) != 2 {
		t.Fatalf("página 2 tem %d, quer 2", len(p2))
	}
	if p2[0].Nome != "Delta" || p2[1].Nome != "Gama" {
		t.Fatalf("ordem da página 2 = %s, %s", p2[0].Nome, p2[1].Nome)
	}
	if prox2 != nil && prox2.TemMais {
		t.Fatal("indicou próxima página na última")
	}

	// Nenhum item repetido nem perdido.
	vistos := map[string]bool{}
	for _, c := range append(p1, p2...) {
		if vistos[c.Nome] {
			t.Errorf("categoria repetida: %s", c.Nome)
		}
		vistos[c.Nome] = true
	}
	if len(vistos) != 4 {
		t.Fatalf("viu %d categorias, quer 4", len(vistos))
	}
}

// TestLimiteAcimaDoTetoRecusado prova que 500 não vira 200 em silêncio.
func TestLimiteAcimaDoTetoRecusado(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.categorias()

	_, _, err := svc.ListarCategorias(ctx, userA, app.Pagina{Limite: 500}, app.FiltrosCategoria{})
	if !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("erro = %v, quer ErrCampoInvalido", err)
	}
}

// TestCursorInvalidoRecusado prova que cursor inventado não derruba a API.
func TestCursorInvalidoRecusado(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.categorias()

	_, _, err := svc.ListarCategorias(ctx, userA,
		app.Pagina{Cursor: "cursor-inventado-por-cliente"}, app.FiltrosCategoria{})
	if !errors.Is(err, app.ErrCursorInvalido) {
		t.Fatalf("erro = %v, quer ErrCursorInvalido", err)
	}
}

// TestPaginacaoDeContasPorCursor é o equivalente em contas.
func TestPaginacaoDeContasPorCursor(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.servico()

	for _, nome := range []string{"Conta A", "Conta B", "Conta C"} {
		if _, err := svc.CriarConta(ctx, userA, app.ContaEntrada{Nome: nome, Tipo: "checking"}); err != nil {
			t.Fatalf("criar %s: %v", nome, err)
		}
	}

	p1, prox, err := svc.ListarContas(ctx, userA, app.Pagina{Limite: 2}, app.FiltrosConta{})
	if err != nil {
		t.Fatalf("página 1: %v", err)
	}
	if len(p1) != 2 || prox == nil {
		t.Fatalf("página 1: %d itens, prox=%v", len(p1), prox)
	}

	p2, _, err := svc.ListarContas(ctx, userA, app.Pagina{Limite: 2, Cursor: prox.Cursor}, app.FiltrosConta{})
	if err != nil {
		t.Fatalf("página 2: %v", err)
	}
	if len(p2) != 1 {
		t.Fatalf("página 2 tem %d, quer 1", len(p2))
	}
	if p2[0].Nome != "Conta C" {
		t.Fatalf("último = %q, quer Conta C", p2[0].Nome)
	}
}

func strPtr(s string) *string { return &s }

var _ = uuid.Nil
