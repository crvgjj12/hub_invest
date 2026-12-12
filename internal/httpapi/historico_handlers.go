package httpapi

import (
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Handlers do histórico (HX12-07): linha do tempo e resumo do mês.

// GetHistoryTimeline devolve os meses com movimento no intervalo pedido.
func (s *Server) GetHistoryTimeline(w http.ResponseWriter, r *http.Request, params GetHistoryTimelineParams) {
	userID, ok := s.sujeitoDeHistorico(w, r)
	if !ok {
		return
	}
	meses, err := s.historico.LinhaDoTempo(r.Context(), userID, string(params.From), string(params.To),
		uuidOpcional(params.AccountId), uuidOpcional(params.CardId))
	if err != nil {
		responderErroDeHistorico(w, err)
		return
	}
	saida := HistoryTimeline{Months: make([]HistoryMonth, 0, len(meses))}
	for _, m := range meses {
		saida.Months = append(saida.Months, HistoryMonth{
			Competencia:   Competencia(m.Competencia),
			Receitas:      m.Receitas,
			Despesas:      m.Despesas,
			Saldo:         m.Saldo,
			TopCategorias: categoriasParaContrato(m.TopCategorias),
		})
	}
	writeJSON(w, http.StatusOK, saida)
}

// GetMonthSummary devolve o resumo, a comparação e os insights de um mês.
func (s *Server) GetMonthSummary(w http.ResponseWriter, r *http.Request, competencia Competencia) {
	userID, ok := s.sujeitoDeHistorico(w, r)
	if !ok {
		return
	}
	resumo, err := s.historico.ResumoDoMes(r.Context(), userID, string(competencia))
	if err != nil {
		responderErroDeHistorico(w, err)
		return
	}
	insights := make([]HistoryInsight, 0, len(resumo.Insights))
	for _, i := range resumo.Insights {
		tipo := HistoryInsightTipo(i.Tipo)
		insights = append(insights, HistoryInsight{Code: i.Code, Texto: i.Texto, Tipo: &tipo})
	}
	writeJSON(w, http.StatusOK, MonthSummary{
		Competencia: Competencia(resumo.Competencia),
		Receitas:    resumo.Receitas,
		Despesas:    resumo.Despesas,
		Sobra:       resumo.Sobra,
		ComparacaoMesAnterior: MonthComparison{
			ReceitasBp: resumo.Comparacao.ReceitasBp,
			DespesasBp: resumo.Comparacao.DespesasBp,
		},
		Media3Meses: MonthAverage{
			Receitas: resumo.Media.Receitas,
			Despesas: resumo.Media.Despesas,
		},
		PorCategoria: categoriasParaContrato(resumo.PorCategoria),
		Insights:     insights,
	})
}

func (s *Server) sujeitoDeHistorico(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return "", false
	}
	if s.historico == nil {
		notImplemented(w)
		return "", false
	}
	return userID, true
}

// responderErroDeHistorico usa só mensagens fixas (R8).
func responderErroDeHistorico(w http.ResponseWriter, err error) {
	if errors.Is(err, app.ErrCampoInvalido) {
		WriteError(w, http.StatusBadRequest, "campo_invalido", "competência deve ser AAAA-MM")
		return
	}
	WriteError(w, http.StatusInternalServerError, "erro_interno", "não foi possível calcular o histórico")
}

func categoriasParaContrato(itens []app.TotalCategoria) []CategoryTotal {
	saida := make([]CategoryTotal, 0, len(itens))
	for _, c := range itens {
		saida = append(saida, CategoryTotal{
			CategoryId: Uuid(c.ID),
			Name:       c.Nome,
			Color:      c.Cor,
			Amount:     Cents(c.Valor),
		})
	}
	return saida
}

// uuidOpcionalPonteiro converte o parâmetro opcional do contrato.
func uuidOpcional(id *Uuid) *uuid.UUID {
	if id == nil {
		return nil
	}
	v := uuid.UUID(*id)
	return &v
}
