package httpapi

import (
	"net/http"
	"time"
)

// MontarComAuth embrulha um handler com o middleware de autenticação.
//
// Existe separado de `NewHandler` para que o teste anti-bypass possa exercitar
// exatamente o mesmo middleware sobre um handler simples. Se alguém trocar o
// `withAuth` por um que libera, os dois caminhos passam a falhar juntos — e o
// teste acusa.
func MontarComAuth(cfg AuthConfig, next http.Handler) http.Handler {
	return withAuth(cfg, next)
}

// MontarCompleto monta todas as defesas de borda sobre um handler qualquer.
//
// Ordem, de fora para dentro:
//
//	cabeçalhos → recover → Host/Origin → auth → idempotência → handler
//
// Auth antes da idempotência: sem token, a resposta é sempre 401. Uma rota
// protegida não deve responder 400 de contrato para quem nem se autenticou.
func MontarCompleto(cfg AuthConfig, reauthWindow time.Duration, hsts bool, next http.Handler) http.Handler {
	cfg.ReauthWindow = reauthWindow
	// A rota de exclusão exige login recente sempre que a janela é usada.
	// Fica aqui, num lugar só, para nenhum caller esquecer de registrar.
	if reauthWindow > 0 && len(cfg.RotasQueExigemReauth) == 0 {
		cfg.RotasQueExigemReauth = []Route{
			{Method: http.MethodDelete, Path: "/api/v1/privacy/account"},
		}
	}

	h := withIdempotency(next)
	h = withAuth(cfg, h)
	h = withOriginCheck(h)
	// Recover logo abaixo dos cabeçalhos: o 500 de um panic ainda sai com
	// CSP/nosniff, e nada do valor do panic vaza (b08-supa 1.6).
	h = withRecover(h)
	h = withSecurityHeaders(hsts, h)
	return h
}
