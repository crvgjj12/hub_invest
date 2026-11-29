package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/crvgjj12/hub_invest/internal/auth"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
	"github.com/crvgjj12/hub_invest/internal/webui"
)

func main() {
	addr := flag.String("addr", defaultAddr(), "endereço de escuta (somente loopback)")
	flag.Parse()

	if err := run(*addr); err != nil {
		slog.Error("falha ao iniciar", "err", err)
		os.Exit(1)
	}
}

func defaultAddr() string {
	if p := os.Getenv("HUB_PORT"); p != "" {
		return "127.0.0.1:" + p
	}
	return "127.0.0.1:3333"
}

var errNotLoopback = errors.New("o servidor só pode escutar em 127.0.0.1")

func run(addr string) error {
	// Só loopback: o app nunca escuta fora de 127.0.0.1.
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if host != "127.0.0.1" && host != "localhost" {
		return errNotLoopback
	}

	httpapi.Version = version

	// Autenticação: sem as variáveis do Supabase, o verificador fica nil e
	// toda rota /api/v1 responde 401. É proposital: falta de configuração
	// nunca vira porta aberta.
	authCfg := configurarAuth()

	op := httpapi.Opcoes{
		Auth: authCfg,
		// Exclusão de conta exige login recente (MFA feito há ≤ 5 min).
		ReauthWindow: 5 * time.Minute,
		// Servindo em HTTP local, HSTS não se aplica.
		HSTS: false,
	}
	op.Auth.RotasQueExigemReauth = []httpapi.Route{
		{Method: http.MethodDelete, Path: "/api/v1/privacy/account"},
	}

	mux := http.NewServeMux()
	// O logger de requisição fica por fora de todas as defesas: registra a
	// requisição que chegou, inclusive a que foi recusada por Host.
	apiHandler := httpapi.WithRequestLog(slog.Default(), httpapi.NewHandler(httpapi.New(), op))
	mux.Handle("/api/", apiHandler)

	ui, ok := webui.Handler()
	if ok {
		mux.Handle("/", ui)
	} else {
		slog.Warn("front não embutido: rode 'task build' para gerar internal/webui/dist")
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "front não compilado", http.StatusNotFound)
		})
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		// Limite de cabeçalhos: evita requisição com cabeçalho gigante.
		MaxHeaderBytes: 64 << 10,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		slog.Info("servidor no ar", "addr", addr, "auth", authCfgAtiva(authCfg))
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		// Desligamento limpo: para de aceitar, espera as requisições em voo.
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		slog.Info("desligando")
		return srv.Shutdown(shutdownCtx)
	}
}

// configurarAuth monta o verificador a partir do ambiente.
//
// Exige `SUPABASE_URL`; o emissor e o JWKS derivam dela. `SUPABASE_AUDIENCE`
// e `SUPABASE_EXIGIR_MFA` ajustam o resto (P4: aal2 ligado por padrão).
func configurarAuth() httpapi.AuthConfig {
	base := strings.TrimSuffix(os.Getenv("SUPABASE_URL"), "/")
	if base == "" {
		slog.Warn("SUPABASE_URL ausente: toda rota de dados responderá 401")
		return httpapi.AuthConfig{Limiter: httpapi.NovoLimiteTentativas(10, time.Minute)}
	}

	audiencia := os.Getenv("SUPABASE_AUDIENCE")
	if audiencia == "" {
		audiencia = "authenticated"
	}
	exigirMFA := os.Getenv("SUPABASE_EXIGIR_MFA") != "false"

	cfg := auth.Config{
		Issuer:      base + "/auth/v1",
		Audience:    audiencia,
		RequireAAL2: exigirMFA,
	}

	return httpapi.AuthConfig{
		Verifier: auth.NewVerifier(cfg, base+"/auth/v1/.well-known/jwks.json", nil),
		Limiter:  httpapi.NovoLimiteTentativas(10, time.Minute),
	}
}

func authCfgAtiva(c httpapi.AuthConfig) string {
	if c.Verifier == nil {
		return "desligada (401 em tudo)"
	}
	return "jwks"
}
