package secure_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/crvgjj12/hub_invest/internal/httpapi"
	"github.com/crvgjj12/hub_invest/internal/store"
)

func TestVazamentoErroHostInexistente(t *testing.T) {
	canais := capturarCanais(t)
	certPEM := gerarCertificadoTeste(t)

	dsn := fmt.Sprintf("postgres://%s:%s@%s:5432/%s?sslmode=verify-full",
		sentinelaUser, sentinelaSenha, sentinelaHost, pgTestDB)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var connErr error
	canais.executarComRequestLog(500, func() {
		_, connErr = store.NewPool(ctx, store.Config{
			ConnectionString: dsn,
			RootCertPEM:      certPEM,
		})
		if connErr != nil {
			slog.Error("falha de conexao", slog.String("erro", connErr.Error()))
		}
	})

	if connErr == nil {
		t.Fatal("esperava erro de conexão para host inexistente")
	}

	procurarSentinela(t, "erro_host_inexistente", connErr.Error())
	procurarSentinela(t, "slog_e_requestlog_host_inexistente", canais.texto())
}

func TestVazamentoErroSSLModeInvalido(t *testing.T) {
	canais := capturarCanais(t)
	certPEM := gerarCertificadoTeste(t)

	dsn := fmt.Sprintf("postgres://%s:%s@%s:5432/%s?sslmode=talvez",
		sentinelaUser, sentinelaSenha, sentinelaHost, pgTestDB)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var connErr error
	canais.executarComRequestLog(500, func() {
		_, connErr = store.NewPool(ctx, store.Config{
			ConnectionString: dsn,
			RootCertPEM:      certPEM,
		})
		if connErr != nil {
			slog.Error("falha de conexao sslmode", slog.String("erro", connErr.Error()))
		}
	})

	if connErr == nil {
		t.Fatal("esperava erro para sslmode=talvez")
	}

	procurarSentinela(t, "erro_sslmode_invalido", connErr.Error())
	procurarSentinela(t, "slog_e_requestlog_sslmode_invalido", canais.texto())
}

func TestVazamentoConexaoPostgres(t *testing.T) {
	ctx := context.Background()
	pg := subirPostgresTeste(t, ctx)

	t.Run("senha_errada", func(t *testing.T) {
		canais := capturarCanais(t)
		pg.definirSenhaSentinela(t, ctx, "senha-diferente-b08")

		dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=verify-full",
			sentinelaUser, sentinelaSenha, pg.host, pg.port, pgTestDB)

		var connErr error
		canais.executarComRequestLog(500, func() {
			_, connErr = store.NewPool(ctx, store.Config{
				ConnectionString: dsn,
				RootCertPEM:      pg.rootPEM,
			})
			if connErr != nil {
				slog.Error("falha de conexao senha errada", slog.String("erro", connErr.Error()))
			}
		})

		if connErr == nil {
			t.Fatal("esperava erro de senha errada")
		}

		procurarSentinela(t, "erro_senha_errada", connErr.Error())
		procurarSentinela(t, "slog_e_requestlog_senha_errada", canais.texto())
	})

	t.Run("banco_inexistente", func(t *testing.T) {
		canais := capturarCanais(t)
		pg.definirSenhaSentinela(t, ctx, sentinelaSenha)

		dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/db_inexistente_b08?sslmode=verify-full",
			sentinelaUser, sentinelaSenha, pg.host, pg.port)

		var connErr error
		canais.executarComRequestLog(500, func() {
			_, connErr = store.NewPool(ctx, store.Config{
				ConnectionString: dsn,
				RootCertPEM:      pg.rootPEM,
			})
			if connErr != nil {
				slog.Error("falha de conexao banco inexistente", slog.String("erro", connErr.Error()))
			}
		})

		if connErr == nil {
			t.Fatal("esperava erro de banco inexistente")
		}

		procurarSentinela(t, "erro_banco_inexistente", connErr.Error())
		procurarSentinela(t, "slog_e_requestlog_banco_inexistente", canais.texto())
	})
}

// 1.6: panic(dsn) numa rota real, atrás do middleware de recover.
func TestVazamentoHTTPPanicRecuperado(t *testing.T) {
	canais := capturarCanais(t)
	logPadrao := capturarLogPadrao(t)
	lerStderr := capturarStderr(t)

	amb := subirAmbienteHTTP(t, servidorQuePanica{Server: httpapi.New(), dsn: dsnSentinela()})
	status, corpo, cab := amb.requisitar(t, http.MethodGet, "/api/health", "")
	stderr := lerStderr()

	if status != http.StatusInternalServerError {
		t.Fatalf("panic deveria virar 500, veio %d", status)
	}
	procurarSentinela(t, "panic_corpo", corpo)
	procurarSentinela(t, "panic_cabecalhos", cab)
	procurarSentinela(t, "panic_slog_e_requestlog", canais.texto())
	procurarSentinela(t, "panic_log_padrao", logPadrao.String())
	procurarSentinela(t, "panic_stderr", stderr)
	if !strings.Contains(canais.texto(), "panic recuperado") {
		t.Fatalf("o panic não passou pelo recover: %s", canais.texto())
	}
}

