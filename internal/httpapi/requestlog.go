package httpapi

import (
	"log/slog"
	"net/http"
	"time"
)

// Logger de requisição.
//
// Regra que vale mais que qualquer outra aqui: **nunca** registrar token,
// e-mail, senha, valor financeiro, descrição, cookie ou corpo. O log serve
// para saber que houve requisição, de que rota, com que status e em quanto
// tempo — não para reconstruir o conteúdo.
//
// Um log que vaza token transforma o arquivo de log num cofre de credenciais.

// RegistroDeRequisicao é o que o logger pode saber da requisição.
type RegistroDeRequisicao struct {
	Method   string
	Path     string
	Status   int
	Bytes    int
	Duration time.Duration
	// UserID nunca é logado. Existe para o teste provar que não vaza.
	UserID string
}

// WithRequestLog registra cada requisição sem conteúdo sensível.
//
// O `user_id` é deliberadamente omitido: correlacionar requisições pelo sujeito
// é conveniência, e conveniência não justifica registrar identificador de
// pessoa em arquivo que fica no disco.
func WithRequestLog(logger *slog.Logger, next http.Handler) http.Handler {
	if logger == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ini := time.Now()
		rec := &gravadorDeStatus{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		// Só o caminho, sem query string: query pode carregar token ou filtro
		// com dado pessoal (`?email=...`).
		logger.Info("requisicao",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", rec.status),
			slog.Int("bytes", rec.bytes),
			slog.Duration("duration", time.Since(ini)),
		)
	})
}

// gravadorDeStatus captura status e tamanho da resposta.
type gravadorDeStatus struct {
	http.ResponseWriter
	status      int
	bytes       int
	escreveuCab bool
}

func (g *gravadorDeStatus) WriteHeader(codigo int) {
	if !g.escreveuCab {
		g.status = codigo
		g.escreveuCab = true
	}
	g.ResponseWriter.WriteHeader(codigo)
}

func (g *gravadorDeStatus) Write(b []byte) (int, error) {
	if !g.escreveuCab {
		g.escreveuCab = true
	}
	n, err := g.ResponseWriter.Write(b)
	g.bytes += n
	return n, err
}

// Flush mantém o comportamento de streaming, quando o handler usar.
func (g *gravadorDeStatus) Flush() {
	if f, ok := g.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
