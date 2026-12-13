package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// TestCorpoInvalidoNaoEcoaODecoder garante que todas as rotas de escrita
// respondam 400 com code "corpo_invalido" e mensagem fixa quando o JSON é
// inválido, sem vazar err.Error() do decoder para o cliente.
func TestCorpoInvalidoNaoEcoaODecoder(t *testing.T) {
	corpoRuim := `{"kind":` // JSON truncado

	var sonda map[string]any
	erroDecoder := json.Unmarshal([]byte(corpoRuim), &sonda)
	if erroDecoder == nil {
		t.Fatalf("corpo de teste deveria ser inválido")
	}
	trechoDoDecoder := erroDecoder.Error()

	id := uuid.NewString()

	casos := []struct {
		nome           string
		metodo         string
		rota           string
		idempotencyKey string
		setup          func(t *testing.T) (http.Handler, string)
	}{
		{
			nome:   "criar conta",
			metodo: http.MethodPost,
			rota:   "/api/v1/accounts",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComContas(t, &contaFalsa{}, true)
			},
		},
		{
			nome:   "editar conta",
			metodo: http.MethodPatch,
			rota:   "/api/v1/accounts/" + id,
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComContas(t, &contaFalsa{}, true)
			},
		},
		{
			nome:   "criar categoria",
			metodo: http.MethodPost,
			rota:   "/api/v1/categories",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComTudo(t, &contaFalsa{}, &categoriaFalsa{}, true)
			},
		},
		{
			nome:   "editar categoria",
			metodo: http.MethodPatch,
			rota:   "/api/v1/categories/" + id,
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComTudo(t, &contaFalsa{}, &categoriaFalsa{}, true)
			},
		},
		{
			nome:   "criar cartao",
			metodo: http.MethodPost,
			rota:   "/api/v1/cards",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComCartoes(t, &cartaoFalso{}, true)
			},
		},
		{
			nome:   "editar cartao",
			metodo: http.MethodPatch,
			rota:   "/api/v1/cards/" + id,
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComCartoes(t, &cartaoFalso{}, true)
			},
		},
		{
			nome:   "pagar fatura",
			metodo: http.MethodPost,
			rota:   "/api/v1/cards/" + id + "/invoices/2026-03/pay",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComFaturas(t, &faturaFalsa{}, true)
			},
		},
		{
			nome:   "gravar orcamento",
			metodo: http.MethodPut,
			rota:   "/api/v1/budgets/2026-03/" + id,
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComOrcamento(t, &orcamentoFalso{}, true)
			},
		},
		{
			nome:   "ack alerta orcamento",
			metodo: http.MethodPost,
			rota:   "/api/v1/budgets/2026-03/" + id + "/ack",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComOrcamento(t, &orcamentoFalso{}, true)
			},
		},
		{
			nome:   "preencher orcamento ano",
			metodo: http.MethodPost,
			rota:   "/api/v1/budgets/fill",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComOrcamento(t, &orcamentoFalso{}, true)
			},
		},
		{
			nome:   "criar meta",
			metodo: http.MethodPost,
			rota:   "/api/v1/goals",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorDeMetas(t, &metaFalsa{}, true)
			},
		},
		{
			nome:   "editar meta",
			metodo: http.MethodPatch,
			rota:   "/api/v1/goals/" + id,
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorDeMetas(t, &metaFalsa{}, true)
			},
		},
		{
			nome:   "contribuir meta",
			metodo: http.MethodPost,
			rota:   "/api/v1/goals/" + id + "/contributions",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorDeMetas(t, &metaFalsa{}, true)
			},
		},
		{
			nome:   "configurar reserva emergencia",
			metodo: http.MethodPut,
			rota:   "/api/v1/goals/emergency-fund",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorDeMetas(t, &metaFalsa{}, true)
			},
		},
		{
			nome:           "excluir conta privacidade",
			metodo:         http.MethodDelete,
			rota:           "/api/v1/privacy/account",
			idempotencyKey: "chave-delete-12345678",
			setup: func(t *testing.T) (http.Handler, string) {
				h, amb := servidorComPrivacidade(t, &privacidadeFalsa{}, false)
				return h, amb.token(t, subA, "aal2", time.Now())
			},
		},
		{
			nome:   "criar recorrencia",
			metodo: http.MethodPost,
			rota:   "/api/v1/recurrences",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComRecorrencias(t, &recorrenciaFalsa{}, true)
			},
		},
		{
			nome:   "editar recorrencia",
			metodo: http.MethodPatch,
			rota:   "/api/v1/recurrences/" + id,
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComRecorrencias(t, &recorrenciaFalsa{}, true)
			},
		},
		{
			nome:   "confirmar recorrencia",
			metodo: http.MethodPost,
			rota:   "/api/v1/recurrences/" + id + "/confirm",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComRecorrencias(t, &recorrenciaFalsa{}, true)
			},
		},
		{
			nome:   "criar despesa sazonal",
			metodo: http.MethodPost,
			rota:   "/api/v1/seasonal-expenses",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComSazonais(t, &sazonaisFalso{})
			},
		},
		{
			nome:   "editar despesa sazonal",
			metodo: http.MethodPatch,
			rota:   "/api/v1/seasonal-expenses/" + id,
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComSazonais(t, &sazonaisFalso{})
			},
		},
		{
			nome:   "criar transacao",
			metodo: http.MethodPost,
			rota:   "/api/v1/transactions",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComTransacoes(t, &transacaoFalsa{}, true)
			},
		},
		{
			nome:   "editar transacao",
			metodo: http.MethodPatch,
			rota:   "/api/v1/transactions/" + id,
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComTransacoes(t, &transacaoFalsa{}, true)
			},
		},
		{
			nome:   "criar regra de categoria",
			metodo: http.MethodPost,
			rota:   "/api/v1/category-rules",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComRegras(t, &regrasFalsa{}, true)
			},
		},
		{
			nome:   "dispensar sugestao de regra",
			metodo: http.MethodPost,
			rota:   "/api/v1/category-rules/suggestions/dismiss",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComRegras(t, &regrasFalsa{}, true)
			},
		},
		{
			nome:   "editar regra de categoria",
			metodo: http.MethodPatch,
			rota:   "/api/v1/category-rules/" + id,
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComRegras(t, &regrasFalsa{}, true)
			},
		},
		{
			nome:   "checar transacao duplicada",
			metodo: http.MethodPost,
			rota:   "/api/v1/transactions/duplicate-check",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComRegras(t, &regrasFalsa{}, true)
			},
		},
		{
			nome:   "pagar conta",
			metodo: http.MethodPost,
			rota:   "/api/v1/bills/" + id + "/pay",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComContas(t, &contaFalsa{}, true)
			},
		},
		{
			nome:   "agendar conta",
			metodo: http.MethodPost,
			rota:   "/api/v1/bills/" + id + "/schedule",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComContas(t, &contaFalsa{}, true)
			},
		},
		{
			nome:   "encargos da conta",
			metodo: http.MethodPut,
			rota:   "/api/v1/bills/" + id + "/charges",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComContas(t, &contaFalsa{}, true)
			},
		},
		{
			nome:   "encargos da recorrencia",
			metodo: http.MethodPut,
			rota:   "/api/v1/recurrences/" + id + "/charges",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComRecorrencias(t, &recorrenciaFalsa{}, true)
			},
		},
		{
			nome:   "criar perfil de importacao",
			metodo: http.MethodPost,
			rota:   "/api/v1/imports/profiles",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComPerfis(t, &perfisFalsa{}, true)
			},
		},
		{
			nome:   "editar perfil de importacao",
			metodo: http.MethodPatch,
			rota:   "/api/v1/imports/profiles/" + id,
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComPerfis(t, &perfisFalsa{}, true)
			},
		},
		{
			nome:   "simular fatura",
			metodo: http.MethodPost,
			rota:   "/api/v1/cards/" + id + "/invoices/2026-03/simulate",
			setup: func(t *testing.T) (http.Handler, string) {
				return servidorComFaturas(t, &faturaFalsa{}, true)
			},
		},
	}

	corpoGrande := jsonComTamanho((1 << 20) + 1)

	variantes := []struct {
		nome        string
		corpo       string
		proibidoEco string
	}{
		{nome: "json_invalido", corpo: corpoRuim, proibidoEco: trechoDoDecoder},
		{nome: "acima_de_1mib", corpo: corpoGrande, proibidoEco: "request body too large"},
	}

	for _, c := range casos {
		for _, v := range variantes {
			t.Run(c.nome+"/"+v.nome, func(t *testing.T) {
				h, token := c.setup(t)
				var rec *httptest.ResponseRecorder
				if c.idempotencyKey != "" {
					rec = fazerComKey(t, h, c.metodo, c.rota, token, c.idempotencyKey, v.corpo)
				} else {
					rec = fazer(t, h, c.metodo, c.rota, token, v.corpo)
				}

				if rec.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
				}

				var resp httpapi.Error
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Fatalf("resposta não é JSON válido: %v (%s)", err, rec.Body.String())
				}
				if resp.Error.Code != "corpo_invalido" {
					t.Fatalf("error.code = %q, quer %q (%s)", resp.Error.Code, "corpo_invalido", rec.Body.String())
				}
				if resp.Error.Message != "corpo JSON inválido" {
					t.Fatalf("error.message = %q, quer %q", resp.Error.Message, "corpo JSON inválido")
				}
				if strings.Contains(rec.Body.String(), v.proibidoEco) {
					t.Fatalf("resposta ecoa o erro interno (%q): %s", v.proibidoEco, rec.Body.String())
				}
			})
		}
	}
}

