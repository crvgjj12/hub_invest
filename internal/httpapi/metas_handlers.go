package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Handlers de metas, contribuicoes e reserva de emergencia (HX6-05).
//
// O handler so traduz: o `user_id` vem do contexto e a regra (saldo, segunda
// reserva, conta de outro usuario) e do servico, que responde ErrConflito /
// ErrNaoEncontrado / ErrCampoInvalido. Corpo e formato sao conferidos aqui.

// marcosDaMeta espelha domain.marcosMeta (25/50/75/100%) para a lista.
var marcosDaMeta = []int{25, 50, 75, 100}

var passosDeArredondamento = map[int64]bool{0: true, 100: true, 500: true, 1000: true}

// ListGoals devolve as metas ativas com o mensal necessario e os marcos.
func (s *Server) ListGoals(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.metas == nil {
		notImplemented(w)
		return
	}

	metas, err := s.metas.Listar(r.Context(), userID)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	lista := GoalList{Itens: make([]GoalSummary, 0, len(metas)), Marcos: marcosDaMeta}
	for _, m := range metas {
		lista.Itens = append(lista.Itens, metaParaContrato(m))
	}
	writeJSON(w, http.StatusOK, lista)
}

// CreateGoal cria uma meta, cofrinho ou a reserva de emergencia.
func (s *Server) CreateGoal(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.metas == nil {
		notImplemented(w)
		return
	}

	var corpo GoalCreate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo invalido: "+err.Error())
		return
	}
	if !tipoDeMetaValido(string(corpo.Kind)) {
		WriteError(w, http.StatusBadRequest, "campo_invalido", "kind deve ser goal, piggy_bank ou emergency_fund")
		return
	}
	passo := int64(0)
	if corpo.RoundingStepCents != nil {
		passo = int64(*corpo.RoundingStepCents)
		if !passosDeArredondamento[passo] {
			WriteError(w, http.StatusBadRequest, "campo_invalido", "roundingStepCents deve ser 0, 100, 500 ou 1000")
			return
		}
	}

	entrada := app.MetaEntrada{
		Tipo:                string(corpo.Kind),
		Nome:                corpo.Name,
		ValorAlvo:           int64(corpo.TargetAmount),
		PassoArredondamento: passo,
	}
	if corpo.Deadline != nil {
		prazo := corpo.Deadline.Format("2006-01-02")
		entrada.Prazo = &prazo
	}
	if corpo.EmergencyMonths != nil {
		entrada.MesesReserva = corpo.EmergencyMonths
	}
	if corpo.AccountId != nil {
		id := uuid.UUID(*corpo.AccountId)
		entrada.ContaID = &id
	}

	criada, err := s.metas.Criar(r.Context(), userID, entrada)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, metaParaContrato(*criada))
}

// UpdateGoal edita uma meta; campo ausente nao muda.
func (s *Server) UpdateGoal(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.metas == nil {
		notImplemented(w)
		return
	}
	metaID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador nao e um UUID")
		return
	}

	var corpo GoalUpdate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo invalido: "+err.Error())
		return
	}

	edicao := app.MetaEdicao{Nome: corpo.Name, MesesReserva: corpo.EmergencyMonths}
	if corpo.TargetAmount != nil {
		valor := int64(*corpo.TargetAmount)
		edicao.ValorAlvo = &valor
	}
	if corpo.RoundingStepCents != nil {
		passo := int64(*corpo.RoundingStepCents)
		if !passosDeArredondamento[passo] {
			WriteError(w, http.StatusBadRequest, "campo_invalido", "roundingStepCents deve ser 0, 100, 500 ou 1000")
			return
		}
		edicao.PassoArredondamento = &passo
	}
	if corpo.Deadline != nil {
		prazo := corpo.Deadline.Format("2006-01-02")
		edicao.Prazo = &prazo
	}
	if corpo.AccountId != nil {
		conta := uuid.UUID(*corpo.AccountId)
		edicao.ContaID = &conta
	}

	atualizada, err := s.metas.Atualizar(r.Context(), userID, metaID, edicao)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, metaParaContrato(*atualizada))
}

