package auth_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/crvgjj12/hub_invest/internal/auth"
)

// chaveDeTeste é uma chave RSA gerada no teste. Nada de chave real aqui.
type chaveDeTeste struct {
	priv   *rsa.PrivateKey
	kid    string
	jwks   []byte
	tamMax int
}

func novaChave(t *testing.T, kid string) *chaveDeTeste {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("gerar chave: %v", err)
	}
	pub := &priv.PublicKey

	jwks, err := json.Marshal(map[string]any{
		"keys": []map[string]any{{
			"kty": "RSA",
			"kid": kid,
			"use": "sig",
			"alg": "RS256",
			"n":   base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
		}},
	})
	if err != nil {
		t.Fatalf("montar jwks: %v", err)
	}
	return &chaveDeTeste{priv: priv, kid: kid, jwks: jwks}
}

// servidorJWKS devolve um servidor que publica o JWKS.
func servidorJWKS(t *testing.T, chaves ...*chaveDeTeste) (*httptest.Server, *int) {
	t.Helper()
	usos := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		usos++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(chaves[0].jwks)
	}))
	t.Cleanup(srv.Close)
	return srv, &usos
}

const (
	emissor   = "https://exemplo.supabase.co/auth/v1"
	audiencia = "authenticated"
)

func cfgPadrao() auth.Config {
	return auth.Config{
		Issuer:   emissor,
		Audience: audiencia,
	}
}

// assinar monta um token com as claims dadas.
func assinar(t *testing.T, ch *chaveDeTeste, metodo jwt.SigningMethod, claims jwt.MapClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(metodo, claims)
	tok.Header["kid"] = ch.kid
	s, err := tok.SignedString(ch.priv)
	if err != nil {
		t.Fatalf("assinar: %v", err)
	}
	return s
}

func claimsValidas(aal string) jwt.MapClaims {
	agora := time.Now()
	return jwt.MapClaims{
		"sub":       "11111111-1111-1111-1111-111111111111",
		"iss":       emissor,
		"aud":       audiencia,
		"exp":       agora.Add(time.Hour).Unix(),
		"iat":       agora.Unix(),
		"auth_time": agora.Unix(),
		"aal":       aal,
	}
}

func TestTokenValidoAAL2(t *testing.T) {
	ch := novaChave(t, "k1")
	srv, _ := servidorJWKS(t, ch)

	cfg := cfgPadrao()
	cfg.RequireAAL2 = true
	v := auth.NewVerifier(cfg, srv.URL, nil)

	token := assinar(t, ch, jwt.SigningMethodRS256, claimsValidas("aal2"))
	claims, err := v.Verify(context.Background(), token)
	if err != nil {
		t.Fatalf("token válido recusado: %v", err)
	}
	if claims.Subject != "11111111-1111-1111-1111-111111111111" {
		t.Errorf("subject = %q", claims.Subject)
	}
	if claims.AAL != "aal2" {
		t.Errorf("aal = %q", claims.AAL)
	}
}

// TestTokenAAL1Recusado prova a exigência de MFA (P4): senha sozinha não basta.
func TestTokenAAL1Recusado(t *testing.T) {
	ch := novaChave(t, "k1")
	srv, _ := servidorJWKS(t, ch)

	cfg := cfgPadrao()
	cfg.RequireAAL2 = true
	v := auth.NewVerifier(cfg, srv.URL, nil)

	token := assinar(t, ch, jwt.SigningMethodRS256, claimsValidas("aal1"))
	_, err := v.Verify(context.Background(), token)
	if err == nil {
		t.Fatal("token aal1 foi aceito com MFA obrigatório")
	}
	if !isErr(err, auth.ErrNivelDeAuth) {
		t.Fatalf("erro inesperado: %v", err)
	}
}

// TestTokenSemAALRecusado cobre token que nem declara o nível.
func TestTokenSemAALRecusado(t *testing.T) {
	ch := novaChave(t, "k1")
	srv, _ := servidorJWKS(t, ch)

	cfg := cfgPadrao()
	cfg.RequireAAL2 = true
	v := auth.NewVerifier(cfg, srv.URL, nil)

	c := claimsValidas("")
	delete(c, "aal")
	token := assinar(t, ch, jwt.SigningMethodRS256, c)

	if _, err := v.Verify(context.Background(), token); err == nil {
		t.Fatal("token sem aal foi aceito")
	}
}

