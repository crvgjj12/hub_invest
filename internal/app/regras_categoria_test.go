package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

const userBRegras = "22222222-2222-2222-2222-222222222222"

func (a *ambiente) regras() *app.RegrasCategoriaService {
	return app.NovoRegrasCategoriaService(a.app)
}

func uuidDe(t *testing.T, s string) uuid.UUID {
	t.Helper()
	u, err := uuid.Parse(s)
	if err != nil {
		t.Fatalf("uuid %q: %v", s, err)
	}
	return u
}

func uuidPtrDe(t *testing.T, s string) *uuid.UUID {
	u := uuidDe(t, s)
	return &u
}

func TestRegrasCategoria(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.regras()
	cat := criarCategoria(t, ctx, amb, "Padaria")

	t.Run("criar lista editar apagar", func(t *testing.T) {
		r, err := svc.Criar(ctx, userA, app.RegraEntrada{Padrao: "  PADARIA  ", CategoriaID: uuidDe(t, cat)})
		if err != nil {
			t.Fatalf("criar: %v", err)
		}
		if r.Padrao != "padaria" {
			t.Fatalf("padrão = %q, quer normalizado", r.Padrao)
		}
		lista, err := svc.Listar(ctx, userA)
		if err != nil || len(lista) != 1 {
			t.Fatalf("lista = %v, err = %v; quer 1", lista, err)
		}
		novo := "pão de açúcar"
		editada, err := svc.Editar(ctx, userA, r.ID, app.RegraEdicao{Padrao: &novo})
		if err != nil || editada.Padrao != "pao de acucar" {
			t.Fatalf("editar = %+v, err = %v", editada, err)
		}
		if err := svc.Apagar(ctx, userA, r.ID); err != nil {
			t.Fatalf("apagar: %v", err)
		}
		if err := svc.Apagar(ctx, userA, r.ID); !errors.Is(err, app.ErrNaoEncontrado) {
			t.Fatalf("apagar de novo = %v, quer ErrNaoEncontrado", err)
		}
	})

	t.Run("padrão duplicado é 409", func(t *testing.T) {
		if _, err := svc.Criar(ctx, userA, app.RegraEntrada{Padrao: "mercado", CategoriaID: uuidDe(t, cat)}); err != nil {
			t.Fatalf("primeira: %v", err)
		}
		if _, err := svc.Criar(ctx, userA, app.RegraEntrada{Padrao: "MERCADO", CategoriaID: uuidDe(t, cat)}); !errors.Is(err, app.ErrConflito) {
			t.Fatalf("duplicada = %v, quer ErrConflito", err)
		}
	})

	t.Run("padrão curto é 400", func(t *testing.T) {
		if _, err := svc.Criar(ctx, userA, app.RegraEntrada{Padrao: "ab", CategoriaID: uuidDe(t, cat)}); !errors.Is(err, app.ErrCampoInvalido) {
			t.Fatalf("curto = %v, quer ErrCampoInvalido", err)
		}
	})

	t.Run("categoria de outro usuário é 404", func(t *testing.T) {
		alheia := criarCategoriaPara(t, ctx, amb, userBRegras, "Alheia")
		if _, err := svc.Criar(ctx, userA, app.RegraEntrada{Padrao: "alheia", CategoriaID: uuidDe(t, alheia)}); !errors.Is(err, app.ErrNaoEncontrado) {
			t.Fatalf("alheia = %v, quer ErrNaoEncontrado", err)
		}
	})

	t.Run("categoria apagada é 404", func(t *testing.T) {
		morta := criarCategoria(t, ctx, amb, "Morta")
		if err := amb.categorias().ExcluirCategoria(ctx, userA, uuidDe(t, morta)); err != nil {
			t.Fatalf("apagar categoria: %v", err)
		}
		if _, err := svc.Criar(ctx, userA, app.RegraEntrada{Padrao: "morta", CategoriaID: uuidDe(t, morta)}); !errors.Is(err, app.ErrNaoEncontrado) {
			t.Fatalf("categoria apagada = %v, quer ErrNaoEncontrado", err)
		}
	})
}

