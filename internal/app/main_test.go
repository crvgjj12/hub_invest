package app_test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/store"
)

// Postgres de teste: credenciais fictícias, sem dado real.
const (
	testDB   = "hub_app_test"
	testUser = "postgres"
	testPass = "teste-ficticio"
	senhaApp = "senha-ficticia-app"
)

const userA = "11111111-1111-1111-1111-111111111111"

type ambiente struct {
	host    string
	port    string
	dsn     string
	rootPEM []byte
	// super é o pool do superusuário: setup e conferência independente.
	super *pgxpool.Pool
	// app é o pool como `hub_app`, que é o papel real da API.
	app *pgxpool.Pool
}

func subirPostgres(t *testing.T, ctx context.Context) *ambiente {
	t.Helper()

	req := testcontainers.ContainerRequest{
		Image: "postgres:17-alpine",
		Env: map[string]string{
			"POSTGRES_PASSWORD": testPass,
			"POSTGRES_USER":     testUser,
			"POSTGRES_DB":       testDB,
		},
		ExposedPorts: []string{"5432/tcp"},
		WaitingFor: wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).
			WithStartupTimeout(120 * time.Second),
		Entrypoint: []string{"sh", "-c", `
			set -e
			command -v openssl >/dev/null 2>&1 || apk add --no-cache openssl >/dev/null 2>&1
			openssl req -new -x509 -days 1 -nodes -subj "/CN=localhost" \
			  -addext "subjectAltName=DNS:localhost,IP:127.0.0.1,IP:::1" \
			  -out /tmp/server.crt -keyout /tmp/server.key
			chmod 600 /tmp/server.key
			chown postgres:postgres /tmp/server.key /tmp/server.crt
			exec docker-entrypoint.sh postgres -c ssl=on \
			  -c ssl_cert_file=/tmp/server.crt -c ssl_key_file=/tmp/server.key
		`},
	}

	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req, Started: true,
	})
	if err != nil {
		if os.Getenv("HUB_EXIGIR_DOCKER") == "1" {
			t.Fatalf("Docker indisponível: %v", err)
		}
		t.Skipf("Docker indisponível: %v", err)
	}
	t.Cleanup(func() { _ = c.Terminate(context.Background()) })

	host, err := c.Host(ctx)
	if err != nil {
		t.Fatalf("host: %v", err)
	}
	porta, err := c.MappedPort(ctx, "5432/tcp")
	if err != nil {
		t.Fatalf("porta: %v", err)
	}

	amb := &ambiente{host: host, port: porta.Port()}
	amb.dsn = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=verify-full",
		testUser, testPass, host, amb.port, testDB)

	amb.rootPEM, err = lerCertificado(host, amb.port)
	if err != nil {
		t.Fatalf("certificado: %v", err)
	}

	amb.super = amb.novoPool(t, ctx, testUser, testPass)
	amb.app = amb.novoPool(t, ctx, "hub_app", senhaApp)

	// Pré-requisito administrativo da SEG-1 (00009): o papel dono da função
	// nasce FORA da migration, por quem tem CREATEROLE — em produção é passo do
	// runbook. O superusuário do container faz o mesmo aqui.
	if _, err := amb.super.Exec(ctx, `
		do $$
		begin
		  if not exists (select 1 from pg_roles where rolname='hub_privacy_owner') then
		    create role hub_privacy_owner nologin noinherit;
		  end if;
		end $$;`); err != nil {
		t.Fatalf("passo admin SEG-1 (papel): %v", err)
	}
	// Migrations com o superusuário (é o que tem DDL no container).
	if err := store.Migrate(ctx, store.Config{
		ConnectionString: amb.dsn, RootCertPEM: amb.rootPEM,
	}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	// O GRANT só faz sentido depois que a 00001 criou o hub_migrator.
	if _, err := amb.super.Exec(ctx, "grant hub_privacy_owner to hub_migrator"); err != nil {
		t.Fatalf("passo admin SEG-1 (grant): %v", err)
	}
	// Senha fictícia para o papel do app poder logar.
	if _, err := amb.super.Exec(ctx,
		fmt.Sprintf("alter role hub_app with login password '%s'", senhaApp)); err != nil {
		t.Fatalf("senha de hub_app: %v", err)
	}

	// O pool do app precisa ser refeito depois da senha.
	amb.app.Close()
	amb.app = amb.novoPool(t, ctx, "hub_app", senhaApp)
	return amb
}

// novoPool abre um pool com TLS verificado para o papel informado.
func (a *ambiente) novoPool(t *testing.T, ctx context.Context, papel, senha string) *pgxpool.Pool {
	t.Helper()
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=verify-full",
		papel, senha, a.host, a.port, testDB)

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse dsn: %v", err)
	}
	poolCA := x509.NewCertPool()
	if !poolCA.AppendCertsFromPEM(a.rootPEM) {
		t.Fatal("CA inválida")
	}
	cfg.ConnConfig.TLSConfig = &tls.Config{
		MinVersion: tls.VersionTLS12,
		RootCAs:    poolCA,
		ServerName: "localhost",
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("pool %s: %v", papel, err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func lerCertificado(host, port string) ([]byte, error) {
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 10 * time.Second}, "tcp",
		host+":"+port, &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12})
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return nil, errors.New("sem certificado")
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certs[0].Raw}), nil
}

// servico devolve o serviço apontando para o pool de `hub_app`.
func (a *ambiente) servico() *app.ContasService {
	return app.NovoContasService(a.app)
}
