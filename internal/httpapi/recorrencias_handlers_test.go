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

// recorrenciaFalsa é o dublê do serviço de recorrências.
type recorrenciaFalsa struct {
	lista       []app.Recorrencia
	erro        error
	recebido    app.RecorrenciaEntrada
	edicao      app.RecorrenciaEdicao
	competencia string
	ultimoUser  string
	excluiu     bool
	chamadas    int
	pagina      app.Pagina
	proximo     *app.ProximoCursor
	lateFee     int
	interest    int
}

func (r *recorrenciaFalsa) DefinirEncargos(ctx context.Context, userID string, id uuid.UUID, lateFeeBp, interestMonthBp int) error {
	r.chamadas++
	r.ultimoUser = userID
	r.lateFee = lateFeeBp
	r.interest = interestMonthBp
	return r.erro
}

func (r *recorrenciaFalsa) CriarRecorrencia(ctx context.Context, userID string, in app.RecorrenciaEntrada) (*app.Recorrencia, error) {
	r.chamadas++
	r.ultimoUser = userID
	r.recebido = in
	if r.erro != nil {
		return nil, r.erro
	}
	return &app.Recorrencia{ID: uuid.New(), Kind: in.Kind, Valor: in.Valor, DiaDoMes: in.DiaDoMes, InicioCompetencia: in.InicioCompetencia, Ativa: true}, nil
}

func (r *recorrenciaFalsa) ObterRecorrencia(ctx context.Context, userID string, id uuid.UUID) (*app.Recorrencia, error) {
	r.chamadas++
	r.ultimoUser = userID
	if r.erro != nil {
		return nil, r.erro
	}
	return &app.Recorrencia{ID: id, Kind: "expense", Valor: 1000, DiaDoMes: 5, InicioCompetencia: "2026-03", Ativa: true}, nil
}

func (r *recorrenciaFalsa) ListarRecorrencias(ctx context.Context, userID string, pagina app.Pagina) ([]app.Recorrencia, *app.ProximoCursor, error) {
	r.chamadas++
	r.ultimoUser = userID
	r.pagina = pagina
	if r.erro != nil {
		return nil, nil, r.erro
	}
	return r.lista, r.proximo, nil
}

func (r *recorrenciaFalsa) EditarRecorrencia(ctx context.Context, userID string, id uuid.UUID, in app.RecorrenciaEdicao) (*app.Recorrencia, error) {
	r.chamadas++
	r.ultimoUser = userID
	r.edicao = in
	if r.erro != nil {
		return nil, r.erro
	}
	return &app.Recorrencia{ID: id, Kind: "expense", Valor: 1000, InicioCompetencia: "2026-03", Ativa: true}, nil
}

func (r *recorrenciaFalsa) ExcluirRecorrencia(ctx context.Context, userID string, id uuid.UUID) error {
	r.chamadas++
	r.ultimoUser = userID
	r.excluiu = true
	return r.erro
}

func (r *recorrenciaFalsa) ConfirmarOcorrencia(ctx context.Context, userID string, id uuid.UUID, competencia string) (*app.Transacao, error) {
	r.chamadas++
	r.ultimoUser = userID
	r.competencia = competencia
	if r.erro != nil {
		return nil, r.erro
	}
	return &app.Transacao{ID: uuid.New(), Tipo: "expense", Status: "posted", Valor: 1000, Competencia: competencia}, nil
}

func servidorComRecorrencias(t *testing.T, rec httpapi.ServicoDeRecorrencias, autenticado bool) (http.Handler, string) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)
	var token string
	if autenticado {
		token = amb.token(t, subA, "aal2", time.Now())
	}
	h := httpapi.NewHandler(
		httpapi.NewComQuatroServicos(&contaFalsa{}, &categoriaFalsa{}, &transacaoFalsa{}, rec),
		httpapi.Opcoes{Auth: amb.cfg(t, true)},
	)
	return h, token
}

const idRecorrencia = "22222222-2222-2222-2222-222222222222"

