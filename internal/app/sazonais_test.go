package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

func sazonais(amb *ambiente) *app.SazonaisService { return app.NovoSazonaisService(amb.app) }

func entradaIPTU(categoria uuid.UUID) app.DespesaSazonalEntrada {
	return app.DespesaSazonalEntrada{
		Nome: "IPTU", CategoriaID: categoria, Valor: 1000,
		Inicio: "2027-01", Vencimento: "2027-03",
	}
}

// TestSazonalCRUD cobre criar, listar, obter, editar só o enviado e excluir.
func TestSazonalCRUD(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := sazonais(amb)
	categoria := novaCategoria(t, ctx, amb, "Impostos", "expense", nil)

	criada, err := svc.CriarSazonal(ctx, userA, entradaIPTU(categoria))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if criada.Nome != "IPTU" || criada.Valor != 1000 || criada.Inicio != "2027-01" {
		t.Fatalf("criada = %+v", criada)
	}

	lista, _, err := svc.ListarSazonais(ctx, userA, app.Pagina{})
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(lista) != 1 || lista[0].ID != criada.ID {
		t.Fatalf("lista = %+v", lista)
	}

	obtida, err := svc.ObterSazonal(ctx, userA, criada.ID)
	if err != nil || obtida.Nome != "IPTU" {
		t.Fatalf("obter = %+v, %v", obtida, err)
	}

	novoNome := "IPTU 2027"
	editada, err := svc.EditarSazonal(ctx, userA, criada.ID, app.DespesaSazonalEdicao{Nome: &novoNome})
	if err != nil {
		t.Fatalf("editar: %v", err)
	}
	if editada.Nome != "IPTU 2027" || editada.Valor != 1000 || editada.Vencimento != "2027-03" {
		t.Fatalf("editada = %+v, quer só o nome trocado", editada)
	}

	if err := svc.ExcluirSazonal(ctx, userA, criada.ID); err != nil {
		t.Fatalf("excluir: %v", err)
	}
	if _, err := svc.ObterSazonal(ctx, userA, criada.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("após excluir, obter = %v, quer ErrNaoEncontrado", err)
	}
	lista, _, err = svc.ListarSazonais(ctx, userA, app.Pagina{})
	if err != nil || len(lista) != 0 {
		t.Fatalf("lista após excluir = %+v, %v", lista, err)
	}
}

// TestSazonalProvisaoDivideNoMes prova o cenário do §8: 1000 de jan a mar
// resulta em 334 em janeiro (o resto vai nos primeiros) e 333 nos outros.
func TestSazonalProvisaoDivideNoMes(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	categoria := novaCategoria(t, ctx, amb, "Impostos", "expense", nil)
	if _, err := sazonais(amb).CriarSazonal(ctx, userA, entradaIPTU(categoria)); err != nil {
		t.Fatalf("criar: %v", err)
	}

	mes := func(comp string) map[uuid.UUID]int64 {
		m, err := orcamentos(amb).Mes(ctx, userA, comp)
		if err != nil {
			t.Fatalf("mês %s: %v", comp, err)
		}
		valores := make(map[uuid.UUID]int64, len(m.Provisoes))
		for _, p := range m.Provisoes {
			valores[p.DespesaID] = p.Valor
		}
		return valores
	}

	jan := mes("2027-01")
	fev := mes("2027-02")
	if len(jan) != 1 || len(fev) != 1 {
		t.Fatalf("provisões jan/fev = %v/%v, quer 1 em cada", jan, fev)
	}
	for _, v := range jan {
		if v != 334 {
			t.Fatalf("provisão de janeiro = %d, quer 334 (resto nos primeiros)", v)
		}
	}
	for _, v := range fev {
		if v != 333 {
			t.Fatalf("provisão de fevereiro = %d, quer 333", v)
		}
	}
}

// TestSazonalValidaEIsola recusa entrada inválida e não deixa B ver A.
func TestSazonalValidaEIsola(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := sazonais(amb)
	categoria := novaCategoria(t, ctx, amb, "Impostos", "expense", nil)

	ruim := entradaIPTU(categoria)
	ruim.Inicio, ruim.Vencimento = "2027-04", "2027-03"
	if _, err := svc.CriarSazonal(ctx, userA, ruim); !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("início depois do vencimento = %v, quer ErrCampoInvalido", err)
	}

	receita := novaCategoria(t, ctx, amb, "Salário", "income", nil)
	if _, err := svc.CriarSazonal(ctx, userA, entradaIPTU(receita)); err == nil {
		t.Fatal("aceitou categoria de receita")
	}

	criada, err := svc.CriarSazonal(ctx, userA, entradaIPTU(categoria))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	const userB = "22222222-2222-2222-2222-222222222222"
	listaB, _, err := svc.ListarSazonais(ctx, userB, app.Pagina{})
	if err != nil {
		t.Fatalf("listar B: %v", err)
	}
	if len(listaB) != 0 {
		t.Fatalf("B viu %d sazonais de A", len(listaB))
	}
	if _, err := svc.ObterSazonal(ctx, userB, criada.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B obteve sazonal de A: %v", err)
	}
}

// TestModelo503020 usa a renda do mês e o orçado por natureza.
func TestModelo503020(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := orcamentos(amb)
	conta := criarConta(t, ctx, amb, "Corrente")
	fixa := novaCategoria(t, ctx, amb, "Aluguel", "expense", nil)
	variavel := novaCategoria(t, ctx, amb, "Lazer", "expense", nil)
	salario := novaCategoria(t, ctx, amb, "Salário", "income", nil)
	const comp = "2027-03"

	lancar(t, ctx, amb, conta, &salario, "income", "posted", 100000, comp)
	// A natureza é da categoria: grava direto para diferenciar as duas.
	if _, err := amb.super.Exec(ctx,
		`update app.categories set nature = 'fixed' where id = $1`, fixa); err != nil {
		t.Fatalf("nature fixa: %v", err)
	}
	if err := svc.Gravar(ctx, userA, comp, fixa, 30000, false); err != nil {
		t.Fatalf("gravar fixa: %v", err)
	}
	if err := svc.Gravar(ctx, userA, comp, variavel, 20000, false); err != nil {
		t.Fatalf("gravar variável: %v", err)
	}

	m, err := svc.Modelo503020(ctx, userA, comp)
	if err != nil {
		t.Fatalf("modelo: %v", err)
	}
	if m.Renda != 100000 || m.Necessidades != 50000 || m.Desejos != 30000 || m.Guardar != 20000 {
		t.Fatalf("modelo = %+v, quer 100000/50000/30000/20000", m)
	}
	if m.OrcadoFixo != 30000 || m.OrcadoVariavel != 20000 {
		t.Fatalf("orçado por natureza = %d/%d, quer 30000/20000", m.OrcadoFixo, m.OrcadoVariavel)
	}
}
