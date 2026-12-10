package secure_test

// b08-supa parte E (2.1, 3.1, 3.3): conferências contra o projeto Supabase real.
//
// Variáveis lidas (nunca impressas):
//   SUPABASE_URL, SUPABASE_ANON_KEY                  projeto S0 v3 (free)
//   SUPABASE_TESTE_EMAIL, SUPABASE_TESTE_SENHA       usuário criado pelo CEO no painel SEM confirmar o e-mail (3.3)
//   HUB_EXIGIR_SUPABASE=1                            falha em vez de pular quando faltar variável
//
// Nota 2.1: desde 2025 o Supabase só entrega o OpenAPI de GET /rest/v1/ para a
// service_role (anon recebe 401). Por isso a lista de schemas expostos vem do
// erro PGRST106 do PostgREST, pedindo o perfil `app` com a anon key.

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

type alvoSupabase struct {
	url  string
	anon string
}

func exigirVar(t *testing.T, nomes ...string) []string {
	t.Helper()
	vals := make([]string, len(nomes))
	for i, n := range nomes {
		vals[i] = strings.TrimSpace(os.Getenv(n))
		if vals[i] != "" {
			continue
		}
		if os.Getenv("HUB_EXIGIR_SUPABASE") == "1" {
			t.Fatalf("%s não definido e HUB_EXIGIR_SUPABASE=1", n)
		}
		t.Skipf("%s não definido: teste contra o Supabase real pulado (defina HUB_EXIGIR_SUPABASE=1 para falhar)", n)
	}
	return vals
}

func supabaseAlvo(t *testing.T) alvoSupabase {
	t.Helper()
	v := exigirVar(t, "SUPABASE_URL", "SUPABASE_ANON_KEY")
	return alvoSupabase{url: strings.TrimRight(v[0], "/"), anon: v[1]}
}

// chamar faz a requisição com a anon key e devolve status e corpo (até 64 KiB).
// O corpo nunca contém a chave; mesmo assim ela é trocada por *** antes de qualquer mensagem.
func (a alvoSupabase) chamar(t *testing.T, metodo, caminho string, corpo []byte, extra map[string]string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(metodo, a.url+caminho, bytes.NewReader(corpo))
	if err != nil {
		t.Fatalf("montar requisição %s: %v", caminho, err)
	}
	req.Header.Set("apikey", a.anon)
	req.Header.Set("Authorization", "Bearer "+a.anon)
	if corpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range extra {
		req.Header.Set(k, v)
	}
	cli := &http.Client{Timeout: 20 * time.Second}
	resp, err := cli.Do(req)
	if err != nil {
		t.Fatalf("chamar %s: %s", caminho, strings.ReplaceAll(err.Error(), a.anon, "***"))
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	return resp.StatusCode, bytes.ReplaceAll(b, []byte(a.anon), []byte("***"))
}

func trecho(b []byte) string {
	s := string(b)
	if len(s) > 200 {
		s = s[:200] + "..."
	}
	return s
}

// schemasExpostos extrai a lista de schemas da resposta PGRST106. PostgREST
// antigo: message "The schema must be one of the following: a, b"; atual
// (visto em 10/12/2026): hint "Only the following schemas are exposed: a, b".
func schemasExpostos(msg string) []string {
	var resto string
	for _, marca := range []string{"one of the following:", "schemas are exposed:"} {
		if i := strings.Index(msg, marca); i >= 0 {
			resto = msg[i+len(marca):]
			break
		}
	}
	if resto == "" {
		return nil
	}
	var out []string
	for _, s := range strings.Split(resto, ",") {
		if s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), ".")); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func TestSchemasExpostosParser(t *testing.T) {
	got := schemasExpostos("The schema must be one of the following: public, graphql_public")
	if strings.Join(got, "|") != "public|graphql_public" {
		t.Fatalf("parser: %q", got)
	}
	got = schemasExpostos("Only the following schemas are exposed: public, graphql_public")
	if strings.Join(got, "|") != "public|graphql_public" {
		t.Fatalf("parser (hint atual): %q", got)
	}
	if schemasExpostos("outra coisa") != nil {
		t.Fatal("parser deveria devolver nil sem a marca")
	}
}

