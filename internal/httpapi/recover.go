package httpapi

import (
	"fmt"
	"log/slog"
	"net/http"
)

// withRecover transforma um panic de handler em 500 genérico.
//
// Sem ele, o net/http recupera o panic sozinho, derruba a conexão e escreve o
// valor do panic com a pilha no log padrão (stderr). Se o valor for um erro do
// driver ou a própria connection string, o segredo sai no stderr (b08-supa 1.6).
//
// Regra: o valor do panic **nunca** vai para corpo, cabeçalho ou log. O log
// registra só método, rota e o TIPO do valor, que basta para achar o bug.
func withRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &gravadorDeStatus{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			// ErrAbortHandler é o jeito oficial de abortar a resposta; o
			// net/http trata e não loga. Repassa sem mexer.
			if v == http.ErrAbortHandler {
				panic(v)
			}
			slog.Error("panic recuperado",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.String("tipo", fmt.Sprintf("%T", v)),
			)
			if rec.escreveuCab {
				// Resposta já começou: não há como trocar o status.
				return
			}
			WriteError(rec, http.StatusInternalServerError, "erro_interno", "erro ao processar a requisição")
		}()
		next.ServeHTTP(rec, r)
	})
}