// DeleteGoal remove (soft delete) uma meta.
func (s *Server) DeleteGoal(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.metas == nil {
		notImplemented(w)
		return
	}
	metaID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador nao e um UUID")
		return
	}
	if err := s.metas.Excluir(r.Context(), userID, metaID); err != nil {
		responderErroApp(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListGoalContributions devolve os aportes e resgates de uma meta.
func (s *Server) ListGoalContributions(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.metas == nil {
		notImplemented(w)
		return
	}
	metaID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador nao e um UUID")
		return
	}

	contribuicoes, err := s.metas.ListarContribuicoes(r.Context(), userID, metaID)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	lista := GoalContributionList{Itens: make([]GoalContribution, 0, len(contribuicoes))}
	for _, c := range contribuicoes {
		lista.Itens = append(lista.Itens, contribuicaoParaContrato(c))
	}
	writeJSON(w, http.StatusOK, lista)
}

// CreateGoalContribution grava aporte, resgate ou troco e devolve a meta
// atualizada (o contrato devolve GoalSummary, nao a contribuicao).
func (s *Server) CreateGoalContribution(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.metas == nil {
		notImplemented(w)
		return
	}
	metaID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador nao e um UUID")
		return
	}

	var corpo GoalContributionInput
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo invalido: "+err.Error())
		return
	}
	tipo := string(corpo.Kind)
	if tipo != "deposit" && tipo != "withdraw" && tipo != "rounding" {
		WriteError(w, http.StatusBadRequest, "campo_invalido", "kind deve ser deposit, withdraw ou rounding")
		return
	}

	entrada := app.ContribuicaoEntrada{
		Tipo:  tipo,
		Valor: int64(corpo.Amount),
		Data:  corpo.OccurredOn.Format("2006-01-02"),
		Nota:  corpo.Note,
	}
	if _, err := s.metas.RegistrarContribuicao(r.Context(), userID, metaID, entrada); err != nil {
		responderErroApp(w, err)
		return
	}

	atualizada, err := s.metaDepoisDaContribuicao(r.Context(), userID, metaID)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, metaParaContrato(*atualizada))
}

// metaDepoisDaContribuicao rele a meta pelo Listar: o servico devolve a
// contribuicao, e o contrato pede a meta com o valor ja somado.
func (s *Server) metaDepoisDaContribuicao(ctx context.Context, userID string, metaID uuid.UUID) (*app.Meta, error) {
	metas, err := s.metas.Listar(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range metas {
		if metas[i].ID == metaID {
			return &metas[i], nil
		}
	}
	return nil, app.ErrNaoEncontrado
}

// GetEmergencyFund devolve a reserva calculada dos ultimos 6 meses completos.
func (s *Server) GetEmergencyFund(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.metas == nil {
		notImplemented(w)
		return
	}

	reserva, err := s.metas.ObterReserva(r.Context(), userID)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, reservaParaContrato(*reserva))
}

// UpsertEmergencyFund grava os meses da reserva e devolve o calculo novo.
func (s *Server) UpsertEmergencyFund(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.metas == nil {
		notImplemented(w)
		return
	}

	var corpo EmergencyFundInput
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo invalido: "+err.Error())
		return
	}
	if corpo.EmergencyMonths < 1 || corpo.EmergencyMonths > 36 {
		WriteError(w, http.StatusBadRequest, "campo_invalido", "emergencyMonths deve ficar entre 1 e 36")
		return
	}
	var contaID *uuid.UUID
	if corpo.AccountId != nil {
		id := uuid.UUID(*corpo.AccountId)
		contaID = &id
	}

	reserva, err := s.metas.ConfigurarReserva(r.Context(), userID, corpo.EmergencyMonths, contaID)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, reservaParaContrato(*reserva))
}

