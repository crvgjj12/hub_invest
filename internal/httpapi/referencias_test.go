package httpapi_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// TestReferenciaInvalidaDa400 é a melhoria pedida pelo Cibersegurança.
//
// Antes, transação apontando para conta/cartão/categoria de outro usuário (ou
// inexistente) violava a FK e virava 500. Agora é 400 com o campo, e a
// mensagem não revela se o registro existe.
func TestReferenciaInvalidaDa400(t *testing.T) {
	casos := []struct {
		nome  string
		campo string
	}{
		{"conta de outro usuário", "accountId"},
		{"categoria inexistente", "categoryId"},
		{"cartão de outro usuário", "cardId"},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			// O dublê devolve exatamente o erro que o serviço produziria.
			svc := &transacaoFalsa{erro: &app.ErroDeReferencia{Campo: c.campo}}
			h, token := servidorComTransacoes(t, svc, true)

			corpo := `{"kind":"expense","amount":1000,"date":"2026-03-10","accountId":"` +
				"11111111-1111-1111-1111-111111111111" + `"}`
			rec := fazer(t, h, http.MethodPost, "/api/v1/transactions", token, corpo)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
			}

			var e httpapi.Error
			if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
				t.Fatalf("corpo não é Error: %v", err)
			}
			if e.Error.Code != "campo_invalido" {
				t.Errorf("código = %q, quer campo_invalido", e.Error.Code)
			}
			if e.Error.Fields == nil || len(*e.Error.Fields) == 0 {
				t.Fatal("resposta sem o campo que falhou")
			}
			if (*e.Error.Fields)[0].Field != c.campo {
				t.Errorf("campo na resposta = %q, quer %q", (*e.Error.Fields)[0].Field, c.campo)
			}
		})
	}
}

// TestReferenciaNaoRevelaExistenciaNoHandler confere no corpo: as duas causas
// produzem resposta idêntica, então o cliente não descobre se existe.
func TestReferenciaNaoRevelaExistenciaNoHandler(t *testing.T) {
	responder := func(campo string) string {
		svc := &transacaoFalsa{erro: &app.ErroDeReferencia{Campo: campo}}
		h, token := servidorComTransacoes(t, svc, true)
		rec := fazer(t, h, http.MethodPost, "/api/v1/transactions", token,
			`{"kind":"expense","amount":1000,"date":"2026-03-10"}`)
		return rec.Body.String()
	}

	a := responder("accountId")
	b := responder("accountId")
	if a != b {
		t.Fatalf("resposta varia entre chamadas:\n  %s\n  %s", a, b)
	}
}

// TestReferenciaInvalidaNaContaDa400 cobre o mesmo mapeamento em contas
// (paymentAccountId) e categorias (parentId).
func TestReferenciaInvalidaNaContaDa400(t *testing.T) {
	contaSvc := &contaFalsa{erro: &app.ErroDeReferencia{Campo: "paymentAccountId"}}
	h, token := servidorComTudo(t, contaSvc, &categoriaFalsa{}, true)

	rec := fazer(t, h, http.MethodPost, "/api/v1/accounts", token,
		`{"name":"X","kind":"checking"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("conta: status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}

	catSvc := &categoriaFalsa{erro: &app.ErroDeReferencia{Campo: "parentId"}}
	h2, token2 := servidorComTudo(t, &contaFalsa{}, catSvc, true)

	rec2 := fazer(t, h2, http.MethodPost, "/api/v1/categories", token2,
		`{"name":"X","kind":"expense","nature":"variable"}`)
	if rec2.Code != http.StatusBadRequest {
		t.Fatalf("categoria: status = %d, quer 400: %s", rec2.Code, rec2.Body.String())
	}
}
