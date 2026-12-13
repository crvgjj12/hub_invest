package app_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/importacao/legado"
	"github.com/crvgjj12/hub_invest/internal/store"
)

// H33: a prévia da planilha antiga não grava nada e reconhece o que já entrou.

func mapaLegado() map[string]interface{} {
	return map[string]interface{}{
		"mySalary": 8000.00,
		"myFixos": []interface{}{
			map[string]interface{}{"id": "fixo-1", "name": "Aluguel", "value": 1500.00},
		},
		"myInter": []interface{}{
			map[string]interface{}{"id": "inter-1", "name": "Spotify", "value": 21.90},
		},
	}
}

// cartoesDoMapa devolve a config mínima: Inter novo (seria criado na gravação).
func cartoesDoMapa() []app.CartaoLegado {
	limite := domain.Cents(100000)
	fechamento, vencimento := 5, 15
	return []app.CartaoLegado{{
		Fonte: "inter", Limite: &limite, Fechamento: &fechamento, Vencimento: &vencimento,
	}}
}

func contagens(t *testing.T, ctx context.Context, pool *pgxpool.Pool) map[string]int {
	t.Helper()
	m := map[string]int{}
	for _, tabela := range []string{"transactions", "categories", "cards", "import_batches", "imported_items"} {
		var n int
		if err := pool.QueryRow(ctx, "select count(*) from app."+tabela).Scan(&n); err != nil {
			t.Fatalf("contar %s: %v", tabela, err)
		}
		m[tabela] = n
	}
	return m
}

// TestPreviaLegadoNaoGravaNada prova a promessa central: prévia é leitura.
func TestPreviaLegadoNaoGravaNada(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	conta := contaDaA(t, ctx, amb)
	svc := app.NovoImportacaoLegadoService(amb.app)

	antes := contagens(t, ctx, amb.app)
	previa, err := svc.Previa(ctx, userA, app.EntradaPreviaLegado{
		Referencia: "2026-03",
		ContaID:    conta.ID,
		Legacy:     mapaLegado(),
		Cartoes:    cartoesDoMapa(),
	})
	if err != nil {
		t.Fatalf("previa: %v", err)
	}
	depois := contagens(t, ctx, amb.app)
	if !reflect.DeepEqual(antes, depois) {
		t.Fatalf("a prévia gravou: antes %v, depois %v", antes, depois)
	}

	if len(previa.Itens) != 3 {
		t.Fatalf("itens = %d, quer 3: %+v", len(previa.Itens), previa.Itens)
	}
	if previa.Itens[0].Origem != "salary" || previa.Itens[0].Tipo != "income" {
		t.Errorf("salário = %+v, quer income", previa.Itens[0])
	}
	if previa.Itens[2].Origem != "inter" || previa.Itens[2].Detalhe != "cartão Inter (criado na gravação)" {
		t.Errorf("inter = %+v", previa.Itens[2])
	}
	// Totais por origem: só o que será criado soma valor.
	if len(previa.Totais) != 3 {
		t.Fatalf("totais = %+v, quer 3 origens", previa.Totais)
	}
	for _, total := range previa.Totais {
		if total.Criar != 1 || total.Ignorar != 0 || total.Problema != 0 {
			t.Errorf("total %s = %+v, quer 1 criar", total.Origem, total)
		}
	}
}

// TestPreviaLegadoReconheceJaImportado: hash igual vira ignorar; hash diferente
// vira problema. A identidade é legacy_key, não o hash.
func TestPreviaLegadoReconheceJaImportado(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	conta := contaDaA(t, ctx, amb)
	svc := app.NovoImportacaoLegadoService(amb.app)

	itens, err := legado.Ler("2026-03", mapaLegado())
	if err != nil {
		t.Fatalf("ler: %v", err)
	}
	if len(itens) != 3 {
		t.Fatalf("itens do leitor = %d, quer 3", len(itens))
	}
	// fixo-1 já importado com o mesmo conteúdo; inter-1 importado com outro hash.
	gravarItem(t, ctx, amb, "fixos", itens[1].Chave, itens[1].Hash)
	gravarItem(t, ctx, amb, "inter", itens[2].Chave, "hash-de-outro-conteudo")

	previa, err := svc.Previa(ctx, userA, app.EntradaPreviaLegado{
		Referencia: "2026-03",
		ContaID:    conta.ID,
		Legacy:     mapaLegado(),
		Cartoes:    cartoesDoMapa(),
	})
	if err != nil {
		t.Fatalf("previa: %v", err)
	}
	if previa.Itens[0].Acao != "criar" {
		t.Errorf("salário = %+v, quer criar", previa.Itens[0])
	}
	if previa.Itens[1].Acao != "ignorar" || previa.Itens[1].Detalhe != "já importado" {
		t.Errorf("fixo = %+v, quer ignorar", previa.Itens[1])
	}
	if previa.Itens[2].Acao != "problema" || previa.Itens[2].Detalhe != "mudou na planilha depois de importado" {
		t.Errorf("inter = %+v, quer problema", previa.Itens[2])
	}
	// Só o criar soma valor no total.
	for _, total := range previa.Totais {
		switch total.Origem {
		case "salary":
			if total.Valor != 800000 {
				t.Errorf("total salário = %d, quer 800000", total.Valor)
			}
		case "fixos":
			if total.Ignorar != 1 || total.Valor != 0 {
				t.Errorf("total fixos = %+v", total)
			}
		case "inter":
			if total.Problema != 1 || total.Valor != 0 {
				t.Errorf("total inter = %+v", total)
			}
		}
	}
}

