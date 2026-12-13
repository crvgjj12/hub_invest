package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// dashboardFalso é o dublê do serviço do resumo do mês.
type dashboardFalso struct {
	resumo     *app.ResumoDashboard
	erro       error
	ultimoUser string
	competenc  string
}

func (d *dashboardFalso) Resumo(ctx context.Context, userID, competencia string) (*app.ResumoDashboard, error) {
	d.ultimoUser = userID
	d.competenc = competencia
	return d.resumo, d.erro
}

func servidorComDashboard(t *testing.T, svc httpapi.ServicoDeDashboard, autenticado bool) (http.Handler, string) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)
	var token string
	if autenticado {
		token = amb.token(t, subA, "aal2", time.Now())
	}
	op := httpapi.Opcoes{Auth: amb.cfg(t, true)}
	return httpapi.NewHandler(httpapi.New().ComDashboard(svc), op), token
}

func TestDashboardResponde200ComOsBlocos(t *testing.T) {
	pct := 39.0196
	svc := &dashboardFalso{resumo: &app.ResumoDashboard{
		Competencia:            "2026-03",
		Realizado:              app.TotaisResumo{Income: 500000, Expense: 160000, Refund: 20000, Net: 360000},
		Previsto:               app.TotaisResumo{Income: 10000, Expense: 39000, Net: -29000},
		PercentualComprometido: &pct,
		Salario:                510000,
		Categorias: []app.CategoriaResumo{{
			CategoriaID: uuid.New(), Nome: "Mercado", Amount: 160000,
		}},
		Cartoes: []app.ResumoCartao{{
			CartaoID: uuid.New(), Nome: "Cartão", Limite: 100000, Disponivel: 60000,
		}},
		Contas: []app.ResumoConta{{
			ContaID: uuid.New(), Nome: "Corrente", Saldo: 360000,
		}},
		Faturas: []app.Fatura{{
			ID: uuid.New(), CartaoID: uuid.New(), Competencia: "2026-03", Status: "closed",
			Fechamento: time.Date(2026, 2, 20, 0, 0, 0, 0, time.UTC),
			Vencimento: time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC),
			Total:      40000, EmAberto: 40000,
		}},
	}}
	h, token := servidorComDashboard(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/dashboard?competencia=2026-03", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	var dto httpapi.Dashboard
	if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
		t.Fatalf("json: %v", err)
	}
	if dto.Competencia != "2026-03" {
		t.Fatalf("competência = %q", dto.Competencia)
	}
	if dto.Realized.Income != 500000 || dto.Realized.Expense != 160000 || dto.Realized.Net != 360000 {
		t.Fatalf("realizado = %+v", dto.Realized)
	}
	if dto.Planned.Net != -29000 {
		t.Fatalf("previsto = %+v", dto.Planned)
	}
	if dto.Salary == nil || *dto.Salary != 510000 {
		t.Fatalf("salário = %v", dto.Salary)
	}
	if dto.CommittedPercent == nil || *dto.CommittedPercent <= 0 {
		t.Fatalf("percentual = %v", dto.CommittedPercent)
	}
	if len(dto.CategoryTotals) != 1 || dto.CategoryTotals[0].Amount != 160000 {
		t.Fatalf("categorias = %+v", dto.CategoryTotals)
	}
	if len(dto.Cards) != 1 || dto.Cards[0].AvailableLimit != 60000 {
		t.Fatalf("cartões = %+v", dto.Cards)
	}
	if len(dto.Accounts) != 1 || dto.Accounts[0].Balance != 360000 {
		t.Fatalf("contas = %+v", dto.Accounts)
	}
	if len(dto.Invoices) != 1 || dto.Invoices[0].Total != 40000 {
		t.Fatalf("faturas = %+v", dto.Invoices)
	}
	if svc.ultimoUser != subA || svc.competenc != "2026-03" {
		t.Fatalf("serviço recebeu user=%q comp=%q", svc.ultimoUser, svc.competenc)
	}
}

func TestDashboardSemCompetenciaEh400(t *testing.T) {
	svc := &dashboardFalso{erro: fmt.Errorf("%w: competencia deve ser YYYY-MM", app.ErrCampoInvalido)}
	h, token := servidorComDashboard(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/dashboard", token, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
}

func TestDashboardSemTokenEh401(t *testing.T) {
	h, _ := servidorComDashboard(t, &dashboardFalso{}, false)

	rec := fazer(t, h, http.MethodGet, "/api/v1/dashboard?competencia=2026-03", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401", rec.Code)
	}
}
