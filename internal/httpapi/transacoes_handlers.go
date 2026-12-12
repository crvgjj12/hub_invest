package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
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
		responderCorpoInvalido(w, r, err)
		return
	}

	entrada := app.TransacaoEntrada{
		Tipo:      string(corpo.Kind),
		Valor:     int64(corpo.Amount),
		Data:      corpo.Date.Format("2006-01-02"),
		Descricao: corpo.Description,

		Observacao: corpo.Notes,
	}
	if corpo.Necessity != nil {
		v := string(*corpo.Necessity)
		entrada.Necessidade = &v
	}
	if corpo.CostCenterId != nil {
		id := uuid.UUID(*corpo.CostCenterId)
		entrada.CentroID = &id
	}
	if corpo.Tags != nil {
		entrada.Tags = *corpo.Tags
	}
	if corpo.Splits != nil {
		entrada.Divisao = divisaoDoContrato(*corpo.Splits)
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

	// O corpo é lido uma vez: o tipo gerado não distingue campo ausente de
	// `null`, então a presença vem do mapa cru.
	bruto, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		responderCorpoInvalido(w, r, err)
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(bruto))

	var corpo TransactionUpdate
	var presentes map[string]json.RawMessage
	err = DecodificarCorpo(r, &corpo, 1<<20)
	if err == nil {
		err = json.Unmarshal(bruto, &presentes)
	}
	if err != nil {
		responderCorpoInvalido(w, r, err)
		return
	}

	edicao := app.TransacaoEdicao{Descricao: corpo.Description, Observacao: corpo.Notes, Tags: corpo.Tags}
	if _, ok := presentes["necessity"]; ok {
		edicao.Necessidade = app.Opcional[string]{Presente: true, Valor: (*string)(corpo.Necessity)}
	}
	if _, ok := presentes["costCenterId"]; ok {
		edicao.CentroID = app.Opcional[uuid.UUID]{Presente: true, Valor: (*uuid.UUID)(corpo.CostCenterId)}
	}
	if corpo.Splits != nil {
		v := divisaoDoContrato(*corpo.Splits)
		edicao.Divisao = &v
	}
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

// divisaoDoContrato converte as partes recebidas; as regras ficam no serviço.
func divisaoDoContrato(partes []TransactionSplit) []app.ParteDivisao {
	out := make([]app.ParteDivisao, 0, len(partes))
	for _, p := range partes {
		out = append(out, app.ParteDivisao{CategoriaID: uuid.UUID(p.CategoryId), Valor: int64(p.Amount)})
	}
	return out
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
	out.Notes = t.Observacao
	if t.Necessidade != nil {
		v := Necessity(*t.Necessidade)
		out.Necessity = &v
	}
	if t.CentroID != nil {
		v := Uuid(*t.CentroID)
		out.CostCenterId = &v
	}
	if len(t.Divisao) > 0 {
		v := make([]TransactionSplit, 0, len(t.Divisao))
		for _, p := range t.Divisao {
			v = append(v, TransactionSplit{CategoryId: Uuid(p.CategoriaID), Amount: CentsPositive(p.Valor)})
		}
		out.Splits = &v
	}
	if len(t.TagsDetalhe) > 0 {
		v := make([]Tag, 0, len(t.TagsDetalhe))
		for _, tag := range t.TagsDetalhe {
			v = append(v, Tag{Id: Uuid(tag.ID), Name: tag.Nome})
		}
		out.Tags = &v
	}
	return out
}
