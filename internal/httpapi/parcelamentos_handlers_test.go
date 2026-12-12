package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// parcelaFalsa é o dublê do serviço de parcelamentos. `donos` guarda quem é
// dono de cada plano, para provar o 404 de plano de outro usuário.
type parcelaFalsa struct {
	erro        error
	donos       map[uuid.UUID]string
	cartaoDe    string
	ultimoUser  string
	entrada     app.ParcelamentoEntrada
	chamouPrev  bool
	cancelou    uuid.UUID
	totalPrevia int64
}

func (f *parcelaFalsa) Previa(total int64, count, startNumber int, firstDate time.Time) ([]app.Parcela, error) {
	f.chamouPrev = true
	f.totalPrevia = total
	if f.erro != nil {
		return nil, f.erro
	}
	saida := []app.Parcela{}
	base := total / int64(count)
	resto := total - base*int64(count)
	for n := startNumber; n <= count; n++ {
		v := base
		if n == 1 {
			v += resto
		}
		saida = append(saida, app.Parcela{Number: n, Amount: v, Competencia: firstDate.AddDate(0, n-startNumber, 0).Format("2006-01")})
	}
	return saida, nil
}

func (f *parcelaFalsa) Criar(ctx context.Context, userID string, in app.ParcelamentoEntrada) (*app.Parcelamento, error) {
	f.ultimoUser = userID
	f.entrada = in
	if f.erro != nil {
		return nil, f.erro
	}
	if f.cartaoDe != "" && f.cartaoDe != userID {
		return nil, app.ErrNaoEncontrado
	}
	id := uuid.New()
	if f.donos != nil {
		f.donos[id] = userID
	}
	return &app.Parcelamento{
		ID: id, CartaoID: in.CartaoID, Total: in.Total, Count: in.Count, StartNumber: in.StartNumber,
		Transacoes: []app.Transacao{{
			ID: uuid.New(), Tipo: "expense", Status: "planned", Valor: in.Total / int64(in.Count),
			Data: in.PrimeiraData, Competencia: "2026-03", CartaoID: &in.CartaoID,
		}},
	}, nil
}

func (f *parcelaFalsa) Cancelar(ctx context.Context, userID string, planID uuid.UUID) error {
	f.ultimoUser = userID
	f.cancelou = planID
	if f.erro != nil {
		return f.erro
	}
	if dono, ok := f.donos[planID]; !ok || dono != userID {
		return app.ErrNaoEncontrado
	}
	return nil
}

func servidorComParcelamentos(t *testing.T, svc httpapi.ServicoDeParcelamentos) (http.Handler, string, string) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)
	tokenA := amb.token(t, subA, "aal2", time.Now())
	tokenB := amb.token(t, subB, "aal2", time.Now())
	op := httpapi.Opcoes{Auth: amb.cfg(t, true)}
	return httpapi.NewHandler(httpapi.New().ComParcelamentos(svc), op), tokenA, tokenB
}

func corpoCriar(extra string) string {
	return `{"cardId":"` + uuid.NewString() + `","total":10000,"count":3,"firstDate":"2026-03-10"` + extra + `}`
}

