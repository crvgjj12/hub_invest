package httpapi

import (
	"net/http"
	"regexp"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Handlers do orçamento do mês (HX3-04).
//
// O handler só traduz: o `user_id` vem do contexto e a regra (valor, limiar,
// categoria de outro usuário) é do serviço, que responde ErrCampoInvalido ou
// ErroDeReferencia. Competência e corpo são validados aqui, antes do serviço.

var competenciaValida = regexp.MustCompile(`^[0-9]{4}-(0[1-9]|1[0-2])$`)

// GetBudgetMonth devolve o orçamento de uma competência.
func (s *Server) GetBudgetMonth(w http.ResponseWriter, r *http.Request, params GetBudgetMonthParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.orcamento == nil {
		notImplemented(w)
		return
	}
	competencia := string(params.Competencia)
	if !competenciaValida.MatchString(competencia) {
		WriteError(w, http.StatusBadRequest, "campo_invalido", "competencia deve ser YYYY-MM")
		return
	}

	mes, err := s.orcamento.Mes(r.Context(), userID, competencia)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, orcamentoParaContrato(*mes))
}

// UpsertBudget grava o orçamento da categoria no mês e devolve a linha.
func (s *Server) UpsertBudget(w http.ResponseWriter, r *http.Request, competencia Competencia, categoryId CategoryId) {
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
	categoriaID, err := uuid.Parse(categoryId.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	var corpo BudgetInput
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo inválido: "+err.Error())
		return
	}
	if err := s.orcamento.Gravar(r.Context(), userID, string(competencia), categoriaID,
		int64(corpo.Amount), corpo.Rollover); err != nil {
		responderErroApp(w, err)
		return
	}

	// O contrato devolve a linha gravada (saldo, percentual): o serviço grava e
	// o mês montado traz a linha pronta com a sobra anterior.
	mes, err := s.orcamento.Mes(r.Context(), userID, string(competencia))
	if err != nil {
		responderErroApp(w, err)
		return
	}
	for _, item := range mes.Itens {
		if item.CategoriaID == categoriaID {
			writeJSON(w, http.StatusOK, itemParaContrato(item))
			return
		}
	}
	WriteError(w, http.StatusInternalServerError, "erro_interno", "orçamento gravado não voltou no mês")
}

// DeleteBudget remove (soft delete) o orçamento da categoria no mês.
func (s *Server) DeleteBudget(w http.ResponseWriter, r *http.Request, competencia Competencia, categoryId CategoryId) {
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
	categoriaID, err := uuid.Parse(categoryId.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	if err := s.orcamento.Excluir(r.Context(), userID, string(competencia), categoriaID); err != nil {
		responderErroApp(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// AckBudgetAlert registra que o aviso de limiar foi visto (o limiar só sobe).
func (s *Server) AckBudgetAlert(w http.ResponseWriter, r *http.Request, competencia Competencia, categoryId CategoryId) {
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
	categoriaID, err := uuid.Parse(categoryId.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	var corpo BudgetAck
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo inválido: "+err.Error())
		return
	}
	if err := s.orcamento.Ack(r.Context(), userID, string(competencia), categoriaID,
		int(corpo.Threshold)); err != nil {
		responderErroApp(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GetBudgetYear devolve a visão anual (12 meses por categoria).
func (s *Server) GetBudgetYear(w http.ResponseWriter, r *http.Request, params GetBudgetYearParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.orcamento == nil {
		notImplemented(w)
		return
	}
	ano, err := s.orcamento.Ano(r.Context(), userID, int(params.Ano))
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, anoParaContrato(*ano))
}

// FillBudgetYear grava o mesmo orçamento nos 12 meses do ano.
func (s *Server) FillBudgetYear(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.orcamento == nil {
		notImplemented(w)
		return
	}
	var corpo BudgetFill
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo inválido: "+err.Error())
		return
	}
	categoriaID, err := uuid.Parse(corpo.CategoryId.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}
	if err := s.orcamento.Preencher(r.Context(), userID, categoriaID, int(corpo.Ano),
		int64(corpo.Amount), corpo.Rollover); err != nil {
		responderErroApp(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// anoParaContrato converte a visão anual do serviço no schema BudgetYear.
func anoParaContrato(a app.OrcamentoAno) BudgetYear {
	linhas := make([]BudgetYearLine, 0, len(a.Linhas))
	for _, l := range a.Linhas {
		meses := make([]BudgetYearMonth, 0, len(l.Meses))
		for _, m := range l.Meses {
			meses = append(meses, BudgetYearMonth{
				Competencia: Competencia(m.Competencia),
				Orcado:      BudgetAmount(m.Orcado),
				Gasto:       BudgetAmount(m.Gasto),
			})
		}
		linhas = append(linhas, BudgetYearLine{CategoryId: l.CategoriaID, CategoryName: l.CategoriaNome, Meses: meses})
	}
	return BudgetYear{Ano: Ano(a.Ano), Linhas: linhas}
}

// orcamentoParaContrato converte o mês do serviço no schema BudgetMonth.
func orcamentoParaContrato(m app.OrcamentoMes) BudgetMonth {
	itens := make([]BudgetItem, 0, len(m.Itens))
	for _, item := range m.Itens {
		itens = append(itens, itemParaContrato(item))
	}
	provisoes := make([]SeasonalProvision, 0, len(m.Provisoes))
	for _, p := range m.Provisoes {
		provisoes = append(provisoes, SeasonalProvision{
			Amount:            BudgetAmount(p.Valor),
			CategoryId:        p.CategoriaID,
			Name:              p.Nome,
			SeasonalExpenseId: p.DespesaID,
		})
	}
	return BudgetMonth{
		Competencia:     Competencia(m.Competencia),
		Renda:           Cents(m.Renda),
		OrcadoTotal:     BudgetAmount(m.OrcadoTotal),
		FaltaDistribuir: Cents(m.FaltaDistribuir),
		Itens:           itens,
		Provisoes:       provisoes,
	}
}

// itemParaContrato converte uma categoria do mês no schema BudgetItem.
func itemParaContrato(it app.OrcamentoItem) BudgetItem {
	return BudgetItem{
		CategoryId:    it.CategoriaID,
		CategoryName:  it.CategoriaNome,
		Orcado:        BudgetAmount(it.Orcado),
		Rollover:      it.Rollover,
		SobraAnterior: BudgetAmount(it.SobraAnterior),
		Gasto:         BudgetAmount(it.Gasto),
		Disponivel:    Cents(it.Disponivel),
		Percentual:    it.Percentual,
		LimiarAtual:   BudgetThreshold(it.LimiarAtual),
		LimiarAvisado: BudgetThreshold(it.LimiarAvisado),
	}
}
