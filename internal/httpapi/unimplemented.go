package httpapi

import (
	"net/http"

	openapi_types "github.com/oapi-codegen/runtime/types"
)

// Rotas publicadas no contrato que ainda não têm implementação nesta etapa.
//
// Respondem 501 e não tocam banco: o contrato existe para o Frontend gerar
// tipos e montar mocks, e o comportamento chega nas tarefas B05–B13.
// O middleware de autenticação responde 401 antes disso, até a B02.

func (s *Server) PreviewLegacyImport(w http.ResponseWriter, r *http.Request, params PreviewLegacyImportParams) {
	notImplemented(w)
}

func (s *Server) CommitLegacyImport(w http.ResponseWriter, r *http.Request, params CommitLegacyImportParams) {
	notImplemented(w)
}

// HX3 (orçamento e sazonais): contrato da HX3-00; comportamento nas HX3-01..08.
// Mês, ano, modelo e sazonais têm handler em orcamento_handlers.go e
// sazonais_handlers.go (HX3-04/HX3-05).

// HX12 (extratos OFX/CSV e histórico): prévia, confirmação e lotes em
// importacao_lotes_handlers.go (HX12-04); linha do tempo e resumo em
// historico_handlers.go (HX12-07).

// HX2 (regras de categorização e duplicados): implementadas em
// regras_categoria_handlers.go (HX2-04).

// HX1 (lançamentos+): contrato da HX1-00; comportamento nas HX1-01..06.
// HX10 (assinaturas): contrato da HX10-00; comportamento nas HX10-01..05.
func (s *Server) ListSubscriptions(w http.ResponseWriter, r *http.Request, params ListSubscriptionsParams) {
	notImplemented(w)
}
func (s *Server) SetSubscriptionMark(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

// HX11 (imposto de renda): contrato da HX11-00; comportamento nas HX11-01..05.

func (s *Server) ListTaxCategoryMarks(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}

func (s *Server) SetTaxCategoryMark(w http.ResponseWriter, r *http.Request, categoryId CategoryId) {
	notImplemented(w)
}

func (s *Server) DeleteTaxDocument(w http.ResponseWriter, r *http.Request, transactionId openapi_types.UUID) {
	notImplemented(w)
}

func (s *Server) GetTaxDocument(w http.ResponseWriter, r *http.Request, transactionId openapi_types.UUID) {
	notImplemented(w)
}

func (s *Server) SetTaxDocument(w http.ResponseWriter, r *http.Request, transactionId openapi_types.UUID) {
	notImplemented(w)
}

func (s *Server) GetTaxReport(w http.ResponseWriter, r *http.Request, params GetTaxReportParams) {
	notImplemented(w)
}

func (s *Server) ExportTaxReport(w http.ResponseWriter, r *http.Request, params ExportTaxReportParams) {
	notImplemented(w)
}

// HX9 (relatórios): contrato da HX9-00; comportamento nas HX9-01..06.
func (s *Server) GetCashFlowReport(w http.ResponseWriter, r *http.Request, params GetCashFlowReportParams) {
	notImplemented(w)
}

func (s *Server) GetComparisonReport(w http.ResponseWriter, r *http.Request, params GetComparisonReportParams) {
	notImplemented(w)
}

func (s *Server) GetRankingReport(w http.ResponseWriter, r *http.Request, params GetRankingReportParams) {
	notImplemented(w)
}

func (s *Server) GetSavingsReport(w http.ResponseWriter, r *http.Request, params GetSavingsReportParams) {
	notImplemented(w)
}

func (s *Server) GetInsightsReport(w http.ResponseWriter, r *http.Request, params GetInsightsReportParams) {
	notImplemented(w)
}

func (s *Server) ExportReport(w http.ResponseWriter, r *http.Request, params ExportReportParams) {
	notImplemented(w)
}
