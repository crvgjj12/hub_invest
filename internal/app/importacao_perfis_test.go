package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/app"
)

func (a *ambiente) importacao() *app.ImportacaoService {
	return app.NovoImportacaoService(a.app)
}

func texto(s string) *string { return &s }

func TestPerfisImportacao(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.importacao()

	entrada := app.PerfilEntrada{
		Nome:        "Banco BR",
		Delimitador: ";",
		Codificacao: "utf-8",
		DecimalSep:  ",",
		DataNome:    texto("Data"),
		DescNome:    texto("Historico"),
		AmountNome:  texto("Valor"),
		KindNome:    texto("Tipo"),
		SkipRows:    1,
	}
	criado, err := svc.Criar(ctx, userA, entrada)
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	lista, err := svc.Listar(ctx, userA)
	if err != nil || len(lista) != 1 || lista[0].Nome != "Banco BR" {
		t.Fatalf("lista = %+v, err = %v", lista, err)
	}
	if lista[0].KindNome == nil || *lista[0].KindNome != "Tipo" {
		t.Fatalf("kindNome = %v", lista[0].KindNome)
	}

	novoNome := "Banco BR 2"
	editado, err := svc.Editar(ctx, userA, criado.ID, app.PerfilEdicao{Nome: &novoNome})
	if err != nil || editado.Nome != "Banco BR 2" {
		t.Fatalf("editar = %+v, err = %v", editado, err)
	}

	// Outro usuario nao ve nem edita: mesmo id responde ErrNaoEncontrado.
	if listaB, err := svc.Listar(ctx, userBRegras); err != nil || len(listaB) != 0 {
		t.Fatalf("lista do B = %+v, err = %v; quer vazia", listaB, err)
	}
	if _, err := svc.Editar(ctx, userBRegras, criado.ID, app.PerfilEdicao{Nome: &novoNome}); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("editar como B = %v, quer ErrNaoEncontrado", err)
	}
	if err := svc.Apagar(ctx, userBRegras, criado.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("apagar como B = %v, quer ErrNaoEncontrado", err)
	}

	if err := svc.Apagar(ctx, userA, criado.ID); err != nil {
		t.Fatalf("apagar: %v", err)
	}
	if lista, err := svc.Listar(ctx, userA); err != nil || len(lista) != 0 {
		t.Fatalf("lista depois do delete = %+v, err = %v", lista, err)
	}
}

// Coluna de valor e par debito/credito juntos sao 400 antes do banco.
func TestPerfilImportacaoMisturaColunasDa400(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.importacao()

	_, err := svc.Criar(ctx, userA, app.PerfilEntrada{
		Nome: "Misto", Delimitador: ";", Codificacao: "utf-8", DecimalSep: ",",
		AmountNome: texto("Valor"), DebitNome: texto("Debito"), CreditNome: texto("Credito"),
		SkipRows: 1,
	})
	if !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("err = %v, quer ErrCampoInvalido", err)
	}
}
