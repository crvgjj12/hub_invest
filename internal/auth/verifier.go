// Package auth valida o JWT do Supabase e extrai o sujeito da requisição.
//
// Regras que valem aqui, e o motivo de cada uma:
//
//   - Algoritmo é escolhido por nós, não pelo token. Aceitar o `alg` do token é
//     o erro clássico: um token com `alg: none` ou `HS256` assinado com uma
//     chave pública viraria administrador.
//   - `iss` e `aud` são conferidos. Sem isso, um token de outro projeto
//     aproveitado no nosso passaria.
//   - `exp` é obrigatório. Token sem validade é token eterno.
//   - `sub` é o `user_id`. Nunca vem do corpo nem da URL.
//   - `aal2` é exigido. MFA no painel sem exigir `aal2` na API não protege nada.
package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Erros sentinela. Todos viram 401 no handler, mas o log distingue.
var (
	ErrTokenAusente          = errors.New("token ausente")
	ErrTokenMalformado       = errors.New("token malformado")
	ErrAlgoritmoNaoPermitido = errors.New("algoritmo não permitido")
	ErrAssinatura            = errors.New("assinatura inválida")
	ErrTokenExpirado         = errors.New("token expirado")
	ErrEmissor               = errors.New("emissor inválido")
	ErrAudiencia             = errors.New("audiência inválida")
	ErrSemSujeito            = errors.New("token sem sujeito")
	ErrNivelDeAuth           = errors.New("nível de autenticação insuficiente")
	ErrJWKS                  = errors.New("falha ao obter chaves")
)

// Claims é o que a API usa do token validado.
type Claims struct {
	Subject string
	// AAL é o nível de autenticação (`aal1` só senha, `aal2` com MFA).
	AAL string
	// AuthTime é o instante do login/segundo fator, para exigir reautenticação.
	AuthTime time.Time
	Email    string
}

// Config define o que é aceito de um token.
type Config struct {
	// Issuer é a URL do projeto; ex. https://abc.supabase.co/auth/v1
	Issuer string
	// Audience é o `aud` esperado; normalmente "authenticated".
	Audience string
	// RequireAAL2 exige MFA feito. Decisão do P4.
	RequireAAL2 bool
	// NotBeforeSlack tolera pequeno desvio de relógio.
	NotBeforeSlack time.Duration
}

// Verifier valida tokens e mantém as chaves públicas em cache.
type Verifier struct {
	cfg    Config
	jwks   *JWKSCache
	config func() Config
}

// NewVerifier cria o verificador.
//
// Se `configFn` for informado, a configuração é relida a cada chamada — isso
// permite trocar `RequireAAL2` ou o emissor sem reiniciar o processo.
func NewVerifier(cfg Config, jwksURL string, client *http.Client) *Verifier {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &Verifier{
		cfg:  cfg,
		jwks: &JWKSCache{url: jwksURL, client: client, ttl: 10 * time.Minute},
	}
}

// NewVerifierComConfig permite configuração dinâmica (usada nos testes e na
// troca de chave em runtime).
func NewVerifierComConfig(configFn func() Config, jwksURL string, client *http.Client) *Verifier {
	v := NewVerifier(configFn(), jwksURL, client)
	v.config = configFn
	return v
}

