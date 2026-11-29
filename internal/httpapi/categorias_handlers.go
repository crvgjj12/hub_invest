package httpapi

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Handlers de categorias e paginação.
//
// A paginação é feita aqui só na tradução: `cursor` e `limit` da query viram
// `app.Pagina`, e o `ProximoCursor` volta como `page.nextCursor`.

// lerPagina lê cursor e limite da query string.
//
// Limite acima do teto é 400, não corte silencioso: o cliente que pediu 500
// precisa saber que não vai receber 500.
func lerPagina(r *http.Request, limitePtr *Limit) (app.Pagina, error) {
	p := app.Pagina{Cursor: r.URL.Query().Get("cursor")}
	if limitePtr != nil {
		p.Limite = int(*limitePtr)
	}
	if p.Limite > app.TetoDePagina {
		return p, app.ErrCampoInvalido
	}
	return p, nil
}

// metaDePagina converte o cursor de aplicação para o contrato.
func metaDePagina(p *app.ProximoCursor) *PageMeta {
	if p == nil {
		return nil
	}
	v := p.Cursor
	return &PageMeta{NextCursor: &v, HasMore: &p.TemMais}
}

// ListCategories devolve uma página de categorias.
func (s *Server) ListCategories(w http.ResponseWriter, r *http.Request, params ListCategoriesParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.categorias == nil {
		notImplemented(w)
		return
	}

	pagina, err := lerPagina(r, params.Limit)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "campo_invalido",
			"limite máximo é "+strconv.Itoa(app.TetoDePagina))
		return
	}

	filtros := app.FiltrosCategoria{}
	if params.Kind != nil {
		v := string(*params.Kind)
		filtros.Tipo = &v
	}
	if params.ParentId != nil {
		id := uuid.UUID(*params.ParentId)
		filtros.PaiID = &id
	}

	categorias, proximo, err := s.categorias.ListarCategorias(r.Context(), userID, pagina, filtros)
	if err != nil {
		responderErroApp(w, err)
		return
	}

	itens := make([]Category, 0, len(categorias))
	for _, c := range categorias {
		itens = append(itens, categoriaParaContrato(c))
	}
	writeJSON(w, http.StatusOK, CategoryPage{Items: itens, Page: metaDePagina(proximo)})
}

// CreateCategory cria uma categoria.
func (s *Server) CreateCategory(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.categorias == nil {
		notImplemented(w)
		return
	}

	var corpo CategoryCreate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo inválido: "+err.Error())
		return
	}

	entrada := app.CategoriaEntrada{
		Nome:     corpo.Name,
		Tipo:     string(corpo.Kind),
		Natureza: string(corpo.Nature),
		Cor:      corpo.Color,
	}
	if corpo.ParentId != nil {
		id := uuid.UUID(*corpo.ParentId)
		entrada.PaiID = &id
	}

	criada, err := s.categorias.CriarCategoria(r.Context(), userID, entrada)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, categoriaParaContrato(*criada))
}

// GetCategory devolve uma categoria.
func (s *Server) GetCategory(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.categorias == nil {
		notImplemented(w)
		return
	}

	catID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	categoria, err := s.categorias.ObterCategoria(r.Context(), userID, catID)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, categoriaParaContrato(*categoria))
}

// UpdateCategory edita uma categoria e recusa ciclo.
func (s *Server) UpdateCategory(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.categorias == nil {
		notImplemented(w)
		return
	}

	catID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	var corpo CategoryUpdate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo inválido: "+err.Error())
		return
	}

	edicao := app.CategoriaEdicao{
		Nome: corpo.Name,
		Cor:  corpo.Color,
	}
	if corpo.Kind != nil {
		v := string(*corpo.Kind)
		edicao.Tipo = &v
	}
	if corpo.Nature != nil {
		v := string(*corpo.Nature)
		edicao.Natureza = &v
	}
	if corpo.ParentId != nil {
		// O DTO do contrato usa `null` para "tirar o pai".
		id := uuid.UUID(*corpo.ParentId)
		edicao.PaiID = &id
	}

	categoria, err := s.categorias.EditarCategoria(r.Context(), userID, catID, edicao)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, categoriaParaContrato(*categoria))
}

// DeleteCategory exclui a categoria (soft delete).
func (s *Server) DeleteCategory(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.categorias == nil {
		notImplemented(w)
		return
	}

	catID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	if err := s.categorias.ExcluirCategoria(r.Context(), userID, catID); err != nil {
		responderErroApp(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// categoriaParaContrato converte a visão de aplicação para o schema.
func categoriaParaContrato(c app.Categoria) Category {
	out := Category{
		Id:        c.ID,
		Name:      c.Nome,
		Kind:      CategoryKind(c.Tipo),
		Nature:    CategoryNature(c.Natureza),
		Color:     c.Cor,
		CreatedAt: c.CriadaEm,
		UpdatedAt: c.AtualizadaEm,
	}
	if c.PaiID != nil {
		id := Uuid(*c.PaiID)
		out.ParentId = &id
	}
	return out
}
