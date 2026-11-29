package httpapi

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
	"strings"
)

// Version é informada pelo main no build.
var Version = "dev"

// Server implementa ServerInterface gerada de api/openapi.yaml.
type Server struct{}

func New() *Server { return &Server{} }

func (s *Server) GetHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, Health{Status: Ok})
}

// GetPublicConfig devolve só o que é público: URL e chave anon do Supabase.
// Lido em tempo de execução; nenhum valor fixo no código.
func (s *Server) GetPublicConfig(w http.ResponseWriter, r *http.Request) {
	url := os.Getenv("SUPABASE_URL")
	anon := os.Getenv("SUPABASE_ANON_KEY")
	if url == "" || anon == "" {
		WriteError(w, http.StatusServiceUnavailable, "config_ausente", "configuração do Supabase não definida")
		return
	}
	writeJSON(w, http.StatusOK, PublicConfig{SupabaseUrl: url, SupabaseAnonKey: anon})
}

// NewHandler monta as rotas geradas com a checagem de Host/Origin.
func NewHandler(si ServerInterface) http.Handler {
	mux := http.NewServeMux()
	HandlerFromMux(si, mux)
	return withOriginCheck(mux)
}

// withOriginCheck recusa Host/Origin estranhos: defesa contra páginas
// abertas no navegador da mesma máquina.
func withOriginCheck(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !allowedHost(r.Host) {
			WriteError(w, http.StatusForbidden, "host_invalido", "host não permitido")
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && !allowedOrigin(origin) {
			WriteError(w, http.StatusForbidden, "origin_invalido", "origem não permitida")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func allowedHost(host string) bool {
	h := host
	if hostOnly, _, err := net.SplitHostPort(host); err == nil {
		h = hostOnly
	}
	return h == "127.0.0.1" || h == "localhost"
}

func allowedOrigin(origin string) bool {
	rest, ok := strings.CutPrefix(origin, "http://")
	if !ok {
		return false
	}
	return allowedHost(rest)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError responde no formato único de erro do contrato.
func WriteError(w http.ResponseWriter, status int, code, msg string) {
	var e Error
	e.Error.Code = code
	e.Error.Message = msg
	writeJSON(w, status, e)
}
