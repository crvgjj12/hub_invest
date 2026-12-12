package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// lotesFalsa e o dublê do servico de lotes de importacao.
type lotesFalsa struct {
	previa   *app.PreviaImportacao
	lote     *app.LoteImportacao
	lotes    []app.LoteImportacao
	proximo  *app.ProximoCursor
	erro     error
	recebeu  app.EntradaPrevia
	confirma app.EntradaConfirmacao
	pagina   app.Pagina
	undoID   uuid.UUID
}

func (l *lotesFalsa) Previa(ctx context.Context, userID string, in app.EntradaPrevia) (*app.PreviaImportacao, error) {
	l.recebeu = in
	return l.previa, l.erro
}

func (l *lotesFalsa) Confirmar(ctx context.Context, userID string, in app.EntradaConfirmacao) (*app.LoteImportacao, error) {
	l.confirma = in
	return l.lote, l.erro
}

func (l *lotesFalsa) ListarLotes(ctx context.Context, userID string, pagina app.Pagina) ([]app.LoteImportacao, *app.ProximoCursor, error) {
	l.pagina = pagina
	return l.lotes, l.proximo, l.erro
}

func (l *lotesFalsa) DesfazerLote(ctx context.Context, userID string, id uuid.UUID) (*app.LoteImportacao, error) {
	l.undoID = id
	return l.lote, l.erro
}

func servidorComLotes(t *testing.T, lotes httpapi.ServicoDeLotesImportacao, autenticado bool) (http.Handler, string) {
	t.Helper()
	amb := novoAmbienteAuthLog(t)
	var token string
	if autenticado {
		token = amb.token(t, subA, "aal2", time.Now())
	}
	srv := httpapi.NewComServicos(&contaFalsa{}, &categoriaFalsa{}).ComLotesImportacao(lotes)
	return httpapi.NewHandler(srv, httpapi.Opcoes{Auth: amb.cfg(t, true)}), token
}

func TestImportPreviewSemTokenDa401(t *testing.T) {
	h, _ := servidorComLotes(t, &lotesFalsa{}, false)
	rec := fazer(t, h, http.MethodPost, "/api/v1/imports/preview", "", "{}")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401", rec.Code)
	}
}

func TestImportPreviewMapeiaLinhas(t *testing.T) {
	alvo := uuid.New()
	svc := &lotesFalsa{previa: &app.PreviaImportacao{
		HashArquivo: "abc123", Formato: "ofx",
		Linhas: []app.LinhaPrevia{{
			Numero: 1, Data: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			Valor: 1050, Tipo: "expense", Descricao: "Padaria", Fitid: "id1",
			Duplicada: false, AvisoManual: true,
		}},
		Novas: 1, AvisosManuais: 1,
	}}
	h, token := servidorComLotes(t, svc, true)
	corpo := `{"targetKind":"account","targetId":"` + alvo.String() + `","format":"ofx","fileName":"e.ofx","contentText":"x"}`
	rec := fazer(t, h, http.MethodPost, "/api/v1/imports/preview", token, corpo)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var previa httpapi.ImportPreview
	if err := json.Unmarshal(rec.Body.Bytes(), &previa); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if previa.FileHash != "abc123" || len(previa.Linhas) != 1 {
		t.Fatalf("previa = %+v", previa)
	}
	linha := previa.Linhas[0]
	if linha.Amount != 1050 || linha.Description != "Padaria" || !linha.ManualWarning || linha.Fitid == nil {
		t.Fatalf("linha = %+v", linha)
	}
	if svc.recebeu.AlvoID != alvo || svc.recebeu.Formato != "ofx" {
		t.Fatalf("recebeu = %+v", svc.recebeu)
	}
}

func TestImportConfirmCria201(t *testing.T) {
	alvo := uuid.New()
	svc := &lotesFalsa{lote: &app.LoteImportacao{
		ID: uuid.New(), AlvoTipo: "account", AlvoID: alvo, Formato: "csv",
		NomeArquivo: "e.csv", ContagemItens: 2, ContagemDuplicados: 1,
		CriadoEm: time.Now(),
	}}
	h, token := servidorComLotes(t, svc, true)
	corpo := `{"targetKind":"account","targetId":"` + alvo.String() + `","format":"csv","fileName":"e.csv",` +
		`"itens":[{"occurredOn":"2026-01-05","amount":1050,"description":"Padaria","kind":"expense"},` +
		`{"occurredOn":"2026-01-06","amount":250000,"description":"Salario","kind":"income"}]}`
	rec := fazer(t, h, http.MethodPost, "/api/v1/imports/confirm", token, corpo)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if len(svc.confirma.Itens) != 2 || svc.confirma.Itens[0].Descricao != "Padaria" {
		t.Fatalf("itens = %+v", svc.confirma.Itens)
	}
	var lote httpapi.ImportBatch
	if err := json.Unmarshal(rec.Body.Bytes(), &lote); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if lote.ItemCount != 2 || lote.DuplicateCount == nil || *lote.DuplicateCount != 1 {
		t.Fatalf("lote = %+v", lote)
	}
}

func TestImportBatchesListaEPagina(t *testing.T) {
	svc := &lotesFalsa{
		lotes: []app.LoteImportacao{{
			ID: uuid.New(), AlvoTipo: "card", AlvoID: uuid.New(), Formato: "ofx",
			ContagemItens: 3, CriadoEm: time.Now(),
		}},
		proximo: &app.ProximoCursor{Cursor: "cur", TemMais: true},
	}
	h, token := servidorComLotes(t, svc, true)
	rec := fazer(t, h, http.MethodGet, "/api/v1/imports/batches?limit=10", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if svc.pagina.Limite != 10 {
		t.Fatalf("limite = %d, quer 10", svc.pagina.Limite)
	}
	var pagina httpapi.ImportBatchPage
	if err := json.Unmarshal(rec.Body.Bytes(), &pagina); err != nil {
		t.Fatalf("corpo: %v", err)
	}
	if len(pagina.Items) != 1 || pagina.Page == nil || pagina.Page.NextCursor == nil {
		t.Fatalf("pagina = %+v", pagina)
	}
}

func TestImportUndoConflitoDa409(t *testing.T) {
	svc := &lotesFalsa{erro: app.ErrConflito}
	h, token := servidorComLotes(t, svc, true)
	id := uuid.New()
	rec := fazer(t, h, http.MethodPost, "/api/v1/imports/batches/"+id.String()+"/undo", token, "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, quer 409: %s", rec.Code, rec.Body.String())
	}
	if svc.undoID != id {
		t.Fatalf("undo id = %s, quer %s", svc.undoID, id)
	}
}

func TestImportPreviewCorpoInvalidoDa400(t *testing.T) {
	h, token := servidorComLotes(t, &lotesFalsa{}, true)
	rec := fazer(t, h, http.MethodPost, "/api/v1/imports/preview", token, "{nao-json")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "nao-json") {
		t.Fatalf("corpo ecoou a entrada: %s", rec.Body.String())
	}
}


