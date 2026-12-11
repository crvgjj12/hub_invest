package httpapi_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

// Testes dos handlers do calendário de contas (HX4-06): sucesso, erro e o
// 404 que não vaza existência para conta de outro usuário.

const idConta = "33333333-3333-3333-3333-333333333333"

func TestListBills(t *testing.T) {
	categoria := uuid.MustParse("44444444-4444-4444-4444-444444444444")
	svc := &contaFalsa{mes: &app.BillMonth{
		Competencia: "2026-03",
		APagar:      2500,
		AReceber:    3000,
		Atrasado:    2500,
		Itens: []app.BillItem{{
			Origem:      app.BillOrigemTransacao,
			ID:          uuid.MustParse(idConta),
			Descricao:   "Aluguel",
			Tipo:        app.BillTipoPagar,
			Valor:       2000,
			Vencimento:  time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC),
			Status:      "overdue",
			DiasAtraso:  2,
			Multa:       100,
			Juros:       50,
			TotalDevido: 2150,
			CategoryID:  &categoria,
		}},
	}}
	h, token := servidorComContas(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/bills?competencia=2026-03", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /bills = %d, quer 200 (corpo %s)", rec.Code, rec.Body.String())
	}
	var body struct {
		Competencia string `json:"competencia"`
		APagar      int64  `json:"aPagar"`
		Itens       []struct {
			Id          string `json:"id"`
			Valor       int64  `json:"valor"`
			Multa       int64  `json:"multa"`
			Juros       int64  `json:"juros"`
			TotalDevido int64  `json:"totalDevido"`
			Vencimento  string `json:"vencimento"`
			CategoryId  string `json:"categoryId"`
		} `json:"itens"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("corpo inválido: %v", err)
	}
	if body.Competencia != "2026-03" || body.APagar != 2500 || len(body.Itens) != 1 {
		t.Fatalf("BillMonth inesperado: %+v", body)
	}
	item := body.Itens[0]
	if item.Valor != 2000 || item.Multa != 100 || item.Juros != 50 || item.TotalDevido != 2150 {
		t.Errorf("valores do item errados: %+v", item)
	}
	if item.Vencimento != "2026-03-10" || item.CategoryId != categoria.String() {
		t.Errorf("datas/referências do item erradas: %+v", item)
	}
}

func TestListBillsCompetenciaInvalidaDa400(t *testing.T) {
	svc := &contaFalsa{erro: app.ErrCampoInvalido}
	h, token := servidorComContas(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/bills?competencia=2026-13", token, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("competência inválida = %d, quer 400 (corpo %s)", rec.Code, rec.Body.String())
	}
}

func TestPayBill(t *testing.T) {
	svc := &contaFalsa{}
	h, token := servidorComContas(t, svc, true)

	rec := fazer(t, h, http.MethodPost, "/api/v1/bills/"+idConta+"/pay", token,
		`{"paidOn":"2026-03-12","encargos":150}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /pay = %d, quer 200 (corpo %s)", rec.Code, rec.Body.String())
	}
	if svc.paidOn.Format("2006-01-02") != "2026-03-12" {
		t.Errorf("paidOn repassado = %v, quer 2026-03-12", svc.paidOn)
	}
	if svc.encargos == nil || *svc.encargos != 150 {
		t.Errorf("encargos repassados = %v, quer 150", svc.encargos)
	}
	var tx struct {
		Id   string `json:"id"`
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &tx); err != nil {
		t.Fatalf("corpo inválido: %v", err)
	}
	if tx.Id != idConta || tx.Kind != "expense" {
		t.Errorf("transação inesperada: %+v", tx)
	}
}

func TestPayBillConflitoDa409(t *testing.T) {
	svc := &contaFalsa{erro: app.ErrConflito}
	h, token := servidorComContas(t, svc, true)

	rec := fazer(t, h, http.MethodPost, "/api/v1/bills/"+idConta+"/pay", token,
		`{"paidOn":"2026-03-12"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("conta já paga = %d, quer 409 (corpo %s)", rec.Code, rec.Body.String())
	}
}

func TestScheduleBill(t *testing.T) {
	svc := &contaFalsa{}
	h, token := servidorComContas(t, svc, true)

	rec := fazer(t, h, http.MethodPost, "/api/v1/bills/"+idConta+"/schedule", token,
		`{"scheduledFor":"2026-03-20"}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("POST /schedule = %d, quer 204 (corpo %s)", rec.Code, rec.Body.String())
	}
	if svc.agendado == nil || svc.agendado.Format("2006-01-02") != "2026-03-20" {
		t.Errorf("scheduledFor repassado = %v, quer 2026-03-20", svc.agendado)
	}
}

