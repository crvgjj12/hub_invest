package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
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
	// HX3-04c: ano e preenchimento.
	ano        int
	chamouAno  bool
	preencheu  int // quantas vezes Preencher foi chamado
	mesesGrava int // meses gravados pelo dublê (12 por Preencher válido)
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

func (o *orcamentoFalso) Ano(ctx context.Context, userID string, ano int) (*app.OrcamentoAno, error) {
	o.chamouAno = true
	o.ultimoUser = userID
	o.ano = ano
	if o.erro != nil {
		return nil, o.erro
	}
	meses := make([]app.OrcamentoAnoMes, 0, 12)
	for m := 1; m <= 12; m++ {
		meses = append(meses, app.OrcamentoAnoMes{Competencia: fmt.Sprintf("%04d-%02d", ano, m), Orcado: 5000, Gasto: 700})
	}
	return &app.OrcamentoAno{Ano: ano, Linhas: []app.OrcamentoAnoLinha{{
		CategoriaID: o.categoriaID, CategoriaNome: "Mercado", Meses: meses,
	}}}, nil
}

func (o *orcamentoFalso) Modelo503020(ctx context.Context, userID, competencia string) (*app.ModeloOrcamento, error) {
	o.ultimoUser = userID
	o.competencia = competencia
	if o.erro != nil {
		return nil, o.erro
	}
	return &app.ModeloOrcamento{
		Renda: 100000, Necessidades: 50000, Desejos: 30000, Guardar: 20000,
		OrcadoFixo: 30000, OrcadoVariavel: 20000,
	}, nil
}

func (o *orcamentoFalso) Preencher(ctx context.Context, userID string, categoriaID uuid.UUID, ano int, valor int64, rollover bool) error {
	o.ultimoUser = userID
	o.categoriaID = categoriaID
	o.ano = ano
	o.valor = valor
	o.rollover = rollover
	if o.erro != nil {
		return o.erro
	}
	o.preencheu++
	o.mesesGrava += 12
	return nil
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

// HX3-04c: /budgets/year é a rota anual, não a competência "year".
func TestGetBudgetYear(t *testing.T) {
	svc := &orcamentoFalso{categoriaID: uuid.New()}
	h, token := servidorComOrcamento(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/budgets/year?ano=2026", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	if svc.chamouMes {
		t.Fatal("GET /budgets/year caiu no handler de competência")
	}
	if !svc.chamouAno || svc.ano != 2026 || svc.ultimoUser != subA {
		t.Fatalf("serviço recebeu ano=%d user=%q", svc.ano, svc.ultimoUser)
	}
	var corpo httpapi.BudgetYear
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("corpo não é BudgetYear: %v", err)
	}
	if corpo.Ano != 2026 || len(corpo.Linhas) != 1 || len(corpo.Linhas[0].Meses) != 12 {
		t.Fatalf("ano = %+v", corpo)
	}
	if corpo.Linhas[0].Meses[0].Competencia != "2026-01" || corpo.Linhas[0].Meses[11].Competencia != "2026-12" {
		t.Fatalf("meses fora de ordem: %+v", corpo.Linhas[0].Meses)
	}
}

func TestGetBudgetYearAnoInvalido(t *testing.T) {
	svc := &orcamentoFalso{erro: fmt.Errorf("%w: ano", app.ErrCampoInvalido)}
	h, token := servidorComOrcamento(t, svc, true)

	// ano fora de 2000..2100 é recusado pelo serviço; sem ano, pelo contrato.
	rec := fazer(t, h, http.MethodGet, "/api/v1/budgets/year?ano=0", token, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ano=0: status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
	rec = fazer(t, h, http.MethodGet, "/api/v1/budgets/year", token, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("sem ano: status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
}

func TestFillBudgetYearGravaDozeMeses(t *testing.T) {
	svc := &orcamentoFalso{}
	h, token := servidorComOrcamento(t, svc, true)
	cat := uuid.New()

	rec := fazer(t, h, http.MethodPost, "/api/v1/budgets/fill", token,
		`{"categoryId":"`+cat.String()+`","ano":2026,"amount":45000,"rollover":true}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, quer 204: %s", rec.Code, rec.Body.String())
	}
	if svc.preencheu != 1 || svc.mesesGrava != 12 {
		t.Fatalf("preencheu=%d meses=%d, quer 1 chamada e 12 meses", svc.preencheu, svc.mesesGrava)
	}
	if svc.categoriaID != cat || svc.ano != 2026 || svc.valor != 45000 || !svc.rollover || svc.ultimoUser != subA {
		t.Fatalf("serviço recebeu %+v", svc)
	}
}

func TestFillBudgetYearCorpoComCampoDesconhecido(t *testing.T) {
	svc := &orcamentoFalso{}
	h, token := servidorComOrcamento(t, svc, true)

	rec := fazer(t, h, http.MethodPost, "/api/v1/budgets/fill", token,
		`{"categoryId":"`+uuid.New().String()+`","ano":2026,"amount":100,"rollover":false,"userId":"outro"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
	if svc.preencheu != 0 {
		t.Fatal("serviço preencheu com campo desconhecido")
	}
}

func TestFillBudgetYearCategoriaAlheiaEAnoInvalido(t *testing.T) {
	cat := uuid.New().String()
	corpo := `{"categoryId":"` + cat + `","ano":2026,"amount":100,"rollover":false}`

	svc := &orcamentoFalso{erro: &app.ErroDeReferencia{Campo: "categoryId"}}
	h, token := servidorComOrcamento(t, svc, true)
	rec := fazer(t, h, http.MethodPost, "/api/v1/budgets/fill", token, corpo)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "campo_invalido") {
		t.Fatalf("categoria alheia: status = %d, quer 400 campo_invalido: %s", rec.Code, rec.Body.String())
	}

	svc = &orcamentoFalso{erro: fmt.Errorf("%w: ano", app.ErrCampoInvalido)}
	h, token = servidorComOrcamento(t, svc, true)
	rec = fazer(t, h, http.MethodPost, "/api/v1/budgets/fill", token,
		`{"categoryId":"`+cat+`","ano":0,"amount":100,"rollover":false}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ano 0: status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
}

func TestBudgetYearEFillSemToken(t *testing.T) {
	svc := &orcamentoFalso{}
	h, _ := servidorComOrcamento(t, svc, false)

	for _, c := range []struct{ metodo, rota, corpo string }{
		{http.MethodGet, "/api/v1/budgets/year?ano=2026", ""},
		{http.MethodPost, "/api/v1/budgets/fill", `{}`},
	} {
		rec := fazer(t, h, c.metodo, c.rota, "", c.corpo)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s = %d, quer 401", c.metodo, c.rota, rec.Code)
		}
	}
}

func TestBudgetYearEFillServicoDesligadoDa501(t *testing.T) {
	amb := novoAmbienteAuthLog(t)
	token := amb.token(t, subA, "aal2", time.Now())
	h := httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{Auth: amb.cfg(t, true)})

	rec := fazer(t, h, http.MethodGet, "/api/v1/budgets/year?ano=2026", token, "")
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("year: status = %d, quer 501: %s", rec.Code, rec.Body.String())
	}
	rec = fazer(t, h, http.MethodPost, "/api/v1/budgets/fill", token,
		`{"categoryId":"`+uuid.New().String()+`","ano":2026,"amount":1,"rollover":false}`)
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("fill: status = %d, quer 501: %s", rec.Code, rec.Body.String())
	}
}