func TestParcelamentosPreviaDevolve200ComParcelasSomandoOTotal(t *testing.T) {
	svc := &parcelaFalsa{}
	h, token, _ := servidorComParcelamentos(t, svc)
	rec := fazer(t, h, http.MethodPost, "/api/v1/installments/preview", token, `{"total":10000,"count":3}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200: %s", rec.Code, rec.Body.String())
	}
	var prev httpapi.InstallmentPreview
	if err := json.Unmarshal(rec.Body.Bytes(), &prev); err != nil {
		t.Fatalf("corpo não é InstallmentPreview: %v", err)
	}
	var soma int64
	for _, p := range prev.Parts {
		soma += int64(p.Amount)
	}
	if len(prev.Parts) != 3 || prev.Count != 3 || prev.Total != 10000 || soma != 10000 {
		t.Errorf("prévia = %+v soma %d, quer 3 parcelas somando 10000", prev, soma)
	}
}

func TestParcelamentosCriaDevolve201EUsaUsuarioDoContexto(t *testing.T) {
	svc := &parcelaFalsa{}
	h, token, _ := servidorComParcelamentos(t, svc)
	rec := fazer(t, h, http.MethodPost, "/api/v1/installments", token, corpoCriar(`,"startNumber":2,"description":"Geladeira"`))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, quer 201: %s", rec.Code, rec.Body.String())
	}
	var plano httpapi.InstallmentPlan
	if err := json.Unmarshal(rec.Body.Bytes(), &plano); err != nil {
		t.Fatalf("corpo não é InstallmentPlan: %v", err)
	}
	if plano.Count != 3 || plano.StartNumber != 2 || len(plano.Transactions) != 1 {
		t.Errorf("plano = %+v", plano)
	}
	if svc.ultimoUser != subA || svc.entrada.StartNumber != 2 || svc.entrada.Descricao == nil || *svc.entrada.Descricao != "Geladeira" {
		t.Errorf("serviço recebeu user=%q entrada=%+v", svc.ultimoUser, svc.entrada)
	}
}

func TestParcelamentosCancelaDevolve204(t *testing.T) {
	svc := &parcelaFalsa{donos: map[uuid.UUID]string{}}
	h, token, _ := servidorComParcelamentos(t, svc)
	rec := fazer(t, h, http.MethodPost, "/api/v1/installments", token, corpoCriar(""))
	var plano httpapi.InstallmentPlan
	_ = json.Unmarshal(rec.Body.Bytes(), &plano)

	rec = fazer(t, h, http.MethodDelete, "/api/v1/installments/"+plano.Id.String(), token, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, quer 204: %s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Errorf("204 com corpo: %q", rec.Body.String())
	}
	if svc.cancelou != plano.Id || svc.ultimoUser != subA {
		t.Errorf("cancelou=%v user=%q", svc.cancelou, svc.ultimoUser)
	}
}

func TestParcelamentosOutroUsuarioRecebe404(t *testing.T) {
	svc := &parcelaFalsa{donos: map[uuid.UUID]string{}, cartaoDe: subA}
	h, tokenA, tokenB := servidorComParcelamentos(t, svc)

	// Cartão de A: B não consegue criar plano nele.
	rec := fazer(t, h, http.MethodPost, "/api/v1/installments", tokenB, corpoCriar(""))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("criar em cartão alheio: status = %d, quer 404: %s", rec.Code, rec.Body.String())
	}

	// Plano de A: B não consegue cancelar, A consegue.
	rec = fazer(t, h, http.MethodPost, "/api/v1/installments", tokenA, corpoCriar(""))
	var plano httpapi.InstallmentPlan
	_ = json.Unmarshal(rec.Body.Bytes(), &plano)
	rec = fazer(t, h, http.MethodDelete, "/api/v1/installments/"+plano.Id.String(), tokenB, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cancelar plano alheio: status = %d, quer 404: %s", rec.Code, rec.Body.String())
	}
	if rec = fazer(t, h, http.MethodDelete, "/api/v1/installments/"+plano.Id.String(), tokenA, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("dono cancela: status = %d, quer 204", rec.Code)
	}
}

func TestParcelamentosPayloadSemanticoInvalidoDevolve422(t *testing.T) {
	casos := []struct{ nome, rota, corpo string }{
		{"startNumber maior que count", "/api/v1/installments", corpoCriar(`,"startNumber":4`)},
		{"total zero", "/api/v1/installments", `{"cardId":"` + uuid.NewString() + `","total":0,"count":3,"firstDate":"2026-03-10"}`},
		{"total negativo", "/api/v1/installments", `{"cardId":"` + uuid.NewString() + `","total":-5,"count":3,"firstDate":"2026-03-10"}`},
		{"count 49", "/api/v1/installments", `{"cardId":"` + uuid.NewString() + `","total":100,"count":49,"firstDate":"2026-03-10"}`},
		{"prévia startNumber maior que count", "/api/v1/installments/preview", `{"total":10000,"count":3,"startNumber":5}`},
		{"prévia total zero", "/api/v1/installments/preview", `{"total":0,"count":3}`},
		{"cardId ausente", "/api/v1/installments", `{"total":1000,"count":3,"firstDate":"2026-03-10"}`},
		{"cardId zerado", "/api/v1/installments", `{"cardId":"00000000-0000-0000-0000-000000000000","total":1000,"count":3,"firstDate":"2026-03-10"}`},
		{"firstDate ausente", "/api/v1/installments", `{"cardId":"` + uuid.NewString() + `","total":1000,"count":3}`},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			svc := &parcelaFalsa{}
			h, token, _ := servidorComParcelamentos(t, svc)
			rec := fazer(t, h, http.MethodPost, c.rota, token, c.corpo)
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, quer 422: %s", rec.Code, rec.Body.String())
			}
			if svc.chamouPrev || svc.ultimoUser != "" {
				t.Errorf("serviço não devia ser chamado com payload inválido")
			}
		})
	}
}

func TestParcelamentosCorpoMalformadoOuComCampoExtraDevolve400SemEco(t *testing.T) {
	casos := map[string]string{
		"json quebrado":    `{"total":`,
		"campo extra":      corpoCriar(`,"userId":"` + subB + `"`),
		"tipo errado":      `{"total":"abc","count":3}`,
		"conteudo extra":   `{"total":100,"count":2}{"x":1}`,
		"campo sorrateiro": `{"total":100,"count":2,"segredoXYZ":1}`,
	}
	for nome, corpo := range casos {
		t.Run(nome, func(t *testing.T) {
			h, token, _ := servidorComParcelamentos(t, &parcelaFalsa{})
			rota := "/api/v1/installments/preview"
			if strings.Contains(corpo, "cardId") {
				rota = "/api/v1/installments"
			}
			rec := fazer(t, h, http.MethodPost, rota, token, corpo)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
			}
			for _, vazou := range []string{"segredoXYZ", "unknown field", "cannot unmarshal", "unexpected"} {
				if strings.Contains(rec.Body.String(), vazou) {
					t.Errorf("resposta ecoa detalhe interno %q: %s", vazou, rec.Body.String())
				}
			}
		})
	}
}

func TestParcelamentosErroInternoNaoEcoaTextoDoServico(t *testing.T) {
	svc := &parcelaFalsa{erro: errors.New("pq: senha do banco = hunter2")}
	h, token, _ := servidorComParcelamentos(t, svc)
	for _, req := range []struct{ metodo, rota, corpo string }{
		{http.MethodPost, "/api/v1/installments/preview", `{"total":100,"count":2}`},
		{http.MethodPost, "/api/v1/installments", corpoCriar("")},
		{http.MethodDelete, "/api/v1/installments/" + uuid.NewString(), ""},
	} {
		rec := fazer(t, h, req.metodo, req.rota, token, req.corpo)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("%s: status = %d, quer 500", req.rota, rec.Code)
		}
		if strings.Contains(rec.Body.String(), "hunter2") {
			t.Errorf("%s: resposta vazou o erro do serviço: %s", req.rota, rec.Body.String())
		}
	}
}

func TestParcelamentosErroDeRegraDoServicoDevolve422SemEco(t *testing.T) {
	svc := &parcelaFalsa{erro: errors.Join(app.ErrRegraDeNegocio, errors.New("detalhe interno ABC"))}
	h, token, _ := servidorComParcelamentos(t, svc)
	rec := fazer(t, h, http.MethodPost, "/api/v1/installments", token, corpoCriar(""))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, quer 422: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "ABC") {
		t.Errorf("resposta ecoa erro do serviço: %s", rec.Body.String())
	}
}

func TestParcelamentosSemTokenDevolve401(t *testing.T) {
	h, _, _ := servidorComParcelamentos(t, &parcelaFalsa{})
	rec := fazer(t, h, http.MethodPost, "/api/v1/installments", "", corpoCriar(""))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401", rec.Code)
	}
}
