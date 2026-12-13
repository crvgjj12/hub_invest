package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

type historicoFalso struct {
	erro error
}

func (h *historicoFalso) LinhaDoTempo(_ context.Context, _ string, de, ate string, _ *uuid.UUID, _ *uuid.UUID) ([]app.MesHistorico, error) {
	if h.erro != nil {
		return nil, h.erro
	}
	return []app.MesHistorico{{
		Competencia: de, Receitas: 500000, Despesas: 200000, Saldo: 300000,
		TopCategorias: []app.TotalCategoria{{ID: uuid.New(), Valor: 200000}},
	}}, nil
}

func (h *historicoFalso) ResumoDoMes(_ context.Context, _ string, competencia string) (*app.ResumoMes, error) {
	if h.erro != nil {
		return nil, h.erro
	}
	return &app.ResumoMes{
		Competencia: competencia, Receitas: 500000, Despesas: 200000, Sobra: 300000,
		Comparacao: app.Comparacao{DespesasBp: -500},
		Media:      app.MediaMeses{Receitas: 400000, Despesas: 100000},
		Insights:   []app.Insight{},
	}, nil
}

func TestHistoricoHTTP(t *testing.T) {
	amb := novoAmbienteAuthLog(t)
	token := amb.token(t, subA, "aal2", time.Now())
	h := httpapi.NewHandler(
		httpapi.NewComServicos(&contaFalsa{}, &categoriaFalsa{}).ComHistorico(&historicoFalso{}),
		httpapi.Opcoes{Auth: amb.cfg(t, true)},
	)

	rec := fazer(t, h, http.MethodGet, "/api/v1/history/months?from=2026-01&to=2026-03", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("linha do tempo = %d: %s", rec.Code, rec.Body)
	}
	var linha httpapi.HistoryTimeline
	if err := json.Unmarshal(rec.Body.Bytes(), &linha); err != nil {
		t.Fatal(err)
	}
	if len(linha.Months) != 1 || linha.Months[0].Competencia != "2026-01" || linha.Months[0].Saldo != 300000 {
		t.Errorf("linha = %+v", linha.Months)
	}

	rec = fazer(t, h, http.MethodGet, "/api/v1/history/months/2026-03/summary", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("resumo = %d: %s", rec.Code, rec.Body)
	}
	var resumo httpapi.MonthSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &resumo); err != nil {
		t.Fatal(err)
	}
	if resumo.Sobra != 300000 || resumo.ComparacaoMesAnterior.DespesasBp != -500 {
		t.Errorf("resumo = %+v", resumo)
	}
	if len(resumo.Insights) != 0 {
		t.Errorf("insights = %+v, quer lista vazia", resumo.Insights)
	}
	// O contrato pede a lista presente: [] e nunca null.
	if !strings.Contains(rec.Body.String(), `"insights":[]`) {
		t.Errorf("JSON sem insights vazio: %s", rec.Body)
	}

	// Competência inválida vira 400 com mensagem fixa.
	h400 := httpapi.NewHandler(
		httpapi.NewComServicos(&contaFalsa{}, &categoriaFalsa{}).ComHistorico(&historicoFalso{erro: app.ErrCampoInvalido}),
		httpapi.Opcoes{Auth: amb.cfg(t, true)},
	)
	rec = fazer(t, h400, http.MethodGet, "/api/v1/history/months/2026-03/summary", token, "")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("competência inválida = %d, quer 400: %s", rec.Code, rec.Body)
	}

	// Serviço desligado responde 501, não finge sucesso.
	h501 := httpapi.NewHandler(
		httpapi.NewComServicos(&contaFalsa{}, &categoriaFalsa{}),
		httpapi.Opcoes{Auth: amb.cfg(t, true)},
	)
	rec = fazer(t, h501, http.MethodGet, "/api/v1/history/months?from=2026-01&to=2026-03", token, "")
	if rec.Code != http.StatusNotImplemented {
		t.Errorf("sem serviço = %d, quer 501", rec.Code)
	}
}
