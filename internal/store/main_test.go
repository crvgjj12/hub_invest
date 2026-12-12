package store_test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/crvgjj12/hub_invest/internal/store"
)

// Postgres de teste: credenciais fictícias, sem dado real.
const (
	testDB   = "hub_test"
	testUser = "postgres"
	testPass = "teste-ficticio"
	senhaApp = "senha-ficticia-app"
	senhaMig = "senha-ficticia-mig"
)

const (
	userA = "11111111-1111-1111-1111-111111111111"
	userB = "22222222-2222-2222-2222-222222222222"
)

// ambiente é o Postgres de teste.
type ambiente struct {
	host    string
	port    string
	dsn     string // superusuário: setup e migrations
	rootPEM []byte // CA de teste (o próprio certificado do servidor)
	pool    *pgxpool.Pool
	// container: o Postgres do Docker, para provas que rodam pg_dump/pg_restore.
	container testcontainers.Container
}

// subirPostgres cria o container com TLS ligado.
//
// TLS é obrigatório no container para o teste de `verify-full` provar algo:
// sem TLS no servidor, "recusa sem TLS" não teria como ser falso.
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
		// Gera certificado autoassinado e sobe com TLS ligado. A senha e o
		// certificado são de teste; nada disso vai para produção.
		Entrypoint: []string{"sh", "-c", `
			set -e
			command -v openssl >/dev/null 2>&1 || apk add --no-cache openssl >/dev/null 2>&1
			# Go exige SAN; CN sozinho é rejeitado desde 1.15.
			openssl req -new -x509 -days 1 -nodes \
			  -subj "/CN=localhost" \
			  -addext "subjectAltName=DNS:localhost,IP:127.0.0.1,IP:::1" \
			  -out /tmp/server.crt -keyout /tmp/server.key
			chmod 600 /tmp/server.key
			chown postgres:postgres /tmp/server.key /tmp/server.crt
			exec docker-entrypoint.sh postgres -c ssl=on \
			  -c ssl_cert_file=/tmp/server.crt \
			  -c ssl_key_file=/tmp/server.key
		`},
	}

	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		if os.Getenv("HUB_EXIGIR_DOCKER") == "1" {
			t.Fatalf("Docker indisponível para teste de integração: %v", err)
		}
		t.Skipf("Docker indisponível para teste de integração: %v", err)
	}
	t.Cleanup(func() { _ = c.Terminate(context.Background()) })

	host, err := c.Host(ctx)
	if err != nil {
		t.Fatalf("host do container: %v", err)
	}
	porta, err := c.MappedPort(ctx, "5432/tcp")
	if err != nil {
		t.Fatalf("porta do container: %v", err)
	}

	amb := &ambiente{host: host, port: porta.Port(), container: c}
	// A DSN do superusuário também pede verify-full: a migration passa pelo
	// mesmo `parseConfig` da API, e a CA de teste já foi lida abaixo.
	amb.dsn = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=verify-full",
		testUser, testPass, host, amb.port, testDB)

	amb.rootPEM, err = lerCertificado(host, amb.port)
	if err != nil {
		t.Fatalf("ler certificado do servidor: %v", err)
	}

	// O pool de setup precisa da CA para falar TLS com o container.
	poolCfg, err := pgxpool.ParseConfig(amb.dsn)
	if err != nil {
		t.Fatalf("parse dsn de setup: %v", err)
	}
	poolCA := x509.NewCertPool()
	if !poolCA.AppendCertsFromPEM(amb.rootPEM) {
		t.Fatalf("CA de teste inválida")
	}
	poolCfg.ConnConfig.TLSConfig = &tls.Config{
		MinVersion: tls.VersionTLS12,
		RootCAs:    poolCA,
		ServerName: "localhost",
	}
	amb.pool, err = pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		t.Fatalf("pool de setup: %v", err)
	}
	t.Cleanup(amb.pool.Close)

	return amb
}

// lerCertificado lê o certificado que o servidor apresenta e o devolve em PEM.
func lerCertificado(host, port string) ([]byte, error) {
	conn, err := tlsDialInseguro(host, port)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return nil, fmt.Errorf("servidor não apresentou certificado")
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certs[0].Raw}), nil
}

// dsnComPapel troca as credenciais e força TLS verify-full.
func (a *ambiente) dsnComPapel(t *testing.T, role, senha string) string {
	t.Helper()
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=verify-full",
		role, senha, a.host, a.port, testDB)
}

// migrar aplica as migrations e devolve erro para o teste decidir.
func (a *ambiente) migrar(t *testing.T, ctx context.Context) {
	t.Helper()
	// Pré-requisito do SEG-1 (00009): o papel dono da função nasce fora da
	// migration, por quem tem CREATEROLE — hub_migrator não tem. Em produção
	// isso é um passo do runbook; aqui é feito antes do primeiro `migrate`.
	if _, err := a.pool.Exec(ctx, `
		do $$
		begin
		  if not exists (select 1 from pg_roles where rolname='hub_privacy_owner') then
		    create role hub_privacy_owner nologin noinherit;
		  end if;
		end $$;`); err != nil {
		t.Fatalf("passo admin SEG-1 (papel): %v", err)
	}
	if err := store.Migrate(ctx, store.Config{ConnectionString: a.dsn, RootCertPEM: a.rootPEM}); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	// O GRANT só faz sentido depois que a 00001 criou o hub_migrator.
	if _, err := a.pool.Exec(ctx, "grant hub_privacy_owner to hub_migrator"); err != nil {
		t.Fatalf("passo admin SEG-1 (grant): %v", err)
	}
}

// definirSenha dá login aos papéis de teste. Em produção cada papel tem senha
// própria; aqui é fictícia.
func (a *ambiente) definirSenha(t *testing.T, ctx context.Context) {
	t.Helper()
	for _, par := range [][2]string{
		{"hub_app", senhaApp},
		{"hub_migrator", senhaMig},
	} {
		// A migration cria os papéis com nologin (papel de serviço não faz
		// login interativo); no teste, liberar login com senha fictícia é o
		// que permite exercitar o mesmo caminho da API.
		if _, err := a.pool.Exec(ctx,
			fmt.Sprintf("alter role %s with login password '%s'", par[0], par[1])); err != nil {
			t.Fatalf("senha de %s: %v", par[0], err)
		}
	}
}