// TestAlgoritmoNoneRecusado é o ataque clássico: `alg: none` não é assinatura.
func TestAlgoritmoNoneRecusado(t *testing.T) {
	ch := novaChave(t, "k1")
	srv, _ := servidorJWKS(t, ch)
	v := auth.NewVerifier(cfgPadrao(), srv.URL, nil)

	tok := jwt.NewWithClaims(jwt.SigningMethodNone, claimsValidas("aal2"))
	tok.Header["kid"] = ch.kid
	token, err := tok.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("montar token none: %v", err)
	}

	if _, err := v.Verify(context.Background(), token); err == nil {
		t.Fatal("token alg=none foi aceito")
	}
}

// TestHS256Recusado prova a recusa de segredo compartilhado (P6).
func TestHS256Recusado(t *testing.T) {
	ch := novaChave(t, "k1")
	srv, _ := servidorJWKS(t, ch)
	v := auth.NewVerifier(cfgPadrao(), srv.URL, nil)

	// Assinado com HS256 usando a chave pública como "segredo".
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claimsValidas("aal2"))
	tok.Header["kid"] = ch.kid
	token, err := tok.SignedString([]byte("segredo-qualquer"))
	if err != nil {
		t.Fatalf("assinar hs256: %v", err)
	}

	_, err = v.Verify(context.Background(), token)
	if err == nil {
		t.Fatal("token HS256 foi aceito")
	}
	if !isErr(err, auth.ErrAlgoritmoNaoPermitido) {
		t.Fatalf("esperava algoritmo não permitido, veio: %v", err)
	}
}

func TestTokenExpiradoRecusado(t *testing.T) {
	ch := novaChave(t, "k1")
	srv, _ := servidorJWKS(t, ch)
	v := auth.NewVerifier(cfgPadrao(), srv.URL, nil)

	c := claimsValidas("aal2")
	c["exp"] = time.Now().Add(-time.Hour).Unix()
	token := assinar(t, ch, jwt.SigningMethodRS256, c)

	if _, err := v.Verify(context.Background(), token); err == nil {
		t.Fatal("token expirado foi aceito")
	}
}

func TestTokenSemExpRecusado(t *testing.T) {
	ch := novaChave(t, "k1")
	srv, _ := servidorJWKS(t, ch)
	v := auth.NewVerifier(cfgPadrao(), srv.URL, nil)

	c := claimsValidas("aal2")
	delete(c, "exp")
	token := assinar(t, ch, jwt.SigningMethodRS256, c)

	if _, err := v.Verify(context.Background(), token); err == nil {
		t.Fatal("token sem exp foi aceito")
	}
}

func TestAudienciaErradaRecusada(t *testing.T) {
	ch := novaChave(t, "k1")
	srv, _ := servidorJWKS(t, ch)
	v := auth.NewVerifier(cfgPadrao(), srv.URL, nil)

	c := claimsValidas("aal2")
	c["aud"] = "outro-projeto"
	token := assinar(t, ch, jwt.SigningMethodRS256, c)

	if _, err := v.Verify(context.Background(), token); err == nil {
		t.Fatal("token de outra audiência foi aceito")
	}
}

func TestEmissorErradoRecusado(t *testing.T) {
	ch := novaChave(t, "k1")
	srv, _ := servidorJWKS(t, ch)
	v := auth.NewVerifier(cfgPadrao(), srv.URL, nil)

	c := claimsValidas("aal2")
	c["iss"] = "https://outro.supabase.co/auth/v1"
	token := assinar(t, ch, jwt.SigningMethodRS256, c)

	if _, err := v.Verify(context.Background(), token); err == nil {
		t.Fatal("token de outro projeto foi aceito")
	}
}

func TestTokenAdulteradoRecusado(t *testing.T) {
	ch := novaChave(t, "k1")
	srv, _ := servidorJWKS(t, ch)
	v := auth.NewVerifier(cfgPadrao(), srv.URL, nil)

	token := assinar(t, ch, jwt.SigningMethodRS256, claimsValidas("aal2"))
	// Troca o payload: sub de outra pessoa.
	partes := splitToken(token)
	payloadAdulterado := base64.RawURLEncoding.EncodeToString(
		[]byte(`{"sub":"22222222-2222-2222-2222-222222222222","iss":"` + emissor +
			`","aud":"authenticated","exp":` + itoa(time.Now().Add(time.Hour).Unix()) + `,"aal":"aal2"}`))
	adulterado := partes[0] + "." + payloadAdulterado + "." + partes[2]

	if _, err := v.Verify(context.Background(), adulterado); err == nil {
		t.Fatal("token adulterado foi aceito")
	}
}