func TestCriarRecorrenciaDa201EPassaOsCampos(t *testing.T) {
	svc := &recorrenciaFalsa{}
	h, token := servidorComRecorrencias(t, svc, true)
	corpo := `{"kind":"expense","amount":12345,"dayOfMonth":31,"startCompetencia":"2026-03","endCompetencia":"2026-12","description":"Aluguel","accountId":"33333333-3333-3333-3333-333333333333"}`

	rec := fazer(t, h, http.MethodPost, "/api/v1/recurrences", token, corpo)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if svc.recebido.Kind != "expense" || svc.recebido.Valor != 12345 || svc.recebido.DiaDoMes != 31 {
		t.Fatalf("serviço recebeu %+v", svc.recebido)
	}
	if svc.recebido.InicioCompetencia != "2026-03" || svc.recebido.FimCompetencia == nil || *svc.recebido.FimCompetencia != "2026-12" {
		t.Fatalf("competências erradas: %+v", svc.recebido)
	}
	if svc.recebido.ContaID == nil {
		t.Fatalf("accountId não chegou ao serviço")
	}
	if svc.ultimoUser != subA {
		t.Fatalf("user_id = %q, esperava o do token", svc.ultimoUser)
	}
}

// 4.2: campo desconhecido é recusado antes do serviço.
func TestCriarRecorrenciaRecusaCampoDesconhecido(t *testing.T) {
	svc := &recorrenciaFalsa{}
	h, token := servidorComRecorrencias(t, svc, true)
	corpo := `{"kind":"expense","amount":100,"dayOfMonth":5,"startCompetencia":"2026-03","ativa":true}`

	rec := fazer(t, h, http.MethodPost, "/api/v1/recurrences", token, corpo)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if svc.chamadas != 0 {
		t.Fatalf("serviço chamado com corpo inválido")
	}
}

// 4.3: regra violada vira 400 regra_violada.
func TestRecorrenciaRegraVioladaDa400(t *testing.T) {
	svc := &recorrenciaFalsa{erro: app.ErrRegraDeNegocio}
	h, token := servidorComRecorrencias(t, svc, true)
	corpo := `{"kind":"expense","amount":100,"dayOfMonth":5,"startCompetencia":"2026-03"}`

	rec := fazer(t, h, http.MethodPost, "/api/v1/recurrences", token, corpo)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var erro struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &erro); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if erro.Error.Code != "regra_violada" {
		t.Fatalf("code = %q, esperava regra_violada", erro.Error.Code)
	}
}

// 4.3: referência inválida vira 400 campo_invalido.
func TestRecorrenciaReferenciaInvalidaDa400CampoInvalido(t *testing.T) {
	svc := &recorrenciaFalsa{erro: app.ErrCampoInvalido}
	h, token := servidorComRecorrencias(t, svc, true)
	corpo := `{"kind":"expense","amount":100,"dayOfMonth":5,"startCompetencia":"2026-03"}`

	rec := fazer(t, h, http.MethodPost, "/api/v1/recurrences", token, corpo)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var erro struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &erro)
	if erro.Error.Code != "campo_invalido" {
		t.Fatalf("code = %q, esperava campo_invalido", erro.Error.Code)
	}
}