func TestRegrasAplicacaoNaCriacao(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.regras()
	txSvc := amb.transacoes()

	padaria := criarCategoria(t, ctx, amb, "Padaria")
	outra := criarCategoria(t, ctx, amb, "Outra")
	conta := criarConta(t, ctx, amb, "Corrente")

	if _, err := svc.Criar(ctx, userA, app.RegraEntrada{Padrao: "padaria", CategoriaID: uuidDe(t, padaria)}); err != nil {
		t.Fatalf("regra: %v", err)
	}

	base := app.TransacaoEntrada{
		Tipo: "expense", Valor: 2500, Data: "2027-03-05",
		Descricao: strPtr("PADARIA SÃO JOÃO"), ContaID: uuidPtrDe(t, conta),
	}
	criada, err := txSvc.CriarTransacao(ctx, userA, base)
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if criada.CategoriaID == nil || *criada.CategoriaID != uuidDe(t, padaria) {
		t.Fatalf("categoria = %v, quer a regra da padaria", criada.CategoriaID)
	}

	// Categoria explícita nunca é trocada pela regra.
	explicita := base
	explicita.CategoriaID = uuidPtrDe(t, outra)
	criada2, err := txSvc.CriarTransacao(ctx, userA, explicita)
	if err != nil {
		t.Fatalf("criar explícita: %v", err)
	}
	if *criada2.CategoriaID != uuidDe(t, outra) {
		t.Fatalf("categoria explícita virou %v", criada2.CategoriaID)
	}

	// Regra com categoria apagada é ignorada (R3).
	morta := criarCategoria(t, ctx, amb, "Morta")
	if _, err := svc.Criar(ctx, userA, app.RegraEntrada{Padrao: "farmácia", CategoriaID: uuidDe(t, morta)}); err != nil {
		t.Fatalf("regra morta: %v", err)
	}
	if err := amb.categorias().ExcluirCategoria(ctx, userA, uuidDe(t, morta)); err != nil {
		t.Fatalf("apagar categoria: %v", err)
	}
	farmacia := base
	farmacia.Descricao = strPtr("FARMÁCIA CENTRAL")
	criada3, err := txSvc.CriarTransacao(ctx, userA, farmacia)
	if err != nil {
		t.Fatalf("criar farmácia: %v", err)
	}
	if criada3.CategoriaID != nil {
		t.Fatalf("regra de categoria apagada categorizou: %v", criada3.CategoriaID)
	}

	// Usuário B não usa a regra de A.
	catB := criarCategoriaPara(t, ctx, amb, userBRegras, "Do B")
	if _, err := svc.Criar(ctx, userBRegras, app.RegraEntrada{Padrao: "padaria", CategoriaID: uuidDe(t, catB)}); err != nil {
		t.Fatalf("regra de B: %v", err)
	}
	contaB := criarContaPara(t, ctx, amb, userBRegras, "Da B")
	semRegraB := base
	semRegraB.ContaID = uuidPtrDe(t, contaB)
	semRegraB.Descricao = strPtr("PADARIA SÃO JOÃO")
	criadaB, err := txSvc.CriarTransacao(ctx, userBRegras, semRegraB)
	if err != nil {
		t.Fatalf("criar B: %v", err)
	}
	if criadaB.CategoriaID == nil || *criadaB.CategoriaID != uuidDe(t, catB) {
		t.Fatalf("B deveria usar a própria regra, veio %v", criadaB.CategoriaID)
	}
}

func TestRegrasCorrecoesESugestoes(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.regras()
	txSvc := amb.transacoes()
	conta := criarConta(t, ctx, amb, "Corrente")
	catA := criarCategoria(t, ctx, amb, "A")
	catB := criarCategoria(t, ctx, amb, "B")

	tx, err := txSvc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 3000, Data: "2027-03-05",
		Descricao: strPtr("MERCADO CENTRAL"), ContaID: uuidPtrDe(t, conta),
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	trocar := func(cat string) {
		if _, err := txSvc.EditarTransacao(ctx, userA, tx.ID, app.TransacaoEdicao{
			CategoriaID: uuidPtrDe(t, cat),
		}); err != nil {
			t.Fatalf("editar para %s: %v", cat, err)
		}
	}
	// Duas idas e voltas deixam 3 correções para B.
	trocar(catB)
	trocar(catA)
	trocar(catB)
	trocar(catA)
	trocar(catB)

	sug, err := svc.Sugestoes(ctx, userA)
	if err != nil {
		t.Fatalf("sugestões: %v", err)
	}
	if len(sug) != 1 || sug[0].Padrao != "mercado central" ||
		sug[0].CategoriaID != uuidDe(t, catB) || sug[0].Correcoes != 3 {
		t.Fatalf("sugestões = %+v, quer mercado central/B/3", sug)
	}

	if err := svc.Dispensar(ctx, userA, "MERCADO CENTRAL", uuidDe(t, catB)); err != nil {
		t.Fatalf("dispensar: %v", err)
	}
	sug, err = svc.Sugestoes(ctx, userA)
	if err != nil || len(sug) != 0 {
		t.Fatalf("depois de dispensar = %v, err = %v; quer vazio", sug, err)
	}
}

