package app_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

func criarCentroPara(t *testing.T, ctx context.Context, amb *ambiente, userID, nome string) uuid.UUID {
	t.Helper()
	uid := parseUUID(t, userID)
	var id uuid.UUID
	if err := store.WithUser(ctx, amb.app, userID, func(tx pgx.Tx) error {
		row, err := sqldb.New(tx).CreateCostCenter(ctx, sqldb.CreateCostCenterParams{
			UserID: uid,
			Name:   nome,
		})
		if err != nil {
			return err
		}
		id = row.ID
		return nil
	}); err != nil {
		t.Fatalf("criar centro %q: %v", nome, err)
	}
	return id
}

func exigirErroValidacao(t *testing.T, err error, codigo string) {
	t.Helper()
	var ev *app.ErroDeValidacao
	if !errors.As(err, &ev) {
		t.Fatalf("err = %v; esperado *app.ErroDeValidacao (%s)", err, codigo)
	}
	if ev.Codigo != codigo {
		t.Fatalf("codigo = %q; esperado %q", ev.Codigo, codigo)
	}
}

func TestLancamentosMaisCriarObterListar(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()

	contaID := parseUUID(t, criarConta(t, ctx, amb, "Conta"))
	cat1 := parseUUID(t, criarCategoria(t, ctx, amb, "Moradia"))
	cat2 := parseUUID(t, criarCategoria(t, ctx, amb, "Luz"))
	centroID := criarCentroPara(t, ctx, amb, userA, "Casa")

	obs := "Pagamento mensal"
	nec := "essencial"
	criada, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo:        "expense",
		Valor:       10000,
		Data:        "2026-03-15",
		ContaID:     &contaID,
		Observacao:  &obs,
		Necessidade: &nec,
		CentroID:    &centroID,
		Tags:        []string{" Casa ", "casa", "Fixo"},
		Divisao: []app.ParteDivisao{
			{CategoriaID: cat1, Valor: 7000},
			{CategoriaID: cat2, Valor: 3000},
		},
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if criada.CategoriaID != nil {
		t.Fatalf("CategoriaID = %v; esperado nil com divisao", criada.CategoriaID)
	}
	if criada.Observacao == nil || *criada.Observacao != obs {
		t.Fatalf("Observacao = %v; esperado %q", criada.Observacao, obs)
	}
	if criada.Necessidade == nil || *criada.Necessidade != nec {
		t.Fatalf("Necessidade = %v; esperado %q", criada.Necessidade, nec)
	}
	if criada.CentroID == nil || *criada.CentroID != centroID {
		t.Fatalf("CentroID = %v; esperado %v", criada.CentroID, centroID)
	}
	if len(criada.Tags) != 2 || criada.Tags[0] != "casa" || criada.Tags[1] != "fixo" {
		t.Fatalf("Tags = %v; esperado [casa fixo]", criada.Tags)
	}
	if len(criada.Divisao) != 2 || criada.Divisao[0].Valor != 7000 || criada.Divisao[1].Valor != 3000 {
		t.Fatalf("Divisao = %+v", criada.Divisao)
	}

	obtida, err := svc.ObterTransacao(ctx, userA, criada.ID)
	if err != nil {
		t.Fatalf("obter: %v", err)
	}
	if len(obtida.Tags) != 2 || len(obtida.Divisao) != 2 || obtida.CentroID == nil || *obtida.CentroID != centroID {
		t.Fatalf("obtida divergiu: %+v", obtida)
	}

	lista, _, err := svc.ListarTransacoes(ctx, userA, app.Pagina{Limite: 10}, app.FiltrosTransacao{})
	if err != nil || len(lista) != 1 {
		t.Fatalf("listar: len=%d err=%v", len(lista), err)
	}
	if len(lista[0].Tags) != 2 || len(lista[0].Divisao) != 2 || lista[0].Observacao == nil || *lista[0].Observacao != obs {
		t.Fatalf("listada divergiu: %+v", lista[0])
	}
}

func TestLancamentosMaisSomaErradaNaoGravaNada(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()

	contaID := parseUUID(t, criarConta(t, ctx, amb, "Conta"))
	cat1 := parseUUID(t, criarCategoria(t, ctx, amb, "Cat1"))
	cat2 := parseUUID(t, criarCategoria(t, ctx, amb, "Cat2"))

	_, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo:    "expense",
		Valor:   10000,
		Data:    "2026-03-15",
		ContaID: &contaID,
		Divisao: []app.ParteDivisao{
			{CategoriaID: cat1, Valor: 6000},
			{CategoriaID: cat2, Valor: 3000},
		},
	})
	exigirErroValidacao(t, err, "divisao_soma_diferente")

	lista, _, err := svc.ListarTransacoes(ctx, userA, app.Pagina{Limite: 10}, app.FiltrosTransacao{})
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(lista) != 0 {
		t.Fatalf("esperado 0 transacoes gravadas, achou %d", len(lista))
	}
}

