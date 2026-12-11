package httpapi

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Handlers do calendário de contas a pagar/receber (HX4-06). Substituem os
// stubs 501: o `user_id` vem sempre do contexto e o serviço decide a regra.

// ListBills devolve o calendário da competência.
func (s *Server) ListBills(w http.ResponseWriter, r *http.Request, params ListBillsParams) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.contas == nil {
		notImplemented(w)
		return
	}

	mes, err := s.contas.Mes(r.Context(), userID, string(params.Competencia))
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, billMonthParaContrato(*mes))
}

// PayBill paga a conta e devolve a transação resultante.
func (s *Server) PayBill(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.contas == nil {
		notImplemented(w)
		return
	}

	contaID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	var corpo BillPay
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo JSON inválido")
		return
	}

	tx, err := s.contas.Pagar(r.Context(), userID, contaID, corpo.PaidOn.Time, corpo.Encargos)
	if err != nil {
		responderErroApp(w, err)
		return
	}
	writeJSON(w, http.StatusOK, transacaoParaContrato(*tx))
}

// ScheduleBill marca a data de pagamento de uma conta futura.
func (s *Server) ScheduleBill(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.contas == nil {
		notImplemented(w)
		return
	}

	contaID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	var corpo BillSchedule
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo JSON inválido")
		return
	}

	if err := s.contas.Agendar(r.Context(), userID, contaID, corpo.ScheduledFor.Time); err != nil {
		responderErroApp(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// UnscheduleBill zera a data agendada. Idempotente.
func (s *Server) UnscheduleBill(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.contas == nil {
		notImplemented(w)
		return
	}

	contaID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	if err := s.contas.Desagendar(r.Context(), userID, contaID); err != nil {
		responderErroApp(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// UpdateBillCharges grava multa e juros mensais da conta.
func (s *Server) UpdateBillCharges(w http.ResponseWriter, r *http.Request, id Id) {
	userID, ok := UserIDDoContexto(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "nao_autenticado", "sessão sem sujeito")
		return
	}
	if s.contas == nil {
		notImplemented(w)
		return
	}

	contaID, err := uuid.Parse(id.String())
	if err != nil {
		WriteError(w, http.StatusBadRequest, "id_invalido", "identificador não é um UUID")
		return
	}

	var corpo ChargesInput
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo JSON inválido")
		return
	}

	if err := s.contas.DefinirEncargos(r.Context(), userID, contaID, corpo.LateFeeBp, corpo.InterestMonthBp); err != nil {
		responderErroApp(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// UpdateRecurrenceCharges grava multa e juros que as próximas ocorrências herdam.
func (s *Server) UpdateRecurrenceCharges(w http.ResponseWriter, r *http.Request, id Id) {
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

	var corpo ChargesInput
	if err := DecodificarCorpo(r, &corpo, 1<<20); err != nil {
		WriteError(w, http.StatusBadRequest, "corpo_invalido", "corpo JSON inválido")
		return
	}

	if err := s.recorrencias.DefinirEncargos(r.Context(), userID, recID, corpo.LateFeeBp, corpo.InterestMonthBp); err != nil {
		responderErroApp(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// billMonthParaContrato converte o calendário do serviço para o contrato.
func billMonthParaContrato(m app.BillMonth) BillMonth {
	out := BillMonth{
		Competencia: Competencia(m.Competencia),
		APagar:      Cents(m.APagar),
		AReceber:    Cents(m.AReceber),
		Atrasado:    Cents(m.Atrasado),
		Itens:       make([]BillItem, 0, len(m.Itens)),
	}
	for _, i := range m.Itens {
		out.Itens = append(out.Itens, billItemParaContrato(i))
	}
	return out
}

func billItemParaContrato(i app.BillItem) BillItem {
	out := BillItem{
		Origem:      BillItemOrigem(i.Origem),
		Id:          Uuid(i.ID),
		Descricao:   i.Descricao,
		Tipo:        BillItemTipo(i.Tipo),
		Valor:       Cents(i.Valor),
		Vencimento:  Data{Time: i.Vencimento},
		Status:      BillItemStatus(i.Status),
		DiasAtraso:  i.DiasAtraso,
		Multa:       Cents(i.Multa),
		Juros:       Cents(i.Juros),
		TotalDevido: Cents(i.TotalDevido),
	}
	if i.AgendadoPara != nil {
		v := Data{Time: *i.AgendadoPara}
		out.AgendadoPara = &v
	}
	if i.PagoEm != nil {
		v := Data{Time: *i.PagoEm}
		out.PagoEm = &v
	}
	if i.CategoryID != nil {
		v := Uuid(*i.CategoryID)
		out.CategoryId = &v
	}
	if i.CardID != nil {
		v := Uuid(*i.CardID)
		out.CardId = &v
	}
	if i.RecurrenceID != nil {
		v := Uuid(*i.RecurrenceID)
		out.RecurrenceId = &v
	}
	return out
}
