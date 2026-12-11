package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// metasDe devolve o servico de metas apontando para o pool do app.
func metasDe(amb *ambiente) *app.MetasService {
	return app.NovoMetasService(amb.app)
}

// contaDo cria uma conta pelo servico e devolve o id.
func contaDo(t *testing.T, ctx context.Context, amb *ambiente, userID string) uuid.UUID {
	t.Helper()
	c, err := app.NovoContasService(amb.app).CriarConta(ctx, userID, app.ContaEntrada{
		Nome: "Conta " + userID[:4], Tipo: "checking",
	})
	if err != nil {
		t.Fatalf("criar conta: %v", err)
	}
	return c.ID
}

// TestMetasDepositoEResgateAtomicos: aporte soma, resgate subtrai, e o total
// fica no current_amount da meta (nunca no saldo da conta).
func TestMetasDepositoEResgateAtomicos(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := metasDe(amb)

	meta, err := svc.Criar(ctx, userA, app.MetaEntrada{
		Tipo: "goal", Nome: "Viagem", ValorAlvo: 100000,
	})
	if err != nil {
		t.Fatalf("criar meta: %v", err)
	}
	if meta.ValorAtual != 0 {
		t.Fatalf("meta nova com saldo %d, quer 0", meta.ValorAtual)
	}

	if _, err := svc.RegistrarContribuicao(ctx, userA, meta.ID, app.ContribuicaoEntrada{
		Tipo: "deposit", Valor: 5000, Data: "2026-03-10",
	}); err != nil {
		t.Fatalf("depositar: %v", err)
	}
	if _, err := svc.RegistrarContribuicao(ctx, userA, meta.ID, app.ContribuicaoEntrada{
		Tipo: "withdraw", Valor: 2000, Data: "2026-03-11",
	}); err != nil {
		t.Fatalf("resgatar: %v", err)
	}

	lista, err := svc.Listar(ctx, userA)
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(lista) != 1 {
		t.Fatalf("listou %d metas, quer 1", len(lista))
	}
	atual := lista[0]
	if atual.ValorAtual != 3000 {
		t.Errorf("valorAtual = %d, quer 3000", atual.ValorAtual)
	}
	// Sem prazo, o mensal necessario e o faltante inteiro.
	if atual.MensalNecessario != 97000 {
		t.Errorf("mensalNecessario = %d, quer 97000", atual.MensalNecessario)
	}

	contribuicoes, err := svc.ListarContribuicoes(ctx, userA, meta.ID)
	if err != nil {
		t.Fatalf("listar contribuicoes: %v", err)
	}
	if len(contribuicoes) != 2 {
		t.Fatalf("listou %d contribuicoes, quer 2", len(contribuicoes))
	}
	if contribuicoes[0].Tipo != "withdraw" {
		t.Errorf("primeira contribuicao = %q, quer withdraw (mais nova)", contribuicoes[0].Tipo)
	}
}

// TestMetasResgateAcimaDoSaldo: resgate maior que o saldo e 409 e nao grava
// contribuicao nem saldo negativo.
func TestMetasResgateAcimaDoSaldo(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := metasDe(amb)

	meta, err := svc.Criar(ctx, userA, app.MetaEntrada{
		Tipo: "piggy_bank", Nome: "Cofrinho", ValorAlvo: 100000,
	})
	if err != nil {
		t.Fatalf("criar meta: %v", err)
	}
	if _, err := svc.RegistrarContribuicao(ctx, userA, meta.ID, app.ContribuicaoEntrada{
		Tipo: "deposit", Valor: 1000, Data: "2026-03-10",
	}); err != nil {
		t.Fatalf("depositar: %v", err)
	}
	if _, err := svc.RegistrarContribuicao(ctx, userA, meta.ID, app.ContribuicaoEntrada{
		Tipo: "withdraw", Valor: 1001, Data: "2026-03-11",
	}); !errors.Is(err, app.ErrConflito) {
		t.Fatalf("resgate acima do saldo = %v, quer ErrConflito", err)
	}

	lista, err := svc.Listar(ctx, userA)
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if lista[0].ValorAtual != 1000 {
		t.Errorf("saldo = %d depois do resgate recusado, quer 1000", lista[0].ValorAtual)
	}
	contribuicoes, err := svc.ListarContribuicoes(ctx, userA, meta.ID)
	if err != nil {
		t.Fatalf("listar contribuicoes: %v", err)
	}
	if len(contribuicoes) != 1 {
		t.Fatalf("gravou %d contribuicoes, quer 1", len(contribuicoes))
	}
}

