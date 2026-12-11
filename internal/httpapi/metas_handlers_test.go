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

// metaFalsa e o dublê do servico de metas.
type metaFalsa struct {
	metas       []app.Meta
	contrib     []app.Contribuicao
	reserva     *app.ReservaView
	sugestoes   *app.SugestoesMetas
	erro        error
	recebido    app.MetaEntrada
	edicao      app.MetaEdicao
	contribIn   app.ContribuicaoEntrada
	meses       int
	competencia string
	excluiu     bool
	ultimoUser  string
}

func (m *metaFalsa) Listar(ctx context.Context, userID string) ([]app.Meta, error) {
	m.ultimoUser = userID
	return m.metas, m.erro
}

func (m *metaFalsa) Criar(ctx context.Context, userID string, in app.MetaEntrada) (*app.Meta, error) {
	m.ultimoUser = userID
	m.recebido = in
	if m.erro != nil {
		return nil, m.erro
	}
	criada := app.Meta{ID: uuid.New(), Tipo: in.Tipo, Nome: in.Nome,
		ValorAlvo: in.ValorAlvo, PassoArredondamento: in.PassoArredondamento}
	return &criada, nil
}

func (m *metaFalsa) Atualizar(ctx context.Context, userID string, id uuid.UUID, in app.MetaEdicao) (*app.Meta, error) {
	m.ultimoUser = userID
	m.edicao = in
	if m.erro != nil {
		return nil, m.erro
	}
	return &app.Meta{ID: id, Nome: "editada"}, nil
}

func (m *metaFalsa) Excluir(ctx context.Context, userID string, id uuid.UUID) error {
	m.ultimoUser = userID
	m.excluiu = true
	return m.erro
}

func (m *metaFalsa) ListarContribuicoes(ctx context.Context, userID string, id uuid.UUID) ([]app.Contribuicao, error) {
	m.ultimoUser = userID
	return m.contrib, m.erro
}

func (m *metaFalsa) RegistrarContribuicao(ctx context.Context, userID string, id uuid.UUID, in app.ContribuicaoEntrada) (*app.Contribuicao, error) {
	m.ultimoUser = userID
	m.contribIn = in
	if m.erro != nil {
		return nil, m.erro
	}
	// O servico soma a contribuicao; a releitura devolve valor novo.
	for i := range m.metas {
		if m.metas[i].ID == id {
			m.metas[i].ValorAtual += in.Valor
			if in.Tipo == "withdraw" {
				m.metas[i].ValorAtual -= 2 * in.Valor
			}
		}
	}
	return &app.Contribuicao{ID: uuid.New(), MetaID: id, Tipo: in.Tipo, Valor: in.Valor}, nil
}

func (m *metaFalsa) ObterReserva(ctx context.Context, userID string) (*app.ReservaView, error) {
	m.ultimoUser = userID
	if m.erro != nil {
		return nil, m.erro
	}
	return m.reserva, nil
}

func (m *metaFalsa) ConfigurarReserva(ctx context.Context, userID string, meses int, contaID *uuid.UUID) (*app.ReservaView, error) {
	m.ultimoUser = userID
	m.meses = meses
	if m.erro != nil {
		return nil, m.erro
	}
	return m.reserva, nil
}

func (m *metaFalsa) SugestoesMes(ctx context.Context, userID, competencia string) (*app.SugestoesMetas, error) {
	m.ultimoUser = userID
	m.competencia = competencia
	if m.erro != nil {
		return nil, m.erro
	}
	return m.sugestoes, nil
}

func servidorDeMetas(t *testing.T, svc httpapi.ServicoDeMetas, autenticado bool) (http.Handler, string) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)
	var token string
	if autenticado {
		token = amb.token(t, subA, "aal2", time.Now())
	}
	h := httpapi.NewHandler(httpapi.New().ComMetas(svc), httpapi.Opcoes{Auth: amb.cfg(t, true)})
	return h, token
}

func TestListGoalsDevolveItensEMarcos(t *testing.T) {
	svc := &metaFalsa{metas: []app.Meta{{ID: uuid.New(), Tipo: "goal", Nome: "Viagem",
		ValorAlvo: 100000, ValorAtual: 25000, ProgressoBp: 2500, Marcos: []int{25},
		MesesReserva: nil}}}
	h, token := servidorDeMetas(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/goals", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	var lista httpapi.GoalList
	if err := json.Unmarshal(rec.Body.Bytes(), &lista); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if len(lista.Itens) != 1 || lista.Itens[0].Name != "Viagem" {
		t.Fatalf("itens = %+v", lista.Itens)
	}
	if len(lista.Marcos) != 4 {
		t.Errorf("marcos = %v, quer 25/50/75/100", lista.Marcos)
	}
	if svc.ultimoUser != subA {
		t.Errorf("user_id = %q, quer %q", svc.ultimoUser, subA)
	}
}

func TestCreateGoalMapeiaCampos(t *testing.T) {
	svc := &metaFalsa{}
	h, token := servidorDeMetas(t, svc, true)

	corpo := `{"kind":"piggy_bank","name":"Reserva","targetAmount":50000,` +
		`"deadline":"2027-01-31","roundingStepCents":500}`
	rec := fazer(t, h, http.MethodPost, "/api/v1/goals", token, corpo)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, quer 201: %s", rec.Code, rec.Body.String())
	}
	if svc.recebido.Tipo != "piggy_bank" || svc.recebido.ValorAlvo != 50000 {
		t.Fatalf("entrada = %+v", svc.recebido)
	}
	if svc.recebido.Prazo == nil || *svc.recebido.Prazo != "2027-01-31" {
		t.Fatalf("prazo = %v", svc.recebido.Prazo)
	}
	var resumo httpapi.GoalSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &resumo); err != nil {
		t.Fatalf("corpo: %v", err)
	}
}