// 1.7: o destino do log devolve erro; a resposta não pode compensar
// despejando o erro do banco no corpo, e nada vai para stderr.
func TestVazamentoHTTPFalhaDeEscritaNoLog(t *testing.T) {
	falho := &writerQueFalha{}
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(falho, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })
	logPadrao := capturarLogPadrao(t)
	lerStderr := capturarStderr(t)

	amb := subirAmbienteHTTP(t, servidorComBancoCaido(t))
	status, corpo, cab := amb.requisitar(t, http.MethodGet, "/api/v1/accounts", "")

	ambPanic := subirAmbienteHTTP(t, servidorQuePanica{Server: httpapi.New(), dsn: dsnSentinela()})
	statusP, corpoP, cabP := ambPanic.requisitar(t, http.MethodGet, "/api/health", "")
	stderr := lerStderr()

	if status != http.StatusInternalServerError || statusP != http.StatusInternalServerError {
		t.Fatalf("esperava 500 nas duas rotas, veio %d e %d", status, statusP)
	}
	if falho.tentativas == 0 {
		t.Fatal("o log nunca tentou escrever: o caminho de falha não foi exercitado")
	}
	procurarSentinela(t, "falha_log_corpo_banco", corpo)
	procurarSentinela(t, "falha_log_cabecalhos_banco", cab)
	procurarSentinela(t, "falha_log_corpo_panic", corpoP)
	procurarSentinela(t, "falha_log_cabecalhos_panic", cabP)
	procurarSentinela(t, "falha_log_log_padrao", logPadrao.String())
	procurarSentinela(t, "falha_log_stderr", stderr)
}

// 1.9: toda rota do contrato, com o banco caído: corpo e TODOS os cabeçalhos
// de cada resposta de erro, além do log.
func TestVazamentoHTTPRespostasDeErroComBancoCaido(t *testing.T) {
	canais := capturarCanais(t)
	logPadrao := capturarLogPadrao(t)
	lerStderr := capturarStderr(t)

	amb := subirAmbienteHTTP(t, servidorComBancoCaido(t))

	erros, erros5xx := 0, 0
	for _, r := range rotasDoContrato(t) {
		// Corpo vazio e "{}" cobrem os 4xx de validação; GET/DELETE chegam ao banco.
		for _, corpo := range []string{"", "{}"} {
			if corpo != "" && (r.metodo == http.MethodGet || r.metodo == http.MethodDelete) {
				continue
			}
			status, body, cab := amb.requisitar(t, r.metodo, r.caminho, corpo)
			if status < 400 {
				continue
			}
			erros++
			if status >= 500 {
				erros5xx++
			}
			canal := fmt.Sprintf("%s %s corpo=%q status=%d", r.metodo, r.caminho, corpo, status)
			procurarSentinela(t, canal+" [corpo]", body)
			procurarSentinela(t, canal+" [cabecalhos]", cab)
		}
	}
	stderr := lerStderr()

	// Sem 5xx o banco nunca foi tocado e o teste não provaria nada.
	if erros5xx < 10 {
		t.Fatalf("só %d respostas 5xx (de %d erros): o banco caído não foi exercitado", erros5xx, erros)
	}
	procurarSentinela(t, "erros_slog_e_requestlog", canais.texto())
	procurarSentinela(t, "erros_log_padrao", logPadrao.String())
	procurarSentinela(t, "erros_stderr", stderr)
	t.Logf("%d respostas de erro conferidas (%d 5xx)", erros, erros5xx)
}

// 1.10: GET /api/health com o host do banco inexistente.
func TestVazamentoHTTPHealthComBancoCaido(t *testing.T) {
	canais := capturarCanais(t)
	amb := subirAmbienteHTTP(t, servidorComBancoCaido(t))

	status, corpo, cab := amb.requisitar(t, http.MethodGet, "/api/health", "")
	if status != http.StatusOK {
		t.Fatalf("health deveria responder 200 mesmo sem banco, veio %d", status)
	}
	procurarSentinela(t, "health_corpo", corpo)
	procurarSentinela(t, "health_cabecalhos", cab)
	procurarSentinela(t, "health_slog_e_requestlog", canais.texto())
}
