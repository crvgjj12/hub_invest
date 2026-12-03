package httpapi

import "net/http"

// politicaCSP é a política servida tanto na API quanto na SPA.
//
// Fica aqui, num lugar só, para que /api/ e / não possam divergir: é o
// cabeçalho que impede script injetado de rodar e a página de ser embutida
// em frame (clickjacking).
const politicaCSP = "default-src 'self'; " +
	"script-src 'self'; " +
	"style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data:; " +
	"connect-src 'self' https://*.supabase.co; " +
	"frame-ancestors 'none'; " +
	"base-uri 'none'; " +
	"form-action 'self'"

// WithSecurityHeaders embrulha um serviço HTTP inteiro com as defesas de
// borda. Serve para o mux que também entrega a SPA: a API já se protege
// sozinha em NewHandler, mas a página em / ainda passava sem CSP.
func WithSecurityHeaders(hsts bool, next http.Handler) http.Handler {
	return withSecurityHeaders(hsts, next)
}

// withSecurityHeaders põe os cabeçalhos que o navegador precisa.
func withSecurityHeaders(hsts bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		DefesasDeBorda(w.Header(), hsts)
		next.ServeHTTP(w, r)
	})
}

// DefesasDeBorda aplica os cabeçalhos de defesa num Header qualquer.
//
// Idempotente: já usa Set, então a SPA pode chamar por fora e a API por
// dentro sem duplicar valor.
func DefesasDeBorda(h http.Header, hsts bool) {
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Content-Security-Policy", politicaCSP)
	if hsts {
		h.Set("Strict-Transport-Security", "max-age=31536000")
	}
}