func TestScheduleBillDataPassadaDa400(t *testing.T) {
	svc := &contaFalsa{erro: app.ErrCampoInvalido}
	h, token := servidorComContas(t, svc, true)

	rec := fazer(t, h, http.MethodPost, "/api/v1/bills/"+idConta+"/schedule", token,
		`{"scheduledFor":"2020-01-01"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("data passada = %d, quer 400 (corpo %s)", rec.Code, rec.Body.String())
	}
}

func TestUnscheduleBill(t *testing.T) {
	svc := &contaFalsa{}
	h, token := servidorComContas(t, svc, true)

	rec := fazer(t, h, http.MethodDelete, "/api/v1/bills/"+idConta+"/schedule", token, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /schedule = %d, quer 204 (corpo %s)", rec.Code, rec.Body.String())
	}
}

func TestUpdateBillCharges(t *testing.T) {
	svc := &contaFalsa{}
	h, token := servidorComContas(t, svc, true)

	rec := fazer(t, h, http.MethodPut, "/api/v1/bills/"+idConta+"/charges", token,
		`{"lateFeeBp":200,"interestMonthBp":100}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("PUT /bills/charges = %d, quer 204 (corpo %s)", rec.Code, rec.Body.String())
	}
	if svc.lateFee != 200 || svc.interest != 100 {
		t.Errorf("encargos = %d/%d, quer 200/100", svc.lateFee, svc.interest)
	}
}

func TestUpdateBillChargesForaDoLimiteDa400(t *testing.T) {
	svc := &contaFalsa{erro: app.ErrCampoInvalido}
	h, token := servidorComContas(t, svc, true)

	rec := fazer(t, h, http.MethodPut, "/api/v1/bills/"+idConta+"/charges", token,
		`{"lateFeeBp":9999,"interestMonthBp":0}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("multa acima do limite = %d, quer 400 (corpo %s)", rec.Code, rec.Body.String())
	}
}

func TestUpdateRecurrenceCharges(t *testing.T) {
	svc := &recorrenciaFalsa{}
	h, token := servidorComRecorrencias(t, svc, true)

	rec := fazer(t, h, http.MethodPut, "/api/v1/recurrences/"+idConta+"/charges", token,
		`{"lateFeeBp":150,"interestMonthBp":50}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("PUT /recurrences/charges = %d, quer 204 (corpo %s)", rec.Code, rec.Body.String())
	}
	if svc.lateFee != 150 || svc.interest != 50 {
		t.Errorf("encargos = %d/%d, quer 150/50", svc.lateFee, svc.interest)
	}
}

// Conta de outro usuário não existe para este token: 404, nunca 403 (não
// vaza existência).
func TestBillsDeOutroUsuarioDa404(t *testing.T) {
	casos := []struct {
		metodo string
		rota   string
		corpo  string
	}{
		{http.MethodPost, "/pay", `{"paidOn":"2026-03-12"}`},
		{http.MethodPost, "/schedule", `{"scheduledFor":"2026-03-20"}`},
		{http.MethodDelete, "/schedule", ""},
		{http.MethodPut, "/charges", `{"lateFeeBp":100,"interestMonthBp":50}`},
	}
	for _, c := range casos {
		svc := &contaFalsa{erro: app.ErrNaoEncontrado}
		h, token := servidorComContas(t, svc, true)
		rec := fazer(t, h, c.metodo, "/api/v1/bills/"+idConta+c.rota, token, c.corpo)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s /bills/{id}%s de outro usuário = %d, quer 404 (corpo %s)",
				c.metodo, c.rota, rec.Code, rec.Body.String())
		}
	}

	svc := &recorrenciaFalsa{erro: app.ErrNaoEncontrado}
	h, token := servidorComRecorrencias(t, svc, true)
	rec := fazer(t, h, http.MethodPut, "/api/v1/recurrences/"+idConta+"/charges", token,
		`{"lateFeeBp":100,"interestMonthBp":50}`)
	if rec.Code != http.StatusNotFound {
		t.Errorf("PUT /recurrences/{id}/charges de outro usuário = %d, quer 404", rec.Code)
	}
}

func TestBillsSemTokenDa401(t *testing.T) {
	casos := []struct {
		metodo string
		rota   string
		corpo  string
	}{
		{http.MethodGet, "/api/v1/bills?competencia=2026-03", ""},
		{http.MethodPost, "/api/v1/bills/" + idConta + "/pay", `{"paidOn":"2026-03-12"}`},
		{http.MethodPost, "/api/v1/bills/" + idConta + "/schedule", `{"scheduledFor":"2026-03-20"}`},
		{http.MethodDelete, "/api/v1/bills/" + idConta + "/schedule", ""},
		{http.MethodPut, "/api/v1/bills/" + idConta + "/charges", `{"lateFeeBp":100,"interestMonthBp":50}`},
		{http.MethodPut, "/api/v1/recurrences/" + idConta + "/charges", `{"lateFeeBp":100,"interestMonthBp":50}`},
	}
	for _, c := range casos {
		h, _ := servidorComRecorrencias(t, &recorrenciaFalsa{}, false)
		rec := fazer(t, h, c.metodo, c.rota, "", c.corpo)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sem token = %d, quer 401", c.metodo, c.rota, rec.Code)
		}
	}
}

func TestBillsCorpoComCampoExtraDa400(t *testing.T) {
	svc := &contaFalsa{}
	h, token := servidorComContas(t, svc, true)

	rec := fazer(t, h, http.MethodPost, "/api/v1/bills/"+idConta+"/pay", token,
		`{"paidOn":"2026-03-12","userId":"outro"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("campo extra no corpo = %d, quer 400 (corpo %s)", rec.Code, rec.Body.String())
	}
}
