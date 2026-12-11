package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// hojeAgenda fixa "hoje" para agendamento e encargos (America/Sao_Paulo).
var hojeAgenda = time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC)

// statusDoMes procura o item da conta no calendário da competência.
func statusDoMes(t *testing.T, ctx context.Context, amb *ambiente, competencia, id string) (string, *time.Time) {
	t.Helper()
	svc := app.NovoContasServiceComRelogio(amb.app, func() time.Time { return hojeAgenda })
	m, err := svc.Mes(ctx, userA, competencia)
	if err != nil {
		t.Fatalf("mes %s: %v", competencia, err)
	}
	for _, it := range m.Itens {
		if it.ID.String() == id {
			return it.Status, it.AgendadoPara
		}
	}
	t.Fatalf("conta %s não apareceu em %s", id, competencia)
	return "", nil
}

func dataAgenda(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		t.Fatalf("data %q: %v", s, err)
	}
	return d
}

func TestContasAgendar(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoContasServiceComRelogio(amb.app, func() time.Time { return hojeAgenda })
	conta := criarConta(t, ctx, amb, "Corrente")
	cartao, _ := criarCartao(t, ctx, amb, "Nubank")

	t.Run("agendar amanhã fica agendado no mês", func(t *testing.T) {
		bill := inserirConta(t, ctx, amb, userA, conta, "", "expense", 10000, "2026-03-20", 0, 0)
		if err := svc.Agendar(ctx, userA, mustUUID(t, bill), dataAgenda(t, "2026-03-16")); err != nil {
			t.Fatalf("agendar: %v", err)
		}
		status, agendado := statusDoMes(t, ctx, amb, "2026-03", bill)
		if status != "agendado" || agendado == nil || agendado.Format("2006-01-02") != "2026-03-16" {
			t.Fatalf("status/agendado = %s/%v, quer agendado/2026-03-16", status, agendado)
		}
	})

	t.Run("agendar ontem é 400", func(t *testing.T) {
		bill := inserirConta(t, ctx, amb, userA, conta, "", "expense", 10000, "2026-03-20", 0, 0)
		if err := svc.Agendar(ctx, userA, mustUUID(t, bill), dataAgenda(t, "2026-03-14")); !errors.Is(err, app.ErrCampoInvalido) {
			t.Fatalf("ontem = %v, quer ErrCampoInvalido", err)
		}
	})

	t.Run("agendar conta paga é 409", func(t *testing.T) {
		bill := inserirConta(t, ctx, amb, userA, conta, "", "expense", 10000, "2026-03-20", 0, 0)
		if _, err := svc.Pagar(ctx, userA, mustUUID(t, bill), dataAgenda(t, "2026-03-15"), nil); err != nil {
			t.Fatalf("pagar: %v", err)
		}
		if err := svc.Agendar(ctx, userA, mustUUID(t, bill), dataAgenda(t, "2026-03-16")); !errors.Is(err, app.ErrConflito) {
			t.Fatalf("paga = %v, quer ErrConflito", err)
		}
	})

	t.Run("agendar conta de cartão é 409", func(t *testing.T) {
		bill := inserirConta(t, ctx, amb, userA, "", cartao, "expense", 10000, "2026-03-20", 0, 0)
		if err := svc.Agendar(ctx, userA, mustUUID(t, bill), dataAgenda(t, "2026-03-16")); !errors.Is(err, app.ErrConflito) {
			t.Fatalf("cartão = %v, quer ErrConflito", err)
		}
	})

	t.Run("desagendar é idempotente", func(t *testing.T) {
		bill := inserirConta(t, ctx, amb, userA, conta, "", "expense", 10000, "2026-03-20", 0, 0)
		if err := svc.Agendar(ctx, userA, mustUUID(t, bill), dataAgenda(t, "2026-03-16")); err != nil {
			t.Fatalf("agendar: %v", err)
		}
		for i := 0; i < 2; i++ {
			if err := svc.Desagendar(ctx, userA, mustUUID(t, bill)); err != nil {
				t.Fatalf("desagendar %d: %v", i, err)
			}
		}
		status, _ := statusDoMes(t, ctx, amb, "2026-03", bill)
		if status != "pendente" {
			t.Fatalf("status = %s, quer pendente", status)
		}
	})
}

