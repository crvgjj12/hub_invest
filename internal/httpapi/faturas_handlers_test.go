package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// faturaFalsa é o dublê do serviço de faturas.
type faturaFalsa struct {
	simulacao  app.SimulacaoFatura
	faturas    []app.Fatura
	erro       error
	ultimoUser string
	filtro     app.FiltroFaturas
	pagamento  app.PagamentoFatura
	competenc  string
}

func (f *faturaFalsa) ListarFaturas(ctx context.Context, userID string, cartaoID uuid.UUID, pagina app.Pagina, filtro app.FiltroFaturas) ([]app.Fatura, *app.ProximoCursor, error) {
	f.ultimoUser = userID
	f.filtro = filtro
	return f.faturas, nil, f.erro
}

func (f *faturaFalsa) PagarFatura(ctx context.Context, userID string, cartaoID uuid.UUID, competencia string, in app.PagamentoFatura) (*app.Fatura, error) {
	f.ultimoUser = userID
	f.pagamento = in
	f.competenc = competencia
	if f.erro != nil {
		return nil, f.erro
	}
	return &app.Fatura{ID: uuid.New(), CartaoID: cartaoID, Competencia: competencia, Status: "open",
		Total: 10000, Pago: in.Valor, EmAberto: 10000 - in.Valor,
		Fechamento: time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC),
		Vencimento: time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)}, nil
}

func servidorComFaturas(t *testing.T, svc httpapi.ServicoDeFaturas, autenticado bool) (http.Handler, string) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)
	var token string
	if autenticado {
		token = amb.token(t, subA, "aal2", time.Now())
	}
	op := httpapi.Opcoes{Auth: amb.cfg(t, true)}
	return httpapi.NewHandler(httpapi.New().ComFaturas(svc), op), token
}

func TestFaturasListaEDevolveValoresDerivados(t *testing.T) {
	svc := &faturaFalsa{faturas: []app.Fatura{{
		ID: uuid.New(), CartaoID: uuid.New(), Competencia: "2026-03", Status: "open",
		Total: 10000, Pago: 4000, EmAberto: 6000,
		Fechamento: time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC),
		Vencimento: time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC),
	}}}
	h, token := servidorComFaturas(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/cards/"+uuid.NewString()+"/invoices?status=open", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	var pagina httpapi.InvoicePage
	if err := json.Unmarshal(rec.Body.Bytes(), &pagina); err != nil {
		t.Fatalf("corpo não é InvoicePage: %v", err)
	}
	if len(pagina.Items) != 1 {
		t.Fatalf("itens = %d, quer 1", len(pagina.Items))
	}
	f := pagina.Items[0]
	if f.Total != 10000 || f.PaidAmount != 4000 || f.OpenAmount == nil || *f.OpenAmount != 6000 {
		t.Errorf("valores = total %d pago %d aberto %v, quer 10000/4000/6000", f.Total, f.PaidAmount, f.OpenAmount)
	}
	if svc.ultimoUser != subA || svc.filtro.Status != "open" {
		t.Errorf("serviço recebeu user %q filtro %q", svc.ultimoUser, svc.filtro.Status)
	}
}

func TestFaturasPagarDevolveFaturaAtualizada(t *testing.T) {
	svc := &faturaFalsa{}
	h, token := servidorComFaturas(t, svc, true)

	conta := uuid.NewString()
	corpo := `{"accountId":"` + conta + `","amount":4000,"date":"2026-03-10"}`
	rec := fazer(t, h, http.MethodPost, "/api/v1/cards/"+uuid.NewString()+"/invoices/2026-03/pay", token, corpo)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	if svc.competenc != "2026-03" || svc.pagamento.Valor != 4000 || svc.pagamento.Data != "2026-03-10" || svc.pagamento.ContaID.String() != conta {
		t.Errorf("serviço recebeu %q %+v", svc.competenc, svc.pagamento)
	}
	var inv httpapi.Invoice
	if err := json.Unmarshal(rec.Body.Bytes(), &inv); err != nil {
		t.Fatalf("corpo não é Invoice: %v", err)
	}
	if inv.PaidAmount != 4000 {
		t.Errorf("paidAmount = %d, quer 4000", inv.PaidAmount)
	}
}

func TestFaturasPagarRecusaCampoDesconhecido(t *testing.T) {
	svc := &faturaFalsa{}
	h, token := servidorComFaturas(t, svc, true)

	corpo := `{"accountId":"` + uuid.NewString() + `","amount":1,"date":"2026-03-10","userId":"outro"}`
	rec := fazer(t, h, http.MethodPost, "/api/v1/cards/"+uuid.NewString()+"/invoices/2026-03/pay", token, corpo)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400", rec.Code)
	}
	if svc.ultimoUser != "" {
		t.Error("serviço foi chamado com corpo inválido")
	}
}

func TestFaturasErrosDoServicoViramStatus(t *testing.T) {
	casos := []struct {
		nome   string
		erro   error
		status int
		codigo string
	}{
		{"regra violada", app.ErrRegraDeNegocio, http.StatusBadRequest, "regra_violada"},
		{"não encontrada", app.ErrNaoEncontrado, http.StatusNotFound, "nao_encontrado"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			h, token := servidorComFaturas(t, &faturaFalsa{erro: c.erro}, true)
			corpo := `{"accountId":"` + uuid.NewString() + `","amount":1,"date":"2026-03-10"}`
			rec := fazer(t, h, http.MethodPost, "/api/v1/cards/"+uuid.NewString()+"/invoices/2026-03/pay", token, corpo)
			if rec.Code != c.status {
				t.Fatalf("status = %d, quer %d: %s", rec.Code, c.status, rec.Body.String())
			}
		})
	}
}

func TestFaturasSemAuthDa401(t *testing.T) {
	h, _ := servidorComFaturas(t, &faturaFalsa{}, false)
	id := uuid.NewString()
	for _, c := range []struct{ method, caminho string }{
		{http.MethodGet, "/api/v1/cards/" + id + "/invoices"},
		{http.MethodPost, "/api/v1/cards/" + id + "/invoices/2026-03/pay"},
	} {
		rec := fazer(t, h, c.method, c.caminho, "", `{}`)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s = %d, quer 401", c.method, c.caminho, rec.Code)
		}
	}
}

// TestFaturasSemServicoDa501: sem banco configurado, rota segue em 501.
func TestFaturasSemServicoDa501(t *testing.T) {
	amb := novoAmbienteAuthLog(t)
	token := amb.token(t, subA, "aal2", time.Now())
	h := httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{Auth: amb.cfg(t, true)})
	rec := fazer(t, h, http.MethodGet, "/api/v1/cards/"+uuid.NewString()+"/invoices", token, "")
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, quer 501", rec.Code)
	}
}
