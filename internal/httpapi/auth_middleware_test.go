package httpapi_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/crvgjj12/hub_invest/internal/auth"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

const (
	emissor   = "https://exemplo.supabase.co/auth/v1"
	audiencia = "authenticated"
	subA      = "11111111-1111-1111-1111-111111111111"
	subB      = "22222222-2222-2222-2222-222222222222"
)

// ambienteAuth é um JWKS de teste com chave gerada na hora.
type ambienteAuth struct {
	priv *rsa.PrivateKey
	kid  string
	srv  *httptest.Server
}

func novoAmbienteAuth(t *testing.T) *ambienteAuth {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("gerar chave: %v", err)
	}
	kid := "k1"
	jwks, err := json.Marshal(map[string]any{
		"keys": []map[string]any{{
			"kty": "RSA", "kid": kid, "use": "sig", "alg": "RS256",
			"n": base64.RawURLEncoding.EncodeToString(priv.PublicKey.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(priv.PublicKey.E)).Bytes()),
		}},
	})
	if err != nil {
		t.Fatalf("jwks: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(jwks)
	}))
	t.Cleanup(srv.Close)
	return &ambienteAuth{priv: priv, kid: kid, srv: srv}
}

func (a *ambienteAuth) cfg(t *testing.T, exigirMFA bool) httpapi.AuthConfig {
	t.Helper()
	return httpapi.AuthConfig{
		Verifier: auth.NewVerifier(auth.Config{
			Issuer:      emissor,
			Audience:    audiencia,
			RequireAAL2: exigirMFA,
		}, a.srv.URL, nil),
	}
}

func (a *ambienteAuth) token(t *testing.T, sub, aal string, authTime time.Time) string {
	t.Helper()
	agora := time.Now()
	c := jwt.MapClaims{
		"sub":       sub,
		"iss":       emissor,
		"aud":       audiencia,
		"exp":       agora.Add(time.Hour).Unix(),
		"iat":       agora.Unix(),
		"aal":       aal,
		"auth_time": authTime.Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, c)
	tok.Header["kid"] = a.kid
	s, err := tok.SignedString(a.priv)
	if err != nil {
		t.Fatalf("assinar: %v", err)
	}
	return s
}

// rotasProtegidas lista as rotas de dados do contrato.
func rotasProtegidas() [][2]string {
	return [][2]string{
		{http.MethodGet, "/api/v1/accounts"},
		{http.MethodPost, "/api/v1/accounts"},
		{http.MethodGet, "/api/v1/transactions"},
		{http.MethodGet, "/api/v1/dashboard?competencia=2026-03"},
		{http.MethodPost, "/api/v1/import/legacy"},
		{http.MethodGet, "/api/v1/privacy/export"},
		{http.MethodDelete, "/api/v1/privacy/account"},
		{http.MethodGet, "/api/v1/budgets?competencia=2026-03"},
		{http.MethodGet, "/api/v1/budgets/year?ano=2026"},
		{http.MethodPost, "/api/v1/budgets/fill"},
		{http.MethodGet, "/api/v1/budgets/2026-03/model-50-30-20"},
		{http.MethodPut, "/api/v1/budgets/2026-03/11111111-1111-1111-1111-111111111111"},
		{http.MethodDelete, "/api/v1/budgets/2026-03/11111111-1111-1111-1111-111111111111"},
		{http.MethodPost, "/api/v1/budgets/2026-03/11111111-1111-1111-1111-111111111111/ack"},
		{http.MethodGet, "/api/v1/seasonal-expenses"},
		{http.MethodPost, "/api/v1/seasonal-expenses"},
		{http.MethodPatch, "/api/v1/seasonal-expenses/11111111-1111-1111-1111-111111111111"},
		{http.MethodDelete, "/api/v1/seasonal-expenses/11111111-1111-1111-1111-111111111111"},
		{http.MethodGet, "/api/v1/bills?competencia=2026-03"},
		{http.MethodPost, "/api/v1/bills/11111111-1111-1111-1111-111111111111/pay"},
		{http.MethodPost, "/api/v1/bills/11111111-1111-1111-1111-111111111111/schedule"},
		{http.MethodDelete, "/api/v1/bills/11111111-1111-1111-1111-111111111111/schedule"},
		{http.MethodPut, "/api/v1/bills/11111111-1111-1111-1111-111111111111/charges"},
		{http.MethodPut, "/api/v1/recurrences/11111111-1111-1111-1111-111111111111/charges"},
		{http.MethodGet, "/api/v1/category-rules"},
		{http.MethodPost, "/api/v1/category-rules"},
		{http.MethodPatch, "/api/v1/category-rules/11111111-1111-1111-1111-111111111111"},
		{http.MethodDelete, "/api/v1/category-rules/11111111-1111-1111-1111-111111111111"},
		{http.MethodGet, "/api/v1/category-rules/suggestions"},
		{http.MethodPost, "/api/v1/category-rules/suggestions/dismiss"},
		{http.MethodPost, "/api/v1/transactions/duplicate-check"},
		{http.MethodGet, "/api/v1/cards/closing-alerts"},
		{http.MethodPost, "/api/v1/cards/11111111-1111-1111-1111-111111111111/invoices/2026-03/simulate"},
	}
}

