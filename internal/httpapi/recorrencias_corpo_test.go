package httpapi_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// Item 4 (#734): JSON inválido em recorrências devolve 400 com mensagem fixa.
// O texto do decoder (err.Error()) não pode chegar ao cliente; vai só para o log.
func TestRecorrenciaJSONInvalidoNaoEcoaODecoder(t *testing.T) {
	corpoRuim := `{"kind":` // JSON truncado

	// Pega o texto real do erro do decoder, para conferir que ele não aparece na resposta.
	var sonda map[string]any
	erroDecoder := json.Unmarshal([]byte(corpoRuim), &sonda)
	if erroDecoder == nil {
		t.Fatalf("corpo de teste deveria ser inválido")
	}
	trechoDoDecoder := erroDecoder.Error()

	casos := []struct {
		nome   string
		metodo string
		rota   string
		id     string
	}{
		{"criar", http.MethodPost, "/api/v1/recurrences", ""},
		{"editar", http.MethodPatch, "/api/v1/recurrences/" + idRecorrencia, ""},
		{"confirmar", http.MethodPost, "/api/v1/recurrences/" + idRecorrencia + "/confirm", ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			svc := &recorrenciaFalsa{}
			h, token := servidorComRecorrencias(t, svc, true)

			rec := fazer(t, h, c.metodo, c.rota, token, corpoRuim)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
			}
			corpo := rec.Body.String()
			if !strings.Contains(corpo, "corpo JSON inválido") {
				t.Fatalf("mensagem fixa ausente: %s", corpo)
			}
			if strings.Contains(corpo, trechoDoDecoder) {
				t.Fatalf("resposta ecoa o decoder (%q): %s", trechoDoDecoder, corpo)
			}
			if svc.chamadas != 0 {
				t.Fatalf("serviço chamado com corpo inválido")
			}
		})
	}
}
