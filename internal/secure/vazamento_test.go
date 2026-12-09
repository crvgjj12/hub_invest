package secure_test

import (
	"context"
	"fmt"
	"log/slog"
	"testing"
	"time"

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
