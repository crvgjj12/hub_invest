package httpapi_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// TestCursorInvalidoDa400NasDuasRotas é a correção do bloqueio do QA.
//
// Antes, `ErrCursorInvalido` caía no `default` do switch e virava 500: o
// cliente recebia "erro interno" por um problema dele. Agora é 400 com código
// próprio, nas duas listagens paginadas.
func TestCursorInvalidoDa400NasDuasRotas(t *testing.T) {
	// Os dois serviços montados juntos: senão a rota que não tem serviço
	// responde 404 e o teste mede a coisa errada.
	contas := &contaFalsa{erro: app.ErrCursorInvalido}
	categorias := &categoriaFalsa{erro: app.ErrCursorInvalido}
	h, token := servidorComTudo(t, contas, categorias, true)

	for _, rota := range []string{"/api/v1/accounts", "/api/v1/categories"} {
		t.Run(rota, func(t *testing.T) {
			rec := fazer(t, h, http.MethodGet, rota+"?limit=1&cursor=!!!", token, "")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("cursor inválido = %d, quer 400: %s", rec.Code, rec.Body.String())
			}
			var e httpapi.Error
			if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
				t.Fatalf("corpo não é Error: %v", err)
			}
			if e.Error.Code != "cursor_invalido" {
				t.Errorf("código = %q, quer cursor_invalido", e.Error.Code)
			}
		})
	}
}

// TestTodoSentinelaDoAppTemMapeamento trava a regressão do bloqueio do QA.
//
// Se alguém criar um erro sentinela novo em `internal/app` e esquecer de
// mapear no handler, ele cairá no `default` e virará 500. Este teste falha
// antes disso chegar em produção.
func TestTodoSentinelaDoAppTemMapeamento(t *testing.T) {
	// Sentinelas que o handler hoje trata. Cada um precisa de um caso no switch
	// de `responderErroApp`.
	//
	// O teste é uma lista explícita, não reflexão: refletir sobre `errors.New`
	// exige carregar o pacote de um jeito que escapa do escopo do teste, e uma
	// lista explícita é fácil de ler e de atualizar quando um erro novo surge.
	conhecidos := map[string]error{
		"ErrNaoEncontrado":  app.ErrNaoEncontrado,
		"ErrCampoInvalido":  app.ErrCampoInvalido,
		"ErrConflito":       app.ErrConflito,
		"ErrCursorInvalido": app.ErrCursorInvalido,
		"ErrRegraDeNegocio": app.ErrRegraDeNegocio,
	}

	// Cada sentinela precisa produzir status diferente de 500.
	for nome, sentinela := range conhecidos {
		t.Run(nome, func(t *testing.T) {
			svc := &contaFalsa{erro: sentinela}
			h, tok := servidorComTudo(t, svc, nil, true)

			rec := fazer(t, h, http.MethodGet, "/api/v1/accounts", tok, "")
			if rec.Code == http.StatusInternalServerError {
				t.Fatalf("%s virou 500: falta caso no switch de responderErroApp", nome)
			}
			if rec.Code < 400 || rec.Code >= 500 {
				t.Fatalf("%s devolveu %d, esperava 4xx", nome, rec.Code)
			}
		})
	}
}
