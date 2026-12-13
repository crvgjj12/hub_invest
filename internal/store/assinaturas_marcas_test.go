package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// HX10-02: marcas de assinatura hoje so guardam "sem uso"/"nao e assinatura"
// por usuario. Aqui se prova a tabela (RLS, status, LGPD, up/down) e o recorte
// A1 da consulta de cobrancas.
//
// As duas consultas de leitura rodam como hub_app (RLS por app.user_id).

func TestAssinaturasMarcasRLSDoisUsuarios(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	if _, err := amb.pool.Exec(ctx, `
		insert into app.subscription_marks (user_id, pattern_norm, status)
		values ($1, 'spotify', 'unused'), ($2, 'netflix', 'ignored')`, userA, userB); err != nil {
		t.Fatalf("semear marcas: %v", err)
	}
	pool := abrirApp(t, ctx, amb)

	visiveis, doAlvo := contarComoSessao(t, ctx, pool, "subscription_marks", userB, userA)
	if visiveis != 1 || doAlvo != 0 {
		t.Fatalf("B viu %d marca(s) e %d de A; quer 1 e 0", visiveis, doAlvo)
	}

	// Atualizar marca de A como B: a RLS nao deixa a linha existir, entao 0 linhas.
	afetadas := executarComo(t, ctx, pool, userB,
		`update app.subscription_marks set status = 'normal'
		 where user_id = $1 and pattern_norm = 'spotify'`, userA)
	if afetadas != 0 {
		t.Fatalf("B alterou %d marca(s) de A", afetadas)
	}

	// hub_app nao tem DELETE: desfazer e voltar para 'normal'.
	err := executarComoErro(t, ctx, pool, userA,
		`delete from app.subscription_marks where pattern_norm = 'spotify'`)
	exigirCodigoPg(t, err, "42501")
}

func TestAssinaturasMarcaStatusInvalidoRecusado(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)
	pool := abrirApp(t, ctx, amb)

	err := executarComoErro(t, ctx, pool, userA,
		`insert into app.subscription_marks (user_id, pattern_norm, status)
		 values ($1, 'spotify', 'pausado')`, userA)
	exigirCodigoPg(t, err, "23514")
}

// TestAssinaturasMigration00022UpDownUp prova que a 00022 desce e sobe limpa.
func TestAssinaturasMigration00022UpDownUp(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)

	existe := func() bool {
		t.Helper()
		var ok bool
		if err := amb.pool.QueryRow(ctx, `
			select exists (
			  select 1 from information_schema.tables
			  where table_schema = 'app' and table_name = 'subscription_marks')`).Scan(&ok); err != nil {
			t.Fatalf("consultar tabela: %v", err)
		}
		return ok
	}
	if !existe() {
		t.Fatal("up: app.subscription_marks nao existe")
	}

	desfazer(t, ctx, amb, "migrations/00023_marcas_ir.sql", 23)
	desfazer(t, ctx, amb, "migrations/00022_assinaturas_marcas.sql", 22)
	if existe() {
		t.Fatal("down: app.subscription_marks continuou no banco")
	}

	if err := store.Migrate(ctx, store.Config{
		ConnectionString: amb.dsn,
		RootCertPEM:      amb.rootPEM,
	}); err != nil {
		t.Fatalf("reapply da 00022: %v", err)
	}
	if !existe() {
		t.Fatal("up reaplicado: app.subscription_marks nao voltou")
	}
}

