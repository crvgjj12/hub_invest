package store_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// HX4-02 — migration 00013 (contas a pagar e receber) e queries bills.sql.
//
// Sem Docker os testes dão SKIP e NÃO valem como prova (ADR-002).

func dataPg(t time.Time) pgtype.Date {
	return pgtype.Date{Time: t, Valid: true}
}

// inserirContaBill grava uma conta (transação sem cartão) de A.
func inserirContaBill(t *testing.T, ctx context.Context, amb *ambiente, userID, conta, kind, status string, valor int64, vencimento string) string {
	t.Helper()
	var id string
	err := amb.pool.QueryRow(ctx, `
		insert into app.transactions (user_id, account_id, kind, status, amount, occurred_on, competencia)
		values ($1, $2, $3, $4, $5, $6::date, $7) returning id`,
		userID, conta, kind, status, valor, vencimento, vencimento[:7]).Scan(&id)
	if err != nil {
		t.Fatalf("inserir conta: %v", err)
	}
	return id
}

func contarColunas(t *testing.T, ctx context.Context, amb *ambiente, tabela string, colunas ...string) int {
	t.Helper()
	var n int
	if err := amb.pool.QueryRow(ctx, `
		select count(*) from information_schema.columns
		where table_schema = 'app' and table_name = $1 and column_name = any($2)`,
		tabela, colunas).Scan(&n); err != nil {
		t.Fatalf("contar colunas de %s: %v", tabela, err)
	}
	return n
}

// TestMigration00013UpDownUp prova a migration pelo papel de DDL real e o
// ciclo up -> down -> up limpo.
func TestMigration00013UpDownUp(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)

	conferir := func(etapa string, querExistir bool) {
		trans := []string{"paid_on", "scheduled_for", "late_fee_bp", "interest_month_bp", "late_charges"}
		recs := []string{"late_fee_bp", "interest_month_bp"}
		nTrans := contarColunas(t, ctx, amb, "transactions", trans...)
		nRecs := contarColunas(t, ctx, amb, "recurrences", recs...)
		quer := 0
		if querExistir {
			quer = len(trans)
		}
		if nTrans != quer {
			t.Errorf("%s: transactions com %d/%d colunas novas", etapa, nTrans, len(trans))
		}
		querRec := 0
		if querExistir {
			querRec = len(recs)
		}
		if nRecs != querRec {
			t.Errorf("%s: recurrences com %d colunas novas, quer %d", etapa, nRecs, querRec)
		}
	}

	conferir("up inicial", true)

	// Desfaz a 00013 e reaplica pelo hub_migrator (não superusuário).
	db, limpar, err := store.AbrirSQLParaTeste(ctx, store.Config{
		ConnectionString: amb.dsnComPapel(t, "hub_migrator", senhaMig),
		RootCertPEM:      amb.rootPEM,
	})
	if err != nil {
		t.Fatalf("abrir conexão de migração: %v", err)
	}
	defer limpar()
	defer db.Close()

	down, err := store.LerDownDaMigration("migrations/00013_contas_pagar_receber.sql")
	if err != nil {
		t.Fatalf("ler Down: %v", err)
	}
	if _, err := db.ExecContext(ctx, down); err != nil {
		t.Fatalf("Down da 00013 falhou: %v", err)
	}
	conferir("down", false)

	desfazerMigrationsRecentes(t, ctx, amb)
	desfazerLancamentos00017(t, ctx, amb)
	if _, err := db.ExecContext(ctx, "delete from goose_db_version where version_id in (13, 14, 15, 16)"); err != nil {
		t.Fatalf("reset das versões 13 a 16: %v", err)
	}
	// A 00014 (HX6-02) também é reaplicada pelo Migrate abaixo: derruba as
	// tabelas dela para o reapply não bater em "already exists".
	if _, err := db.ExecContext(ctx, "drop table if exists app.goal_contributions, app.goals"); err != nil {
		t.Fatalf("drop tabelas 00014: %v", err)
	}
	// A 00014 concede CREATE no schema ao dono da função de exclusão, como a
	// 00012: só o dono do schema concede. Em produção o schema é do migrator.
	if _, err := amb.pool.Exec(ctx, "alter schema app owner to hub_migrator"); err != nil {
		t.Fatalf("owner do schema app: %v", err)
	}
	if err := store.Migrate(ctx, store.Config{
		ConnectionString: amb.dsnComPapel(t, "hub_migrator", senhaMig),
		RootCertPEM:      amb.rootPEM,
	}); err != nil {
		t.Fatalf("reapply da 00013 como hub_migrator: %v", err)
	}
	conferir("up reaplicado", true)
}

