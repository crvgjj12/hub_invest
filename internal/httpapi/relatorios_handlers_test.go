package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// relatoriosFalso é o dublê do serviço de relatórios.
type relatoriosFalso struct {
	fluxo *app.FluxoProjetado
	erro  error
	meses int
}

func (r *relatoriosFalso) FluxoProjetado(_ context.Context, _ string, meses int) (*app.FluxoProjetado, error) {
	r.meses = meses
	return r.fluxo, r.erro
}

func servidorComRelatorios(t *testing.T, svc httpapi.ServicoDeRelatorios, autenticado bool) (http.Handler, string) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)
	var token string
	if autenticado {
		token = amb.token(t, subA, "aal2", time.Now())
	}
	op := httpapi.Opcoes{Auth: amb.cfg(t, true)}
	return httpapi.NewHandler(httpapi.New().ComRelatorios(svc), op), token
}

func TestRelatorioFluxoProjetadoResponde200(t *testing.T) {
	svc := &relatoriosFalso{fluxo: &app.FluxoProjetado{
		SaldoInicial: 100000,
		Meses: []domain.MesCaixa{{
			Competencia: domain.Calendar{Year: 2026, Month: time.March},
			Entradas:    50000, SaidasConta: 20000, Faturas: 15000, SaldoFinal: 115000,
		}},
	}}
	h, token := servidorComRelatorios(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/reports/cash-flow?months=6", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	if svc.meses != 6 {
		t.Fatalf("meses = %d, quer 6", svc.meses)
	}
	var corpo httpapi.CashFlowReport
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if corpo.SaldoInicial != 100000 || len(corpo.Months) != 1 {
		t.Fatalf("corpo = %+v, quer saldo 100000 e 1 mês", corpo)
	}
	if corpo.Months[0].Competencia != "2026-03" || corpo.Months[0].SaldoFinal != 115000 {
		t.Fatalf("mês = %+v", corpo.Months[0])
	}
}

// TestRelatorioFluxoProjetadoMesesForaDoPadrao: horizonte fora de 3/6/12 é erro
// do cliente (400), nunca projeção inventada.
func TestRelatorioFluxoProjetadoMesesForaDoPadrao(t *testing.T) {
	svc := &relatoriosFalso{erro: fmt.Errorf("%w: months", app.ErrCampoInvalido)}
	h, token := servidorComRelatorios(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/reports/cash-flow?months=5", token, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
	if svc.meses != 5 {
		t.Fatalf("meses = %d, quer 5", svc.meses)
	}
}

func TestRelatorioFluxoProjetadoSemSessao(t *testing.T) {
	h, _ := servidorComRelatorios(t, &relatoriosFalso{}, false)

	rec := fazer(t, h, http.MethodGet, "/api/v1/reports/cash-flow", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401", rec.Code)
	}
}
