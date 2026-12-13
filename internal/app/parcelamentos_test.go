package app_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

func (a *ambiente) parcelamentos() *app.ParcelamentosService {
	return app.NovoParcelamentosService(a.app)
}

func dataParcela(ano int, mes time.Month, dia int) time.Time {
	return time.Date(ano, mes, dia, 0, 0, 0, 0, time.UTC)
}

// TestPreviaDivideComRestoNaPrimeiraParcela: 10000 em 3 nunca perde um centavo.
func TestPreviaDivideComRestoNaPrimeiraParcela(t *testing.T) {
	svc := app.NovoParcelamentosService(nil)

	partes, err := svc.Previa(10000, 3, 1, dataParcela(2026, time.March, 10))
	if err != nil {
		t.Fatalf("prévia: %v", err)
	}
	if len(partes) != 3 {
		t.Fatalf("partes = %d, quer 3", len(partes))
	}
	queridos := []int64{3334, 3333, 3333}
	competencias := []string{"2026-03", "2026-04", "2026-05"}
	for i, p := range partes {
		if p.Number != i+1 {
			t.Fatalf("número da parte %d = %d", i, p.Number)
		}
		if p.Amount != queridos[i] {
			t.Fatalf("valor da parte %d = %d, quer %d", i+1, p.Amount, queridos[i])
		}
		if p.Competencia != competencias[i] {
			t.Fatalf("competência da parte %d = %q, quer %q", i+1, p.Competencia, competencias[i])
		}
	}
}

// TestPreviaComecaNaParcelaK: startNumber=3 em 6 devolve de 3 a 6, mantendo o
// valor que a parcela original teria.
func TestPreviaComecaNaParcelaK(t *testing.T) {
	svc := app.NovoParcelamentosService(nil)

	partes, err := svc.Previa(10000, 6, 3, dataParcela(2026, time.March, 10))
	if err != nil {
		t.Fatalf("prévia: %v", err)
	}
	if len(partes) != 4 {
		t.Fatalf("partes = %d, quer 4", len(partes))
	}
	for i, p := range partes {
		if p.Number != i+3 {
			t.Fatalf("número da parte %d = %d, quer %d", i, p.Number, i+3)
		}
		if p.Amount != 1666 {
			t.Fatalf("valor da parte %d = %d, quer 1666", p.Number, p.Amount)
		}
		if quer := []string{"2026-03", "2026-04", "2026-05", "2026-06"}[i]; p.Competencia != quer {
			t.Fatalf("competência da parte %d = %q, quer %q", p.Number, p.Competencia, quer)
		}
	}
}

// TestPreviaRecusaEntradaInvalida: limites do contrato, sem tocar no banco.
func TestPreviaRecusaEntradaInvalida(t *testing.T) {
	svc := app.NovoParcelamentosService(nil)
	quando := dataParcela(2026, time.March, 10)

	if _, err := svc.Previa(10000, 49, 1, quando); !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("count 49 = %v, quer ErrCampoInvalido", err)
	}
	if _, err := svc.Previa(10000, 3, 4, quando); !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("startNumber > count = %v, quer ErrCampoInvalido", err)
	}
	if _, err := svc.Previa(0, 3, 1, quando); !errors.Is(err, app.ErrRegraDeNegocio) {
		t.Fatalf("total 0 = %v, quer ErrRegraDeNegocio", err)
	}
}

