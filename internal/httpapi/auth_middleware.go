package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/crvgjj12/hub_invest/internal/auth"
)

// contextKey é tipo próprio para não colidir com chave de outro pacote.
type contextKey string

const (
	// claimsKey guarda as claims validadas na requisição.
	claimsKey contextKey = "claims"
)

// ClaimsDoContexto devolve as claims. Só existe com `withAuth` na frente.
func ClaimsDoContexto(ctx context.Context) (*auth.Claims, bool) {
	c, ok := ctx.Value(claimsKey).(*auth.Claims)
	return c, ok
}

// UserIDDoContexto é o único caminho legítimo para saber de quem é o dado.
//
// Nunca lê de corpo, query ou header: quem manda no sujeito é o token.
func UserIDDoContexto(ctx context.Context) (string, bool) {
	c, ok := ClaimsDoContexto(ctx)
	if !ok || c.Subject == "" {
		return "", false
	}
	return c.Subject, true
}

// AuthConfig reúne o que o middleware precisa saber.
type AuthConfig struct {
	// Verifier valida o token. Se nil, autenticação está desligada e o
	// middleware nega tudo (nunca libera).
	Verifier *auth.Verifier
	// ReauthWindow é a janela de reautenticação recente para operações
	// destrutivas (exclusão de conta). Zero desliga a exigência.
	ReauthWindow time.Duration
	// RotasQueExigemReauth lista caminho e método que pedem login recente.
	RotasQueExigemReauth []Route
	// Limiter limita tentativas falhas de autenticação.
	Limiter *LimiteTentativas
	// Clock permite testar tempo.
	Clock func() time.Time
}

// Route identifica método e caminho exato.
type Route struct {
	Method string
	Path   string
}

// withAuth exige JWT válido em toda rota /api/v1 e põe as claims no contexto.
//
// Regra que não pode ser afrouxada: se `Verifier` for nil, **nega tudo**. Um
// middleware que libera quando falta configuração é a pior falha possível —
// transforma um erro de setup em porta aberta.
func withAuth(cfg AuthConfig, next http.Handler) http.Handler {
	if cfg.Clock == nil {
		cfg.Clock = time.Now
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/v1/") {
			next.ServeHTTP(w, r)
			return
		}

		// Limite por IP **antes** de tocar no token: verificação de assinatura
		// é cara, e tentativa falha não pode virar custo ilimitado.
		if cfg.Limiter != nil {
			if !cfg.Limiter.Permitir(ipDaRequisicao(r)) {
				w.Header().Set("Retry-After", "60")
				WriteError(w, http.StatusTooManyRequests, "muitas_tentativas",
					"muitas tentativas de autenticação; aguarde")
				return
			}
		}

		if cfg.Verifier == nil {
			WriteError(w, http.StatusUnauthorized, "nao_autenticado",
				"autenticação não configurada")
			return
		}

		token := tokenDoCabecalho(r)
		if token == "" {
			registrarFalha(cfg, r)
			WriteError(w, http.StatusUnauthorized, "nao_autenticado", "token ausente")
			return
		}

		claims, err := cfg.Verifier.Verify(r.Context(), token)
		if err != nil {
			registrarFalha(cfg, r)
			// Mensagem genérica: dizer "expirado" ou "assinatura inválida"
			// ensina o atacante onde ajustar.
			WriteError(w, http.StatusUnauthorized, "nao_autenticado", "token inválido")
			return
		}

		// Token bom: zera a contagem daquele IP.
		if cfg.Limiter != nil {
			cfg.Limiter.Limpar(ipDaRequisicao(r))
		}

		if exigeReauth(cfg, r) {
			janela := cfg.ReauthWindow
			if janela <= 0 {
				janela = 5 * time.Minute
			}
			if claims.AuthTime.IsZero() || cfg.Clock().Sub(claims.AuthTime) > janela {
				WriteError(w, http.StatusUnauthorized, "reauth_necessaria",
					"confirme o login novamente para esta operação")
				return
			}
		}

		ctx := context.WithValue(r.Context(), claimsKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// tokenDoCabecalho lê só `Authorization: Bearer`. Nunca de query string:
// token na URL vai para log de servidor, histórico e Referer.
func tokenDoCabecalho(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if h == "" {
		return ""
	}
	partes := strings.SplitN(h, " ", 2)
	if len(partes) != 2 || !strings.EqualFold(partes[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(partes[1])
}

func exigeReauth(cfg AuthConfig, r *http.Request) bool {
	for _, rota := range cfg.RotasQueExigemReauth {
		if r.Method == rota.Method && r.URL.Path == rota.Path {
			return true
		}
	}
	return false
}

func ipDaRequisicao(r *http.Request) string {
	host := r.RemoteAddr
	if i := strings.LastIndex(host, ":"); i > 0 {
		host = host[:i]
	}
	return host
}

func registrarFalha(cfg AuthConfig, r *http.Request) {
	if cfg.Limiter == nil {
		return
	}
	cfg.Limiter.RegistrarFalha(ipDaRequisicao(r))
}

// LimiteTentativas conta falhas por chave e bloqueia por uma janela.
//
// Simples de propósito: mapa com reset. Não precisa de Redis para uma máquina
// só; precisa não vazar memória.
type LimiteTentativas struct {
	Maximo int
	Janela time.Duration
	Clock  func() time.Time
	mu     sync.Mutex
	estado map[string]*janelaTentativas
}

type janelaTentativas struct {
	falhas int
	expira time.Time
}

// NovoLimiteTentativas cria o limitador com valores padrão.
func NovoLimiteTentativas(maximo int, janela time.Duration) *LimiteTentativas {
	if maximo <= 0 {
		maximo = 10
	}
	if janela <= 0 {
		janela = time.Minute
	}
	return &LimiteTentativas{
		Maximo: maximo,
		Janela: janela,
		Clock:  time.Now,
		estado: make(map[string]*janelaTentativas),
	}
}

// Permitir informa se a chave ainda pode tentar.
func (l *LimiteTentativas) Permitir(chave string) bool {
	if l == nil {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	agora := l.Clock()
	j, ok := l.estado[chave]
	if !ok || agora.After(j.expira) {
		l.estado[chave] = &janelaTentativas{falhas: 0, expira: agora.Add(l.Janela)}
		return true
	}
	return j.falhas < l.Maximo
}

// RegistrarFalha incrementa a contagem da chave.
func (l *LimiteTentativas) RegistrarFalha(chave string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	agora := l.Clock()
	j, ok := l.estado[chave]
	if !ok || agora.After(j.expira) {
		l.estado[chave] = &janelaTentativas{falhas: 1, expira: agora.Add(l.Janela)}
		return
	}
	j.falhas++
}

// Limpar apaga o estado de uma chave (após login legítimo).
func (l *LimiteTentativas) Limpar(chave string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.estado, chave)
}

var _ = errors.Is