// TestTodaRotaProtegidaSemTokenDa401 é a base: nada de dado sem login.
func TestTodaRotaProtegidaSemTokenDa401(t *testing.T) {
	amb := novoAmbienteAuth(t)
	h := httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{Auth: amb.cfg(t, true)})

	for _, rota := range rotasProtegidas() {
		req := httptest.NewRequest(rota[0], "http://127.0.0.1:3333"+rota[1], strings.NewReader("{}"))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sem token = %d, quer 401", rota[0], rota[1], rec.Code)
		}
	}
}

// TestTokenValidoPassaPeloMiddleware prova que o caminho felizmente chega ao
// handler (que responde 501, porque a lógica de dados é de B05+).
func TestTokenValidoPassaPeloMiddleware(t *testing.T) {
	amb := novoAmbienteAuth(t)
	h := httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{Auth: amb.cfg(t, true)})

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/v1/accounts", nil)
	req.Header.Set("Authorization", "Bearer "+amb.token(t, subA, "aal2", time.Now()))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("token válido = %d, quer 501 (autenticou e chegou ao handler)", rec.Code)
	}
}

// TestAAL1BloqueadoNoMiddleware prova P4 na borda: sem MFA, 401.
func TestAAL1BloqueadoNoMiddleware(t *testing.T) {
	amb := novoAmbienteAuth(t)
	h := httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{Auth: amb.cfg(t, true)})

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/v1/accounts", nil)
	req.Header.Set("Authorization", "Bearer "+amb.token(t, subA, "aal1", time.Now()))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("aal1 = %d, quer 401", rec.Code)
	}
}

// TestSemVerifierNegaTudo é a defesa contra configuração ausente virar porta
// aberta: sem verificador, 401 em tudo.
func TestSemVerifierNegaTudo(t *testing.T) {
	h := httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{Auth: httpapi.AuthConfig{}})

	for _, rota := range rotasProtegidas() {
		req := httptest.NewRequest(rota[0], "http://127.0.0.1:3333"+rota[1], nil)
		req.Header.Set("Authorization", "Bearer algo")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sem verificador = %d, quer 401", rota[0], rota[1], rec.Code)
		}
	}
}

// TestRotasPublicasContinuamAbertas: health e config não pedem token.
func TestRotasPublicasContinuamAbertas(t *testing.T) {
	amb := novoAmbienteAuth(t)
	h := httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{Auth: amb.cfg(t, true)})

	for _, caminho := range []string{"/api/health", "/api/config/public"} {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333"+caminho, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code == http.StatusUnauthorized {
			t.Errorf("%s pediu token, mas é rota pública", caminho)
		}
	}
}

// TestTokenSoEhAceitoNoCabecalho prova que token em query string é ignorado.
func TestTokenSoEhAceitoNoCabecalho(t *testing.T) {
	amb := novoAmbienteAuth(t)
	h := httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{Auth: amb.cfg(t, true)})

	tok := amb.token(t, subA, "aal2", time.Now())
	req := httptest.NewRequest(http.MethodGet,
		"http://127.0.0.1:3333/api/v1/accounts?access_token="+tok, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("token na query foi aceito (%d): token só vale no cabeçalho", rec.Code)
	}
}

