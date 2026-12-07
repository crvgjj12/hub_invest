package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Regressão da B07 (#734): categoria de outro usuário, transfer recusado e
// horizonte de geração. Postgres real, RLS ligado, como os testes de recorrências.

// estadoDaRecorrencia lê do banco (como superusuário) a regra e as ocorrências
// vivas. Serve para provar que nada mudou depois de uma operação recusada.
func estadoDaRecorrencia(t *testing.T, ctx context.Context, amb *ambiente, recID string) string {
	t.Helper()
	var regra string
	err := amb.super.QueryRow(ctx, `
		select amount::text || '|' || coalesce(description,'') || '|' || coalesce(category_id::text,'-')
		  from app.recurrences where id = $1`, recID).Scan(&regra)
	if err != nil {
		t.Fatalf("ler regra: %v", err)
	}
	var ocorrencias string
	err = amb.super.QueryRow(ctx, `
		select coalesce(string_agg(competencia || ':' || amount::text || ':' || status || ':' || coalesce(category_id::text,'-'), ',' order by competencia), '')
		  from app.transactions where recurrence_id = $1 and deleted_at is null`, recID).Scan(&ocorrencias)
	if err != nil {
		t.Fatalf("ler ocorrências: %v", err)
	}
	return regra + "#" + ocorrencias
}

// 1 (#734): A edita a recorrência passando categoryId da categoria de B. Erro de
// referência, e a regra e as ocorrências de A ficam exatamente como estavam.
func TestEditarRecorrenciaComCategoriaDeOutroUsuario(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	fim := "2026-06"
	rec, err := svc.CriarRecorrencia(ctx, userA, entradaRec(conta, "2026-03", &fim, 5))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	catB, err := amb.categorias().CriarCategoria(ctx, usuarioBRec, app.CategoriaEntrada{Nome: "Cat B", Tipo: "expense", Natureza: "variable"})
	if err != nil {
		t.Fatalf("categoria de B: %v", err)
	}

	antes := estadoDaRecorrencia(t, ctx, amb, rec.ID.String())
	catOutro := catB.ID
	_, err = svc.EditarRecorrencia(ctx, userA, rec.ID, app.RecorrenciaEdicao{CategoriaID: &catOutro})
	if !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("editar com categoria de B: erro = %v, quer campo_invalido", err)
	}
	if !strings.Contains(err.Error(), "categoryId não corresponde a um registro válido") {
		t.Fatalf("mensagem = %q, quer a de referência inválida", err.Error())
	}
	if depois := estadoDaRecorrencia(t, ctx, amb, rec.ID.String()); depois != antes {
		t.Fatalf("recorrência de A mudou após edição recusada:\nantes:  %s\ndepois: %s", antes, depois)
	}
}

// 1 (#734), criação: A cria recorrência com categoryId de B. Recusada e nada gravado.
func TestCriarRecorrenciaComCategoriaDeOutroUsuarioNaoGrava(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))
	catB, err := amb.categorias().CriarCategoria(ctx, usuarioBRec, app.CategoriaEntrada{Nome: "Cat B", Tipo: "expense", Natureza: "variable"})
	if err != nil {
		t.Fatalf("categoria de B: %v", err)
	}

	fim := "2026-06"
	e := entradaRec(conta, "2026-03", &fim, 5)
	catOutro := catB.ID
	e.CategoriaID = &catOutro
	if _, err := svc.CriarRecorrencia(ctx, userA, e); !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("criar com categoria de B: erro = %v, quer campo_invalido", err)
	}
	lista, _, err := svc.ListarRecorrencias(ctx, userA, app.Pagina{})
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(lista) != 0 {
		t.Fatalf("A tem %d recorrências após criação recusada, quer 0", len(lista))
	}
	var n int
	if err := amb.super.QueryRow(ctx, `select count(*) from app.transactions where recurrence_id is not null`).Scan(&n); err != nil {
		t.Fatalf("contar ocorrências: %v", err)
	}
	if n != 0 {
		t.Fatalf("ocorrências gravadas após criação recusada: %d", n)
	}
}

// 2 (#734): transfer não é recorrência. Recusado como regra violada e 0 linhas.
func TestCriarRecorrenciaTransferRecusadaSemGravar(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	fim := "2026-06"
	e := entradaRec(conta, "2026-03", &fim, 5)
	e.Kind = "transfer"
	if _, err := svc.CriarRecorrencia(ctx, userA, e); !errors.Is(err, app.ErrRegraDeNegocio) {
		t.Fatalf("transfer: erro = %v, quer regra_violada", err)
	}
	var linhas, ocorrencias int
	if err := amb.super.QueryRow(ctx, `select count(*) from app.recurrences`).Scan(&linhas); err != nil {
		t.Fatalf("contar recorrências: %v", err)
	}
	if err := amb.super.QueryRow(ctx, `select count(*) from app.transactions where recurrence_id is not null`).Scan(&ocorrencias); err != nil {
		t.Fatalf("contar ocorrências: %v", err)
	}
	if linhas != 0 || ocorrencias != 0 {
		t.Fatalf("transfer recusada gravou %d recorrência(s) e %d ocorrência(s); quer 0 e 0", linhas, ocorrencias)
	}
}

// 3 (#734): relógio fixo em 2026-03-15, horizonte de 12 meses. Mensal sem fim
// gera exatamente 03/2026 a 03/2027 (13), sem nenhuma a mais, e gerar de novo
// não duplica.
func TestGeracaoMensalExatoAteOHorizonte(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	rec, err := svc.CriarRecorrencia(ctx, userA, entradaRec(conta, "2026-03", nil, 5))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	var n int
	var primeira, ultima string
	err = amb.super.QueryRow(ctx, `
		select count(*), min(competencia), max(competencia)
		  from app.transactions where recurrence_id = $1 and deleted_at is null`, rec.ID).Scan(&n, &primeira, &ultima)
	if err != nil {
		t.Fatalf("ler horizonte: %v", err)
	}
	if n != 13 || primeira != "2026-03" || ultima != "2027-03" {
		t.Fatalf("horizonte: %d ocorrências de %s a %s; quer 13 de 2026-03 a 2027-03", n, primeira, ultima)
	}

	for i := 1; i <= 2; i++ {
		criadas, err := svc.GerarOcorrencias(ctx, userA, rec.ID)
		if err != nil {
			t.Fatalf("gerar %dª vez: %v", i, err)
		}
		if criadas != 0 {
			t.Fatalf("gerar %dª vez criou %d ocorrências; quer 0", i, criadas)
		}
	}
	if total := contarOcorrencias(t, ctx, amb, rec.ID, ""); total != 13 {
		t.Fatalf("após gerar 2x: %d ocorrências, quer 13", total)
	}
}
