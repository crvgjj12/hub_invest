package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// TestFiltroDeArquivadas é o aceite do ADR B05-filtro-arquivadas, no nível de
// serviço: ativa, arquivada e excluída convivem, e cada combinação de filtro
// devolve o esperado.
func TestFiltroDeArquivadas(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.servico()

	ativa, err := svc.CriarConta(ctx, userA, app.ContaEntrada{Nome: "Ativa", Tipo: "checking"})
	if err != nil {
		t.Fatalf("criar ativa: %v", err)
	}
	arquivada, err := svc.CriarConta(ctx, userA, app.ContaEntrada{Nome: "Arquivada", Tipo: "savings"})
	if err != nil {
		t.Fatalf("criar arquivada: %v", err)
	}
	excluida, err := svc.CriarConta(ctx, userA, app.ContaEntrada{Nome: "Excluída", Tipo: "cash"})
	if err != nil {
		t.Fatalf("criar excluída: %v", err)
	}

	// Arquivar uma e excluir outra.
	arquivar := true
	if _, err := svc.EditarConta(ctx, userA, arquivada.ID, app.ContaEdicao{Arquivada: &arquivar}); err != nil {
		t.Fatalf("arquivar: %v", err)
	}
	if err := svc.ExcluirConta(ctx, userA, excluida.ID); err != nil {
		t.Fatalf("excluir: %v", err)
	}

	nomes := func(lista []app.Conta) map[string]bool {
		m := map[string]bool{}
		for _, c := range lista {
			m[c.Nome] = true
		}
		return m
	}

	// Omitido (Arquivada = &false): só a ativa.
	falso := false
	semArquivadas, _, err := svc.ListarContas(ctx, userA,
		app.Pagina{}, app.FiltrosConta{Arquivada: &falso})
	if err != nil {
		t.Fatalf("listar sem arquivadas: %v", err)
	}
	got := nomes(semArquivadas)
	if len(got) != 1 || !got["Ativa"] {
		t.Fatalf("sem arquivadas = %v, quer só Ativa", got)
	}

	// `true` (Arquivada = nil): ativa e arquivada, nunca a excluída.
	todas, _, err := svc.ListarContas(ctx, userA, app.Pagina{}, app.FiltrosConta{})
	if err != nil {
		t.Fatalf("listar todas: %v", err)
	}
	got = nomes(todas)
	if len(got) != 2 || !got["Ativa"] || !got["Arquivada"] {
		t.Fatalf("com arquivadas = %v, quer Ativa e Arquivada", got)
	}
	if got["Excluída"] {
		t.Fatal("conta excluída voltou na listagem")
	}

	// A excluída continua fora mesmo filtrando por arquivada.
	verdadeiro := true
	soArquivadas, _, err := svc.ListarContas(ctx, userA,
		app.Pagina{}, app.FiltrosConta{Arquivada: &verdadeiro})
	if err != nil {
		t.Fatalf("listar só arquivadas: %v", err)
	}
	got = nomes(soArquivadas)
	if len(got) != 1 || !got["Arquivada"] {
		t.Fatalf("só arquivadas = %v, quer só Arquivada", got)
	}

	// GET por id: arquivada devolve, excluída não.
	obtida, err := svc.ObterConta(ctx, userA, arquivada.ID)
	if err != nil {
		t.Fatalf("GET da arquivada: %v", err)
	}
	if !obtida.Arquivada {
		t.Error("conta deveria vir arquivada")
	}
	if _, err := svc.ObterConta(ctx, userA, excluida.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("GET da excluída = %v, quer ErrNaoEncontrado", err)
	}

	// A conta ativa nunca sumiu.
	if _, err := svc.ObterConta(ctx, userA, ativa.ID); err != nil {
		t.Fatalf("GET da ativa: %v", err)
	}
}

// TestArquivarEDesarquivar prova que a conta volta ao filtro padrão ao
// desarquivar.
func TestArquivarEDesarquivar(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.servico()

	c, err := svc.CriarConta(ctx, userA, app.ContaEntrada{Nome: "Vai e volta", Tipo: "checking"})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	arquivar := true
	if _, err := svc.EditarConta(ctx, userA, c.ID, app.ContaEdicao{Arquivada: &arquivar}); err != nil {
		t.Fatalf("arquivar: %v", err)
	}
	falso := false
	sem, _, err := svc.ListarContas(ctx, userA, app.Pagina{}, app.FiltrosConta{Arquivada: &falso})
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(sem) != 0 {
		t.Fatalf("arquivada apareceu no filtro padrão: %d", len(sem))
	}

	desarquivar := false
	if _, err := svc.EditarConta(ctx, userA, c.ID, app.ContaEdicao{Arquivada: &desarquivar}); err != nil {
		t.Fatalf("desarquivar: %v", err)
	}
	com, _, err := svc.ListarContas(ctx, userA, app.Pagina{}, app.FiltrosConta{Arquivada: &falso})
	if err != nil {
		t.Fatalf("listar após desarquivar: %v", err)
	}
	if len(com) != 1 {
		t.Fatalf("desarquivada não voltou: %d", len(com))
	}
}