// GetGoalSuggestions devolve o troco virtual (R5) e o rateio do aporte (R6).
func (s *Server) GetGoalSuggestions(w http.ResponseWriter, r *http.Request, params GetGoalSuggestionsParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessao sem sujeito")
		return
	}
	if s.metas == nil {
		notImplemented(w)
		return
	}
	competencia := string(params.Competencia)
	if !competenciaValida.MatchString(competencia) {
		WriteError(w, http.StatusBadRequest, "campo_invalido", "competencia deve ser YYYY-MM")
		return
	}

	sugestoes, err := s.metas.SugestoesMes(r.Context(), userID, competencia)
	if err != nil {
		responderErroApp(w, err)
		return
	}

	// O contrato expoe um troco por meta; com varias metas o valor e o da
	// primeira com passo (o rateio detalhado fica nos aportes sugeridos).
	var trocoPorMeta int64
	if len(sugestoes.TrocoPorMeta) > 0 {
		trocoPorMeta = sugestoes.TrocoPorMeta[0].Troco
	}
	alocacoes := make([]GoalAllocation, 0, len(sugestoes.Aportes))
	for _, a := range sugestoes.Aportes {
		alocacoes = append(alocacoes, GoalAllocation{
			GoalId:          a.MetaID,
			Name:            a.Nome,
			SuggestedAmount: a.Valor,
			Reason:          a.Motivo,
		})
	}
	writeJSON(w, http.StatusOK, GoalSuggestions{
		Competencia:      Competencia(sugestoes.Competencia),
		RoundingTotal:    sugestoes.TrocoTotal,
		RoundingPerGoal:  trocoPorMeta,
		AvailableSurplus: sugestoes.SobraDisponivel,
		Allocations:      alocacoes,
	})
}

func tipoDeMetaValido(tipo string) bool {
	return tipo == "goal" || tipo == "piggy_bank" || tipo == "emergency_fund"
}

func metaParaContrato(m app.Meta) GoalSummary {
	resumo := GoalSummary{
		Id:                m.ID,
		Kind:              GoalKind(m.Tipo),
		Name:              m.Nome,
		TargetAmount:      m.ValorAlvo,
		CurrentAmount:     m.ValorAtual,
		MonthlyRequired:   m.MensalNecessario,
		ProgressBp:        int(m.ProgressoBp),
		RoundingStepCents: GoalSummaryRoundingStepCents(m.PassoArredondamento),
		ReachedMilestones: m.Marcos,
		NextMilestone:     m.ProximoMarco,
	}
	if len(resumo.ReachedMilestones) == 0 {
		resumo.ReachedMilestones = []int{}
	}
	if m.ContaID != nil {
		resumo.AccountId = (*openapi_types.UUID)(m.ContaID)
	}
	if m.Prazo != nil {
		if data, err := time.Parse("2006-01-02", *m.Prazo); err == nil {
			resumo.Deadline = &openapi_types.Date{Time: data}
		}
	}
	return resumo
}

func contribuicaoParaContrato(c app.Contribuicao) GoalContribution {
	item := GoalContribution{
		Id:         c.ID,
		GoalId:     c.MetaID,
		Kind:       GoalContributionKind(c.Tipo),
		Amount:     c.Valor,
		OccurredOn: openapi_types.Date{Time: c.Data},
		Note:       c.Nota,
	}
	return item
}

func reservaParaContrato(v app.ReservaView) EmergencyFundView {
	// O nome do campo do dominio (Faltante) e o "deficit" do contrato.
	return EmergencyFundView{
		AverageMonthlyExpense: v.MediaMensal,
		MonthsWithData:        v.MesesComDados,
		TargetAmount:          v.ValorAlvo,
		CurrentAmount:         v.ValorAtual,
		Deficit:               v.Faltante,
		MonthlyRequired:       v.MensalNecessario,
		Goal:                  metaDeReserva(v.Meta),
	}
}

func metaDeReserva(m *app.Meta) *GoalSummary {
	if m == nil {
		return nil
	}
	resumo := metaParaContrato(*m)
	return &resumo
}
