package httpapi

import (
	"net/http"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// GetDashboard devolve o resumo do mês (B10). O handler só traduz: toda a conta
// fica no serviço, e o `user_id` vem do contexto.
func (s *Server) GetDashboard(w http.ResponseWriter, r *http.Request, params GetDashboardParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.dashboard == nil {
		notImplemented(w)
		return
	}

	resumo, err := s.dashboard.Resumo(r.Context(), userID, params.Competencia)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dashboardParaContrato(*resumo))
}

func dashboardParaContrato(d app.ResumoDashboard) Dashboard {
	dto := Dashboard{
		Competencia:    d.Competencia,
		Realized:       totaisParaContrato(d.Realizado),
		Planned:        totaisParaContrato(d.Previsto),
		CategoryTotals: make([]CategoryTotal, 0, len(d.Categorias)),
		Invoices:       make([]Invoice, 0, len(d.Faturas)),
		Cards:          make([]CardSummary, 0, len(d.Cartoes)),
		Accounts:       make([]AccountSummary, 0, len(d.Contas)),
	}
	salario := Cents(d.Salario)
	dto.Salary = &salario
	if d.PercentualComprometido != nil {
		pct := float32(*d.PercentualComprometido)
		dto.CommittedPercent = &pct
	}
	for _, c := range d.Categorias {
		nome := c.Nome
		dto.CategoryTotals = append(dto.CategoryTotals, CategoryTotal{
			CategoryId: c.CategoriaID,
			Name:       &nome,
			Color:      c.Cor,
			Amount:     Cents(c.Amount),
		})
	}
	for _, f := range d.Faturas {
		dto.Invoices = append(dto.Invoices, faturaParaContrato(f))
	}
	for _, c := range d.Cartoes {
		nome := c.Nome
		dto.Cards = append(dto.Cards, CardSummary{
			CardId:         c.CartaoID,
			Name:           &nome,
			Limit:          Cents(c.Limite),
			AvailableLimit: Cents(c.Disponivel),
		})
	}
	for _, c := range d.Contas {
		nome := c.Nome
		dto.Accounts = append(dto.Accounts, AccountSummary{
			AccountId: c.ContaID,
			Name:      &nome,
			Balance:   Cents(c.Saldo),
		})
	}
	return dto
}

func totaisParaContrato(t app.TotaisResumo) DashboardTotals {
	return DashboardTotals{
		Income:  Cents(t.Income),
		Expense: Cents(t.Expense),
		Refund:  Cents(t.Refund),
		Net:     Cents(t.Net),
	}
}
