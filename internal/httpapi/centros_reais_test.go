package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

func TestCentrosETagsHTTPReal(t *testing.T) {
	ctx := context.Background()
	banco := subirPostgres(t, ctx)
	amb := novoAmbienteAuthLog(t)
	tokenA := amb.token(t, subA, "aal2", time.Now())
	tokenB := amb.token(t, subB, "aal2", time.Now())
	h := httpapi.NewHandler(
		httpapi.NewComServicos(&contaFalsa{}, &categoriaFalsa{}).ComCentros(app.NovoCentrosService(banco.app)),
		httpapi.Opcoes{Auth: amb.cfg(t, true)},
	)
	pedir := func(token, metodo, rota, corpo string, status int) string {
		t.Helper()
		w := fazer(t, h, metodo, rota, token, corpo)
		if w.Code != status {
			t.Fatalf("%s %s = %d, esperado %d: %s", metodo, rota, w.Code, status, w.Body)
		}
		return w.Body.String()
	}
	criar := func(token, nome string) string {
		t.Helper()
		var c httpapi.CostCenter
		corpo := pedir(token, http.MethodPost, "/api/v1/cost-centers", `{"name":"`+nome+`"}`, 201)
		if err := json.Unmarshal([]byte(corpo), &c); err != nil {
			t.Fatal(err)
		}
		return "/api/v1/cost-centers/" + c.Id.String()
	}
	duplicado := func(corpo string) {
		t.Helper()
		if !strings.Contains(corpo, `"centro_duplicado"`) {
			t.Fatalf("erro = %s", corpo)
		}
	}

	casa := criar(tokenA, "Casa")
	obra := criar(tokenA, "Obra")
	// Outro usuário pode repetir o nome.
	criar(tokenB, "Casa")
	pedir(tokenA, "POST", "/api/v1/cost-centers", `{"name":"  "}`, 400)
	pedir(tokenA, "POST", "/api/v1/cost-centers", `{"name":"`+strings.Repeat("á", 61)+`"}`, 400)
	criar(tokenA, strings.Repeat("á", 60))
	duplicado(pedir(tokenA, "POST", "/api/v1/cost-centers", `{"name":"casa"}`, 409))
	duplicado(pedir(tokenA, "PATCH", obra, `{"name":"CASA"}`, 409))
	pedir(tokenA, "PATCH", obra, `{}`, 400)
	pedir(tokenA, "PATCH", obra, `{"name":"Reforma"}`, 200)
	pedir(tokenB, "PATCH", casa, `{"name":"Minha"}`, 404)
	pedir(tokenB, "DELETE", casa, "", 404)

	// Arquivar tira da lista e não apaga o lançamento.
	conta, err := app.NovoContasService(banco.app).CriarConta(ctx, subA, app.ContaEntrada{Nome: "Conta", Tipo: "checking"})
	if err != nil {
		t.Fatal(err)
	}
	idCasa := strings.TrimPrefix(casa, "/api/v1/cost-centers/")
	var idTx string
	if err := banco.super.QueryRow(ctx, `insert into app.transactions
		(user_id, account_id, kind, amount, occurred_on, competencia, cost_center_id)
		values ($1, $2, 'expense', 100, '2026-03-15', '2026-03', $3) returning id::text`,
		subA, conta.ID, idCasa).Scan(&idTx); err != nil {
		t.Fatal(err)
	}
	pedir(tokenA, "DELETE", casa, "", 204)
	pedir(tokenA, "DELETE", casa, "", 404)
	if lista := pedir(tokenA, "GET", "/api/v1/cost-centers", "", 200); strings.Contains(lista, idCasa) || !strings.Contains(lista, "Reforma") {
		t.Fatalf("lista = %s", lista)
	}
	var vivos int
	if err := banco.super.QueryRow(ctx, `select count(*) from app.transactions
		where id = $1 and deleted_at is null and cost_center_id = $2`, idTx, idCasa).Scan(&vivos); err != nil || vivos != 1 {
		t.Fatalf("lançamento do centro arquivado: %d, %v", vivos, err)
	}

	if _, err := banco.super.Exec(ctx, `insert into app.tags (user_id, name) values ($1, 'viagem'), ($2, 'alheia')`, subA, subB); err != nil {
		t.Fatal(err)
	}
	if tags := pedir(tokenA, "GET", "/api/v1/tags", "", 200); !strings.Contains(tags, "viagem") || strings.Contains(tags, "alheia") {
		t.Fatalf("tags = %s", tags)
	}
}
