package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"sync"
	"time"
)

// JWKSCache mantém as chaves públicas do projeto, com expiração.
//
// Duas coisas que este cache precisa fazer e a maioria esquece:
//
//  1. Quando chega um `kid` desconhecido, recarregar antes de negar. Sem isso,
//     uma rotação de chave derruba a API até reiniciar.
//  2. Não recarregar sem limite. Um atacante que manda `kid` aleatório em
//     sequência transformaria cada requisição numa chamada ao provedor — DoS
//     contra nós e contra ele.
type JWKSCache struct {
	url    string
	client *http.Client
	ttl    time.Duration

	mu         sync.RWMutex
	chaves     map[string]any
	carregado  time.Time
	recargaMin time.Time // próximo momento permitido para recarregar por kid desconhecido
}

// chaveDesconhecidaCooldown limita a recarga disparada por `kid` desconhecido.
const chaveDesconhecidaCooldown = 30 * time.Second

// Chave devolve a chave pública do `kid`.
func (c *JWKSCache) Chave(ctx context.Context, kid string) (any, error) {
	c.mu.RLock()
	chave, achou := c.chaves[kid]
	expirado := time.Since(c.carregado) > c.ttl
	podeRecarregar := time.Now().After(c.recargaMin)
	c.mu.RUnlock()

	if achou && !expirado {
		return chave, nil
	}
	// `kid` desconhecido: pode ser rotação. Recarrega, mas com cooldown.
	if !achou && !podeRecarregar {
		return nil, fmt.Errorf("%w: kid %q desconhecido (recarga em cooldown)", ErrJWKS, kid)
	}

	if err := c.carregar(ctx); err != nil {
		// Se já tínhamos a chave e a recarga falhou, seguimos com a antiga:
		// indisponibilidade do provedor não deve derrubar quem já autenticava.
		if achou {
			return chave, nil
		}
		return nil, err
	}

	c.mu.RLock()
	defer c.mu.RUnlock()
	chave, achou = c.chaves[kid]
	if !achou {
		return nil, fmt.Errorf("%w: kid %q não encontrado", ErrJWKS, kid)
	}
	return chave, nil
}

// carregar busca o JWKS e converte as chaves.
func (c *JWKSCache) carregar(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrJWKS, err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrJWKS, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: status %d", ErrJWKS, resp.StatusCode)
	}

	var doc struct {
		Keys []struct {
			Kid string `json:"kid"`
			Kty string `json:"kty"`
			N   string `json:"n"`
			E   string `json:"e"`
			Crv string `json:"crv"`
			X   string `json:"x"`
			Y   string `json:"y"`
			Alg string `json:"alg"`
			Use string `json:"use"`
		} `json:"keys"`
	}
	// Limite de tamanho: um JWKS não tem por que ser enorme.
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 1<<20)).Decode(&doc); err != nil {
		return fmt.Errorf("%w: %v", ErrJWKS, err)
	}

	novas := make(map[string]any, len(doc.Keys))
	for i, k := range doc.Keys {
		// Chave de assinatura só; `use: enc` é para criptografia.
		if k.Use != "" && k.Use != "sig" {
			continue
		}
		id := k.Kid
		if id == "" {
			// JWKS sem kid: usa índice, mas registra que não é ideal.
			id = fmt.Sprintf("__sem_kid_%d", i)
		}
		switch k.Kty {
		case "RSA":
			pub, err := rsaDeJWK(k.N, k.E)
			if err != nil {
				return fmt.Errorf("%w: %v", ErrJWKS, err)
			}
			novas[id] = pub
		case "EC":
			pub, err := ecdsaDeJWK(k.Crv, k.X, k.Y)
			if err != nil {
				return fmt.Errorf("%w: %v", ErrJWKS, err)
			}
			novas[id] = pub
		default:
			// Tipo desconhecido é ignorado, não é erro fatal.
			continue
		}
	}
	if len(novas) == 0 {
		return fmt.Errorf("%w: nenhuma chave de assinatura utilizável", ErrJWKS)
	}

	c.mu.Lock()
	c.chaves = novas
	c.carregado = time.Now()
	c.recargaMin = time.Now().Add(chaveDesconhecidaCooldown)
	c.mu.Unlock()
	return nil
}

// ForcarRecarga limpa o cache. Usado na troca de chave e nos testes.
func (c *JWKSCache) ForcarRecarga(ctx context.Context) error {
	c.mu.Lock()
	c.carregado = time.Time{}
	c.recargaMin = time.Time{}
	c.mu.Unlock()
	return c.carregar(ctx)
}

func rsaDeJWK(nB64, eB64 string) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(nB64)
	if err != nil {
		return nil, err
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(eB64)
	if err != nil {
		return nil, err
	}
	var e int
	for _, b := range eBytes {
		e = e<<8 | int(b)
	}
	if e == 0 {
		return nil, fmt.Errorf("expoente inválido")
	}
	return &rsa.PublicKey{N: new(big.Int).SetBytes(nBytes), E: e}, nil
}

func ecdsaDeJWK(crv, xB64, yB64 string) (*ecdsa.PublicKey, error) {
	var curva elliptic.Curve
	switch crv {
	case "P-256":
		curva = elliptic.P256()
	case "P-384":
		curva = elliptic.P384()
	case "P-521":
		curva = elliptic.P521()
	default:
		return nil, fmt.Errorf("curva não suportada: %q", crv)
	}
	xBytes, err := base64.RawURLEncoding.DecodeString(xB64)
	if err != nil {
		return nil, err
	}
	yBytes, err := base64.RawURLEncoding.DecodeString(yB64)
	if err != nil {
		return nil, err
	}
	// Ponto nao comprimido (0x04 || X || Y), cada coordenada com o tamanho da curva.
	tam := (curva.Params().BitSize + 7) / 8
	if len(xBytes) > tam || len(yBytes) > tam {
		return nil, errors.New("coordenada maior que a curva")
	}
	ponto := make([]byte, 1+2*tam)
	ponto[0] = 4
	copy(ponto[1+tam-len(xBytes):1+tam], xBytes)
	copy(ponto[1+2*tam-len(yBytes):], yBytes)
	return ecdsa.ParseUncompressedPublicKey(curva, ponto)
}