// TestCriarParcelamentoGeraParcelasEmFaturasConsecutivas cobre criação atômica
// no Postgres real: plano, faturas e transações `planned`.
func TestCriarParcelamentoGeraParcelasEmFaturasConsecutivas(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	cartao, _ := criarCartao(t, ctx, amb, "Cartão do parcelamento")
	categoria := criarCategoria(t, ctx, amb, "Casa")
	svc := amb.parcelamentos()

	plano, err := svc.Criar(ctx, userA, app.ParcelamentoEntrada{
		CartaoID:     parseUUID(t, cartao),
		CategoriaID:  uuidPonteiro(t, categoria),
		Descricao:    strRef("Notebook"),
		Total:        10000,
		Count:        3,
		PrimeiraData: dataParcela(2026, time.March, 10),
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if len(plano.Transacoes) != 3 {
		t.Fatalf("transações = %d, quer 3", len(plano.Transacoes))
	}

	queridos := []int64{3334, 3333, 3333}
	competencias := []string{"2026-04", "2026-05", "2026-06"}
	for i, tx := range plano.Transacoes {
		if tx.Valor != queridos[i] {
			t.Fatalf("parcela %d = %d, quer %d", i+1, tx.Valor, queridos[i])
		}
		if tx.Competencia != competencias[i] {
			t.Fatalf("competência %d = %q, quer %q", i+1, tx.Competencia, competencias[i])
		}
		if tx.Status != "planned" || tx.Tipo != "expense" {
			t.Fatalf("parcela %d: status=%q tipo=%q, quer planned/expense", i+1, tx.Status, tx.Tipo)
		}
		if tx.PlanoParceladoID == nil || *tx.PlanoParceladoID != plano.ID {
			t.Fatalf("parcela %d sem plano", i+1)
		}
		if tx.Descricao == nil || *tx.Descricao != fmt.Sprintf("Notebook (%d/3)", i+1) {
			t.Fatalf("descrição da parcela %d = %v", i+1, tx.Descricao)
		}
	}

	var faturas int
	if err := amb.super.QueryRow(ctx,
		`select count(*) from app.invoices where card_id = $1 and competencia in ('2026-04','2026-05','2026-06')`,
		cartao).Scan(&faturas); err != nil {
		t.Fatalf("contar faturas: %v", err)
	}
	if faturas != 3 {
		t.Fatalf("faturas = %d, quer 3", faturas)
	}
}

// TestCriarParcelamentoEmCartaoAdicionalUsaFaturaDoTitular: R6 — adicional não
// tem fatura própria; as parcelas moram nas faturas do titular.
func TestCriarParcelamentoEmCartaoAdicionalUsaFaturaDoTitular(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	titular, _ := criarCartao(t, ctx, amb, "Titular")
	var adicional string
	if err := amb.super.QueryRow(ctx, `
		insert into app.cards (user_id, name, parent_card_id, closing_day, due_day)
		values ($1, $2, $3, 20, 10) returning id::text`, userA, "Adicional", titular).Scan(&adicional); err != nil {
		t.Fatalf("criar adicional: %v", err)
	}
	svc := amb.parcelamentos()

	plano, err := svc.Criar(ctx, userA, app.ParcelamentoEntrada{
		CartaoID:     parseUUID(t, adicional),
		Total:        9000,
		Count:        3,
		PrimeiraData: dataParcela(2026, time.March, 10),
	})
	if err != nil {
		t.Fatalf("criar no adicional: %v", err)
	}

	var faturasAdicional, faturasTitular, parcelas int
	if err := amb.super.QueryRow(ctx,
		`select count(*) from app.invoices where card_id = $1`, adicional).Scan(&faturasAdicional); err != nil {
		t.Fatalf("contar faturas do adicional: %v", err)
	}
	if err := amb.super.QueryRow(ctx,
		`select count(*) from app.invoices where card_id = $1`, titular).Scan(&faturasTitular); err != nil {
		t.Fatalf("contar faturas do titular: %v", err)
	}
	if err := amb.super.QueryRow(ctx,
		`select count(*) from app.transactions where card_id = $1 and installment_plan_id = $2`,
		adicional, plano.ID).Scan(&parcelas); err != nil {
		t.Fatalf("contar parcelas: %v", err)
	}
	if faturasAdicional != 0 || faturasTitular != 3 || parcelas != 3 {
		t.Fatalf("faturas adicional=%d titular=%d parcelas=%d, quer 0/3/3",
			faturasAdicional, faturasTitular, parcelas)
	}

	lista, _, err := faturasSvc(amb).ListarFaturas(ctx, userA, parseUUID(t, titular), app.Pagina{}, app.FiltroFaturas{})
	if err != nil {
		t.Fatalf("listar faturas do titular: %v", err)
	}
	if len(lista) != 3 {
		t.Fatalf("faturas do titular = %d, quer 3", len(lista))
	}
	if _, _, err := faturasSvc(amb).ListarFaturas(ctx, userA, parseUUID(t, adicional), app.Pagina{}, app.FiltroFaturas{}); !errors.Is(err, app.ErrCartaoAdicionalSemFatura) {
		t.Fatalf("faturas do adicional = %v, quer ErrCartaoAdicionalSemFatura", err)
	}
}

// TestCriarParcelamentoEhAtomico força a falha na transação (descrição da
// parcela passa de 500) depois do plano gravado e confere que nada sobrou.
func TestCriarParcelamentoEhAtomico(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	cartao, _ := criarCartao(t, ctx, amb, "Cartão atômico")
	svc := amb.parcelamentos()

	// 499 passa no check do plano; a transação acrescenta " (1/3)" e passa de 500.
	longa := strings.Repeat("x", 499)
	_, err := svc.Criar(ctx, userA, app.ParcelamentoEntrada{
		CartaoID:     parseUUID(t, cartao),
		Descricao:    &longa,
		Total:        9000,
		Count:        3,
		PrimeiraData: dataParcela(2026, time.March, 10),
	})
	if err == nil {
		t.Fatal("criar com descrição longa deveria falhar")
	}

	var planos, transacoes int
	if err := amb.super.QueryRow(ctx,
		`select count(*) from app.installment_plans where card_id = $1`, cartao).Scan(&planos); err != nil {
		t.Fatalf("contar planos: %v", err)
	}
	if err := amb.super.QueryRow(ctx,
		`select count(*) from app.transactions where card_id = $1`, cartao).Scan(&transacoes); err != nil {
		t.Fatalf("contar transações: %v", err)
	}
	if planos != 0 || transacoes != 0 {
		t.Fatalf("sobrou plano=%d transação=%d, quer 0/0", planos, transacoes)
	}
}

// TestCancelarPreservaParcelaPaga: só `planned` sai; `posted` é histórico.
func TestCancelarPreservaParcelaPaga(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	cartao, _ := criarCartao(t, ctx, amb, "Cartão cancelado")
	svc := amb.parcelamentos()

	plano, err := svc.Criar(ctx, userA, app.ParcelamentoEntrada{
		CartaoID:     parseUUID(t, cartao),
		Total:        9000,
		Count:        3,
		PrimeiraData: dataParcela(2026, time.March, 10),
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	paga := plano.Transacoes[0].ID
	if _, err := amb.super.Exec(ctx,
		`update app.transactions set status = 'posted' where id = $1`, paga); err != nil {
		t.Fatalf("marcar paga: %v", err)
	}

	if err := svc.Cancelar(ctx, userA, plano.ID); err != nil {
		t.Fatalf("cancelar: %v", err)
	}

	var vivas int
	if err := amb.super.QueryRow(ctx,
		`select count(*) from app.transactions where installment_plan_id = $1 and deleted_at is null`,
		plano.ID).Scan(&vivas); err != nil {
		t.Fatalf("contar vivas: %v", err)
	}
	if vivas != 1 {
		t.Fatalf("parcelas vivas = %d, quer 1 (a paga)", vivas)
	}
	var status string
	if err := amb.super.QueryRow(ctx,
		`select status from app.transactions where installment_plan_id = $1 and deleted_at is null`,
		plano.ID).Scan(&status); err != nil {
		t.Fatalf("status da viva: %v", err)
	}
	if status != "posted" {
		t.Fatalf("parcela preservada com status %q, quer posted", status)
	}
	if err := svc.Cancelar(ctx, userA, plano.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("cancelar de novo = %v, quer ErrNaoEncontrado", err)
	}
}

// TestParcelamentoDeOutroUsuarioNaoEhAcessivel: RLS nos dois sentidos.
func TestParcelamentoDeOutroUsuarioNaoEhAcessivel(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	cartaoA, _ := criarCartao(t, ctx, amb, "Cartão da A")
	categoriaA := criarCategoria(t, ctx, amb, "Da A")
	svc := amb.parcelamentos()

	planoA, err := svc.Criar(ctx, userA, app.ParcelamentoEntrada{
		CartaoID:     parseUUID(t, cartaoA),
		Total:        3000,
		Count:        3,
		PrimeiraData: dataParcela(2026, time.March, 10),
	})
	if err != nil {
		t.Fatalf("criar A: %v", err)
	}

	// B não cria no cartão de A.
	if _, err := svc.Criar(ctx, userB, app.ParcelamentoEntrada{
		CartaoID:     parseUUID(t, cartaoA),
		Total:        3000,
		Count:        3,
		PrimeiraData: dataParcela(2026, time.March, 10),
	}); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B criando no cartão de A = %v, quer ErrNaoEncontrado", err)
	}

	// B não usa categoria de A com cartão próprio.
	cartaoB, _ := criarCartao(t, ctx, amb, "Cartão da B")
	if _, err := svc.Criar(ctx, userB, app.ParcelamentoEntrada{
		CartaoID:     parseUUID(t, cartaoB),
		CategoriaID:  uuidPonteiro(t, categoriaA),
		Total:        3000,
		Count:        3,
		PrimeiraData: dataParcela(2026, time.March, 10),
	}); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B usando categoria de A = %v, quer ErrNaoEncontrado", err)
	}

	// B não cancela o plano de A.
	if err := svc.Cancelar(ctx, userB, planoA.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Fatalf("B cancelando plano de A = %v, quer ErrNaoEncontrado", err)
	}

	// O plano de A continua vivo.
	var vivas int
	if err := amb.super.QueryRow(ctx,
		`select count(*) from app.transactions where installment_plan_id = $1 and deleted_at is null`,
		planoA.ID).Scan(&vivas); err != nil {
		t.Fatalf("contar vivas de A: %v", err)
	}
	if vivas != 3 {
		t.Fatalf("parcelas vivas de A = %d, quer 3", vivas)
	}
}

func uuidPonteiro(t *testing.T, s string) *uuid.UUID {
	t.Helper()
	id := parseUUID(t, s)
	return &id
}