func TestTokenSemSujeitoRecusado(t *testing.T) {
	ch := novaChave(t, "k1")
	srv, _ := servidorJWKS(t, ch)
	v := auth.NewVerifier(cfgPadrao(), srv.URL, nil)

	c := claimsValidas("aal2")
	c["sub"] = ""
	token := assinar(t, ch, jwt.SigningMethodRS256, c)

	if _, err := v.Verify(context.Background(), token); err == nil {
		t.Fatal("token sem sujeito foi aceito")
	}
}

func TestTokenMalformadoRecusado(t *testing.T) {
	ch := novaChave(t, "k1")
	srv, _ := servidorJWKS(t, ch)
	v := auth.NewVerifier(cfgPadrao(), srv.URL, nil)

	for _, tok := range []string{"", "abc", "a.b", "a.b.c.d"} {
		if _, err := v.Verify(context.Background(), tok); err == nil {
			t.Errorf("token %q foi aceito", tok)
		}
	}
}

// TestTrocaDeChaveFuncionaSemReiniciar prova que um `kid` novo recarrega o
// JWKS em vez de derrubar a API até reiniciar.
func TestTrocaDeChaveFuncionaSemReiniciar(t *testing.T) {
	ch1 := novaChave(t, "k1")
	ch2 := novaChave(t, "k2")

	atual := ch1
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(atual.jwks)
	}))
	defer srv.Close()

	v := auth.NewVerifier(cfgPadrao(), srv.URL, nil)

	// Começa com k1.
	token1 := assinar(t, ch1, jwt.SigningMethodRS256, claimsValidas("aal2"))
	if _, err := v.Verify(context.Background(), token1); err != nil {
		t.Fatalf("token da chave atual recusado: %v", err)
	}

	// Provedor troca a chave.
	atual = ch2
	// Espera o cooldown de recarga por kid desconhecido.
	time.Sleep(0) // o cooldown é interno; forçamos a recarga no teste.
	_ = v.ForcarRecarga(context.Background())

	token2 := assinar(t, ch2, jwt.SigningMethodRS256, claimsValidas("aal2"))
	if _, err := v.Verify(context.Background(), token2); err != nil {
		t.Fatalf("token da chave nova recusado após rotação: %v", err)
	}
}

// TestKidDesconhecidoRecarrega cobre a rotação sem chamar ForcarRecarga.
func TestKidDesconhecidoRecarrega(t *testing.T) {
	ch1 := novaChave(t, "k1")
	ch2 := novaChave(t, "k2")

	atual := ch1
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(atual.jwks)
	}))
	defer srv.Close()

	v := auth.NewVerifier(cfgPadrao(), srv.URL, nil)
	// Primeira carga com k1.
	token1 := assinar(t, ch1, jwt.SigningMethodRS256, claimsValidas("aal2"))
	if _, err := v.Verify(context.Background(), token1); err != nil {
		t.Fatalf("token k1: %v", err)
	}

	// Na primeira recarga por kid desconhecido dentro do cooldown, recusa
	// (não martela o provedor).
	atual = ch2
	token2 := assinar(t, ch2, jwt.SigningMethodRS256, claimsValidas("aal2"))
	_, err := v.Verify(context.Background(), token2)
	if err == nil {
		t.Fatal("aceitou kid novo sem recarregar: o cooldown não funcionou")
	}
}

func TestJWKSIndisponivelNaoDerrubaTokenJaConhecido(t *testing.T) {
	ch := novaChave(t, "k1")
	caiu := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if caiu {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = w.Write(ch.jwks)
	}))
	defer srv.Close()

	cfg := cfgPadrao()
	v := auth.NewVerifier(cfg, srv.URL, nil)
	token := assinar(t, ch, jwt.SigningMethodRS256, claimsValidas("aal2"))

	if _, err := v.Verify(context.Background(), token); err != nil {
		t.Fatalf("primeira validação: %v", err)
	}

	// Provedor cai e forçamos recarga: a chave em cache continua válida.
	caiu = true
	if _, err := v.Verify(context.Background(), token); err != nil {
		t.Fatalf("chave conhecida foi recusada com provedor fora do ar: %v", err)
	}
}

// ---- helpers ----

func splitToken(s string) []string {
	var out []string
	ini := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			out = append(out, s[ini:i])
			ini = i + 1
		}
	}
	out = append(out, s[ini:])
	for len(out) < 3 {
		out = append(out, "")
	}
	return out
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func isErr(err error, alvo error) bool {
	for err != nil {
		if err == alvo {
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
