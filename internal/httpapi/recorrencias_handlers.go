package httpapi

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Handlers de recorrências (B07). Substituem os stubs 501 da B04a.
//
// Ordem de checagem igual à das transações: sessão primeiro (401), serviço
// desligado depois (501), e só então o corpo. Assim um cliente sem token nunca
// chega ao serviço.

// respostaCorpoInvalido devolve 400 com mensagem fixa. O texto do decoder vai só
// para o log do servidor, nunca para o cliente (item 4 da #734).
func respostaCorpoInvalido(w http.ResponseWriter, err error) {
	slog.Warn("corpo JSON inválido em recorrências", slog.String("erro", err.Error()))
	WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo JSON inválido")
}

// ListRecurrences devolve uma página de recorrências.
func (s *Server) ListRecurrences(w http.ResponseWriter, r *http.Request, params ListRecurrencesParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.recorrencias == nil {
		notImplemented(w)
		return
	}

	pagina, err := lerPagina(r, params.Limit)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "campo_invalido",
			"limite máximo é "+strconv.Itoa(app.TetoDePagina))
		return
	}

	lista, proximo, err := s.recorrencias.ListarRecorrencias(r.Context(), userID, pagina)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	itens := make([]Recurrence, 0, len(lista))
	for _, rec := range lista {
		itens = append(itens, recorrenciaParaContrato(rec))
	}
	writeJSON(w, http.StatusOK, RecurrencePage{Items: itens, Page: metaDePagina(proximo)})
}

// CreateRecurrence valida, grava e gera as ocorrências até o horizonte.
func (s *Server) CreateRecurrence(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.recorrencias == nil {
		notImplemented(w)
		return
	}

	var corpo RecurrenceCreate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		respostaCorpoInvalido(w, err)
		return
	}

	entrada := app.RecorrenciaEntrada{
		Kind:              string(corpo.Kind),
		Valor:             corpo.Amount,
		DiaDoMes:          corpo.DayOfMonth,
		Descricao:         corpo.Description,
		InicioCompetencia: string(corpo.StartCompetencia),
	}
	if corpo.EndCompetencia != nil {
		v := string(*corpo.EndCompetencia)
		entrada.FimCompetencia = &v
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

	criada, err := s.recorrencias.CriarRecorrencia(r.Context(), userID, entrada)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, recorrenciaParaContrato(*criada))
}

// GetRecurrence devolve uma recorrência do usuário.
func (s *Server) GetRecurrence(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.recorrencias == nil {
		notImplemented(w)
		return
	}

	recID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	rec, err := s.recorrencias.ObterRecorrencia(r.Context(), userID, recID)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, recorrenciaParaContrato(*rec))
}

// UpdateRecurrence altera a regra. Só as ocorrências `planned` mudam.
func (s *Server) UpdateRecurrence(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.recorrencias == nil {
		notImplemented(w)
		return
	}

	recID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	var corpo RecurrenceUpdate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		respostaCorpoInvalido(w, err)
		return
	}

	edicao := app.RecorrenciaEdicao{
		Ativa:     corpo.Active,
		Valor:     corpo.Amount,
		DiaDoMes:  corpo.DayOfMonth,
		Descricao: corpo.Description,
	}
	if corpo.EndCompetencia != nil {
		v := *corpo.EndCompetencia
		edicao.FimCompetencia = &v
	}
	if corpo.CategoryId != nil {
		cat := uuid.UUID(*corpo.CategoryId)
		edicao.CategoriaID = &cat
	}

	rec, err := s.recorrencias.EditarRecorrencia(r.Context(), userID, recID, edicao)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, recorrenciaParaContrato(*rec))
}

// DeleteRecurrence exclui a recorrência e as `planned` futuras. As `posted` ficam.
func (s *Server) DeleteRecurrence(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.recorrencias == nil {
		notImplemented(w)
		return
	}

	recID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	if err := s.recorrencias.ExcluirRecorrencia(r.Context(), userID, recID); err != nil {
		responderErroApp(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ConfirmRecurrence muda a ocorrência da competência de `planned` para `posted`.
func (s *Server) ConfirmRecurrence(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.recorrencias == nil {
		notImplemented(w)
		return
	}

	recID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	var corpo RecurrenceConfirm
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		respostaCorpoInvalido(w, err)
		return
	}

	tx, err := s.recorrencias.ConfirmarOcorrencia(r.Context(), userID, recID, string(corpo.Competencia))
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, transacaoParaContrato(*tx))
}

// recorrenciaParaContrato converte a visão do serviço para o contrato gerado.
func recorrenciaParaContrato(r app.Recorrencia) Recurrence {
	out := Recurrence{
		Id:               r.ID,
		Kind:             TransactionKind(r.Kind),
		Active:           r.Ativa,
		Amount:           r.Valor,
		DayOfMonth:       r.DiaDoMes,
		Description:      r.Descricao,
		EndCompetencia:   r.FimCompetencia,
		StartCompetencia: Competencia(r.InicioCompetencia),
		CreatedAt:        r.CriadaEm,
		UpdatedAt:        r.AtualizadaEm,
	}
	if r.ContaID != nil {
		v := Uuid(*r.ContaID)
		out.AccountId = &v
	}
	if r.CartaoID != nil {
		v := Uuid(*r.CartaoID)
		out.CardId = &v
	}
	if r.CategoriaID != nil {
		v := Uuid(*r.CategoriaID)
		out.CategoryId = &v
	}
	return out
}
