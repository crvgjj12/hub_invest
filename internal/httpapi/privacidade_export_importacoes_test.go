package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// TestExportImportacoesAnexos: dois usuarios no Postgres real. O downloadPath
// do export baixa o arquivo para o dono (200) e nao para o outro (404).
func TestExportImportacoesAnexos(t *testing.T) {
	ctx := context.Background()
	pool := subirPostgresAnexo(t, ctx)
	amb := novoAmbienteAuthLog(t)
	tokenA := amb.token(t, anexoUserA, "aal2", time.Now())
	tokenB := amb.token(t, anexoUserB, "aal2", time.Now())
	srv := httpapi.New().
		ComAnexos(httpapi.NovoPostgresAnexoStore(pool)).
		WithPrivacidade(app.NovoPrivacidadeService(pool))
	h := httpapi.NewHandler(srv, httpapi.Opcoes{Auth: amb.cfg(t, true)})

	chamar := func(req *http.Request) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	get := func(url, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, url, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Idempotency-Key", "export-teste-0000000001")
		return chamar(req)
	}

	txID := criarTransacaoTeste(t, ctx, pool, anexoUserA)
	png := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x01}
	up := chamar(reqMultipartAnexo(t,
		"http://127.0.0.1/api/v1/transactions/"+txID.String()+"/attachments",
		tokenA, "nota.png", "image/png", png))
	if up.Code != http.StatusCreated {
		t.Fatalf("upload = %d (%s)", up.Code, up.Body.String())
	}

	exportar := func(token string) (httpapi.UserDataExport, *httptest.ResponseRecorder) {
		rec := get("http://127.0.0.1/api/v1/privacy/export", token)
		if rec.Code != http.StatusOK {
			t.Fatalf("export = %d (%s)", rec.Code, rec.Body.String())
		}
		var out httpapi.UserDataExport
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		return out, rec
	}

	dono, rec := exportar(tokenA)
	if dono.Version != "2" {
		t.Fatalf("version = %q", dono.Version)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
	if got := rec.Header().Get("Content-Disposition"); got != `attachment; filename="hub_invest-export.json"` {
		t.Fatalf("Content-Disposition = %q", got)
	}
	if dono.Attachments == nil || len(*dono.Attachments) != 1 {
		t.Fatalf("attachments do dono: %v", dono.Attachments)
	}
	caminho := (*dono.Attachments)[0].DownloadPath
	if !strings.HasPrefix(caminho, "/api/v1/transactions/") {
		t.Fatalf("downloadPath = %q", caminho)
	}
	if r := get("http://127.0.0.1"+caminho, tokenA); r.Code != http.StatusOK {
		t.Fatalf("download do dono = %d", r.Code)
	}
	if r := get("http://127.0.0.1"+caminho, tokenB); r.Code != http.StatusNotFound {
		t.Fatalf("download do outro = %d; esperado 404", r.Code)
	}
	outro, _ := exportar(tokenB)
	if outro.Attachments == nil || len(*outro.Attachments) != 0 {
		t.Fatalf("anexo vazou para o outro usuario: %v", outro.Attachments)
	}
}