func jsonComTamanho(n int) string {
	const prefixo = `{"name":"`
	const sufixo = `"}`
	preenchimento := n - len(prefixo) - len(sufixo)
	return prefixo + strings.Repeat("a", preenchimento) + sufixo
}

// TestDecodificarCorpoLimite1MiB trava o limite exato de 1 MiB (1<<20 bytes) e o
// fallback para 1 MiB quando limite <= 0.
func TestDecodificarCorpoLimite1MiB(t *testing.T) {
	const umMiB = 1 << 20
	corpoExato := jsonComTamanho(umMiB)
	corpoExcedido := jsonComTamanho(umMiB + 1)

	if len(corpoExato) != umMiB || len(corpoExcedido) != umMiB+1 {
		t.Fatalf("tamanhos inesperados: exato=%d excedido=%d", len(corpoExato), len(corpoExcedido))
	}

	casos := []struct {
		nome       string
		limite     int64
		corpo      string
		devePassar bool
	}{
		{nome: "limite_exato_1mib_passa", limite: umMiB, corpo: corpoExato, devePassar: true},
		{nome: "limite_1mib_mais_1_falha", limite: umMiB, corpo: corpoExcedido, devePassar: false},
		{nome: "limite_zero_cai_no_padrao_passa", limite: 0, corpo: corpoExato, devePassar: true},
		{nome: "limite_zero_cai_no_padrao_falha", limite: 0, corpo: corpoExcedido, devePassar: false},
		{nome: "limite_negativo_cai_no_padrao_passa", limite: -1, corpo: corpoExato, devePassar: true},
		{nome: "limite_negativo_cai_no_padrao_falha", limite: -1, corpo: corpoExcedido, devePassar: false},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(c.corpo))
			var dst struct {
				Name string `json:"name"`
			}
			err := httpapi.DecodificarCorpo(req, &dst, c.limite)
			if c.devePassar && err != nil {
				t.Fatalf("esperava sucesso, obteve erro: %v", err)
			}
			if !c.devePassar && err == nil {
				t.Fatalf("esperava erro para corpo com %d bytes e limite %d, mas passou", len(c.corpo), c.limite)
			}
		})
	}
}

// TestCorpoInvalidoNaSegundaLeituraDoPatchDeCartao cobre o JSON sintaticamente
// válido com tipo errado, que passa na primeira leitura do PATCH e falha na segunda.
func TestCorpoInvalidoNaSegundaLeituraDoPatchDeCartao(t *testing.T) {
	h, token := servidorComCartoes(t, &cartaoFalso{}, true)
	rec := fazer(t, h, http.MethodPatch, "/api/v1/cards/"+uuid.NewString(), token, `{"name":1}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quer 400: %s", rec.Code, rec.Body.String())
	}
	var resp httpapi.Error
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("resposta não é JSON válido: %v (%s)", err, rec.Body.String())
	}
	if resp.Error.Code != "corpo_invalido" || resp.Error.Message != "corpo JSON inválido" {
		t.Fatalf("erro = %q %q, quer corpo_invalido com mensagem fixa", resp.Error.Code, resp.Error.Message)
	}
}