// TestPreviaLegadoIsolaUsuarios: o que A importou não aparece para B. B usa a
// própria conta, para a prévia chegar até a consulta de imported_items: quem
// filtra ali é só a RLS.
func TestPreviaLegadoIsolaUsuarios(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	conta := contaDaA(t, ctx, amb)
	svc := app.NovoImportacaoLegadoService(amb.app)

	itens, err := legado.Ler("2026-03", mapaLegado())
	if err != nil {
		t.Fatalf("ler: %v", err)
	}
	gravarItem(t, ctx, amb, "salary", itens[0].Chave, itens[0].Hash)

	contaB, err := app.NovoContasService(amb.app).CriarConta(ctx, userB, app.ContaEntrada{
		Nome: "Conta de B", Tipo: "checking",
	})
	if err != nil {
		t.Fatalf("conta de B: %v", err)
	}

	// A conta de A continua invisível para B.
	_, err = svc.Previa(ctx, userB, app.EntradaPreviaLegado{
		Referencia: "2026-03",
		ContaID:    conta.ID,
		Legacy:     mapaLegado(),
		Cartoes:    cartoesDoMapa(),
	})
	if !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("erro = %v, quer ErrNaoEncontrado", err)
	}

	previa, err := svc.Previa(ctx, userB, app.EntradaPreviaLegado{
		Referencia: "2026-03",
		ContaID:    contaB.ID,
		Legacy:     mapaLegado(),
		Cartoes:    cartoesDoMapa(),
	})
	if err != nil {
		t.Fatalf("previa de B: %v", err)
	}
	if len(previa.Itens) != 3 {
		t.Fatalf("itens de B = %d, quer 3: %+v", len(previa.Itens), previa.Itens)
	}
	for _, item := range previa.Itens {
		if item.Acao != "criar" {
			t.Errorf("item de B = %+v, quer criar: o import de A vazou", item)
		}
	}
}

// TestPreviaLegadoCartaoObrigatorio: item de cartão exige a config do cartão.
func TestPreviaLegadoCartaoObrigatorio(t *testing.T) {
	svc := app.NovoImportacaoLegadoService(nil)
	_, err := svc.Previa(context.Background(), userA, app.EntradaPreviaLegado{
		Referencia: "2026-03",
		Legacy:     mapaLegado(),
	})
	if !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("erro = %v, quer ErrCampoInvalido (cartão Inter)", err)
	}

	// Sem cardId, os três campos são obrigatórios.
	_, err = svc.Previa(context.Background(), userA, app.EntradaPreviaLegado{
		Referencia: "2026-03",
		Legacy:     mapaLegado(),
		Cartoes:    []app.CartaoLegado{{Fonte: "inter", Fechamento: ponteiroInt(5)}},
	})
	if !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("erro = %v, quer ErrCampoInvalido (limit/closing/due)", err)
	}

	// Referência fora de YYYY-MM também é campo inválido.
	_, err = svc.Previa(context.Background(), userA, app.EntradaPreviaLegado{
		Referencia: "03/2026",
		Legacy:     mapaLegado(),
	})
	if !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("erro = %v, quer ErrCampoInvalido (referência)", err)
	}
}

func ponteiroInt(v int) *int { return &v }

func gravarItem(t *testing.T, ctx context.Context, amb *ambiente, origem, chave, hash string) {
	t.Helper()
	err := store.WithUser(ctx, amb.app, userA, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into app.imported_items (user_id, origem, item_hash, legacy_key)
			values ($1, $2, $3, $4)`, userA, origem, hash, chave)
		return err
	})
	if err != nil {
		t.Fatalf("gravar item importado: %v", err)
	}
}