// TestListarCobrancasParaAssinaturaRecorteA1 roda a consulta como hub_app e
// confere o recorte: so despesa posted, nao apagada, com descricao, sem
// parcelamento nem transferencia; estorno abate e cobranca zerada some.
func TestListarCobrancasParaAssinaturaRecorteA1(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	conta := inserirConta(t, ctx, amb, userA, "Corrente")
	outra := inserirConta(t, ctx, amb, userA, "Poupanca")
	cartao := inserirCartao(t, ctx, amb, userA, "Cartao")
	var plano string
	if err := amb.pool.QueryRow(ctx, `
		insert into app.installment_plans (user_id, card_id, total, count, description)
		values ($1, $2, 30000, 3, 'Sofa') returning id`, userA, cartao).Scan(&plano); err != nil {
		t.Fatalf("semear plano: %v", err)
	}

	lancar := func(sql string, args ...any) string {
		t.Helper()
		var id string
		if err := amb.pool.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatalf("lancar (%s): %v", sql[:40], err)
		}
		return id
	}

	// 1. cobranca simples: entra inteira.
	lancar(`insert into app.transactions (user_id, account_id, kind, status, amount, description, occurred_on, competencia)
	        values ($1, $2, 'expense', 'posted', 1990, 'Spotify', '2026-01-10', '2026-01')
	        returning id`, userA, conta)
	// 2. cobranca com estorno parcial: entra abatida.
	abatida := lancar(`insert into app.transactions (user_id, account_id, kind, status, amount, description, occurred_on, competencia)
	                   values ($1, $2, 'expense', 'posted', 1990, 'Spotify', '2026-02-10', '2026-02')
	                   returning id`, userA, conta)
	lancar(`insert into app.transactions (user_id, account_id, kind, status, amount, description, occurred_on, competencia, refund_of_id)
	        values ($1, $2, 'refund', 'posted', 500, 'Spotify', '2026-02-12', '2026-02', $3)
	        returning id`, userA, conta, abatida)
	// 3. cobranca totalmente estornada: some.
	zerada := lancar(`insert into app.transactions (user_id, account_id, kind, status, amount, description, occurred_on, competencia)
	                  values ($1, $2, 'expense', 'posted', 3000, 'Netflix', '2026-03-01', '2026-03')
	                  returning id`, userA, conta)
	lancar(`insert into app.transactions (user_id, account_id, kind, status, amount, description, occurred_on, competencia, refund_of_id)
	        values ($1, $2, 'refund', 'posted', 3000, 'Netflix', '2026-03-03', '2026-03', $3)
	        returning id`, userA, conta, zerada)

	// Fora do recorte.
	lancar(`insert into app.transactions (user_id, account_id, kind, status, amount, description, occurred_on, competencia)
	        values ($1, $2, 'expense', 'planned', 500, 'Prevista', '2026-01-15', '2026-01')
	        returning id`, userA, conta)
	lancar(`insert into app.transactions (user_id, account_id, kind, status, amount, description, occurred_on, competencia, deleted_at)
	        values ($1, $2, 'expense', 'posted', 700, 'Apagada', '2026-01-16', '2026-01', now())
	        returning id`, userA, conta)
	lancar(`insert into app.transactions (user_id, account_id, transfer_account_id, kind, status, amount, description, occurred_on, competencia)
	        values ($1, $2, $3, 'transfer', 'posted', 99000, 'Entre contas', '2026-01-17', '2026-01')
	        returning id`, userA, conta, outra)
	lancar(`insert into app.transactions (user_id, card_id, installment_plan_id, kind, status, amount, description, occurred_on, competencia)
	        values ($1, $2, $3, 'expense', 'posted', 10000, 'Sofa', '2026-01-18', '2026-01')
	        returning id`, userA, cartao, plano)
	lancar(`insert into app.transactions (user_id, account_id, kind, status, amount, description, occurred_on, competencia)
	        values ($1, $2, 'expense', 'posted', 10000, 'Loja (1/3)', '2026-01-19', '2026-01')
	        returning id`, userA, conta)
	lancar(`insert into app.transactions (user_id, account_id, kind, status, amount, description, occurred_on, competencia)
	        values ($1, $2, 'expense', 'posted', 10000, 'Loja 2/3', '2026-01-20', '2026-01')
	        returning id`, userA, conta)

	pool := abrirApp(t, ctx, amb)
	err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		cobrancas, err := sqldb.New(tx).ListarCobrancasParaAssinatura(ctx,
			sqldb.ListarCobrancasParaAssinaturaParams{
				De:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
				Ate: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
			})
		if err != nil {
			return err
		}
		if len(cobrancas) != 2 {
			t.Fatalf("cobrancas = %d, quer 2 (Spotify jan e fev); veio %+v", len(cobrancas), cobrancas)
		}
		if cobrancas[0].Valor != 1990 || cobrancas[1].Valor != 1490 {
			t.Fatalf("valores = %d e %d, quer 1990 e 1490",
				cobrancas[0].Valor, cobrancas[1].Valor)
		}
		if cobrancas[1].Description.String != "Spotify" {
			t.Fatalf("descricao = %q, quer Spotify", cobrancas[1].Description.String)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("consulta: %v", err)
	}
}

// TestGravarMarcaAssinaturaUpsertETrocaDeStatus grava, troca e prova que a
// segunda gravacao da mesma chave atualiza em vez de duplicar.
func TestGravarMarcaAssinaturaUpsertETrocaDeStatus(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)
	pool := abrirApp(t, ctx, amb)

	err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		if _, err := q.GravarMarcaAssinatura(ctx, sqldb.GravarMarcaAssinaturaParams{
			UserID: uuid.MustParse(userA), PatternNorm: "spotify", Status: "unused",
		}); err != nil {
			return err
		}
		if _, err := q.GravarMarcaAssinatura(ctx, sqldb.GravarMarcaAssinaturaParams{
			UserID: uuid.MustParse(userA), PatternNorm: "spotify", Status: "ignored",
		}); err != nil {
			return err
		}
		marcas, err := q.ListarMarcasAssinatura(ctx)
		if err != nil {
			return err
		}
		if len(marcas) != 1 || marcas[0].Status != "ignored" {
			t.Fatalf("marcas = %+v, quer 1 com status ignored", marcas)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
}