// 2.1: o PostgREST não pode aceitar nem listar o schema app.
func TestPostgRESTNaoExpoeSchemaApp(t *testing.T) {
	a := supabaseAlvo(t)
	status, corpo := a.chamar(t, http.MethodGet, "/rest/v1/b08_sonda?limit=0", nil,
		map[string]string{"Accept-Profile": "app"})
	if status >= 200 && status < 300 {
		t.Fatalf("PostgREST aceitou Accept-Profile: app (status %d): schema app EXPOSTO", status)
	}
	var e struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Hint    string `json:"hint"`
	}
	if err := json.Unmarshal(corpo, &e); err != nil || e.Code != "PGRST106" {
		t.Fatalf("esperava 406/PGRST106 do PostgREST, veio status %d: %s", status, trecho(corpo))
	}
	lista := schemasExpostos(e.Hint)
	if lista == nil {
		lista = schemasExpostos(e.Message)
	}
	if len(lista) == 0 {
		t.Fatalf("PGRST106 sem lista de schemas: %s", trecho(corpo))
	}
	for _, s := range lista {
		if s == "app" {
			t.Fatalf("schema app aparece entre os expostos: %v", lista)
		}
	}
	t.Logf("schemas expostos: %v (sem app)", lista)
}

// 3.1 (parte automatizável): confirmação de e-mail ligada = mailer_autoconfirm false.
func TestAuthExigeConfirmacaoDeEmail(t *testing.T) {
	a := supabaseAlvo(t)
	status, corpo := a.chamar(t, http.MethodGet, "/auth/v1/settings", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("GET /auth/v1/settings: status %d: %s", status, trecho(corpo))
	}
	var s struct {
		MailerAutoconfirm *bool `json:"mailer_autoconfirm"`
	}
	if err := json.Unmarshal(corpo, &s); err != nil || s.MailerAutoconfirm == nil {
		t.Fatalf("settings sem mailer_autoconfirm: %s", trecho(corpo))
	}
	if *s.MailerAutoconfirm {
		t.Fatal("Confirm email DESLIGADO no painel (mailer_autoconfirm=true): aplicar checklist 3.1")
	}
}

// 3.3: login com senha de usuário sem e-mail confirmado não recebe sessão.
// GoTrue responde 400 com error_code email_not_confirmed (a spec cita 401; vale "4xx sem token").
func TestLoginSemEmailConfirmadoRecusado(t *testing.T) {
	a := supabaseAlvo(t)
	cred := exigirVar(t, "SUPABASE_TESTE_EMAIL", "SUPABASE_TESTE_SENHA")
	corpoReq, _ := json.Marshal(map[string]string{"email": cred[0], "password": cred[1]})
	status, corpo := a.chamar(t, http.MethodPost, "/auth/v1/token?grant_type=password", corpoReq, nil)
	limpo := strings.ReplaceAll(strings.ReplaceAll(trecho(corpo), cred[1], "***"), cred[0], "<email>")
	var r struct {
		AccessToken string `json:"access_token"`
		ErrorCode   string `json:"error_code"`
	}
	_ = json.Unmarshal(corpo, &r)
	if r.AccessToken != "" || (status >= 200 && status < 300) {
		t.Fatalf("login sem e-mail confirmado recebeu sessão (status %d)", status)
	}
	if status != http.StatusBadRequest && status != http.StatusUnauthorized {
		t.Fatalf("esperava 400/401, veio %d: %s", status, limpo)
	}
	if r.ErrorCode != "email_not_confirmed" {
		t.Fatalf("esperava error_code email_not_confirmed, veio %q (status %d): %s", r.ErrorCode, status, limpo)
	}
}