// TestReauthExigidaParaExclusao prova a janela de reautenticação.
func TestReauthExigidaParaExclusao(t *testing.T) {
	amb := novoAmbienteAuth(t)
	op := httpapi.Opcoes{
		Auth:         amb.cfg(t, true),
		ReauthWindow: 5 * time.Minute,
	}
	h := httpapi.NewHandler(httpapi.New(), op)

	// Login antigo (30 min): recusa.
	antigo := amb.token(t, subA, "aal2", time.Now().Add(-30*time.Minute))
	req := httptest.NewRequest(http.MethodDelete, "http://127.0.0.1:3333/api/v1/privacy/account",
		strings.NewReader(`{"confirmation":"EXCLUIR TUDO"}`))
	req.Header.Set("Authorization", "Bearer "+antigo)
	req.Header.Set("Idempotency-Key", "chave-de-teste-1234567890")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("login antigo = %d, quer 401 (reauth necessária)", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "reauth_necessaria") {
		t.Errorf("corpo sem código de reauth: %s", rec.Body.String())
	}

	// Login recente (1 min): passa da autenticação.
	recente := amb.token(t, subA, "aal2", time.Now().Add(-1*time.Minute))
	req2 := httptest.NewRequest(http.MethodDelete, "http://127.0.0.1:3333/api/v1/privacy/account",
		strings.NewReader(`{"confirmation":"EXCLUIR TUDO"}`))
	req2.Header.Set("Authorization", "Bearer "+recente)
	req2.Header.Set("Idempotency-Key", "chave-de-teste-1234567890")
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)

	if rec2.Code == http.StatusUnauthorized {
		t.Fatalf("login recente foi recusado: %s", rec2.Body.String())
	}
}

// TestIdempotencyKeyAusenteDa400 é uma das notas do CEO: ausente é 400 com
// campo, não 500 nem 401.
func TestIdempotencyKeyAusenteDa400(t *testing.T) {
	amb := novoAmbienteAuth(t)
	h := httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{Auth: amb.cfg(t, true)})

	casos := [][2]string{
		{http.MethodPost, "/api/v1/import/legacy"},
		{http.MethodPost, "/api/v1/import/legacy/commit"},
		{http.MethodGet, "/api/v1/privacy/export"},
		{http.MethodDelete, "/api/v1/privacy/account"},
	}
	for _, c := range casos {
		req := httptest.NewRequest(c[0], "http://127.0.0.1:3333"+c[1], strings.NewReader(`{}`))
		req.Header.Set("Authorization", "Bearer "+amb.token(t, subA, "aal2", time.Now()))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s %s sem Idempotency-Key = %d, quer 400", c[0], c[1], rec.Code)
			continue
		}
		corpo := rec.Body.String()
		if !strings.Contains(corpo, "Idempotency-Key") {
			t.Errorf("%s %s: corpo não cita o campo: %s", c[0], c[1], corpo)
		}
	}
}

// TestIdempotencyKeyCurta400: chave fora do tamanho mínimo é 400.
func TestIdempotencyKeyCurta400(t *testing.T) {
	amb := novoAmbienteAuth(t)
	h := httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{Auth: amb.cfg(t, true)})

	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3333/api/v1/import/legacy",
		strings.NewReader(`{}`))
	req.Header.Set("Authorization", "Bearer "+amb.token(t, subA, "aal2", time.Now()))
	req.Header.Set("Idempotency-Key", "curta")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("chave curta = %d, quer 400", rec.Code)
	}
}

// TestCabecalhosDeSeguranca prova os cabeçalhos de borda.
func TestCabecalhosDeSeguranca(t *testing.T) {
	amb := novoAmbienteAuth(t)
	h := httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{Auth: amb.cfg(t, true)})

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/health", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	esperados := []string{
		"X-Content-Type-Options",
		"X-Frame-Options",
		"Referrer-Policy",
		"Content-Security-Policy",
		"Cross-Origin-Opener-Policy",
	}
	for _, cab := range esperados {
		if rec.Header().Get(cab) == "" {
			t.Errorf("cabeçalho %s ausente", cab)
		}
	}
	// HSTS desligado em HTTP local.
	if rec.Header().Get("Strict-Transport-Security") != "" {
		t.Error("HSTS ligado sem HTTPS")
	}
}

