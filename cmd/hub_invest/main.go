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

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/auth"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
	"github.com/crvgjj12/hub_invest/internal/secure"
	"github.com/crvgjj12/hub_invest/internal/store"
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

	// Serviço de contas só se liga com banco configurado. Sem banco, a rota
	// responde 501 honesto em vez de falhar em tempo de execução.
	var servidor *httpapi.Server
	if pool := abrirBancoSeConfigurado(); pool != nil {
		defer pool.Close()
		servidor = httpapi.NewComTresServicos(
			app.NovoContasService(pool),
			app.NovoCategoriasService(pool),
			app.NovoTransacoesService(pool),
		).WithPrivacidade(app.NovoPrivacidadeService(pool))
		if removedor := configurarRemocaoDeLogin(); removedor != nil {
			servidor = servidor.WithRemocaoDeLogin(removedor)
		}
	} else {
		servidor = httpapi.New()
	}

	// O logger de requisição fica por fora de todas as defesas: registra a
	// requisição que chegou, inclusive a que foi recusada por Host.
	apiHandler := httpapi.WithRequestLog(slog.Default(), httpapi.NewHandler(servidor, op))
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
		Addr: addr,
		// O mux inteiro (API + SPA) sai com os cabeçalhos de defesa; a API já
		// os põe por dentro, e Set é idempotente.
		Handler:           httpapi.WithSecurityHeaders(op.HSTS, mux),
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
// e `SUPABASE_EXIGIR_MFA` ajustam o resto (P4: aal2 ligado por padrão;
// `SUPABASE_EXIGIR_MFA=false` só tem efeito quando `HUB_ENV=dev`).
func configurarAuth() httpapi.AuthConfig {
	cfg, ok := lerAuthConfig()
	if !ok {
		slog.Warn("SUPABASE_URL ausente: toda rota de dados responderá 401")
		return httpapi.AuthConfig{Limiter: httpapi.NovoLimiteTentativas(10, time.Minute)}
	}

	return httpapi.AuthConfig{
		Verifier: auth.NewVerifier(cfg, strings.TrimSuffix(os.Getenv("SUPABASE_URL"), "/")+"/auth/v1/.well-known/jwks.json", nil),
		Limiter:  httpapi.NovoLimiteTentativas(10, time.Minute),
	}
}

func lerAuthConfig() (auth.Config, bool) {
	base := strings.TrimSuffix(os.Getenv("SUPABASE_URL"), "/")
	if base == "" {
		return auth.Config{}, false
	}

	audiencia := os.Getenv("SUPABASE_AUDIENCE")
	if audiencia == "" {
		audiencia = "authenticated"
	}
	exigirMFA := true
	if os.Getenv("SUPABASE_EXIGIR_MFA") == "false" {
		if strings.EqualFold(strings.TrimSpace(os.Getenv("HUB_ENV")), "dev") {
			exigirMFA = false
		} else {
			slog.Warn("SUPABASE_EXIGIR_MFA=false ignorado fora de dev (HUB_ENV=dev)")
		}
	}

	return auth.Config{
		Issuer:      base + "/auth/v1",
		Audience:    audiencia,
		RequireAAL2: exigirMFA,
	}, true
}

// abrirBancoSeConfigurado abre o pool com o segredo do cofre, se houver.
//
// Devolve nil quando não há configuração: nesse caso as rotas de dados
// respondem 501 e o resto do app continua funcionando. Falhar aqui derrubaria
// o app antes de o usuário conseguir configurar qualquer coisa.
func abrirBancoSeConfigurado() *pgxpool.Pool {
	if !secure.Existe() {
		slog.Warn("cofre sem segredo: rotas de dados respondem 501; rode 'hubctl config'")
		return nil
	}
	dsn, err := secure.Carregar()
	if err != nil {
		slog.Warn("não foi possível ler o cofre: rotas de dados respondem 501", "err", err)
		return nil
	}

	// A CA vem do ambiente; sem ela não há TLS verificado, e o pool recusa.
	caminhoCA := os.Getenv("HUB_DB_CA_FILE")
	if caminhoCA == "" {
		slog.Warn("HUB_DB_CA_FILE ausente: rotas de dados respondem 501")
		return nil
	}
	ca, err := os.ReadFile(caminhoCA)
	if err != nil {
		slog.Warn("CA ilegível: rotas de dados respondem 501", "err", err)
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := store.NewPool(ctx, store.Config{
		ConnectionString: dsn,
		RootCertPEM:      ca,
		MaxConns:         8,
	})
	if err != nil {
		slog.Warn("banco indisponível: rotas de dados respondem 501", "err", err)
		return nil
	}
	return pool
}

func authCfgAtiva(c httpapi.AuthConfig) string {
	if c.Verifier == nil {
		return "desligada (401 em tudo)"
	}
	return "jwks"
}
