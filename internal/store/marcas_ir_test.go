package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/crvgjj12/hub_invest/internal/store"
	"github.com/crvgjj12/hub_invest/internal/store/sqldb"
)

// uuidDeTexto converte o id semeado em uuid.UUID para os parametros do sqlc.
func uuidDeTexto(t *testing.T, s string) uuid.UUID {
	t.Helper()
	id, err := uuid.Parse(s)
	if err != nil {
		t.Fatalf("uuid %q: %v", s, err)
	}
	return id
}

func ptr(s string) *string { return &s }

// HX11-01: marcas de Imposto de Renda. Prova a tabela (RLS, FK composta, LGPD)
// e as consultas do relatorio (I2 a I8) rodando como hub_app.

// inserirCategoriaIR cria categoria de despesa; pai nil = raiz.
func inserirCategoriaIR(t *testing.T, ctx context.Context, amb *ambiente, userID, nome string, pai *string) string {
	t.Helper()
	var id string
	if err := amb.pool.QueryRow(ctx, `
		insert into app.categories (user_id, parent_id, name, kind, nature)
		values ($1, $2, $3, 'expense', 'variable') returning id`,
		userID, pai, nome).Scan(&id); err != nil {
		t.Fatalf("inserir categoria %s: %v", nome, err)
	}
	return id
}

func marcarCategoriaIR(t *testing.T, ctx context.Context, amb *ambiente, userID, categoria, grupo string) {
	t.Helper()
	if _, err := amb.pool.Exec(ctx, `
		insert into app.tax_category_marks (user_id, category_id, tax_group)
		values ($1, $2, $3)`, userID, categoria, grupo); err != nil {
		t.Fatalf("marcar categoria: %v", err)
	}
}

// inserirLancamentoIR cria lancamento na conta; categoria nil = dividido.
func inserirLancamentoIR(t *testing.T, ctx context.Context, amb *ambiente, userID, conta, categoria string, kind, status string, valor int64, ocorrido string) string {
	t.Helper()
	var cat any
	if categoria != "" {
		cat = categoria
	}
	var id string
	if err := amb.pool.QueryRow(ctx, `
		insert into app.transactions (user_id, account_id, category_id, kind, status, amount, description, occurred_on, competencia)
		values ($1, $2, $3, $4, $5, $6, 'Teste', $7::date, substr($7::text, 1, 7))
		returning id`, userID, conta, cat, kind, status, valor, ocorrido).Scan(&id); err != nil {
		t.Fatalf("inserir lancamento: %v", err)
	}
	return id
}

func somarLancamentos(linhas []sqldb.LancamentosDedutiveisRow) map[string]int64 {
	soma := map[string]int64{}
	for _, l := range linhas {
		if l.TaxGroup.Valid {
			soma[l.TaxGroup.String] += l.Amount
		}
	}
	return soma
}