func TestContasEncargos(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	svc := app.NovoContasServiceComRelogio(amb.app, func() time.Time { return hojeAgenda })
	conta := criarConta(t, ctx, amb, "Corrente")

	t.Run("limites de R8", func(t *testing.T) {
		bill := inserirConta(t, ctx, amb, userA, conta, "", "expense", 10000, "2026-03-20", 0, 0)
		if err := svc.DefinirEncargos(ctx, userA, mustUUID(t, bill), 2001, 0); !errors.Is(err, app.ErrCampoInvalido) {
			t.Fatalf("multa 2001 = %v, quer ErrCampoInvalido", err)
		}
		if err := svc.DefinirEncargos(ctx, userA, mustUUID(t, bill), 0, 1001); !errors.Is(err, app.ErrCampoInvalido) {
			t.Fatalf("juros 1001 = %v, quer ErrCampoInvalido", err)
		}
	})

	t.Run("no teto é aceito e aparece no mês", func(t *testing.T) {
		bill := inserirConta(t, ctx, amb, userA, conta, "", "expense", 10000, "2026-02-10", 0, 0)
		if err := svc.DefinirEncargos(ctx, userA, mustUUID(t, bill), 2000, 1000); err != nil {
			t.Fatalf("encargos: %v", err)
		}
		m, err := svc.Mes(ctx, userA, "2026-02")
		if err != nil {
			t.Fatalf("mes: %v", err)
		}
		for _, it := range m.Itens {
			if it.ID.String() != bill {
				continue
			}
			// 33 dias de atraso em 10/02: multa 20% (2000) + juros 1% × 33/30 (1100)
			if it.Multa != 2000 || it.Juros != 1100 {
				t.Fatalf("multa/juros = %d/%d, quer 2000/1100", it.Multa, it.Juros)
			}
			return
		}
		t.Fatalf("conta não apareceu no mês")
	})

	t.Run("conta paga não aceita encargos", func(t *testing.T) {
		bill := inserirConta(t, ctx, amb, userA, conta, "", "expense", 10000, "2026-03-20", 0, 0)
		if _, err := svc.Pagar(ctx, userA, mustUUID(t, bill), dataAgenda(t, "2026-03-15"), nil); err != nil {
			t.Fatalf("pagar: %v", err)
		}
		if err := svc.DefinirEncargos(ctx, userA, mustUUID(t, bill), 100, 100); !errors.Is(err, app.ErrConflito) {
			t.Fatalf("paga = %v, quer ErrConflito", err)
		}
	})
}

// R7: a ocorrência gerada depois da mudança herda os encargos da recorrência;
// a já gerada mantém os seus.
func TestRecorrenciaEncargosHerdados(t *testing.T) {
	ctx := context.Background()
	amb := subirPostgres(t, ctx)
	recSvc := amb.recorrencias(hojeRec)
	conta := parseUUID(t, criarConta(t, ctx, amb, "Conta"))
	fim := "2026-03"
	rec, err := recSvc.CriarRecorrencia(ctx, userA, entradaRec(conta, "2026-03", &fim, 5))
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	if err := recSvc.DefinirEncargos(ctx, userA, rec.ID, 200, 100); err != nil {
		t.Fatalf("definir encargos da recorrência: %v", err)
	}
	if err := recSvc.DefinirEncargos(ctx, userA, rec.ID, 2001, 0); !errors.Is(err, app.ErrCampoInvalido) {
		t.Fatalf("limite = %v, quer ErrCampoInvalido", err)
	}

	novoFim := "2026-04"
	if _, err := recSvc.EditarRecorrencia(ctx, userA, rec.ID, app.RecorrenciaEdicao{FimCompetencia: &novoFim}); err != nil {
		t.Fatalf("estender: %v", err)
	}
	if _, err := recSvc.GerarOcorrencias(ctx, userA, rec.ID); err != nil {
		t.Fatalf("gerar: %v", err)
	}

	encargosDe := func(comp string) (int32, int32) {
		t.Helper()
		var multa, juros int32
		err := amb.super.QueryRow(ctx, `
			select late_fee_bp, interest_month_bp from app.transactions
			 where recurrence_id = $1 and competencia = $2 and deleted_at is null`,
			rec.ID, comp).Scan(&multa, &juros)
		if err != nil {
			t.Fatalf("encargos de %s: %v", comp, err)
		}
		return multa, juros
	}
	if m, j := encargosDe("2026-04"); m != 200 || j != 100 {
		t.Fatalf("abril = %d/%d, quer 200/100 (herdou)", m, j)
	}
	if m, j := encargosDe("2026-03"); m != 0 || j != 0 {
		t.Fatalf("março = %d/%d, quer 0/0 (não muda o já gerado)", m, j)
	}
}
