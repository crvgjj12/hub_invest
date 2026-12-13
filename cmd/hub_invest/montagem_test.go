package main

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/auth"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

const (
	emissorTeste   = "https://exemplo.supabase.co/auth/v1"
	audienciaTeste = "authenticated"
	sujeitoTeste   = "11111111-1111-1111-1111-111111111111"
)

// ambienteAuth é um JWKS local com chave gerada no teste.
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

func (a *ambienteAuth) cfg() httpapi.AuthConfig {
	return httpapi.AuthConfig{
		Verifier: auth.NewVerifier(auth.Config{
			Issuer:   emissorTeste,
			Audience: audienciaTeste,
		}, a.srv.URL, nil),
	}
}

func (a *ambienteAuth) token(t *testing.T) string {
	t.Helper()
	agora := time.Now()
	c := jwt.MapClaims{
		"sub":       sujeitoTeste,
		"iss":       emissorTeste,
		"aud":       audienciaTeste,
		"exp":       agora.Add(time.Hour).Unix(),
		"iat":       agora.Unix(),
		"aal":       "aal1",
		"auth_time": agora.Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, c)
	tok.Header["kid"] = a.kid
	s, err := tok.SignedString(a.priv)
	if err != nil {
		t.Fatalf("assinar: %v", err)
	}
	return s
}

// poolLazy devolve um pool válido sem banco no outro lado: a fiação e a
// validação de entrada acontecem antes de qualquer consulta.
func poolLazy(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, "postgres://x:y@127.0.0.1:1/z?sslmode=disable&connect_timeout=1")
	if err != nil {
		t.Fatalf("criar pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// TestMontagemLigaH33EHX9 cobre a fiação real de montarAPI: num pouso anterior
// a ligação do legado e dos relatórios se perdeu e as rotas voltaram a 501.
func TestMontagemLigaH33EHX9(t *testing.T) {
	authEnv := novoAmbienteAuth(t)
	servidor := montarAPI(poolLazy(t), nil)
	handler := httpapi.NewHandler(servidor, httpapi.Opcoes{Auth: authEnv.cfg()})
	tok := authEnv.token(t)

	casos := []struct {
		nome     string
		metodo   string
		alvo     string
		corpo    string
		esperado int
	}{
		// Corpo inválido: a resposta 400 prova que o serviço está ligado (sem a
		// ligação o handler responde 501 antes de ler o corpo).
		{"previa do legado", http.MethodPost, "/api/v1/import/legacy", "{", http.StatusBadRequest},
		// Sem banco alcançável a consulta falha (5xx), mas nunca com 501.
		{"fluxo projetado", http.MethodGet, "/api/v1/reports/cash-flow?months=3", "", 0},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			var corpo io.Reader
			if caso.corpo != "" {
				corpo = strings.NewReader(caso.corpo)
			}
			req := httptest.NewRequest(caso.metodo, caso.alvo, corpo)
			req.Host = "127.0.0.1:3333"
			req.Header.Set("Authorization", "Bearer "+tok)
			req.Header.Set("Idempotency-Key", "teste-de-montagem-0001")
			if caso.corpo != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code == http.StatusNotImplemented {
				t.Fatalf("%s respondeu 501: a montagem perdeu a ligação", caso.alvo)
			}
			if rec.Code == http.StatusUnauthorized || rec.Code == http.StatusForbidden {
				t.Fatalf("%s respondeu %d: token ou host de teste recusado", caso.alvo, rec.Code)
			}
			if caso.esperado != 0 && rec.Code != caso.esperado {
				t.Fatalf("%s respondeu %d, quer %d", caso.alvo, rec.Code, caso.esperado)
			}
		})
	}
}