// 6.3: cursor inválido vira 400 cursor_invalido.
func TestCursorInvalidoEmRecorrenciasDa400(t *testing.T) {
	svc := &recorrenciaFalsa{erro: app.ErrCursorInvalido}
	h, token := servidorComRecorrencias(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/recurrences?cursor=lixo", token, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var erro struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &erro)
	if erro.Error.Code != "cursor_invalido" {
		t.Fatalf("code = %q, esperava cursor_invalido", erro.Error.Code)
	}
}

// 6.1: listar devolve a página com o cursor do serviço.
func TestListarRecorrenciasDevolvePagina(t *testing.T) {
	svc := &recorrenciaFalsa{
		lista:   []app.Recorrencia{{ID: uuid.New(), Kind: "expense", Valor: 100, DiaDoMes: 5, InicioCompetencia: "2026-03", Ativa: true}},
		proximo: &app.ProximoCursor{Cursor: "prox", TemMais: true},
	}
	h, token := servidorComRecorrencias(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/recurrences?limit=1", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var page httpapi.RecurrencePage
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if len(page.Items) != 1 || page.Page == nil || page.Page.NextCursor == nil || *page.Page.NextCursor != "prox" {
		t.Fatalf("página inesperada: %+v", page)
	}
	if svc.pagina.Limite != 1 {
		t.Fatalf("limite chegou como %d", svc.pagina.Limite)
	}
}

// 6.1: obter, editar, excluir e confirmar.
func TestRotasDeRecorrenciaUmaAUma(t *testing.T) {
	svc := &recorrenciaFalsa{}
	h, token := servidorComRecorrencias(t, svc, true)
	base := "/api/v1/recurrences/" + idRecorrencia

	if rec := fazer(t, h, http.MethodGet, base, token, ""); rec.Code != http.StatusOK {
		t.Fatalf("obter: status = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := fazer(t, h, http.MethodPatch, base, token, `{"amount":2000,"dayOfMonth":10}`); rec.Code != http.StatusOK {
		t.Fatalf("editar: status = %d: %s", rec.Code, rec.Body.String())
	}
	if svc.edicao.Valor == nil || *svc.edicao.Valor != 2000 || svc.edicao.DiaDoMes == nil || *svc.edicao.DiaDoMes != 10 {
		t.Fatalf("edição não chegou: %+v", svc.edicao)
	}
	if rec := fazer(t, h, http.MethodPost, base+"/confirm", token, `{"competencia":"2026-04"}`); rec.Code != http.StatusOK {
		t.Fatalf("confirmar: status = %d: %s", rec.Code, rec.Body.String())
	}
	if svc.competencia != "2026-04" {
		t.Fatalf("competência = %q", svc.competencia)
	}
	if rec := fazer(t, h, http.MethodDelete, base, token, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("excluir: status = %d: %s", rec.Code, rec.Body.String())
	}
	if !svc.excluiu {
		t.Fatalf("serviço não recebeu a exclusão")
	}
}

// 6.1: id que não é UUID vira 400 antes do serviço.
func TestRecorrenciaIdInvalidoDa400(t *testing.T) {
	svc := &recorrenciaFalsa{}
	h, token := servidorComRecorrencias(t, svc, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/recurrences/nao-e-uuid", token, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if svc.chamadas != 0 {
		t.Fatalf("serviço chamado com id inválido")
	}
}

// 4.4: sem token, 401 em todas as rotas, e o serviço nunca é chamado.
func TestRecorrenciasSemAuthDa401(t *testing.T) {
	svc := &recorrenciaFalsa{}
	h, _ := servidorComRecorrencias(t, svc, false)
	casos := []struct{ metodo, caminho string }{
		{http.MethodGet, "/api/v1/recurrences"},
		{http.MethodPost, "/api/v1/recurrences"},
		{http.MethodGet, "/api/v1/recurrences/" + idRecorrencia},
		{http.MethodPatch, "/api/v1/recurrences/" + idRecorrencia},
		{http.MethodDelete, "/api/v1/recurrences/" + idRecorrencia},
		{http.MethodPost, "/api/v1/recurrences/" + idRecorrencia + "/confirm"},
	}
	for _, c := range casos {
		rec := fazer(t, h, c.metodo, c.caminho, "", "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s: status = %d, esperava 401", c.metodo, c.caminho, rec.Code)
		}
	}
	if svc.chamadas != 0 {
		t.Fatalf("serviço chamado sem autenticação")
	}
}

// 4.5: serviço desligado responde 501.
func TestRecorrenciasDesligadasDa501(t *testing.T) {
	amb := novoAmbienteAuthLog(t)
	h := httpapi.NewHandler(
		httpapi.NewComTresServicos(&contaFalsa{}, &categoriaFalsa{}, &transacaoFalsa{}),
		httpapi.Opcoes{Auth: amb.cfg(t, true)},
	)
	token := amb.token(t, subA, "aal2", time.Now())

	rec := fazer(t, h, http.MethodGet, "/api/v1/recurrences", token, "")
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, esperava 501", rec.Code)
	}
}