func TestDuplicadas(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	txSvc := amb.transacoes()
	svc := amb.regras()
	conta := criarConta(t, ctx, amb, "Corrente")
	outra := criarConta(t, ctx, amb, "Outra")

	criar := func(valor int64, data, desc, contaID string) {
		if _, err := txSvc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
			Tipo: "expense", Valor: valor, Data: data,
			Descricao: strPtr(desc), ContaID: uuidPtrDe(t, contaID),
		}); err != nil {
			t.Fatalf("criar %q: %v", desc, err)
		}
	}
	criar(1500, "2027-03-05", "Padaria São João", conta)

	cand := app.CandidatoDuplicado{
		Tipo: "expense", Valor: 1500, Data: "2027-03-06",
		Descricao: "PADARIA SAO JOAO LTDA", ContaID: uuidPtrDe(t, conta),
	}
	achadas, err := svc.VerificarDuplicadas(ctx, userA, cand)
	if err != nil {
		t.Fatalf("verificar: %v", err)
	}
	if len(achadas) != 1 {
		t.Fatalf("candidatas = %d, quer 1", len(achadas))
	}

	// Valor diferente, 2 dias de distância, outra conta ou descrição distinta
	// não são duplicata.
	casos := []app.CandidatoDuplicado{
		{Tipo: "expense", Valor: 1600, Data: "2027-03-05", Descricao: "Padaria São João", ContaID: uuidPtrDe(t, conta)},
		{Tipo: "expense", Valor: 1500, Data: "2027-03-07", Descricao: "Padaria São João", ContaID: uuidPtrDe(t, conta)},
		{Tipo: "expense", Valor: 1500, Data: "2027-03-05", Descricao: "Padaria São João", ContaID: uuidPtrDe(t, outra)},
		{Tipo: "expense", Valor: 1500, Data: "2027-03-05", Descricao: "Posto Shell", ContaID: uuidPtrDe(t, conta)},
	}
	for i, c := range casos {
		got, err := svc.VerificarDuplicadas(ctx, userA, c)
		if err != nil {
			t.Fatalf("caso %d: %v", i, err)
		}
		if len(got) != 0 {
			t.Fatalf("caso %d achou %d, quer 0", i, len(got))
		}
	}

	// Nunca bloqueia: gravar a duplicata continua permitido.
	if _, err := txSvc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 1500, Data: "2027-03-06",
		Descricao: strPtr("Padaria São João"), ContaID: uuidPtrDe(t, conta),
	}); err != nil {
		t.Fatalf("gravar duplicata foi bloqueado: %v", err)
	}

	// No máximo 5 candidatas.
	for i := 0; i < 6; i++ {
		criar(900, "2027-04-10", "Café do Ponto", conta)
	}
	moeda := app.CandidatoDuplicado{
		Tipo: "expense", Valor: 900, Data: "2027-04-10",
		Descricao: "Café do Ponto", ContaID: uuidPtrDe(t, conta),
	}
	got, err := svc.VerificarDuplicadas(ctx, userA, moeda)
	if err != nil {
		t.Fatalf("verificar limite: %v", err)
	}
	if len(got) != 5 {
		t.Fatalf("candidatas = %d, quer 5 no máximo", len(got))
	}

	// RLS: B não vê a conta nem a transação de A.
	gotB, err := svc.VerificarDuplicadas(ctx, userBRegras, cand)
	if err != nil {
		t.Fatalf("verificar B: %v", err)
	}
	if len(gotB) != 0 {
		t.Fatalf("B viu %d candidatas de A", len(gotB))
	}
}
