package httpapi

import (
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Handlers de regras de categorização e de checagem de duplicidade (HX2-04).

// responderConflitoRegra devolve o 409 que o contrato chama de
// `regra_duplicada`; devolve false quando o erro é outro.
func responderConflitoRegra(w http.ResponseWriter, err error) bool {
	if !errors.Is(err, app.ErrConflito) {
		return false
	}
	WriteError(w, http.StatusConflict, "regra_duplicada", "já existe regra com este padrão")
	return true
}

// ListCategoryRules lista as regras do usuário.
func (s *Server) ListCategoryRules(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.regrasCategoria == nil {
		notImplemented(w)
		return
	}

	regras, err := s.regrasCategoria.Listar(r.Context(), userID)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	itens := make([]CategoryRule, 0, len(regras))
	for _, regra := range regras {
		itens = append(itens, regraParaContrato(regra))
	}
	writeJSON(w, http.StatusOK, CategoryRuleList{Itens: itens})
}

// CreateCategoryRule cria uma regra; padrão repetido é 409 `regra_duplicada`.
func (s *Server) CreateCategoryRule(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.regrasCategoria == nil {
		notImplemented(w)
		return
	}

	var corpo CategoryRuleCreate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo inválido: "+err.Error())
		return
	}
	criada, err := s.regrasCategoria.Criar(r.Context(), userID, app.RegraEntrada{
		Padrao: corpo.Pattern, CategoriaID: uuid.UUID(corpo.CategoryId),
	})
	if err != nil {
		if !responderConflitoRegra(w, err) {
			responderErroApp(w, err)
		}
		return
	}
	writeJSON(w, http.StatusCreated, regraParaContrato(*criada))
}

// ListCategoryRuleSuggestions devolve as sugestões a partir de correções.
func (s *Server) ListCategoryRuleSuggestions(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.regrasCategoria == nil {
		notImplemented(w)
		return
	}

	sugestoes, err := s.regrasCategoria.Sugestoes(r.Context(), userID)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	itens := make([]CategoryRuleSuggestion, 0, len(sugestoes))
	for _, sug := range sugestoes {
		itens = append(itens, CategoryRuleSuggestion{
			Pattern:     sug.Padrao,
			CategoryId:  Uuid(sug.CategoriaID),
			Corrections: sug.Correcoes,
		})
	}
	writeJSON(w, http.StatusOK, CategoryRuleSuggestionList{Itens: itens})
}

// DismissCategoryRuleSuggestion dispensa a sugestão (idempotente).
func (s *Server) DismissCategoryRuleSuggestion(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.regrasCategoria == nil {
		notImplemented(w)
		return
	}

	var corpo CategoryRuleSuggestionDismiss
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo inválido: "+err.Error())
		return
	}
	if err := s.regrasCategoria.Dispensar(r.Context(), userID, corpo.Pattern, uuid.UUID(corpo.CategoryId)); err != nil {
		responderErroApp(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// UpdateCategoryRule edita padrão e/ou categoria; corpo vazio é 400.
func (s *Server) UpdateCategoryRule(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.regrasCategoria == nil {
		notImplemented(w)
		return
	}

	regraID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}
	var corpo CategoryRuleUpdate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo inválido: "+err.Error())
		return
	}
	edicao := app.RegraEdicao{Padrao: corpo.Pattern}
	if corpo.CategoryId != nil {
		v := uuid.UUID(*corpo.CategoryId)
		edicao.CategoriaID = &v
	}
	atualizada, err := s.regrasCategoria.Editar(r.Context(), userID, regraID, edicao)
	if err != nil {
		if !responderConflitoRegra(w, err) {
			responderErroApp(w, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, regraParaContrato(*atualizada))
}

// DeleteCategoryRule exclui a regra.
func (s *Server) DeleteCategoryRule(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.regrasCategoria == nil {
		notImplemented(w)
		return
	}

	regraID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}
	if err := s.regrasCategoria.Apagar(r.Context(), userID, regraID); err != nil {
		responderErroApp(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// CheckTransactionDuplicate procura parecidas antes de gravar. Sempre 200:
// é aviso, não bloqueio.
func (s *Server) CheckTransactionDuplicate(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.regrasCategoria == nil {
		notImplemented(w)
		return
	}

	var corpo TransactionDuplicateCheck
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo inválido: "+err.Error())
		return
	}
	cand := app.CandidatoDuplicado{
		Tipo:     string(corpo.Kind),
		Valor:    int64(corpo.Amount),
		Data:     corpo.Date.Time.Format("2006-01-02"),
		ContaID:  uuidPtrDeContrato(corpo.AccountId),
		CartaoID: uuidPtrDeContrato(corpo.CardId),
	}
	if corpo.Description != nil {
		cand.Descricao = *corpo.Description
	}
	achadas, err := s.regrasCategoria.VerificarDuplicadas(r.Context(), userID, cand)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	itens := make([]Transaction, 0, len(achadas))
	for _, t := range achadas {
		itens = append(itens, transacaoParaContrato(t))
	}
	writeJSON(w, http.StatusOK, TransactionDuplicateCandidates{Candidates: itens})
}

// regraParaContrato converte a visão de aplicação para o schema.
func regraParaContrato(r app.RegraCategoria) CategoryRule {
	return CategoryRule{
		Id:         Uuid(r.ID),
		Pattern:    r.Padrao,
		CategoryId: Uuid(r.CategoriaID),
		CreatedAt:  r.CriadaEm,
	}
}

// uuidPtrDeContrato converte o ponteiro do contrato para uuid.UUID.
func uuidPtrDeContrato(u *Uuid) *uuid.UUID {
	if u == nil {
		return nil
	}
	v := uuid.UUID(*u)
	return &v
}
