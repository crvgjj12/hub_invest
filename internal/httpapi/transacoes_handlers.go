package httpapi

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Handlers de transações.

// ListTransactions devolve uma página de transações com filtros.
func (s *Server) ListTransactions(w http.ResponseWriter, r *http.Request, params ListTransactionsParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.transacoes == nil {
		notImplemented(w)
		return
	}

	pagina, err := lerPagina(r, params.Limit)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "campo_invalido",
			"limite máximo é "+strconv.Itoa(app.TetoDePagina))
		return
	}

	filtros := app.FiltrosTransacao{}
	if params.Competencia != nil {
		v := string(*params.Competencia)
		filtros.Competencia = &v
	}
	if params.AccountId != nil {
		id := uuid.UUID(*params.AccountId)
		filtros.ContaID = &id
	}
	if params.CardId != nil {
		id := uuid.UUID(*params.CardId)
		filtros.CartaoID = &id
	}
	if params.CategoryId != nil {
		id := uuid.UUID(*params.CategoryId)
		filtros.CategoriaID = &id
	}
	if params.Status != nil {
		v := string(*params.Status)
		filtros.Status = &v
	}
	if params.Kind != nil {
		v := string(*params.Kind)
		filtros.Tipo = &v
	}

	lista, proximo, err := s.transacoes.ListarTransacoes(r.Context(), userID, pagina, filtros)
	if err != nil {
		responderErroApp(w, err)
		return
	}

	itens := make([]Transaction, 0, len(lista))
	for _, t := range lista {
		itens = append(itens, transacaoParaContrato(t))
	}
	writeJSON(w, http.StatusOK, TransactionPage{Items: itens, Page: metaDePagina(proximo)})
}

// CreateTransaction cria uma transação.
func (s *Server) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.transacoes == nil {
		notImplemented(w)
		return
	}

	var corpo TransactionCreate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo inválido: "+err.Error())
		return
	}

	entrada := app.TransacaoEntrada{
		Tipo:      string(corpo.Kind),
		Valor:     int64(corpo.Amount),
		Data:      corpo.Date.Format("2006-01-02"),
		Descricao: corpo.Description,
	}
	if corpo.Competencia != nil {
		entrada.Competencia = string(*corpo.Competencia)
	}
	if corpo.Status != nil {
		entrada.Status = string(*corpo.Status)
	}
	if corpo.AccountId != nil {
		id := uuid.UUID(*corpo.AccountId)
		entrada.ContaID = &id
	}
	if corpo.CardId != nil {
		id := uuid.UUID(*corpo.CardId)
		entrada.CartaoID = &id
	}
	if corpo.CategoryId != nil {
		id := uuid.UUID(*corpo.CategoryId)
		entrada.CategoriaID = &id
	}
	if corpo.TransferAccountId != nil {
		id := uuid.UUID(*corpo.TransferAccountId)
		entrada.ContaDestinoID = &id
	}
	if corpo.RefundOfId != nil {
		id := uuid.UUID(*corpo.RefundOfId)
		entrada.EstornoDeID = &id
	}

	criada, err := s.transacoes.CriarTransacao(r.Context(), userID, entrada)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, transacaoParaContrato(*criada))
}

// GetTransaction devolve uma transação.
func (s *Server) GetTransaction(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.transacoes == nil {
		notImplemented(w)
		return
	}

	txID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	tx, err := s.transacoes.ObterTransacao(r.Context(), userID, txID)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, transacaoParaContrato(*tx))
}

// UpdateTransaction edita uma transação.
func (s *Server) UpdateTransaction(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.transacoes == nil {
		notImplemented(w)
		return
	}

	txID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	var corpo TransactionUpdate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo inválido: "+err.Error())
		return
	}

	edicao := app.TransacaoEdicao{Descricao: corpo.Description}
	if corpo.Amount != nil {
		v := int64(*corpo.Amount)
		edicao.Valor = &v
	}
	if corpo.Date != nil {
		v := corpo.Date.Format("2006-01-02")
		edicao.Data = &v
	}
	if corpo.Competencia != nil {
		v := string(*corpo.Competencia)
		edicao.Competencia = &v
	}
	if corpo.Status != nil {
		v := string(*corpo.Status)
		edicao.Status = &v
	}
	if corpo.CategoryId != nil {
		v := uuid.UUID(*corpo.CategoryId)
		edicao.CategoriaID = &v
	}

	editada, err := s.transacoes.EditarTransacao(r.Context(), userID, txID, edicao)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, transacaoParaContrato(*editada))
}

// DeleteTransaction exclui uma transação (soft delete).
func (s *Server) DeleteTransaction(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.transacoes == nil {
		notImplemented(w)
		return
	}

	txID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	if err := s.transacoes.ExcluirTransacao(r.Context(), userID, txID); err != nil {
		responderErroApp(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// transacaoParaContrato converte a visão de aplicação para o schema.
func transacaoParaContrato(t app.Transacao) Transaction {
	out := Transaction{
		Id:          t.ID,
		Kind:        TransactionKind(t.Tipo),
		Status:      TransactionStatus(t.Status),
		Amount:      Cents(t.Valor),
		Date:        openapi_types.Date{Time: t.Data},
		Competencia: Competencia(t.Competencia),
		Description: t.Descricao,
		CreatedAt:   t.CriadaEm,
		UpdatedAt:   t.AtualizadaEm,
	}
	if t.ContaID != nil {
		v := Uuid(*t.ContaID)
		out.AccountId = &v
	}
	if t.CartaoID != nil {
		v := Uuid(*t.CartaoID)
		out.CardId = &v
	}
	if t.CategoriaID != nil {
		v := Uuid(*t.CategoriaID)
		out.CategoryId = &v
	}
	if t.ContaDestinoID != nil {
		v := Uuid(*t.ContaDestinoID)
		out.TransferAccountId = &v
	}
	if t.FaturaID != nil {
		v := Uuid(*t.FaturaID)
		out.InvoiceId = &v
	}
	if t.EstornoDeID != nil {
		v := Uuid(*t.EstornoDeID)
		out.RefundOfId = &v
	}
	if t.RecorrenciaID != nil {
		v := Uuid(*t.RecorrenciaID)
		out.RecurrenceId = &v
	}
	if t.PlanoParceladoID != nil {
		v := Uuid(*t.PlanoParceladoID)
		out.InstallmentPlanId = &v
	}
	return out
}