// TestMetasSegundaReservaAtiva: so uma reserva de emergencia por usuario.
func TestMetasSegundaReservaAtiva(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := metasDe(amb)

	if _, err := svc.Criar(ctx, userA, app.MetaEntrada{
		Tipo: "emergency_fund", Nome: "Reserva", ValorAlvo: 600000, MesesReserva: intPtr(6),
	}); err != nil {
		t.Fatalf("primeira reserva: %v", err)
	}
	if _, err := svc.Criar(ctx, userA, app.MetaEntrada{
		Tipo: "emergency_fund", Nome: "Reserva 2", ValorAlvo: 600000, MesesReserva: intPtr(6),
	}); !errors.Is(err, app.ErrConflito) {
		t.Fatalf("segunda reserva = %v, quer ErrConflito", err)
	}
}

// TestMetasUserBNaoAchaMetaDeA: RLS esconde a meta e o servico responde nao
// encontrado, nunca dado de A.
func TestMetasUserBNaoAchaMetaDeA(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := metasDe(amb)

	meta, err := svc.Criar(ctx, userA, app.MetaEntrada{
		Tipo: "goal", Nome: "Viagem A", ValorAlvo: 100000,
	})
	if err != nil {
		t.Fatalf("criar meta: %v", err)
	}
	if _, err := svc.ListarContribuicoes(ctx, userB, meta.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Errorf("B listou contribuicoes de A: %v", err)
	}
	if _, err := svc.RegistrarContribuicao(ctx, userB, meta.ID, app.ContribuicaoEntrada{
		Tipo: "deposit", Valor: 100, Data: "2026-03-10",
	}); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Errorf("B aportou na meta de A: %v", err)
	}
	novoNome := "Invadida"
	if _, err := svc.Atualizar(ctx, userB, meta.ID, app.MetaEdicao{Nome: &novoNome}); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Errorf("B editou a meta de A: %v", err)
	}
	if err := svc.Excluir(ctx, userB, meta.ID); !errors.Is(err, app.ErrNaoEncontrado) {
		t.Errorf("B excluiu a meta de A: %v", err)
	}
}

// TestMetasContaDeOutroUsuario: accountId de B na meta de A vira 400, nao 500.
func TestMetasContaDeOutroUsuario(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := metasDe(amb)

	contaB := contaDo(t, ctx, amb, userB)
	if _, err := svc.Criar(ctx, userA, app.MetaEntrada{
		ContaID: &contaB, Tipo: "goal", Nome: "X", ValorAlvo: 100,
	}); !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("meta de A com conta de B = %v, quer ErrCampoInvalido", err)
	}
}

// TestMetasMarcos: 25% atingido aparece em Marcos e o proximo e 50.
func TestMetasMarcos(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := metasDe(amb)

	meta, err := svc.Criar(ctx, userA, app.MetaEntrada{
		Tipo: "goal", Nome: "Meta", ValorAlvo: 10000,
	})
	if err != nil {
		t.Fatalf("criar meta: %v", err)
	}
	if _, err := svc.RegistrarContribuicao(ctx, userA, meta.ID, app.ContribuicaoEntrada{
		Tipo: "deposit", Valor: 2500, Data: "2026-03-10",
	}); err != nil {
		t.Fatalf("depositar: %v", err)
	}
	lista, err := svc.Listar(ctx, userA)
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	m := lista[0]
	if m.ProgressoBp != 2500 {
		t.Errorf("progresso = %d bp, quer 2500", m.ProgressoBp)
	}
	if len(m.Marcos) != 1 || m.Marcos[0] != 25 {
		t.Errorf("marcos = %v, quer [25]", m.Marcos)
	}
	if m.ProximoMarco == nil || *m.ProximoMarco != 50 {
		t.Errorf("proximo marco = %v, quer 50", m.ProximoMarco)
	}
}

// TestMetasExcluirSomeDaLista: soft delete esconde sem apagar o historico.
func TestMetasExcluirSomeDaLista(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := metasDe(amb)

	meta, err := svc.Criar(ctx, userA, app.MetaEntrada{
		Tipo: "goal", Nome: "Some", ValorAlvo: 100,
	})
	if err != nil {
		t.Fatalf("criar meta: %v", err)
	}
	if err := svc.Excluir(ctx, userA, meta.ID); err != nil {
		t.Fatalf("excluir: %v", err)
	}
	lista, err := svc.Listar(ctx, userA)
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(lista) != 0 {
		t.Fatalf("lista tem %d metas, quer 0", len(lista))
	}
	var restou int
	if err := amb.super.QueryRow(ctx,
		"select count(*) from app.goals where id = $1", meta.ID).Scan(&restou); err != nil {
		t.Fatalf("conferir meta: %v", err)
	}
	if restou != 1 {
		t.Errorf("meta sumiu do banco, quer soft delete")
	}
}

func intPtr(v int) *int { return &v }
