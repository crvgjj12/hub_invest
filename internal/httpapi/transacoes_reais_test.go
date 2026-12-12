package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

func chamar(t *testing.T, h http.Handler, token, metodo, rota, corpo string, status int) map[string]any {
	t.Helper()
	req := httptest.NewRequest(metodo, "http://127.0.0.1"+rota, strings.NewReader(corpo))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", uuid.NewString())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != status {
		t.Fatalf("%s %s = %d, esperado %d: %s", metodo, rota, w.Code, status, w.Body)
	}
	out := map[string]any{}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestLancamentosMaisHTTPReal(t *testing.T) {
	ctx := context.Background()
	banco := subirPostgres(t, ctx)
	contas := app.NovoContasService(banco.app)
	conta, err := contas.CriarConta(ctx, subA, app.ContaEntrada{Nome: "Conta", Tipo: "checking"})
	if err != nil {
		t.Fatal(err)
	}
	cat, err := app.NovoCategoriasService(banco.app).CriarCategoria(ctx, subA, app.CategoriaEntrada{Nome: "Casa", Tipo: "expense", Natureza: "variable"})
	if err != nil {
		t.Fatal(err)
	}
	outra, err := app.NovoCategoriasService(banco.app).CriarCategoria(ctx, subA, app.CategoriaEntrada{Nome: "Luz", Tipo: "expense", Natureza: "variable"})
	if err != nil {
		t.Fatal(err)
	}
	amb := novoAmbienteAuthLog(t)
	token := amb.token(t, subA, "aal2", time.Now())
	h := httpapi.NewHandler(
		httpapi.NewComTresServicos(&contaFalsa{}, &categoriaFalsa{}, app.NovoTransacoesService(banco.app)),
		httpapi.Opcoes{Auth: amb.cfg(t, true)},
	)

	base := `{"kind":"expense","amount":1000,"date":"2026-03-15","accountId":"` + conta.ID.String() + `"`
	parte := `"splits":[{"categoryId":"` + cat.ID.String() + `","amount":400},{"categoryId":"` + outra.ID.String() + `","amount":`
	criado := chamar(t, h, token, "POST", "/api/v1/transactions",
		base+`,"notes":"obs","necessity":"essencial","tags":["viagem"],`+parte+`600}]}`, 201)
	rota := "/api/v1/transactions/" + criado["id"].(string)
	lido := chamar(t, h, token, "GET", rota, "", 200)
	for _, campo := range []string{"notes", "necessity", "tags", "splits"} {
		a, _ := json.Marshal(criado[campo])
		b, _ := json.Marshal(lido[campo])
		if string(a) == "null" || string(a) != string(b) {
			t.Fatalf("%s: criado %s, lido %s", campo, a, b)
		}
	}
	// o id devolvido pela API tem que ser o da tabela de tags.
	var idTag string
	if err := banco.super.QueryRow(ctx, `select id::text from app.tags where name = 'viagem'`).Scan(&idTag); err != nil {
		t.Fatal(err)
	}
	if got, _ := json.Marshal(lido["tags"]); string(got) != `[{"id":"`+idTag+`","name":"viagem"}]` {
		t.Fatalf("tags = %s, esperado id %s", got, idTag)
	}

	erro := chamar(t, h, token, "POST", "/api/v1/transactions", base+`,`+parte+`500}]}`, 422)
	texto, _ := json.Marshal(erro)
	if !strings.Contains(string(texto), "divisao_soma_diferente") || !strings.Contains(string(texto), `"splits"`) {
		t.Fatalf("erro = %s", texto)
	}
	chamar(t, h, token, "POST", "/api/v1/transactions", base+`,"tags":["1","2","3","4","5","6","7","8","9","10","11"]}`, 422)
	chamar(t, h, token, "POST", "/api/v1/transactions", base+`,"necessity":"nenhuma"}`, 422)
	chamar(t, h, token, "POST", "/api/v1/transactions", base+`,"costCenterId":"`+uuid.NewString()+`"}`, 404)

	if got := chamar(t, h, token, "PATCH", rota, `{"amount":1000}`, 200); got["necessity"] != "essencial" {
		t.Fatalf("PATCH sem o campo apagou necessity: %v", got["necessity"])
	}
	if got := chamar(t, h, token, "PATCH", rota, `{"necessity":null}`, 200); got["necessity"] != nil {
		t.Fatalf("PATCH null nao limpou: %v", got["necessity"])
	}
	// PATCH sem costCenterId mantém o centro; com null, limpa.
	var centro string
	if err := banco.super.QueryRow(ctx, `insert into app.cost_centers (user_id, name) values ($1, 'Casa') returning id::text`, subA).Scan(&centro); err != nil {
		t.Fatal(err)
	}
	chamar(t, h, token, "PATCH", rota, `{"costCenterId":"`+centro+`"}`, 200)
	if got := chamar(t, h, token, "PATCH", rota, `{"amount":1000}`, 200); got["costCenterId"] != centro {
		t.Fatalf("PATCH sem o campo apagou o centro: %v", got["costCenterId"])
	}
	if got := chamar(t, h, token, "PATCH", rota, `{"costCenterId":null}`, 200); got["costCenterId"] != nil {
		t.Fatalf("PATCH null nao limpou o centro: %v", got["costCenterId"])
	}
	ruim := chamar(t, h, token, "PATCH", rota, `{"segredo_do_usuario":1}`, 400)
	if texto, _ := json.Marshal(ruim); strings.Contains(string(texto), "segredo_do_usuario") {
		t.Fatalf("erro devolve o texto enviado: %s", texto)
	}
}
