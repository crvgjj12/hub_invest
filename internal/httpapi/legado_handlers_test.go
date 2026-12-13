package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// H33: a rota da prévia da planilha antiga.

type legadoFalsa struct {
	previa     *app.PreviaLegado
	erro       error
	recebido   app.EntradaPreviaLegado
	ultimoUser string
}

func (l *legadoFalsa) Previa(_ context.Context, userID string, in app.EntradaPreviaLegado) (*app.PreviaLegado, error) {
	l.ultimoUser, l.recebido = userID, in
	return l.previa, l.erro
}

func servidorComLegado(t *testing.T, servico httpapi.ServicoDeImportacaoLegado) (http.Handler, string) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)
	token := amb.token(t, subA, "aal2", time.Now())
	srv := httpapi.NewComServicos(&contaFalsa{}, &categoriaFalsa{}).ComImportacaoLegado(servico)
	return httpapi.NewHandler(srv, httpapi.Opcoes{Auth: amb.cfg(t, true)}), token
}

// pedirLegado monta o POST com o cabeçalho obrigatório do contrato.
func pedirLegado(t *testing.T, h http.Handler, token, corpo string, comChave bool) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3333/api/v1/import/legacy", strings.NewReader(corpo))
	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("Content-Type", "application/json")
	if comChave {
		r.Header.Set("Idempotency-Key", "chave-de-teste-123456")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func corpoLegado(contaID uuid.UUID) string {
	return `{"referencia":"2026-03","accountId":"` + contaID.String() + `",` +
		`"legacy":{"mySalary":8000},"cards":[{"source":"inter","limit":100000,"closingDay":5,"dueDay":15}]}`
}

func TestPreviewLegacyImportResponde200ComItensETotais(t *testing.T) {
	contaID := uuid.New()
	servico := &legadoFalsa{previa: &app.PreviaLegado{
		Itens: []app.ItemPreviaLegado{{
			Origem: "salary", Acao: "criar", Tipo: domain.KindIncome,
			Valor: 800000, Competencia: "2026-03", Descricao: "Salário", Detalhe: "conta escolhida",
		}},
		Totais: []app.TotalPreviaLegado{{Origem: "salary", Criar: 1, Valor: 800000}},
	}}
	h, token := servidorComLegado(t, servico)

	rec := pedirLegado(t, h, token, corpoLegado(contaID), true)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var resposta httpapi.LegacyImportPreview
	if err := json.Unmarshal(rec.Body.Bytes(), &resposta); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(resposta.Items) != 1 || resposta.Items[0].Acao != "criar" {
		t.Fatalf("itens = %+v", resposta.Items)
	}
	if len(resposta.Totals) != 1 || resposta.Totals[0].Criar != 1 || resposta.Totals[0].Amount != 800000 {
		t.Fatalf("totais = %+v", resposta.Totals)
	}
	if servico.ultimoUser != subA {
		t.Errorf("usuario = %q, quer %q", servico.ultimoUser, subA)
	}
	if servico.recebido.ContaID != contaID || servico.recebido.Referencia != "2026-03" {
		t.Errorf("entrada = %+v", servico.recebido)
	}
	if len(servico.recebido.Cartoes) != 1 || servico.recebido.Cartoes[0].Fonte != "inter" {
		t.Errorf("cartões = %+v", servico.recebido.Cartoes)
	}
}

func TestPreviewLegacyImportSemIdempotencyKeyDa400(t *testing.T) {
	servico := &legadoFalsa{previa: &app.PreviaLegado{}}
	h, token := servidorComLegado(t, servico)

	rec := pedirLegado(t, h, token, corpoLegado(uuid.New()), false)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
}

func TestPreviewLegacyImportCorpoAcimaDe1MiBDa400(t *testing.T) {
	servico := &legadoFalsa{previa: &app.PreviaLegado{}}
	h, token := servidorComLegado(t, servico)

	grande := `{"referencia":"2026-03","accountId":"` + uuid.New().String() +
		`","legacy":{"mySalary":"` + strings.Repeat("9", 1<<20) + `"}}`
	rec := pedirLegado(t, h, token, grande, true)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
}

func TestPreviewLegacyImportContaDeOutroUsuarioDa404(t *testing.T) {
	servico := &legadoFalsa{erro: app.ErrNaoEncontrado}
	h, token := servidorComLegado(t, servico)

	rec := pedirLegado(t, h, token, corpoLegado(uuid.New()), true)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, quer 404: %s", rec.Code, rec.Body.String())
	}
}

func TestPreviewLegacyImportSemTokenDa401(t *testing.T) {
	h, _ := servidorComLegado(t, &legadoFalsa{previa: &app.PreviaLegado{}})
	r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3333/api/v1/import/legacy",
		strings.NewReader(corpoLegado(uuid.New())))
	r.Header.Set("Idempotency-Key", "chave-de-teste-123456")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401", rec.Code)
	}
}
