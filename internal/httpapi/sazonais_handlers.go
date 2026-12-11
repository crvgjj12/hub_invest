package httpapi

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Handlers de despesas sazonais e do modelo 50/30/20 (HX3-05).
//
// Como no orçamento, o handler só traduz; a regra (valor, competências,
// categoria) é do serviço, que responde ErrCampoInvalido ou ErroDeReferencia.

// GetBudgetModel503020 devolve a sugestão 50/30/20 sobre a renda do mês.
func (s *Server) GetBudgetModel503020(w http.ResponseWriter, r *http.Request, competencia Competencia) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.orcamento == nil {
		notImplemented(w)
		return
	}
	if !competenciaValida.MatchString(string(competencia)) {
		WriteError(w, http.StatusBadRequest, "campo_invalido", "competencia deve ser YYYY-MM")
		return
	}
	modelo, err := s.orcamento.Modelo503020(r.Context(), userID, string(competencia))
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, BudgetModel503020{
		Renda:          Cents(modelo.Renda),
		Necessidades:   Cents(modelo.Necessidades),
		Desejos:        Cents(modelo.Desejos),
		Guardar:        Cents(modelo.Guardar),
		OrcadoFixo:     BudgetAmount(modelo.OrcadoFixo),
		OrcadoVariavel: BudgetAmount(modelo.OrcadoVariavel),
	})
}

// ListSeasonalExpenses devolve uma página de despesas sazonais.
func (s *Server) ListSeasonalExpenses(w http.ResponseWriter, r *http.Request, params ListSeasonalExpensesParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.sazonais == nil {
		notImplemented(w)
		return
	}
	pagina, err := lerPagina(r, params.Limit)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "campo_invalido",
			"limite máximo é "+strconv.Itoa(app.TetoDePagina))
		return
	}
	itens, proximo, err := s.sazonais.ListarSazonais(r.Context(), userID, pagina)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	saida := make([]SeasonalExpense, 0, len(itens))
	for _, d := range itens {
		saida = append(saida, sazonalParaContrato(d))
	}
	writeJSON(w, http.StatusOK, SeasonalExpensePage{Items: saida, Page: metaDePagina(proximo)})
}

// CreateSeasonalExpense cria uma despesa sazonal (IPTU, IPVA, matrícula).
func (s *Server) CreateSeasonalExpense(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.sazonais == nil {
		notImplemented(w)
		return
	}
	var corpo SeasonalExpenseCreate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo inválido: "+err.Error())
		return
	}
	categoriaID, err := uuid.Parse(corpo.CategoryId.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}
	criada, err := s.sazonais.CriarSazonal(r.Context(), userID, app.DespesaSazonalEntrada{
		Nome:        corpo.Name,
		CategoriaID: categoriaID,
		Valor:       int64(corpo.Amount),
		Inicio:      string(corpo.Inicio),
		Vencimento:  string(corpo.Vencimento),
	})
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, sazonalParaContrato(*criada))
}

// UpdateSeasonalExpense edita só os campos enviados.
func (s *Server) UpdateSeasonalExpense(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.sazonais == nil {
		notImplemented(w)
		return
	}
	idSazonal, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}
	var corpo SeasonalExpenseUpdate
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo inválido: "+err.Error())
		return
	}

	edicao := app.DespesaSazonalEdicao{Nome: corpo.Name}
	if corpo.CategoryId != nil {
		categoriaID, err := uuid.Parse(corpo.CategoryId.String())
		if err != nil {
			WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
			return
		}
		edicao.CategoriaID = &categoriaID
	}
	if corpo.Amount != nil {
		valor := int64(*corpo.Amount)
		edicao.Valor = &valor
	}
	if corpo.Inicio != nil {
		inicio := string(*corpo.Inicio)
		edicao.Inicio = &inicio
	}
	if corpo.Vencimento != nil {
		vencimento := string(*corpo.Vencimento)
		edicao.Vencimento = &vencimento
	}

	atualizada, err := s.sazonais.EditarSazonal(r.Context(), userID, idSazonal, edicao)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sazonalParaContrato(*atualizada))
}

// DeleteSeasonalExpense faz o soft delete da despesa sazonal.
func (s *Server) DeleteSeasonalExpense(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.sazonais == nil {
		notImplemented(w)
		return
	}
	idSazonal, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}
	if err := s.sazonais.ExcluirSazonal(r.Context(), userID, idSazonal); err != nil {
		responderErroApp(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// sazonalParaContrato converte a despesa do serviço no schema SeasonalExpense.
func sazonalParaContrato(d app.DespesaSazonal) SeasonalExpense {
	return SeasonalExpense{
		Id:         d.ID,
		Name:       d.Nome,
		CategoryId: d.CategoriaID,
		Amount:     CentsPositive(d.Valor),
		Inicio:     Competencia(d.Inicio),
		Vencimento: Competencia(d.Vencimento),
	}
}