// TestMarcasIRRLSDoisUsuarios: B nao le nem grava marca de A, nem marca a
// categoria ou o lancamento de A (FK composta).
func TestMarcasIRRLSDoisUsuarios(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	categoriaA := inserirCategoriaIR(t, ctx, amb, userA, "Saude", nil)
	categoriaB := inserirCategoriaIR(t, ctx, amb, userB, "Saude", nil)
	marcarCategoriaIR(t, ctx, amb, userA, categoriaA, "health")
	marcarCategoriaIR(t, ctx, amb, userB, categoriaB, "education")

	contaA := inserirConta(t, ctx, amb, userA, "Corrente")
	lancamentoA := inserirLancamentoIR(t, ctx, amb, userA, contaA, categoriaA, "expense", "posted", 5000, "2026-03-10")
	if _, err := amb.pool.Exec(ctx, `
		insert into app.tax_documents (user_id, transaction_id, tax_year)
		values ($1, $2, 2026)`, userA, lancamentoA); err != nil {
		t.Fatalf("semear documento: %v", err)
	}

	pool := abrirApp(t, ctx, amb)
	err := store.WithUser(ctx, pool, userB, func(tx pgx.Tx) error {
		q := sqldb.New(tx)

		marcas, err := q.ListarMarcasCategoriaIR(ctx)
		if err != nil {
			return err
		}
		if len(marcas) != 1 || marcas[0].TaxGroup != "education" {
			t.Fatalf("B viu %+v; quer so a marca de B", marcas)
		}

		if _, err := q.LerDocumentoIR(ctx, uuidDeTexto(t, lancamentoA)); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("B leu documento de A: err = %v", err)
		}

		// Apagar marca de A como B: RLS deixa 0 linhas.
		apagadas, err := q.ApagarMarcaCategoriaIR(ctx, uuidDeTexto(t, categoriaA))
		if err != nil {
			return err
		}
		if apagadas != 0 {
			t.Fatalf("B apagou %d marca(s) de A", apagadas)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("consulta: %v", err)
	}

	// Gravar marca com categoria de A bate na FK composta (transacao propria: o
	// erro aborta a transacao).
	err = store.WithUser(ctx, pool, userB, func(tx pgx.Tx) error {
		return sqldb.New(tx).GravarMarcaCategoriaIR(ctx, sqldb.GravarMarcaCategoriaIRParams{
			UserID:     uuidDeTexto(t, userB),
			CategoryID: uuidDeTexto(t, categoriaA),
			TaxGroup:   "health",
		})
	})
	exigirCodigoPg(t, err, "23503")

	err = store.WithUser(ctx, pool, userB, func(tx pgx.Tx) error {
		return sqldb.New(tx).GravarDocumentoIR(ctx, sqldb.GravarDocumentoIRParams{
			UserID:        uuidDeTexto(t, userB),
			TransactionID: uuidDeTexto(t, lancamentoA),
			TaxYear:       2026,
		})
	})
	exigirCodigoPg(t, err, "23503")

	if n := contarDoUsuario(t, ctx, amb, "tax_category_marks", userA); n != 1 {
		t.Fatalf("marca de A sumiu: %d", n)
	}
}

// TestLancamentosDedutiveisRegras cobre I2 a I5: heranca, filha `none`,
// categoria sem marca, dividido, estorno, planned/apagado e o limite do ano.
func TestLancamentosDedutiveisRegras(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	conta := inserirConta(t, ctx, amb, userA, "Corrente")
	saude := inserirCategoriaIR(t, ctx, amb, userA, "Saude", nil)
	marcarCategoriaIR(t, ctx, amb, userA, saude, "health")
	filha := inserirCategoriaIR(t, ctx, amb, userA, "Plano de saude", ptr(saude))
	neta := inserirCategoriaIR(t, ctx, amb, userA, "Dentista", ptr(filha))
	nenhuma := inserirCategoriaIR(t, ctx, amb, userA, "Academia", ptr(saude))
	marcarCategoriaIR(t, ctx, amb, userA, nenhuma, "none")
	educacao := inserirCategoriaIR(t, ctx, amb, userA, "Educacao", nil)
	marcarCategoriaIR(t, ctx, amb, userA, educacao, "education")
	semMarca := inserirCategoriaIR(t, ctx, amb, userA, "Mercado", nil)

	inserirLancamentoIR(t, ctx, amb, userA, conta, saude, "expense", "posted", 10000, "2026-03-10")
	inserirLancamentoIR(t, ctx, amb, userA, conta, filha, "expense", "posted", 4000, "2026-03-11")
	inserirLancamentoIR(t, ctx, amb, userA, conta, neta, "expense", "posted", 2000, "2026-03-12")
	inserirLancamentoIR(t, ctx, amb, userA, conta, nenhuma, "expense", "posted", 5000, "2026-03-13")
	inserirLancamentoIR(t, ctx, amb, userA, conta, semMarca, "expense", "posted", 7000, "2026-03-14")

	// Dividido 60/40: so a parte da categoria marcada conta.
	dividido := inserirLancamentoIR(t, ctx, amb, userA, conta, "", "expense", "posted", 10000, "2026-03-15")
	for _, p := range []struct {
		categoria string
		valor     int64
	}{{educacao, 6000}, {semMarca, 4000}} {
		if _, err := amb.pool.Exec(ctx, `
			insert into app.transaction_splits (transaction_id, user_id, category_id, amount)
			values ($1, $2, $3, $4)`, dividido, userA, p.categoria, p.valor); err != nil {
			t.Fatalf("semear divisao: %v", err)
		}
	}

	inserirLancamentoIR(t, ctx, amb, userA, conta, saude, "refund", "posted", 1000, "2026-04-01")
	inserirLancamentoIR(t, ctx, amb, userA, conta, saude, "expense", "planned", 9999, "2026-05-01")
	apagado := inserirLancamentoIR(t, ctx, amb, userA, conta, saude, "expense", "posted", 8888, "2026-05-02")
	if _, err := amb.pool.Exec(ctx, `update app.transactions set deleted_at = now() where id = $1`, apagado); err != nil {
		t.Fatalf("apagar lancamento: %v", err)
	}
	inserirLancamentoIR(t, ctx, amb, userA, conta, educacao, "expense", "posted", 400, "2026-01-01")
	inserirLancamentoIR(t, ctx, amb, userA, conta, educacao, "expense", "posted", 200, "2026-12-31")
	inserirLancamentoIR(t, ctx, amb, userA, conta, educacao, "expense", "posted", 300, "2027-01-01")

	pool := abrirApp(t, ctx, amb)
	err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		linhas, err := sqldb.New(tx).LancamentosDedutiveis(ctx, sqldb.LancamentosDedutiveisParams{
			De:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			Ate: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
		})
		if err != nil {
			return err
		}
		soma := somarLancamentos(linhas)
		// health: 10000 + 4000 (filha) + 2000 (neta herda) - 1000 (estorno).
		if soma["health"] != 15000 {
			t.Fatalf("health = %d, quer 15000 (linhas %+v)", soma["health"], linhas)
		}
		// education: 6000 (parte do dividido) + 400 (01/01) + 200 (31/12).
		if soma["education"] != 6600 {
			t.Fatalf("education = %d, quer 6600", soma["education"])
		}
		if len(linhas) != 7 {
			t.Fatalf("linhas = %d, quer 7", len(linhas))
		}
		for _, l := range linhas {
			if l.Kind == "refund" && l.Amount != -1000 {
				t.Fatalf("estorno = %d, quer -1000", l.Amount)
			}
			if l.CategoryName == "Mercado" || l.CategoryName == "Academia" {
				t.Fatalf("categoria sem marca ou `none` entrou: %+v", l)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("consulta: %v", err)
	}
}

// TestDocumentosIRAnexosDoAno: documento nao soma, anexo vem sem binario e o
// recorte do ano e do dono.
func TestDocumentosIRAnexosDoAno(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	amb.migrar(t, ctx)
	amb.definirSenha(t, ctx)

	categoria := inserirCategoriaIR(t, ctx, amb, userA, "Saude", nil)
	marcarCategoriaIR(t, ctx, amb, userA, categoria, "health")
	conta := inserirConta(t, ctx, amb, userA, "Corrente")
	comAnexo := inserirLancamentoIR(t, ctx, amb, userA, conta, categoria, "expense", "posted", 30000, "2026-02-10")
	semAnexo := inserirLancamentoIR(t, ctx, amb, userA, conta, categoria, "income", "posted", 900000, "2026-02-11")
	outroAno := inserirLancamentoIR(t, ctx, amb, userA, conta, categoria, "expense", "posted", 5000, "2026-02-12")
	if _, err := amb.pool.Exec(ctx, `
		insert into app.tax_documents (user_id, transaction_id, tax_year)
		values ($1, $2, 2026), ($1, $3, 2026), ($1, $4, 2025)`,
		userA, comAnexo, semAnexo, outroAno); err != nil {
		t.Fatalf("semear documentos: %v", err)
	}
	if _, err := amb.pool.Exec(ctx, `
		insert into app.transaction_attachments (user_id, transaction_id, mime, size_bytes, sha256, content)
		values ($1, $2, 'application/pdf', 3, repeat('a', 64), 'abc')`, userA, comAnexo); err != nil {
		t.Fatalf("semear anexo: %v", err)
	}

	pool := abrirApp(t, ctx, amb)
	err := store.WithUser(ctx, pool, userA, func(tx pgx.Tx) error {
		q := sqldb.New(tx)
		docs, err := q.DocumentosDoAno(ctx, 2026)
		if err != nil {
			return err
		}
		if len(docs) != 2 {
			t.Fatalf("documentos de 2026 = %d, quer 2", len(docs))
		}

		ids := []uuid.UUID{uuidDeTexto(t, comAnexo), uuidDeTexto(t, semAnexo)}
		anexos, err := q.AnexosDeLancamentos(ctx, ids)
		if err != nil {
			return err
		}
		if len(anexos) != 1 || anexos[0].Mime != "application/pdf" || anexos[0].SizeBytes != 3 {
			t.Fatalf("anexos = %+v, quer so o PDF de 3 bytes", anexos)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("consulta: %v", err)
	}
}