// Verify valida o token e devolve as claims úteis.
func (v *Verifier) Verify(ctx context.Context, token string) (*Claims, error) {
	cfg := v.cfg
	if v.config != nil {
		cfg = v.config()
	}

	// Lê o cabeçalho sem confiar no conteúdo, só para saber o `kid`.
	kid, algHeader, err := lerCabecalho(token)
	if err != nil {
		return nil, err
	}
	if err := algoritmoPermitido(algHeader); err != nil {
		return nil, err
	}

	chave, err := v.jwks.Chave(ctx, kid)
	if err != nil {
		return nil, err
	}

	claims := jwt.MapClaims{}
	parser := jwt.NewParser(
		jwt.WithValidMethods(algLista()),
		jwt.WithIssuer(cfg.Issuer),
		jwt.WithAudience(cfg.Audience),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(cfg.NotBeforeSlack),
		jwt.WithIssuedAt(),
	)

	if _, err := parser.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		// Defesa explícita: mesmo que o parser já tenha restringido os
		// algoritmos, conferimos de novo. Custo zero, evita regressão silenciosa.
		if err := algoritmoPermitido(t.Method.Alg()); err != nil {
			return nil, err
		}
		return chave, nil
	}); err != nil {
		return nil, classificarErroJWT(err)
	}

	sub, _ := claims["sub"].(string)
	if strings.TrimSpace(sub) == "" {
		return nil, ErrSemSujeito
	}

	aal, _ := claims["aal"].(string)
	if cfg.RequireAAL2 && aal != "aal2" {
		return nil, fmt.Errorf("%w: aal=%q", ErrNivelDeAuth, aal)
	}

	out := &Claims{Subject: sub, AAL: aal}
	if email, ok := claims["email"].(string); ok {
		out.Email = email
	}
	// `auth_time` vem em segundos desde a época.
	if v, ok := claims["auth_time"].(float64); ok {
		out.AuthTime = time.Unix(int64(v), 0).UTC()
	} else if v, ok := claims["iat"].(float64); ok {
		out.AuthTime = time.Unix(int64(v), 0).UTC()
	}
	return out, nil
}

// ForcarRecarga descarta o cache de chaves e busca de novo.
//
// Usado no teste de rotação e disponível para diagnóstico; não é necessário
// no fluxo normal, porque `kid` desconhecido já dispara recarga.
func (v *Verifier) ForcarRecarga(ctx context.Context) error {
	return v.jwks.ForcarRecarga(ctx)
}

// lerCabecalho devolve o `kid` e o `alg` declarados no cabeçalho do token.
func lerCabecalho(token string) (kid, alg string, err error) {
	partes := strings.Split(token, ".")
	if len(partes) != 3 {
		return "", "", ErrTokenMalformado
	}
	raw, err := base64.RawURLEncoding.DecodeString(partes[0])
	if err != nil {
		return "", "", ErrTokenMalformado
	}
	var h struct {
		KID string `json:"kid"`
		Alg string `json:"alg"`
	}
	if err := json.Unmarshal(raw, &h); err != nil {
		return "", "", ErrTokenMalformado
	}
	return h.KID, h.Alg, nil
}

// algoritmoPermitido aceita só assinatura assimétrica. HS* e `none` são
// recusados: com segredo compartilhado o JWKS não serve, e `none` não é
// assinatura.
func algoritmoPermitido(alg string) error {
	switch alg {
	case "RS256", "RS384", "RS512", "ES256", "ES384", "ES512", "PS256", "PS384", "PS512":
		return nil
	case "":
		return fmt.Errorf("%w: %q", ErrAlgoritmoNaoPermitido, alg)
	default:
		return fmt.Errorf("%w: %q", ErrAlgoritmoNaoPermitido, alg)
	}
}

func algLista() []string {
	return []string{
		"RS256", "RS384", "RS512",
		"ES256", "ES384", "ES512",
		"PS256", "PS384", "PS512",
	}
}

func classificarErroJWT(err error) error {
	switch {
	case errors.Is(err, jwt.ErrTokenExpired):
		return fmt.Errorf("%w: %v", ErrTokenExpirado, err)
	case errors.Is(err, jwt.ErrTokenInvalidIssuer):
		return fmt.Errorf("%w: %v", ErrEmissor, err)
	case errors.Is(err, jwt.ErrTokenInvalidAudience):
		return fmt.Errorf("%w: %v", ErrAudiencia, err)
	case errors.Is(err, jwt.ErrTokenSignatureInvalid):
		return fmt.Errorf("%w: %v", ErrAssinatura, err)
	case errors.Is(err, jwt.ErrTokenMalformed):
		return fmt.Errorf("%w: %v", ErrTokenMalformado, err)
	case errors.Is(err, jwt.ErrTokenRequiredClaimMissing):
		return fmt.Errorf("%w: %v", ErrTokenMalformado, err)
	default:
		return fmt.Errorf("%w: %v", ErrAssinatura, err)
	}
}
