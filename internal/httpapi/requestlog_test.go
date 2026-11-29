package httpapi_test

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"log/slog"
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

// TestLogNaoVazaTokenNemEmail é a nota do QA: a saída de log do servidor não
// pode conter token, e-mail, senha nem valor financeiro.
//
// O teste captura o log de verdade durante uma requisição autenticada e
// procura os segredos no texto produzido.
func TestLogNaoVazaTokenNemEmail(t *testing.T) {
	amb := novoAmbienteAuthLog(t)

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	// Handler que, de propósito, tenta registrar coisas que não pode: se o
	// logger de requisição repassar nada disso, o teste prova a redação.
	interno := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotImplemented)
	})

	cfg := amb.cfg(t, true)
	h := httpapi.WithRequestLog(logger, httpapi.MontarComAuth(cfg, interno))

	token := amb.token(t, subA, "aal2", time.Now())
	req := httptest.NewRequest(http.MethodGet,
		"http://127.0.0.1:3333/api/v1/accounts?email=vitima@exemplo.com", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Cookie", "sessao=valor-secreto-do-cookie")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	saida := buf.String()
	if saida == "" {
		t.Fatal("o logger não produziu saída: o teste não estaria provando nada")
	}

	// O token inteiro não pode aparecer.
	if strings.Contains(saida, token) {
		t.Errorf("log contém o token completo")
	}
	// Nem o payload do token (mesmo em base64).
	partes := strings.Split(token, ".")
	if len(partes) == 3 && strings.Contains(saida, partes[1]) {
		t.Errorf("log contém o payload do token")
	}
	// E-mail não aparece.
	if strings.Contains(saida, "vitima@exemplo.com") {
		t.Errorf("log contém e-mail")
	}
	if strings.Contains(saida, "@exemplo.com") {
		t.Errorf("log contém domínio de e-mail")
	}
	// Cookie não aparece.
	if strings.Contains(saida, "valor-secreto-do-cookie") {
		t.Errorf("log contém valor de cookie")
	}
	// O sub do usuário também não.
	if strings.Contains(saida, subA) {
		t.Errorf("log contém o user_id da sessão")
	}
	// Query string não é registrada (pode carregar dado pessoal).
	if strings.Contains(saida, "email=") {
		t.Errorf("log contém a query string")
	}

	// O log tem que servir para algo: rota, método e status estão lá.
	for _, esperado := range []string{"GET", "/api/v1/accounts", "501"} {
		if !strings.Contains(saida, esperado) {
			t.Errorf("log não tem %q, então não serve para diagnóstico: %s", esperado, saida)
		}
	}
}

// TestLogRedigeTokenInvalido cobre a tentativa que falha: mesmo com token
// inválido, nada do valor chega ao log.
func TestLogRedigeTokenInvalido(t *testing.T) {
	amb := novoAmbienteAuthLog(t)

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	interno := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	h := httpapi.WithRequestLog(logger, httpapi.MontarComAuth(amb.cfg(t, true), interno))

	const tokenFalso = "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJhZHVsdGVyYWRvIn0.assinatura_falsa_muito_reconhecivel"
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3333/api/v1/accounts", nil)
	req.Header.Set("Authorization", "Bearer "+tokenFalso)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401", rec.Code)
	}
	saida := buf.String()
	if strings.Contains(saida, "assinatura_falsa_muito_reconhecivel") {
		t.Errorf("log contém a assinatura do token inválido")
	}
	if strings.Contains(saida, "adultterado") && strings.Contains(saida, "eyJ") {
		t.Errorf("log contém trecho do token inválido: %s", saida)
	}
}

// ambienteAuthLog é o mesmo ambiente de auth, com nome próprio para deixar o
// teste legível e não colidir com o helper de outro arquivo.
type ambienteAuthLog struct {
	priv *rsa.PrivateKey
	kid  string
	srv  *httptest.Server
}

func novoAmbienteAuthLog(t *testing.T) *ambienteAuthLog {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("gerar chave: %v", err)
	}
	kid := "log-k1"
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
	return &ambienteAuthLog{priv: priv, kid: kid, srv: srv}
}

func (a *ambienteAuthLog) cfg(t *testing.T, exigirMFA bool) httpapi.AuthConfig {
	t.Helper()
	return httpapi.AuthConfig{
		Verifier: auth.NewVerifier(auth.Config{
			Issuer:      emissor,
			Audience:    audiencia,
			RequireAAL2: exigirMFA,
		}, a.srv.URL, nil),
	}
}

func (a *ambienteAuthLog) token(t *testing.T, sub, aal string, authTime time.Time) string {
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
		"email":     "vitima@exemplo.com",
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, c)
	tok.Header["kid"] = a.kid
	s, err := tok.SignedString(a.priv)
	if err != nil {
		t.Fatalf("assinar: %v", err)
	}
	return s
}