// TestBillsListUsaIndiceDeVencimento prova que o índice parcial da 00013 serve
// para a consulta do calendário.
func TestBillsListUsaIndiceDeVencimento(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	migrarComoMigrator(t, ctx, amb)

	conn, err := amb.pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	defer conn.Release()

	// Tabela vazia sempre escolheria seq scan; desligá-lo mostra se o índice é
	// utilizável pelo mesmo predicado da ListBillsByMonth.
	if _, err := conn.Exec(ctx, "set enable_seqscan = off"); err != nil {
		t.Fatalf("set enable_seqscan: %v", err)
	}
	rows, err := conn.Query(ctx, `
		explain select id from app.transactions
		where user_id = $1 and deleted_at is null and card_id is null
		  and occurred_on >= '2026-03-01' and occurred_on < '2026-04-01'`, userA)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	var plano []string
	for rows.Next() {
		var linha string
		if err := rows.Scan(&linha); err != nil {
			t.Fatalf("scan plano: %v", err)
		}
		plano = append(plano, linha)
	}
	rows.Close()
	texto := strings.Join(plano, "\n")
	if !strings.Contains(texto, "transactions_bills_user_occurred_idx") {
		t.Errorf("EXPLAIN não usou o índice:\n%s", texto)
	}
}

// TestContasRlsDoisUsuarios prova o isolamento: B não lista, não paga e não
// agenda conta de A.
func TestContasRlsDoisUsuarios(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	conta := inserirConta(t, ctx, amb, userA, "Conta da A")
	idA := inserirContaBill(t, ctx, amb, userA, conta, "expense", "planned", 10000, "2026-03-10")
	pool := abrirApp(t, ctx, amb)

	err := store.WithUser(ctx, pool, userB, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		bills, err := q.ListBillsByMonth(ctx, "2026-03")
		if err != nil {
			return err
		}
		if len(bills) != 0 {
			t.Errorf("B listou %d contas de A, quer 0", len(bills))
		}
		n, err := q.PayBill(ctx, sqldb.PayBillParams{
			PaidOn: dataPg(data(2026, time.March, 10)), Amount: 10000, LateCharges: 0, ID: uuid.MustParse(idA),
		})
		if err != nil {
			return err
		}
		if n != 0 {
			t.Errorf("B pagou %d conta(s) de A, quer 0", n)
		}
		n, err = q.ScheduleBill(ctx, sqldb.ScheduleBillParams{
			ScheduledFor: dataPg(data(2026, time.March, 9)), ID: uuid.MustParse(idA),
		})
		if err != nil {
			return err
		}
		if n != 0 {
			t.Errorf("B agendou %d conta(s) de A, quer 0", n)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("consultas como B: %v", err)
	}

	err = store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		bills, err := sqldb.New(tx).ListBillsByMonth(ctx, "2026-03")
		if err != nil {
			return err
		}
		if len(bills) != 1 {
			t.Errorf("A viu %d contas, quer 1", len(bills))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("consulta como A: %v", err)
	}
}

// TestBillsQueriesComportamento cobre R1-R3 e R6-R8 no nível das queries.
func TestBillsQueriesComportamento(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	conta := inserirConta(t, ctx, amb, userA, "Conta da A")
	contaDestino := inserirConta(t, ctx, amb, userA, "Conta destino da A")
	cartao := inserirCartao(t, ctx, amb, userA, "Cartão da A")
	categoria := inserirCategoria(t, ctx, amb, userA, "Mercado")

	// R1: entram planned, receita prevista e posted com paid_on. Saem compra
	// avulsa posted, transferência, item de cartão e conta de outro mês.
	aluguel := inserirContaBill(t, ctx, amb, userA, conta, "expense", "planned", 10000, "2026-03-10")
	receita := inserirContaBill(t, ctx, amb, userA, conta, "income", "planned", 50000, "2026-03-20")
	paga := inserirContaBill(t, ctx, amb, userA, conta, "expense", "posted", 7000, "2026-03-12")
	if _, err := amb.pool.Exec(ctx,
		"update app.transactions set paid_on = '2026-03-12' where id = $1", paga); err != nil {
		t.Fatalf("marcar paid_on: %v", err)
	}
	inserirContaBill(t, ctx, amb, userA, conta, "expense", "posted", 3000, "2026-03-11")
	inserirContaBill(t, ctx, amb, userA, conta, "expense", "planned", 4000, "2026-02-10")
	inserirContaBill(t, ctx, amb, userA, conta, "expense", "planned", 4000, "2026-04-10")
	if _, err := amb.pool.Exec(ctx, `
		insert into app.transactions (user_id, account_id, transfer_account_id, kind, status, amount, occurred_on, competencia)
		values ($1, $2, $3, 'transfer', 'planned', 1000, '2026-03-05', '2026-03')`, userA, conta, contaDestino); err != nil {
		t.Fatalf("inserir transferência: %v", err)
	}
	var cartaoPlanned string
	if err := amb.pool.QueryRow(ctx, `
		insert into app.transactions (user_id, card_id, category_id, kind, status, amount, occurred_on, competencia)
		values ($1, $2, $3, 'expense', 'planned', 9000, '2026-03-15', '2026-03') returning id`,
		userA, cartao, categoria).Scan(&cartaoPlanned); err != nil {
		t.Fatalf("inserir compra planned no cartão: %v", err)
	}

	pool := abrirApp(t, ctx, amb)

	err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		bills, err := q.ListBillsByMonth(ctx, "2026-03")
		if err != nil {
			return err
		}
		ids := make([]string, 0, len(bills))
		for _, b := range bills {
			ids = append(ids, b.ID.String())
		}
		if len(bills) != 3 {
			t.Errorf("R1/R3: listou %d contas (%v), quer 3", len(bills), ids)
		}

		// R6: paga uma vez e não paga de novo.
		n, err := q.PayBill(ctx, sqldb.PayBillParams{
			PaidOn: dataPg(data(2026, time.March, 12)), Amount: 10300, LateCharges: 300, ID: uuid.MustParse(aluguel),
		})
		if err != nil {
			return err
		}
		if n != 1 {
			t.Errorf("PayBill casou %d linhas, quer 1", n)
		}
		n, err = q.PayBill(ctx, sqldb.PayBillParams{
			PaidOn: dataPg(data(2026, time.March, 12)), Amount: 10300, LateCharges: 300, ID: uuid.MustParse(aluguel),
		})
		if err != nil {
			return err
		}
		if n != 0 {
			t.Errorf("PayBill pagou duas vezes")
		}

		// R6/R1: item de cartão e posted nunca pagam por aqui.
		n, err = q.PayBill(ctx, sqldb.PayBillParams{
			PaidOn: dataPg(data(2026, time.March, 12)), Amount: 9000, LateCharges: 0, ID: uuid.MustParse(cartaoPlanned),
		})
		if err != nil {
			return err
		}
		if n != 0 {
			t.Errorf("PayBill aceitou compra de cartão")
		}

		// R7: agenda só planned sem cartão.
		n, err = q.ScheduleBill(ctx, sqldb.ScheduleBillParams{
			ScheduledFor: dataPg(data(2026, time.March, 19)), ID: uuid.MustParse(receita),
		})
		if err != nil {
			return err
		}
		if n != 1 {
			t.Errorf("ScheduleBill casou %d linhas, quer 1", n)
		}
		n, err = q.ScheduleBill(ctx, sqldb.ScheduleBillParams{
			ScheduledFor: dataPg(data(2026, time.March, 19)), ID: uuid.MustParse(cartaoPlanned),
		})
		if err != nil {
			return err
		}
		if n != 0 {
			t.Errorf("ScheduleBill aceitou compra de cartão")
		}
		n, err = q.UnscheduleBill(ctx, uuid.MustParse(receita))
		if err != nil {
			return err
		}
		if n != 1 {
			t.Errorf("UnscheduleBill casou %d linhas, quer 1", n)
		}

		// R8: encargos só em planned.
		n, err = q.SetBillCharges(ctx, sqldb.SetBillChargesParams{
			LateFeeBp: 200, InterestMonthBp: 100, ID: uuid.MustParse(receita),
		})
		if err != nil {
			return err
		}
		if n != 1 {
			t.Errorf("SetBillCharges casou %d linhas, quer 1", n)
		}
		n, err = q.SetBillCharges(ctx, sqldb.SetBillChargesParams{
			LateFeeBp: 200, InterestMonthBp: 100, ID: uuid.MustParse(aluguel),
		})
		if err != nil {
			return err
		}
		if n != 0 {
			t.Errorf("SetBillCharges aceitou conta paga")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("queries de contas: %v", err)
	}

	var status, paidOn, scheduled string
	var amount, late int64
	if err := amb.pool.QueryRow(ctx, `
		select status, to_char(paid_on, 'YYYY-MM-DD'), amount, late_charges
		from app.transactions where id = $1`, aluguel).Scan(&status, &paidOn, &amount, &late); err != nil {
		t.Fatalf("conferir paga: %v", err)
	}
	if status != "posted" || paidOn != "2026-03-12" || amount != 10300 || late != 300 {
		t.Errorf("paga = %s/%s/%d/%d, quer posted/2026-03-12/10300/300", status, paidOn, amount, late)
	}
	var lateBp, interestBp int
	if err := amb.pool.QueryRow(ctx, `
		select late_fee_bp, interest_month_bp, coalesce(to_char(scheduled_for, 'YYYY-MM-DD'), '')
		from app.transactions where id = $1`, receita).Scan(&lateBp, &interestBp, &scheduled); err != nil {
		t.Fatalf("conferir receita: %v", err)
	}
	if lateBp != 200 || interestBp != 100 || scheduled != "" {
		t.Errorf("receita = %d/%d/%q, quer 200/100/\"\"", lateBp, interestBp, scheduled)
	}
}

// TestBillsFaturasDoMes prova a ListInvoicesDueInMonth: saldo, pago e filtro
// de R3.
func TestBillsFaturasDoMes(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	conta := inserirConta(t, ctx, amb, userA, "Conta da A")
	cardComSaldo := inserirCartao(t, ctx, amb, userA, "Com saldo")
	cardZerado := inserirCartao(t, ctx, amb, userA, "Zerado")
	cardPago := inserirCartao(t, ctx, amb, userA, "Pago")

	var fatura string
	if err := amb.pool.QueryRow(ctx, `
		insert into app.invoices (user_id, card_id, competencia, closing_date, due_date)
		values ($1, $2, '2026-03', '2026-03-05', '2026-03-20') returning id`, userA, cardComSaldo).Scan(&fatura); err != nil {
		t.Fatalf("inserir fatura: %v", err)
	}
	for _, c := range []string{cardZerado, cardPago} {
		if _, err := amb.pool.Exec(ctx, `
			insert into app.invoices (user_id, card_id, competencia, closing_date, due_date, status)
			values ($1, $2, '2026-03', '2026-03-05', '2026-03-25', $3)`,
			userA, c, func() string {
				if c == cardPago {
					return "paid"
				}
				return "open"
			}()); err != nil {
			t.Fatalf("inserir fatura: %v", err)
		}
	}

	if _, err := amb.pool.Exec(ctx, `
		insert into app.transactions (user_id, card_id, kind, status, amount, occurred_on, competencia, invoice_id)
		values ($1, $2, 'expense', 'posted', 3000, '2026-03-10', '2026-03', $3)`,
		userA, cardComSaldo, fatura); err != nil {
		t.Fatalf("compra: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, `
		insert into app.transactions (user_id, account_id, card_id, invoice_id, kind, status, amount, occurred_on, competencia)
		values ($1, $2, $3, $4, 'transfer', 'posted', 1000, '2026-03-15', '2026-03')`,
		userA, conta, cardComSaldo, fatura); err != nil {
		t.Fatalf("pagamento: %v", err)
	}

	pool := abrirApp(t, ctx, amb)
	err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		fats, err := sqldb.New(tx).ListInvoicesDueInMonth(ctx, "2026-03")
		if err != nil {
			return err
		}
		// A fatura com saldo e a paga entram; a zerada e aberta sai (R3).
		if len(fats) != 2 {
			t.Fatalf("R3: listou %d faturas, quer 2", len(fats))
		}
		if fats[0].ID != uuid.MustParse(fatura) || fats[0].Total != 3000 || fats[0].Pago != 1000 {
			t.Errorf("fatura = %s total=%d pago=%d, quer %s/3000/1000",
				fats[0].ID, fats[0].Total, fats[0].Pago, fatura)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("faturas do mês: %v", err)
	}
}

// TestBillsRecorrenciaEncargos prova a SetRecurrenceCharges e o RLS.
func TestBillsRecorrenciaEncargos(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	conta := inserirConta(t, ctx, amb, userA, "Conta da A")
	var rec string
	if err := amb.pool.QueryRow(ctx, `
		insert into app.recurrences (user_id, account_id, kind, amount, description, day_of_month, start_comp)
		values ($1, $2, 'expense', 50000, 'Aluguel', 10, '2026-01') returning id`,
		userA, conta).Scan(&rec); err != nil {
		t.Fatalf("inserir recorrência: %v", err)
	}

	pool := abrirApp(t, ctx, amb)
	err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		n, err := sqldb.New(tx).SetRecurrenceCharges(ctx, sqldb.SetRecurrenceChargesParams{
			LateFeeBp: 200, InterestMonthBp: 100, ID: uuid.MustParse(rec),
		})
		if err != nil {
			return err
		}
		if n != 1 {
			t.Errorf("SetRecurrenceCharges casou %d linhas, quer 1", n)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("encargos da recorrência: %v", err)
	}

	var lateBp, interestBp int
	if err := amb.pool.QueryRow(ctx,
		"select late_fee_bp, interest_month_bp from app.recurrences where id = $1", rec).
		Scan(&lateBp, &interestBp); err != nil {
		t.Fatalf("conferir recorrência: %v", err)
	}
	if lateBp != 200 || interestBp != 100 {
		t.Errorf("recorrência = %d/%d, quer 200/100", lateBp, interestBp)
	}

	err = store.WithUser(ctx, pool, userB, func(tx pgx.Tx) error {
		n, err := sqldb.New(tx).SetRecurrenceCharges(ctx, sqldb.SetRecurrenceChargesParams{
			LateFeeBp: 0, InterestMonthBp: 0, ID: uuid.MustParse(rec),
		})
		if err != nil {
			return err
		}
		if n != 0 {
			t.Errorf("B alterou %d recorrência(s) de A, quer 0", n)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("RLS da recorrência: %v", err)
	}
}
