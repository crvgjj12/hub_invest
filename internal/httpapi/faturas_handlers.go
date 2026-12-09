package httpapi

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Handlers de faturas (B08, ADR-003). O handler só traduz: regra e conta
// ficam no serviço, e o `user_id` vem sempre do contexto.

// ListInvoices devolve uma página de faturas do cartão.
func (s *Server) ListInvoices(w http.ResponseWriter, r *http.Request, id Id, params ListInvoicesParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.faturas == nil {
		notImplemented(w)
		return
	}

	cartaoID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}
	pagina, err := lerPagina(r, params.Limit)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "campo_invalido",
			"limite máximo é "+strconv.Itoa(app.TetoDePagina))
		return
	}
	filtro := app.FiltroFaturas{}
	if params.Status != nil {
		filtro.Status = string(*params.Status)
	}

	faturas, proximo, err := s.faturas.ListarFaturas(r.Context(), userID, cartaoID, pagina, filtro)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	itens := make([]Invoice, 0, len(faturas))
	for _, f := range faturas {
		itens = append(itens, faturaParaContrato(f))
	}
	writeJSON(w, http.StatusOK, InvoicePage{Items: itens, Page: metaDePagina(proximo)})
}

// PayInvoice paga a fatura (total ou parcial) e devolve a fatura atualizada.
func (s *Server) PayInvoice(w http.ResponseWriter, r *http.Request, id Id, competencia Competencia) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.faturas == nil {
		notImplemented(w)
		return
	}

	cartaoID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	var corpo InvoicePaymentCreate
	// 1 MiB e campo desconhecido recusado: fecha mass assignment.
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo inválido: "+err.Error())
		return
	}

	fatura, err := s.faturas.PagarFatura(r.Context(), userID, cartaoID, competencia, app.PagamentoFatura{
		ContaID: uuid.UUID(corpo.AccountId),
		Valor:   int64(corpo.Amount),
		Data:    corpo.Date.Format("2006-01-02"),
	})
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, faturaParaContrato(*fatura))
}

func faturaParaContrato(f app.Fatura) Invoice {
	fechamento := openapi_types.Date{Time: f.Fechamento}
	vencimento := openapi_types.Date{Time: f.Vencimento}
	aberto := Cents(f.EmAberto)
	return Invoice{
		Id:          f.ID,
		CardId:      f.CartaoID,
		Competencia: f.Competencia,
		Status:      InvoiceStatus(f.Status),
		ClosingDate: &fechamento,
		DueDate:     &vencimento,
		Total:       Cents(f.Total),
		PaidAmount:  Cents(f.Pago),
		OpenAmount:  &aberto,
	}
}