func TestCreateGoalValidaPassoEKind(t *testing.T) {
	svc := &metaFalsa{}
	h, token := servidorDeMetas(t, svc, true)

	rec := fazer(t, h, http.MethodPost, "/api/v1/goals", token,
		`{"kind":"goal","name":"X","targetAmount":100,"roundingStepCents":300}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("passo 300 = %d, quer 400", rec.Code)
	}
	rec = fazer(t, h, http.MethodPost, "/api/v1/goals", token,
		`{"kind":"cofre","name":"X","targetAmount":100}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("kind invalido = %d, quer 400", rec.Code)
	}
}

func TestUpdateGoalEIdInvalido(t *testing.T) {
	svc := &metaFalsa{}
	h, token := servidorDeMetas(t, svc, true)
	id := uuid.New()

	rec := fazer(t, h, http.MethodPatch, "/api/v1/goals/"+id.String(), token,
		`{"name":"Novo nome"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	if svc.edicao.Nome == nil || *svc.edicao.Nome != "Novo nome" {
		t.Fatalf("edicao = %+v", svc.edicao)
	}

	rec = fazer(t, h, http.MethodPatch, "/api/v1/goals/nao-e-uuid", token, `{"name":"x"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("id invalido = %d, quer 400", rec.Code)
	}
}

// TestDeleteGoalDeOutroUsuarioDa404 e a prova de seguranca da ficha: meta de
// outra pessoa nunca vira 403 (o 403 confirmaria que ela existe).
func TestDeleteGoalDeOutroUsuarioDa404(t *testing.T) {
	svc := &metaFalsa{erro: app.ErrNaoEncontrado}
	h, token := servidorDeMetas(t, svc, true)

	rec := fazer(t, h, http.MethodDelete, "/api/v1/goals/"+uuid.New().String(), token, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, quer 404", rec.Code)
	}
	if !svc.excluiu {
		t.Fatal("servico nao foi chamado")
	}
}

func TestDeleteGoalRemove(t *testing.T) {
	svc := &metaFalsa{}
	h, token := servidorDeMetas(t, svc, true)

	rec := fazer(t, h, http.MethodDelete, "/api/v1/goals/"+uuid.New().String(), token, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, quer 204", rec.Code)
	}
}

func TestListGoalContributions(t *testing.T) {
	svc := &metaFalsa{contrib: []app.Contribuicao{{ID: uuid.New(), MetaID: uuid.New(),
		Tipo: "deposit", Valor: 1000, Data: time.Now()}}}
	h, token := servidorDeMetas(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/goals/"+uuid.New().String()+"/contributions", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	var lista httpapi.GoalContributionList
	if err := json.Unmarshal(rec.Body.Bytes(), &lista); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if len(lista.Itens) != 1 || lista.Itens[0].Kind != "deposit" {
		t.Fatalf("itens = %+v", lista.Itens)
	}
}

func TestCreateGoalContributionDevolveMetaAtualizada(t *testing.T) {
	id := uuid.New()
	svc := &metaFalsa{metas: []app.Meta{{ID: id, Tipo: "goal", Nome: "Viagem", ValorAtual: 1000}}}
	h, token := servidorDeMetas(t, svc, true)

	rec := fazer(t, h, http.MethodPost, "/api/v1/goals/"+id.String()+"/contributions", token,
		`{"kind":"deposit","amount":500,"occurredOn":"2026-12-01"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, quer 201: %s", rec.Code, rec.Body.String())
	}
	var resumo httpapi.GoalSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &resumo); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if resumo.CurrentAmount != 1500 {
		t.Fatalf("valor atual = %d, quer 1500 (meta, nao contribuicao)", resumo.CurrentAmount)
	}
	if svc.contribIn.Tipo != "deposit" || svc.contribIn.Valor != 500 ||
		svc.contribIn.Data != "2026-12-01" {
		t.Fatalf("entrada = %+v", svc.contribIn)
	}
}

func TestCreateGoalContributionSaldoInsuficienteDa409(t *testing.T) {
	id := uuid.New()
	svc := &metaFalsa{erro: app.ErrConflito}
	h, token := servidorDeMetas(t, svc, true)

	rec := fazer(t, h, http.MethodPost, "/api/v1/goals/"+id.String()+"/contributions", token,
		`{"kind":"withdraw","amount":999999,"occurredOn":"2026-12-01"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, quer 409", rec.Code)
	}
}

func TestCreateGoalContributionValidaKind(t *testing.T) {
	svc := &metaFalsa{}
	h, token := servidorDeMetas(t, svc, true)

	rec := fazer(t, h, http.MethodPost, "/api/v1/goals/"+uuid.New().String()+"/contributions",
		token, `{"kind":"transfer","amount":100,"occurredOn":"2026-12-01"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("kind invalido = %d, quer 400", rec.Code)
	}
}

func TestGetEmergencyFund(t *testing.T) {
	meta := &app.Meta{ID: uuid.New(), Tipo: "emergency_fund", Nome: "Reserva", ValorAlvo: 600000}
	svc := &metaFalsa{reserva: &app.ReservaView{Meta: meta, MediaMensal: 100000,
		MesesComDados: 6, ValorAlvo: 600000, ValorAtual: 200000, Faltante: 400000,
		MensalNecessario: 33334}}
	h, token := servidorDeMetas(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/goals/emergency-fund", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	var vista httpapi.EmergencyFundView
	if err := json.Unmarshal(rec.Body.Bytes(), &vista); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if vista.Deficit != 400000 || vista.MonthsWithData != 6 || vista.Goal == nil {
		t.Fatalf("vista = %+v", vista)
	}
}

func TestUpsertEmergencyFundValidaMeses(t *testing.T) {
	svc := &metaFalsa{reserva: &app.ReservaView{MediaMensal: 1}}
	h, token := servidorDeMetas(t, svc, true)

	rec := fazer(t, h, http.MethodPut, "/api/v1/goals/emergency-fund", token,
		`{"emergencyMonths":6}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	if svc.meses != 6 {
		t.Fatalf("meses = %d, quer 6", svc.meses)
	}

	rec = fazer(t, h, http.MethodPut, "/api/v1/goals/emergency-fund", token,
		`{"emergencyMonths":37}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("meses 37 = %d, quer 400", rec.Code)
	}
}

func TestGetGoalSuggestions(t *testing.T) {
	metaID := uuid.New()
	svc := &metaFalsa{sugestoes: &app.SugestoesMetas{Competencia: "2026-12",
		TrocoTotal: 700, TrocoPorMeta: []app.TrocoMeta{{MetaID: metaID, Passo: 100, Troco: 350}},
		SobraDisponivel: 5000, Aportes: []app.AporteSugerido{{MetaID: metaID, Nome: "Viagem",
			Valor: 5000, Motivo: "prazo"}}}}
	h, token := servidorDeMetas(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/goals/suggestions?competencia=2026-12", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	var sugestoes httpapi.GoalSuggestions
	if err := json.Unmarshal(rec.Body.Bytes(), &sugestoes); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if sugestoes.RoundingTotal != 700 || sugestoes.RoundingPerGoal != 350 ||
		sugestoes.AvailableSurplus != 5000 || len(sugestoes.Allocations) != 1 {
		t.Fatalf("sugestoes = %+v", sugestoes)
	}
	if svc.competencia != "2026-12" {
		t.Fatalf("competencia = %q", svc.competencia)
	}

	rec = fazer(t, h, http.MethodGet, "/api/v1/goals/suggestions?competencia=12-2026", token, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("competencia invalida = %d, quer 400", rec.Code)
	}
}

// TestRotasDeMetasSemTokenDa401 cobre o checklist de seguranca em todas as rotas.
func TestRotasDeMetasSemTokenDa401(t *testing.T) {
	svc := &metaFalsa{}
	h, _ := servidorDeMetas(t, svc, false)
	id := uuid.New().String()

	casos := []struct{ method, caminho string }{
		{http.MethodGet, "/api/v1/goals"},
		{http.MethodPost, "/api/v1/goals"},
		{http.MethodGet, "/api/v1/goals/emergency-fund"},
		{http.MethodPut, "/api/v1/goals/emergency-fund"},
		{http.MethodGet, "/api/v1/goals/suggestions?competencia=2026-12"},
		{http.MethodPatch, "/api/v1/goals/" + id},
		{http.MethodDelete, "/api/v1/goals/" + id},
		{http.MethodGet, "/api/v1/goals/" + id + "/contributions"},
		{http.MethodPost, "/api/v1/goals/" + id + "/contributions"},
	}
	for _, c := range casos {
		rec := fazer(t, h, c.method, c.caminho, "", "")
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sem token = %d, quer 401", c.method, c.caminho, rec.Code)
		}
	}
}