// TestSemCORSQuandoOrigemNaoPermitida: sem Access-Control-Allow-Origin aberto.
func TestSemCORSQuandoOrigemNaoPermitida(t *testing.T) {
	amb := novoAmbienteAuth(t)
	h := httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{Auth: amb.cfg(t, true)})

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/health", nil)
	req.Header.Set("Origin", "https://outro.site")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("origem estranha = %d, quer 403", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") == "*" {
		t.Error("CORS aberto para qualquer origem")
	}
}

// TestLimiteDeTentativasBloqueia prova o limite por IP.
func TestLimiteDeTentativasBloqueia(t *testing.T) {
	amb := novoAmbienteAuth(t)
	cfg := amb.cfg(t, true)
	cfg.Limiter = httpapi.NovoLimiteTentativas(3, time.Minute)
	h := httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{Auth: cfg})

	// Três tentativas com token inválido.
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/v1/accounts", nil)
		req.RemoteAddr = "127.0.0.1:5555"
		req.Header.Set("Authorization", "Bearer invalido")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
	}
	// A quarta é barrada pelo limite, não pela assinatura.
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/v1/accounts", nil)
	req.RemoteAddr = "127.0.0.1:5555"
	req.Header.Set("Authorization", "Bearer invalido")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("quarta tentativa = %d, quer 429", rec.Code)
	}
}

// TestUserIDVemSoDoToken prova que corpo e URL não definem o sujeito.
func TestUserIDVemSoDoToken(t *testing.T) {
	amb := novoAmbienteAuth(t)
	// Handler de teste que devolve o user_id do contexto.
	var visto string
	handlerInterno := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := httpapi.UserIDDoContexto(r.Context())
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		visto = id
		w.WriteHeader(http.StatusOK)
	})
	h := httpapi.MontarComAuth(amb.cfg(t, true), handlerInterno)

	// Token é de A; corpo e query tentam B.
	req := httptest.NewRequest(http.MethodPost,
		"http://127.0.0.1:3333/api/v1/accounts?userId="+subB,
		strings.NewReader(`{"userId":"`+subB+`","user_id":"`+subB+`"}`))
	req.Header.Set("Authorization", "Bearer "+amb.token(t, subA, "aal2", time.Now()))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if visto != subA {
		t.Fatalf("user_id do contexto = %q, quer o do token (%q)", visto, subA)
	}
}

// TestAntiBypassSubstituirWithAuth é a nota do CEO: se alguém trocar o
// withAuth por um que libere, o teste precisa falhar.
//
// O teste não confia em uma implementação alternativa: ele prova que o
// middleware padrão nega, e que o helper público de montagem também nega sem
// token — dois caminhos, para o bypass de um ser detectado.
func TestAntiBypassSubstituirWithAuth(t *testing.T) {
	amb := novoAmbienteAuth(t)

	// Caminho 1: o handler padrão, sem token.
	hPadrao := httpapi.NewHandler(httpapi.New(), httpapi.Opcoes{Auth: amb.cfg(t, true)})
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/v1/accounts", nil)
	rec := httptest.NewRecorder()
	hPadrao.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("handler padrão sem token = %d, quer 401", rec.Code)
	}

	// Caminho 2: o helper de montagem com auth, sem token.
	chamou := false
	interno := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chamou = true
		w.WriteHeader(http.StatusOK)
	})
	hComAuth := httpapi.MontarComAuth(amb.cfg(t, true), interno)
	req2 := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/v1/accounts", nil)
	rec2 := httptest.NewRecorder()
	hComAuth.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusUnauthorized {
		t.Fatalf("MontarComAuth sem token = %d, quer 401", rec2.Code)
	}
	if chamou {
		t.Fatal("handler interno foi chamado sem autenticação: o middleware está bypassado")
	}
}

// TestRotasPublicasNaoPassamPeloAuth confere que o bypass é só para as
// públicas, não um furo geral.
func TestRotasPublicasNaoPassamPeloAuth(t *testing.T) {
	amb := novoAmbienteAuth(t)

	chamou := false
	interno := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chamou = true
		w.WriteHeader(http.StatusOK)
	})
	h := httpapi.MontarComAuth(amb.cfg(t, true), interno)

	// Rota pública: passa.
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/health", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !chamou {
		t.Fatal("rota pública foi bloqueada pelo auth")
	}
}

var _ = context.Background
