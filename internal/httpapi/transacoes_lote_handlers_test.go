package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
)

func TestLoteHandler(t *testing.T) {
	id := uuid.New()
	corpo := `{"ids":["` + id.String() + `"],"op":"update","patch":{"costCenterId":null,"addTags":["x"]}}`
	casos := []struct {
		nome   string
		erro   error
		corpo  string
		status int
		contem string
	}{
		{"sucesso", nil, corpo, http.StatusNoContent, ""},
		{"ausente", &app.ErroDeLote{Ausentes: []uuid.UUID{id}}, corpo, http.StatusNotFound, id.String()},
		{"regra", &app.ErroDeLote{Regra: []uuid.UUID{id}}, corpo, http.StatusUnprocessableEntity, id.String()},
		{"validacao", &app.ErroDeValidacao{Codigo: "lote_invalido", Campo: "ids", Mensagem: "m"}, corpo, http.StatusUnprocessableEntity, "lote_invalido"},
		{"campo desconhecido", nil, `{"ids":["` + id.String() + `"],"op":"update","patch":{"valor":1}}`, http.StatusBadRequest, "corpo_invalido"},
		{"op invalida", nil, `{"ids":["` + id.String() + `"],"op":"x"}`, http.StatusBadRequest, "corpo_invalido"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			falso := &transacaoFalsa{erro: c.erro}
			h, token := servidorComTransacoes(t, falso, true)
			req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3333/api/v1/transactions/batch", strings.NewReader(c.corpo))
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != c.status || !strings.Contains(rec.Body.String(), c.contem) {
				t.Fatalf("status=%d corpo=%s", rec.Code, rec.Body.String())
			}
			if c.nome == "sucesso" {
				p := falso.lote.Patch
				if p == nil || !p.CentroID.Presente || p.CentroID.Valor != nil || p.Necessidade.Presente || len(p.AdicionaTags) != 1 {
					t.Errorf("patch = %+v", p)
				}
			}
		})
	}
}
