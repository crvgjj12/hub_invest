package app_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// TestEstornosConcorrentesNaoPassamDoOriginal é a prova da trava.
//
// Sem `FOR UPDATE`, N goroutines leem o mesmo "já estornado = 0", cada uma
// conclui que cabe, e a soma final passa do original. Com a trava, a linha do
// original serializa as tentativas: só as que cabem passam.
func TestEstornosConcorrentesNaoPassamDoOriginal(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	const valorOriginal int64 = 10000
	const tentativas = 10
	const valorCada int64 = 3000 // 10 x 3000 = 30000, muito acima de 10000

	original, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: valorOriginal, Data: "2026-03-10", ContaID: &conta,
	})
	if err != nil {
		t.Fatalf("criar original: %v", err)
	}

	var aceitos int32
	var wg sync.WaitGroup
	inicio := make(chan struct{})

	for i := 0; i < tentativas; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-inicio // todas disparam juntas
			_, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
				Tipo: "refund", Valor: valorCada, Data: "2026-03-11",
				ContaID: &conta, EstornoDeID: &original.ID,
			})
			if err == nil {
				atomic.AddInt32(&aceitos, 1)
				return
			}
			// Recusa por regra é o esperado para quem não cabe.
			if !errors.Is(err, app.ErrRegraDeNegocio) {
				t.Errorf("erro inesperado: %v", err)
			}
		}()
	}

	close(inicio)
	wg.Wait()

	// Só cabem 3 de 3000 em 10000. Aceitar 4 já estouraria o original.
	if aceitos > 3 {
		t.Fatalf("aceitou %d estornos de %d em original de %d: soma estourou",
			aceitos, valorCada, valorOriginal)
	}
	if aceitos == 0 {
		t.Fatal("nenhum estorno aceito: a trava pode estar travando tudo")
	}

	// Conferência independente: soma dos estornos no banco nunca passa do original.
	var somado int64
	if err := amb.super.QueryRow(ctx, `
		select coalesce(sum(amount), 0)::bigint from app.transactions
		where refund_of_id = $1 and kind = 'refund' and deleted_at is null`,
		original.ID).Scan(&somado); err != nil {
		t.Fatalf("somar estornos: %v", err)
	}
	if somado > valorOriginal {
		t.Fatalf("soma dos estornos = %d, passa do original %d", somado, valorOriginal)
	}
	t.Logf("estornos aceitos: %d, soma: %d de %d", aceitos, somado, valorOriginal)
}

// TestEstornoSequencialRespeitaRestante é o caso não concorrente, que
// continua valendo: a trava não pode quebrar o caminho normal.
func TestEstornoSequencialRespeitaRestante(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))

	original, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 10000, Data: "2026-03-10", ContaID: &conta,
	})
	if err != nil {
		t.Fatalf("criar original: %v", err)
	}

	if _, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "refund", Valor: 6000, Data: "2026-03-11", ContaID: &conta, EstornoDeID: &original.ID,
	}); err != nil {
		t.Fatalf("primeiro estorno: %v", err)
	}
	if _, err := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "refund", Valor: 4000, Data: "2026-03-12", ContaID: &conta, EstornoDeID: &original.ID,
	}); err != nil {
		t.Fatalf("segundo estorno (restante exato): %v", err)
	}
	// Agora não cabe mais nada.
	_, err = svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "refund", Valor: 1, Data: "2026-03-13", ContaID: &conta, EstornoDeID: &original.ID,
	})
	if !errors.Is(err, app.ErrRegraDeNegocio) {
		t.Fatalf("terceiro estorno = %v, quer ErrRegraDeNegocio", err)
	}
}

// TestReferenciaDeOutroUsuarioDa400 prova que FK violada não vira 500 e que a
// resposta não revela se o registro existe.
func TestReferenciaDeOutroUsuarioDa400(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()

	// Conta que pertence ao usuário B.
	contaDeB := parseUUID(t, criarContaPara(t, ctx, amb, userB, "Conta de B"))
	categoriaDeB := parseUUID(t, criarCategoriaPara(t, ctx, amb, userB, "Categoria de B"))

	casos := []struct {
		nome    string
		entrada app.TransacaoEntrada
		campo   string
	}{
		{
			nome: "conta de outro usuário",
			entrada: app.TransacaoEntrada{
				Tipo: "expense", Valor: 1000, Data: "2026-03-10", ContaID: &contaDeB,
			},
			campo: "accountId",
		},
		{
			nome: "categoria de outro usuário",
			entrada: app.TransacaoEntrada{
				Tipo: "expense", Valor: 1000, Data: "2026-03-10",
				ContaID:     func() *uuid.UUID { id := parseUUID(t, criarConta(t, ctx, amb, "Minha")); return &id }(),
				CategoriaID: &categoriaDeB,
			},
			campo: "categoryId",
		},
		{
			nome: "conta inexistente",
			entrada: app.TransacaoEntrada{
				Tipo: "expense", Valor: 1000, Data: "2026-03-10",
				ContaID: func() *uuid.UUID { id := uuid.New(); return &id }(),
			},
			campo: "accountId",
		},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := svc.CriarTransacao(ctx, userA, c.entrada)
			if err == nil {
				t.Fatal("criou transação com referência inválida")
			}
			var refErr *app.ErroDeReferencia
			if !errors.As(err, &refErr) {
				t.Fatalf("erro = %v (%T), quer ErroDeReferencia", err, err)
			}
			if refErr.Campo != c.campo {
				t.Errorf("campo = %q, quer %q", refErr.Campo, c.campo)
			}
			// E é ErrCampoInvalido, para o handler devolver 400.
			if !errors.Is(err, app.ErrCampoInvalido) {
				t.Errorf("ErroDeReferencia não é ErrCampoInvalido")
			}
		})
	}
}

// TestMensagemNaoRevelaExistencia prova que "de outro usuário" e "inexistente"
// produzem a mesma mensagem. Oráculo de existência é vazamento.
func TestMensagemNaoRevelaExistencia(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := amb.transacoes()

	contaDeB := parseUUID(t, criarContaPara(t, ctx, amb, userB, "De B"))
	inexistente := uuid.New()

	_, errOutro := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 1000, Data: "2026-03-10", ContaID: &contaDeB,
	})
	_, errInexistente := svc.CriarTransacao(ctx, userA, app.TransacaoEntrada{
		Tipo: "expense", Valor: 1000, Data: "2026-03-10", ContaID: &inexistente,
	})

	if errOutro == nil || errInexistente == nil {
		t.Fatalf("erro esperado nos dois casos")
	}
	if errOutro.Error() != errInexistente.Error() {
		t.Fatalf("mensagens diferentes revelam existência:\n  outro: %q\n  inexistente: %q",
			errOutro.Error(), errInexistente.Error())
	}
}

// ---- helpers de criação para outro usuário ----

func criarContaPara(t *testing.T, ctx context.Context, amb *ambiente, userID, nome string) string {
	t.Helper()
	c, err := amb.servico().CriarConta(ctx, userID, app.ContaEntrada{Nome: nome, Tipo: "checking"})
	if err != nil {
		t.Fatalf("criar conta para %s: %v", userID, err)
	}
	return c.ID.String()
}

func criarCategoriaPara(t *testing.T, ctx context.Context, amb *ambiente, userID, nome string) string {
	t.Helper()
	c, err := amb.categorias().CriarCategoria(ctx, userID, app.CategoriaEntrada{
		Nome: nome, Tipo: "expense", Natureza: "variable",
	})
	if err != nil {
		t.Fatalf("criar categoria para %s: %v", userID, err)
	}
	return c.ID.String()
}
