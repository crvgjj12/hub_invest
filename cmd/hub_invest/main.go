package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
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
	"github.com/crvgjj12/hub_invest/internal/webui"
)

func main() {
	addr, mostrarVersao := lerFlags(os.Args[1:])
	if mostrarVersao {
		fmt.Print(formatarVersao("hub_invest", version))
		return
	}

	if err := run(addr); err != nil {
		slog.Error("falha ao iniciar", "err", err)
		os.Exit(1)
	}
}

// lerFlags lê os argumentos sem depender do flag global: é o que permite
// testar `-version` sem subir o servidor.
func lerFlags(args []string) (addr string, mostrarVersao bool) {
	fs := flag.NewFlagSet("hub_invest", flag.ContinueOnError)
	endereco := fs.String("addr", defaultAddr(), "endereço de escuta (somente loopback)")
	versao := fs.Bool("version", false, "imprime a versão e sai")
	if err := fs.Parse(args); err != nil {
		// Mesmo desfecho do flag.Parse: argumento inválido termina em 2.
		os.Exit(2)
	}
	return *endereco, *versao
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

	removedor, err := configurarRemovedorDeLogin()
	if err != nil {
		return err
	}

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
		servidor = montarAPI(pool, removedor)
		servidor.ComRemocaoDeLogin(removedor != nil)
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
		Addr:              addr,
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
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	case err := <-errCh:
		return err
	}
}

// montarAPI liga todos os serviços ao pool. Fica fora de run() para o teste
// poder cobrir a fiação real (H33 e HX9-02 já perderam a ligação num pouso).
func montarAPI(pool *pgxpool.Pool, removedor auth.RemovedorDeLogin) *httpapi.Server {
	return httpapi.NewComQuatroServicos(
		app.NovoContasService(pool),
		app.NovoCategoriasService(pool),
		app.NovoTransacoesService(pool),
		app.NovoRecorrenciasService(pool),
	).WithPrivacidade(app.NovoPrivacidadeService(pool).ComRemovedorDeLogin(removedor)).ComCartoes(app.NovoCartoesService(pool)).ComFaturas(app.NovoFaturasService(pool)).ComOrcamento(app.NovoOrcamentoService(pool)).ComSazonais(app.NovoSazonaisService(pool)).ComMetas(app.NovoMetasService(pool)).ComRegrasCategoria(app.NovoRegrasCategoriaService(pool)).ComPerfisImportacao(app.NovoImportacaoService(pool)).ComLotesImportacao(app.NovoImportacaoLotesService(pool)).ComImportacaoLegado(app.NovoImportacaoLegadoService(pool)).ComCentros(app.NovoCentrosService(pool)).ComAnexos(httpapi.NovoPostgresAnexoStore(pool)).ComParcelamentos(app.NovoParcelamentosService(pool)).ComHistorico(app.NovoHistoricoService(pool)).ComDashboard(app.NovoDashboardService(pool)).ComRelatorios(app.NovoRelatoriosServiceComRelogio(pool, time.Now))
}
func abrirBancoSeConfigurado() *pgxpool.Pool {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		slog.Warn("banco não abriu", "err", err)
		return nil
	}
	if err := pool.Ping(ctx); err != nil {
		slog.Warn("banco não respondeu", "err", err)
		pool.Close()
		return nil
	}
	return pool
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

// configurarRemovedorDeLogin liga a remoção de auth.users (D39-A) só quando a
// chave service_role existe no ambiente do servidor. Com a chave e sem URL
// https, o servidor NÃO sobe: a mensagem nunca inclui o valor da chave.
func configurarRemovedorDeLogin() (auth.RemovedorDeLogin, error) {
	chave := os.Getenv("SUPABASE_SERVICE_ROLE_KEY")
	if strings.TrimSpace(chave) == "" {
		return nil, nil
	}
	base := strings.TrimSuffix(os.Getenv("SUPABASE_URL"), "/")
	if !strings.HasPrefix(base, "https://") {
		return nil, errors.New("SUPABASE_SERVICE_ROLE_KEY exige SUPABASE_URL https")
	}
	return auth.NovoRemovedorDeLogin(base, chave, slog.Default())
}