func TestLancamentosMaisValidacoesTagsNecessidadeObs(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	contaID := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	var onze []string
	for i := 0; i < 11; i++ {
		onze = append(onze, fmt.Sprintf("tag%d", i))
	}
	_, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 1000, Data: "2026-03-15", ContaID: &contaID, Tags: onze,
	})
	exigirErroValidacao(t, err, "tag_invalida")

	invalida := "luxo"
	_, err = svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 1000, Data: "2026-03-15", ContaID: &contaID, Necessidade: &invalida,
	})
	exigirErroValidacao(t, err, "necessidade_invalida")

	longa := strings.Repeat("a", 2001)
	_, err = svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 1000, Data: "2026-03-15", ContaID: &contaID, Observacao: &longa,
	})
	exigirErroValidacao(t, err, "observacao_longa")
}

func TestLancamentosMaisEditarValorDivididoECamposOpcionais(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()

	contaID := parseUUID(t, criarConta(t, ctx, amb, "Conta"))
	cat1 := parseUUID(t, criarCategoria(t, ctx, amb, "Cat1"))
	cat2 := parseUUID(t, criarCategoria(t, ctx, amb, "Cat2"))
	centroID := criarCentroPara(t, ctx, amb, userA, "Trabalho")
	nec := "superfluo"

	criada, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo:        "expense",
		Valor:       1000,
		Data:        "2026-03-15",
		ContaID:     &contaID,
		Necessidade: &nec,
		CentroID:    &centroID,
		Divisao: []app.ParteDivisao{
			{CategoriaID: cat1, Valor: 600},
			{CategoriaID: cat2, Valor: 400},
		},
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	novoValor := int64(2000)
	_, err = svc.EditarTransacao(ctx, userA, criada.ID, app.TransacaoEdicao{
		Valor: &novoValor,
	})
	exigirErroValidacao(t, err, "divisao_soma_diferente")

	novasPartes := []app.ParteDivisao{
		{CategoriaID: cat1, Valor: 1500},
		{CategoriaID: cat2, Valor: 500},
	}
	editada, err := svc.EditarTransacao(ctx, userA, criada.ID, app.TransacaoEdicao{
		Valor:   &novoValor,
		Divisao: &novasPartes,
	})
	if err != nil {
		t.Fatalf("editar valor+partes: %v", err)
	}
	if editada.Necessidade == nil || *editada.Necessidade != nec || editada.CentroID == nil || *editada.CentroID != centroID {
		t.Fatalf("ausente deveria manter necessidade e centro: %+v", editada)
	}

	limpa, err := svc.EditarTransacao(ctx, userA, criada.ID, app.TransacaoEdicao{
		Necessidade: app.Opcional[string]{Presente: true, Valor: nil},
		CentroID:    app.Opcional[uuid.UUID]{Presente: true, Valor: nil},
	})
	if err != nil {
		t.Fatalf("limpar necessidade/centro: %v", err)
	}
	if limpa.Necessidade != nil || limpa.CentroID != nil {
		t.Fatalf("esperado necessidade e centro limpos: %+v", limpa)
	}
}

func TestLancamentosMaisRegraECrossTenant(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	regras := app.NovoRegrasCategoriaService(amb.app)

	contaA := parseUUID(t, criarConta(t, ctx, amb, "ContaA"))
	catA1 := parseUUID(t, criarCategoria(t, ctx, amb, "CatA1"))
	catA2 := parseUUID(t, criarCategoria(t, ctx, amb, "CatA2"))
	catRegra := parseUUID(t, criarCategoria(t, ctx, amb, "RegraCat"))

	if _, err := regras.Criar(ctx, userA, app.RegraEntrada{
		Padrao: "padaria", CategoriaID: catRegra,
	}); err != nil {
		t.Fatalf("criar regra: %v", err)
	}

	desc := "Padaria central"
	comDivisao, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 1000, Data: "2026-03-15", ContaID: &contaA, Descricao: &desc,
		Divisao: []app.ParteDivisao{
			{CategoriaID: catA1, Valor: 600},
			{CategoriaID: catA2, Valor: 400},
		},
	})
	if err != nil {
		t.Fatalf("criar com divisao e regra: %v", err)
	}
	if comDivisao.CategoriaID != nil {
		t.Fatalf("regra nao deveria preencher categoria quando ha divisao: %v", comDivisao.CategoriaID)
	}

	const userB = "22222222-2222-2222-2222-222222222222"
	centroB := criarCentroPara(t, ctx, amb, userB, "CentroB")
	catB := parseUUID(t, criarCategoriaPara(t, ctx, amb, userB, "CatB"))

	_, err = svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 1000, Data: "2026-03-15", ContaID: &contaA, CentroID: &centroB,
	})
	if !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("centro de B para A: err = %v, esperado ErrNaoEncontrado", err)
	}

	_, err = svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 1000, Data: "2026-03-15", ContaID: &contaA,
		Divisao: []app.ParteDivisao{
			{CategoriaID: catA1, Valor: 500},
			{CategoriaID: catB, Valor: 500},
		},
	})
	if !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("categoria de B para A: err = %v, esperado ErrNaoEncontrado", err)
	}
}
