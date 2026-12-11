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

// sazonaisFalso guarda o que o handler enviou e devolve o que o teste mandar.
type sazonaisFalso struct {
	erro       error
	ultimoUser string
	itens      []app.DespesaSazonal
	criada     *app.DespesaSazonal
	editada    *app.DespesaSazonal
	excluiu    bool
	entrada    app.DespesaSazonalEntrada
	edicao     app.DespesaSazonalEdicao
}

func (s *sazonaisFalso) ListarSazonais(ctx context.Context, userID string, pagina app.Pagina) ([]app.DespesaSazonal, *app.ProximoCursor, error) {
	s.ultimoUser = userID
	return s.itens, nil, s.erro
}

func (s *sazonaisFalso) ObterSazonal(ctx context.Context, userID string, id uuid.UUID) (*app.DespesaSazonal, error) {
	s.ultimoUser = userID
	return nil, s.erro
}

func (s *sazonaisFalso) CriarSazonal(ctx context.Context, userID string, in app.DespesaSazonalEntrada) (*app.DespesaSazonal, error) {
	s.ultimoUser = userID
	s.entrada = in
	if s.erro != nil {
		return nil, s.erro
	}
	if s.criada != nil {
		return s.criada, nil
	}
	return &app.DespesaSazonal{
		ID: uuid.New(), Nome: in.Nome, CategoriaID: in.CategoriaID,
		Valor: in.Valor, Inicio: in.Inicio, Vencimento: in.Vencimento,
	}, nil
}

func (s *sazonaisFalso) EditarSazonal(ctx context.Context, userID string, id uuid.UUID, in app.DespesaSazonalEdicao) (*app.DespesaSazonal, error) {
	s.ultimoUser = userID
	s.edicao = in
	if s.erro != nil {
		return nil, s.erro
	}
	if s.editada != nil {
		return s.editada, nil
	}
	return &app.DespesaSazonal{
		ID: id, Nome: "IPTU", Valor: 100000, Inicio: "2027-01", Vencimento: "2027-03",
	}, nil
}

func (s *sazonaisFalso) ExcluirSazonal(ctx context.Context, userID string, id uuid.UUID) error {
	s.ultimoUser = userID
	s.excluiu = true
	return s.erro
}

func servidorComSazonais(t *testing.T, svc httpapi.ServicoDeSazonais) (http.Handler, string) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)
	token := amb.token(t, subA, "aal2", time.Now())
	return httpapi.NewHandler(httpapi.New().ComSazonais(svc), httpapi.Opcoes{Auth: amb.cfg(t, true)}), token
}

func TestListSeasonalExpenses(t *testing.T) {
	svc := &sazonaisFalso{itens: []app.DespesaSazonal{{
		ID: uuid.New(), Nome: "IPTU", CategoriaID: uuid.New(),
		Valor: 100000, Inicio: "2027-01", Vencimento: "2027-03",
	}}}
	h, token := servidorComSazonais(t, svc)

	rec := fazer(t, h, http.MethodGet, "/api/v1/seasonal-expenses", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	var corpo httpapi.SeasonalExpensePage
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("corpo não é SeasonalExpensePage: %v", err)
	}
	if len(corpo.Items) != 1 || corpo.Items[0].Name != "IPTU" {
		t.Fatalf("itens = %+v", corpo.Items)
	}
	if svc.ultimoUser != subA {
		t.Fatalf("serviço recebeu user_id %q, quer %q", svc.ultimoUser, subA)
	}
}

func TestCreateSeasonalExpense(t *testing.T) {
	svc := &sazonaisFalso{}
	h, token := servidorComSazonais(t, svc)
	cat := uuid.New()

	rec := fazer(t, h, http.MethodPost, "/api/v1/seasonal-expenses", token,
		`{"name":"IPTU","categoryId":"`+cat.String()+`","amount":100000,"inicio":"2027-01","vencimento":"2027-03"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, quer 201: %s", rec.Code, rec.Body.String())
	}
	if svc.entrada.Nome != "IPTU" || svc.entrada.Valor != 100000 || svc.entrada.CategoriaID != cat {
		t.Fatalf("entrada = %+v", svc.entrada)
	}
	var corpo httpapi.SeasonalExpense
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("corpo não é SeasonalExpense: %v", err)
	}
	if corpo.Amount != 100000 {
		t.Fatalf("amount = %d", corpo.Amount)
	}
}

func TestCreateSeasonalExpenseCorpoComCampoDesconhecido(t *testing.T) {
	svc := &sazonaisFalso{}
	h, token := servidorComSazonais(t, svc)

	rec := fazer(t, h, http.MethodPost, "/api/v1/seasonal-expenses", token,
		`{"name":"IPTU","categoryId":"`+uuid.New().String()+`","amount":100,"inicio":"2027-01","vencimento":"2027-03","userId":"outro"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
	if svc.entrada.Nome != "" {
		t.Fatal("serviço criou com campo desconhecido")
	}
}

func TestUpdateSeasonalExpenseIdInvalido(t *testing.T) {
	svc := &sazonaisFalso{}
	h, token := servidorComSazonais(t, svc)

	rec := fazer(t, h, http.MethodPatch, "/api/v1/seasonal-expenses/nao-e-uuid", token, `{"name":"x"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
}

func TestUpdateSeasonalExpense(t *testing.T) {
	svc := &sazonaisFalso{}
	h, token := servidorComSazonais(t, svc)
	id := uuid.New()

	rec := fazer(t, h, http.MethodPatch, "/api/v1/seasonal-expenses/"+id.String(), token, `{"name":"IPTU 2027"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	if svc.edicao.Nome == nil || *svc.edicao.Nome != "IPTU 2027" {
		t.Fatalf("edição = %+v", svc.edicao)
	}
}

func TestDeleteSeasonalExpense(t *testing.T) {
	svc := &sazonaisFalso{}
	h, token := servidorComSazonais(t, svc)

	rec := fazer(t, h, http.MethodDelete, "/api/v1/seasonal-expenses/"+uuid.New().String(), token, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, quer 204: %s", rec.Code, rec.Body.String())
	}
	if !svc.excluiu {
		t.Fatal("serviço não recebeu a exclusão")
	}
}

func TestDeleteSeasonalExpenseNaoEncontrado(t *testing.T) {
	svc := &sazonaisFalso{erro: app.ErrNaoEncontrado}
	h, token := servidorComSazonais(t, svc)

	rec := fazer(t, h, http.MethodDelete, "/api/v1/seasonal-expenses/"+uuid.New().String(), token, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, quer 404: %s", rec.Code, rec.Body.String())
	}
}

func TestGetBudgetModel503020(t *testing.T) {
	svc := &orcamentoFalso{}
	h, token := servidorComOrcamento(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/budgets/2027-03/model-50-30-20", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	var corpo httpapi.BudgetModel503020
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("corpo não é BudgetModel503020: %v", err)
	}
	if corpo.Renda != 100000 || corpo.Necessidades != 50000 || corpo.Guardar != 20000 ||
		corpo.OrcadoFixo != 30000 || corpo.OrcadoVariavel != 20000 {
		t.Fatalf("modelo = %+v", corpo)
	}
}
