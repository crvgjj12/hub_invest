package httpapi

import "net/http"

// Rotas publicadas no contrato que ainda não têm implementação nesta etapa.
//
// Respondem 501 e não tocam banco: o contrato existe para o Frontend gerar
// tipos e montar mocks, e o comportamento chega nas tarefas B05–B13.
// O middleware de autenticação responde 401 antes disso, até a B02.

func (s *Server) ListAccounts(w http.ResponseWriter, r *http.Request, params ListAccountsParams) {
	notImplemented(w)
}

func (s *Server) CreateAccount(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) DeleteAccount(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) GetAccount(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) UpdateAccount(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) ListCards(w http.ResponseWriter, r *http.Request, params ListCardsParams) {
	notImplemented(w)
}

func (s *Server) CreateCard(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) DeleteCard(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) GetCard(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) UpdateCard(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) GetBestPurchaseDay(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) ListInvoices(w http.ResponseWriter, r *http.Request, id Id, params ListInvoicesParams) {
	notImplemented(w)
}

func (s *Server) PayInvoice(w http.ResponseWriter, r *http.Request, id Id, competencia Competencia) {
	notImplemented(w)
}

func (s *Server) ListCategories(w http.ResponseWriter, r *http.Request, params ListCategoriesParams) {
	notImplemented(w)
}

func (s *Server) CreateCategory(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) DeleteCategory(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) GetCategory(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) UpdateCategory(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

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

func (s *Server) DeleteUserData(w http.ResponseWriter, r *http.Request, params DeleteUserDataParams) {
	notImplemented(w)
}

func (s *Server) ExportUserData(w http.ResponseWriter, r *http.Request, params ExportUserDataParams) {
	notImplemented(w)
}

func (s *Server) ListRecurrences(w http.ResponseWriter, r *http.Request, params ListRecurrencesParams) {
	notImplemented(w)
}

func (s *Server) CreateRecurrence(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) DeleteRecurrence(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) GetRecurrence(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) UpdateRecurrence(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) ConfirmRecurrence(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) ListTransactions(w http.ResponseWriter, r *http.Request, params ListTransactionsParams) {
	notImplemented(w)
}

func (s *Server) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) DeleteTransaction(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) GetTransaction(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

func (s *Server) UpdateTransaction(w http.ResponseWriter, r *http.Request, id Id) {
	notImplemented(w)
}

