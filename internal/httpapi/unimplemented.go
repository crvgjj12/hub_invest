package httpapi

import "net/http"

// Rotas publicadas no contrato que ainda não têm implementação nesta etapa.
//
// Respondem 501 e não tocam banco: o contrato existe para o Frontend gerar
// tipos e montar mocks, e o comportamento chega nas tarefas B05–B13.
// O middleware de autenticação responde 401 antes disso, até a B02.

func (s *Server) GetDashboard(w http.ResponseWriter, r *http.Request, params GetDashboardParams) {
	notImplemented(w)
}

func (s *Server) PreviewLegacyImport(w http.ResponseWriter, r *http.Request, params PreviewLegacyImportParams) {
	notImplemented(w)
}

func (s *Server) CommitLegacyImport(w http.ResponseWriter, r *http.Request, params CommitLegacyImportParams) {
	notImplemented(w)
}

func (s *Server) CreateInstallments(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) PreviewInstallments(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) CancelInstallments(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

// HX3 (orçamento e sazonais): contrato da HX3-00; comportamento nas HX3-01..08.
// Mês e ano gravados viram handler em orcamento_handlers.go (HX3-04).

func (s *Server) GetBudgetYear(w http.ResponseWriter, r *http.Request, params GetBudgetYearParams) {
	notImplemented(w)
}

func (s *Server) FillBudgetYear(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) GetBudgetModel503020(w http.ResponseWriter, r *http.Request, competencia Competencia) {
	notImplemented(w)
}

func (s *Server) ListSeasonalExpenses(w http.ResponseWriter, r *http.Request, params ListSeasonalExpensesParams) {
	notImplemented(w)
}

func (s *Server) CreateSeasonalExpense(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) UpdateSeasonalExpense(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) DeleteSeasonalExpense(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

// HX4 (contas a pagar e receber): contrato da HX4-00; comportamento nas HX4-01..09.

func (s *Server) ListBills(w http.ResponseWriter, r *http.Request, params ListBillsParams) {
	notImplemented(w)
}

func (s *Server) PayBill(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) ScheduleBill(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) UnscheduleBill(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) UpdateBillCharges(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) UpdateRecurrenceCharges(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

// HX6 (metas e reserva de emergência): contrato da HX6-00; comportamento nas HX6-01..08.

func (s *Server) ListGoals(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) CreateGoal(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) GetEmergencyFund(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) UpsertEmergencyFund(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) GetGoalSuggestions(w http.ResponseWriter, r *http.Request, params GetGoalSuggestionsParams) {
	notImplemented(w)
}

func (s *Server) UpdateGoal(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) DeleteGoal(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) ListGoalContributions(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) CreateGoalContribution(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

// HX12 (extratos OFX/CSV e histórico): contrato da HX12-00; comportamento nas HX12-01..09.

func (s *Server) ListImportProfiles(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) CreateImportProfile(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) UpdateImportProfile(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) DeleteImportProfile(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) PreviewImport(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) ConfirmImport(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) ListImportBatches(w http.ResponseWriter, r *http.Request, params ListImportBatchesParams) {
	notImplemented(w)
}

func (s *Server) UndoImportBatch(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) GetHistoryTimeline(w http.ResponseWriter, r *http.Request, params GetHistoryTimelineParams) {
	notImplemented(w)
}

func (s *Server) GetMonthSummary(w http.ResponseWriter, r *http.Request, competencia Competencia) {
	notImplemented(w)
}

// HX2 (regras de categorização e duplicados): contrato da HX2-00; comportamento
// nas HX2-01..04.

func (s *Server) ListCategoryRules(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) CreateCategoryRule(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) ListCategoryRuleSuggestions(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) DismissCategoryRuleSuggestion(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) UpdateCategoryRule(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) DeleteCategoryRule(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) CheckTransactionDuplicate(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

// HX1 (lançamentos+): contrato da HX1-00; comportamento nas HX1-01..06.

func (s *Server) ListCostCenters(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) CreateCostCenter(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) UpdateCostCenter(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) DeleteCostCenter(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) ListTags(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) BatchTransactions(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) ListTransactionAttachments(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) UploadTransactionAttachment(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) GetTransactionAttachment(w http.ResponseWriter, r *http.Request, id Id, attId AttachmentId) {
	notImplemented(w)
}

func (s *Server) DeleteTransactionAttachment(w http.ResponseWriter, r *http.Request, id Id, attId AttachmentId) {
	notImplemented(w)
}
