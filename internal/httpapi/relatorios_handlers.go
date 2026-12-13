package httpapi

import (
	"net/http"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// GetCashFlowReport devolve a projeção de caixa (HX9-02). O handler só traduz:
// o `user_id` vem do contexto e a conta fica no serviço.
func (s *Server) GetCashFlowReport(w http.ResponseWriter, r *http.Request, params GetCashFlowReportParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.relatorios == nil {
		notImplemented(w)
		return
	}
	meses := 3
	if params.Months != nil {
		meses = int(*params.Months)
	}

	fluxo, err := s.relatorios.FluxoProjetado(r.Context(), userID, meses)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, fluxoParaContrato(*fluxo))
}

func fluxoParaContrato(f app.FluxoProjetado) CashFlowReport {
	dto := CashFlowReport{
		SaldoInicial: Cents(f.SaldoInicial),
		Months:       make([]CashFlowMonth, 0, len(f.Meses)),
	}
	for _, m := range f.Meses {
		dto.Months = append(dto.Months, CashFlowMonth{
			Competencia: Competencia(m.Competencia.String()),
			Entradas:    Cents(m.Entradas),
			SaidasConta: Cents(m.SaidasConta),
			Faturas:     Cents(m.Faturas),
			SaldoFinal:  Cents(m.SaldoFinal),
		})
	}
	return dto
}
