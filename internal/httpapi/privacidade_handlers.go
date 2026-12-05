package httpapi

import (
	"net/http"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// ExportUserData devolve o pacote JSON com todos os dados do usuário autenticado (LGPD).
func (s *Server) ExportUserData(w http.ResponseWriter, r *http.Request, params ExportUserDataParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.privacidade == nil {
		notImplemented(w)
		return
	}

	dados, err := s.privacidade.ExportarDados(r.Context(), userID)
	if err != nil {
		responderErroApp(w, err)
		return
	}

	contas := make([]Account, 0, len(dados.Contas))
	for _, c := range dados.Contas {
		contas = append(contas, contaParaContrato(c, nil))
	}
	categorias := make([]Category, 0, len(dados.Categorias))
	for _, c := range dados.Categorias {
		categorias = append(categorias, categoriaParaContrato(c))
	}
	transacoes := make([]Transaction, 0, len(dados.Transacoes))
	for _, t := range dados.Transacoes {
		transacoes = append(transacoes, transacaoParaContrato(t))
	}
	cartoes := make([]Card, 0, len(dados.Cartoes))
	for _, c := range dados.Cartoes {
		cartoes = append(cartoes, cartaoParaContrato(c))
	}
	recorrencias := make([]Recurrence, 0, len(dados.Recorrencias))
	for _, rec := range dados.Recorrencias {
		recorrencias = append(recorrencias, recorrenciaParaContrato(rec))
	}

	writeJSON(w, http.StatusOK, UserDataExport{
		Version:      dados.Versao,
		ExportedAt:   dados.ExportadoEm,
		Accounts:     contas,
		Categories:   categorias,
		Transactions: transacoes,
		Cards:        cartoes,
		Recurrences:  recorrencias,
	})
}

// DeleteUserData exclui todos os dados do usuário autenticado no schema app (SEG-1).
func (s *Server) DeleteUserData(w http.ResponseWriter, r *http.Request, params DeleteUserDataParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.privacidade == nil {
		notImplemented(w)
		return
	}

	var corpo DeleteUserDataRequest
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteErrorComCampos(w, http.StatusBadRequest, "corpo_invalido",
			"corpo inválido: "+err.Error(),
			[]struct {
				Field   string `json:"field"`
				Message string `json:"message"`
			}{})
		return
	}

	if corpo.Confirmation != EXCLUIRTUDO {
		WriteErrorComCampos(w, http.StatusBadRequest, "campo_invalido",
			"confirmação deve ser exatamente "+string(EXCLUIRTUDO),
			[]struct {
				Field   string `json:"field"`
				Message string `json:"message"`
			}{{Field: "confirmation", Message: "digite exatamente " + string(EXCLUIRTUDO)}})
		return
	}

	if err := s.privacidade.ExcluirConta(r.Context(), userID, string(corpo.Confirmation)); err != nil {
		responderErroApp(w, err)
		return
	}

	// Depois do schema app: o login sai do auth.users pela Admin API (D39 A).
	// Se falhar, a exclusão de dados já foi feita e a repetição é segura
	// (a função é idempotente e a Admin API trata 404 como já removido).
	if s.removerAuth != nil {
		if err := s.removerAuth.ApagarUsuario(r.Context(), userID); err != nil {
			WriteError(w, http.StatusBadGateway, "remocao_login_falhou",
				"dados apagados, mas o login não foi removido; tente a exclusão de novo")
			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func cartaoParaContrato(c app.Cartao) Card {
	out := Card{
		Id:         c.ID,
		Name:       c.Nome,
		Brand:      c.Bandeira,
		Limit:      Cents(c.LimiteCredito),
		ClosingDay: c.DiaFechamento,
		DueDay:     c.DiaVencimento,
		CreatedAt:  c.CriadoEm,
		UpdatedAt:  c.AtualizadoEm,
		DeletedAt:  c.ExcluidoEm,
	}
	if c.ContaPagamentoID != nil {
		v := Uuid(*c.ContaPagamentoID)
		out.PaymentAccountId = &v
	}
	return out
}

func recorrenciaParaContrato(r app.Recorrencia) Recurrence {
	out := Recurrence{
		Id:               r.ID,
		Kind:             TransactionKind(r.Tipo),
		Amount:           CentsPositive(r.Valor),
		Description:      r.Descricao,
		DayOfMonth:       r.DiaDoMes,
		StartCompetencia: Competencia(r.CompetenciaInicio),
		EndCompetencia:   r.CompetenciaFim,
		Active:           r.Ativa,
		CreatedAt:        r.CriadaEm,
		UpdatedAt:        r.AtualizadaEm,
		DeletedAt:        r.ExcluidaEm,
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
