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

// orcamentoFalso é o dublê do serviço de orçamento: guarda o que recebeu e
// devolve o que o teste mandar.
type orcamentoFalso struct {
	erro        error
	ultimoUser  string
	competencia string
	categoriaID uuid.UUID
	valor       int64
	rollover    bool
	limiar      int
	gravou      bool
	excluiu     bool
	chamouMes   bool
}

func (o *orcamentoFalso) Mes(ctx context.Context, userID, competencia string) (*app.OrcamentoMes, error) {
	o.chamouMes = true
	o.ultimoUser = userID
	o.competencia = competencia
	if o.erro != nil {
		return nil, o.erro
	}
	return &app.OrcamentoMes{
		Competencia: competencia,
		Itens: []app.OrcamentoItem{{
			CategoriaID:   o.categoriaID,
			CategoriaNome: "Mercado",
			Orcado:        o.valor,
			Rollover:      o.rollover,
			Gasto:         1000,
			Disponivel:    o.valor - 1000,
		}},
	}, nil
}

func (o *orcamentoFalso) Gravar(ctx context.Context, userID, competencia string, categoriaID uuid.UUID, valor int64, rollover bool) error {
	o.ultimoUser = userID
	o.competencia = competencia
	o.categoriaID = categoriaID
	o.valor = valor
	o.rollover = rollover
	o.gravou = true
	return o.erro
}

func (o *orcamentoFalso) Excluir(ctx context.Context, userID, competencia string, categoriaID uuid.UUID) error {
	o.ultimoUser = userID
	o.categoriaID = categoriaID
	o.excluiu = true
	return o.erro
}

func (o *orcamentoFalso) Ack(ctx context.Context, userID, competencia string, categoriaID uuid.UUID, limiar int) error {
	o.ultimoUser = userID
	o.categoriaID = categoriaID
	o.limiar = limiar
	return o.erro
}

// servidorComOrcamento monta o handler com o dublê de orçamento.
func servidorComOrcamento(t *testing.T, svc httpapi.ServicoDeOrcamento, autenticado bool) (http.Handler, string) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)

	var token string
	if autenticado {
		token = amb.token(t, subA, "aal2", time.Now())
	}
	op := httpapi.Opcoes{Auth: amb.cfg(t, true)}
	return httpapi.NewHandler(httpapi.New().ComOrcamento(svc), op), token
}

func TestGetBudgetMonth(t *testing.T) {
	svc := &orcamentoFalso{categoriaID: uuid.New(), valor: 80000}
	h, token := servidorComOrcamento(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/budgets?competencia=2026-03", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	var corpo httpapi.BudgetMonth
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("corpo não é BudgetMonth: %v", err)
	}
	if corpo.Competencia != "2026-03" || len(corpo.Itens) != 1 {
		t.Fatalf("mês = %+v", corpo)
	}
	if corpo.Itens[0].Orcado != 80000 || corpo.Itens[0].CategoryName != "Mercado" {
		t.Fatalf("item = %+v", corpo.Itens[0])
	}
	if svc.ultimoUser != subA {
		t.Fatalf("serviço recebeu user_id %q, quer %q", svc.ultimoUser, subA)
	}
}

func TestGetBudgetMonthCompetenciaInvalida(t *testing.T) {
	svc := &orcamentoFalso{}
	h, token := servidorComOrcamento(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/budgets?competencia=2026-13", token, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
	if svc.chamouMes {
		t.Fatal("serviço foi chamado com competência inválida")
	}
}

func TestUpsertBudget(t *testing.T) {
	svc := &orcamentoFalso{}
	h, token := servidorComOrcamento(t, svc, true)
	cat := uuid.New()

	rec := fazer(t, h, http.MethodPut, "/api/v1/budgets/2026-03/"+cat.String(), token,
		`{"amount":80000,"rollover":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	if !svc.gravou || svc.valor != 80000 || !svc.rollover || svc.categoriaID != cat {
		t.Fatalf("serviço recebeu %+v", svc)
	}
	if svc.ultimoUser != subA || svc.competencia != "2026-03" {
		t.Fatalf("user/competência = %q/%q", svc.ultimoUser, svc.competencia)
	}
	var corpo httpapi.BudgetItem
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("corpo não é BudgetItem: %v", err)
	}
	if corpo.CategoryId != cat || corpo.Orcado != 80000 || !corpo.Rollover {
		t.Fatalf("item = %+v", corpo)
	}
}

func TestUpsertBudgetCorpoComCampoDesconhecido(t *testing.T) {
	svc := &orcamentoFalso{}
	h, token := servidorComOrcamento(t, svc, true)

	rec := fazer(t, h, http.MethodPut, "/api/v1/budgets/2026-03/"+uuid.New().String(), token,
		`{"amount":100,"rollover":false,"userId":"outro"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
	if svc.gravou {
		t.Fatal("serviço gravou corpo com campo desconhecido")
	}
}

func TestUpsertBudgetCategoriaAlheia(t *testing.T) {
	svc := &orcamentoFalso{erro: &app.ErroDeReferencia{Campo: "categoryId"}}
	h, token := servidorComOrcamento(t, svc, true)

	rec := fazer(t, h, http.MethodPut, "/api/v1/budgets/2026-03/"+uuid.New().String(), token,
		`{"amount":100,"rollover":false}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
}

func TestDeleteBudget(t *testing.T) {
	svc := &orcamentoFalso{}
	h, token := servidorComOrcamento(t, svc, true)
	cat := uuid.New()

	rec := fazer(t, h, http.MethodDelete, "/api/v1/budgets/2026-03/"+cat.String(), token, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, quer 204: %s", rec.Code, rec.Body.String())
	}
	if !svc.excluiu || svc.categoriaID != cat {
		t.Fatalf("serviço recebeu %+v", svc)
	}
}

func TestAckBudgetAlert(t *testing.T) {
	svc := &orcamentoFalso{}
	h, token := servidorComOrcamento(t, svc, true)

	rec := fazer(t, h, http.MethodPost, "/api/v1/budgets/2026-03/"+uuid.New().String()+"/ack", token,
		`{"threshold":90}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, quer 204: %s", rec.Code, rec.Body.String())
	}
	if svc.limiar != 90 {
		t.Fatalf("limiar = %d, quer 90", svc.limiar)
	}
}

func TestGetBudgetMonthSemToken(t *testing.T) {
	svc := &orcamentoFalso{}
	h, _ := servidorComOrcamento(t, svc, false)

	rec := fazer(t, h, http.MethodGet, "/api/v1/budgets?competencia=2026-03", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401: %s", rec.Code, rec.Body.String())
	}
}

func TestOrcamentoServicoDesligadoDa501(t *testing.T) {
	amb := novoAmbienteAuthLog(t)
	token := amb.token(t, subA, "aal2", time.Now())
	op := httpapi.Opcoes{Auth: amb.cfg(t, true)}
	h := httpapi.NewHandler(httpapi.New(), op)

	rec := fazer(t, h, http.MethodGet, "/api/v1/budgets?competencia=2026-03", token, "")
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, quer 501: %s", rec.Code, rec.Body.String())
	}
}
