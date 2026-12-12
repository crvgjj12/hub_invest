package httpapi

import (
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Handlers de centros de custo e tags (HX1-04a).

// ListCostCenters devolve os centros ativos do usuário.
func (s *Server) ListCostCenters(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.sujeitoDeCentros(w, r)
	if !ok {
		return
	}
	centros, err := s.centros.ListarCentros(r.Context(), userID)
	if err != nil {
		responderErroDeCentro(w, err)
		return
	}
	itens := make([]CostCenter, 0, len(centros))
	for _, c := range centros {
		itens = append(itens, centroParaContrato(c))
	}
	writeJSON(w, http.StatusOK, CostCenterList{Items: itens})
}

// CreateCostCenter cria um centro de custo.
func (s *Server) CreateCostCenter(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.sujeitoDeCentros(w, r)
	if !ok {
		return
	}
	var corpo CostCenterCreate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		responderCorpoInvalido(w, r, err)
		return
	}
	criado, err := s.centros.CriarCentro(r.Context(), userID, corpo.Name)
	if err != nil {
		responderErroDeCentro(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, centroParaContrato(*criado))
}

// UpdateCostCenter renomeia um centro de custo.
func (s *Server) UpdateCostCenter(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := s.sujeitoDeCentros(w, r)
	if !ok {
		return
	}
	var corpo CostCenterUpdate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		responderCorpoInvalido(w, r, err)
		return
	}
	nome := ""
	if corpo.Name != nil {
		nome = *corpo.Name
	}
	centro, err := s.centros.RenomearCentro(r.Context(), userID, uuid.UUID(id), nome)
	if err != nil {
		responderErroDeCentro(w, err)
		return
	}
	writeJSON(w, http.StatusOK, centroParaContrato(*centro))
}

// DeleteCostCenter arquiva o centro de custo.
func (s *Server) DeleteCostCenter(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := s.sujeitoDeCentros(w, r)
	if !ok {
		return
	}
	if err := s.centros.ArquivarCentro(r.Context(), userID, uuid.UUID(id)); err != nil {
		responderErroDeCentro(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListTags devolve as tags do usuário.
func (s *Server) ListTags(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.sujeitoDeCentros(w, r)
	if !ok {
		return
	}
	tags, err := s.centros.ListarTags(r.Context(), userID)
	if err != nil {
		responderErroDeCentro(w, err)
		return
	}
	itens := make([]Tag, 0, len(tags))
	for _, t := range tags {
		itens = append(itens, Tag{Id: t.ID, Name: t.Nome})
	}
	writeJSON(w, http.StatusOK, TagList{Items: itens})
}

func (s *Server) sujeitoDeCentros(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return "", false
	}
	if s.centros == nil {
		notImplemented(w)
		return "", false
	}
	return userID, true
}

// responderErroDeCentro usa só mensagens fixas (R8).
func responderErroDeCentro(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, app.ErrCentroDuplicado):
		WriteError(w, http.StatusConflict, "centro_duplicado", "já existe um centro de custo ativo com este nome")
	case errors.Is(err, app.ErrCampoInvalido):
		WriteError(w, http.StatusBadRequest, "campo_invalido", "nome deve ter de 1 a 60 caracteres")
	default:
		responderErroApp(w, err)
	}
}

func centroParaContrato(c app.CentroDeCusto) CostCenter {
	return CostCenter{Id: c.ID, Name: c.Nome, CreatedAt: c.CriadoEm, UpdatedAt: c.AtualizadoEm}
}
