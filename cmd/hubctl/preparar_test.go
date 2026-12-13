package main

import (
	"context"
	"crypto/tls"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/crvgjj12/hub_invest/internal/store"
)

// bancoNovo sobe um Postgres descartável com TLS e um administrador SEM
// superusuário, como no banco gerenciado. Deixa a DSN dele em HUB_TESTE_DSN e
// devolve os argumentos comuns dos subcomandos e uma conexão de superusuário.
// Dados fictícios.
func bancoNovo(t *testing.T, ctx context.Context) (args []string, super *pgx.Conn) {
	t.Helper()
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		Started: true,
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "postgres:17-alpine",
			Env:          map[string]string{"POSTGRES_PASSWORD": "teste-ficticio"},
			ExposedPorts: []string{"5432/tcp"},
			WaitingFor: wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(120 * time.Second),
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
		},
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
		t.Fatal(err)
	}
	porta, err := c.MappedPort(ctx, "5432/tcp")
	if err != nil {
		t.Fatal(err)
	}

	// Captura o certificado autoassinado para usar como CA.
	cfg, err := pgx.ParseConfig(fmt.Sprintf(
		"postgres://postgres:teste-ficticio@%s:%s/postgres?sslmode=require", host, porta.Port()))
	if err != nil {
		t.Fatal(err)
	}
	cfg.TLSConfig = &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12}
	super, err = pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = super.Close(context.Background()) })
	conn, ok := super.PgConn().Conn().(*tls.Conn)
	if !ok {
		t.Fatal("conexão sem TLS")
	}
	ca := filepath.Join(t.TempDir(), "ca.pem")
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: conn.ConnectionState().PeerCertificates[0].Raw})
	if err := os.WriteFile(ca, certPEM, 0o600); err != nil {
		t.Fatal(err)
	}

	for _, sql := range []string{
		"create role admin_teste login password 'senha-ficticia' createrole createdb replication bypassrls",
		"create role comum_teste login password 'senha-ficticia'",
		"create database banco_teste owner admin_teste",
	} {
		if _, err := super.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	dsn := fmt.Sprintf("postgres://admin_teste:senha-ficticia@%s:%s/banco_teste?sslmode=verify-full", host, porta.Port())
	t.Setenv("HUB_TESTE_DSN", dsn)
	t.Setenv("HUB_TESTE_COMUM_DSN", strings.Replace(dsn, "admin_teste:", "comum_teste:", 1))
	return []string{"--dsn-env", "HUB_TESTE_DSN", "--ca-file", ca}, super
}

// recusa confere que a mensagem explica o motivo sem vazar dado da conexão.
func recusa(t *testing.T, err error, trecho string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), trecho) {
		t.Fatalf("erro = %v, quer conter %q", err, trecho)
	}
	for _, proibido := range []string{"senha-ficticia", "admin_teste", "comum_teste", "localhost", "postgres://"} {
		if strings.Contains(err.Error(), proibido) {
			t.Fatalf("a mensagem vazou %q: %v", proibido, err)
		}
	}
}

func TestPrepararBancoNovoDePontaAPonta(t *testing.T) {
	ctx := context.Background()
	args, super := bancoNovo(t, ctx)
	antes := append([]string{"--fase", "antes"}, args...)
	depois := append([]string{"--fase", "depois"}, args...)

	recusa(t, cmdPreparar(ctx, depois), "hub_migrator não existe")
	comum := append([]string{"--fase", "antes"}, args...)
	comum[3] = "HUB_TESTE_COMUM_DSN"
	recusa(t, cmdPreparar(ctx, comum), "CREATEROLE")

	// Um `status` antes cria a tabela do goose; o banco continua vazio.
	if err := cmdStatus(ctx, args); err != nil {
		t.Fatalf("status inicial: %v", err)
	}

	concessoes := func() (n int) {
		t.Helper()
		if err := super.QueryRow(ctx, `select count(*) from pg_auth_members m
			join pg_roles r on r.oid = m.roleid where r.rolname = 'hub_privacy_owner'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	duasVezes := func(fase []string) {
		t.Helper()
		if err := cmdPreparar(ctx, fase); err != nil {
			t.Fatalf("preparar %v: %v", fase[1], err)
		}
		n := concessoes()
		if err := cmdPreparar(ctx, fase); err != nil {
			t.Fatalf("preparar %v de novo: %v", fase[1], err)
		}
		if m := concessoes(); m != n {
			t.Fatalf("repetir %v mudou as concessões: %d -> %d", fase[1], n, m)
		}
	}

	duasVezes(antes)
	if err := cmdMigrate(ctx, args); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	duasVezes(depois)

	caPEM, err := lerCA(args[3])
	if err != nil {
		t.Fatal(err)
	}
	pendentes, err := store.MigrateStatus(ctx, store.Config{ConnectionString: os.Getenv("HUB_TESTE_DSN"), RootCertPEM: caPEM})
	if err != nil || len(pendentes) != 0 {
		t.Fatalf("pendentes = %v, %v", pendentes, err)
	}
	if err := cmdCheck(ctx, args); err != nil {
		t.Fatalf("check: %v", err)
	}
	recusa(t, cmdPreparar(ctx, antes), "não está vazio")
}

// Mordida: sem a fase "antes" o migrate não passa.
func TestMigrateSemPrepararFalha(t *testing.T) {
	ctx := context.Background()
	args, _ := bancoNovo(t, ctx)
	if err := cmdMigrate(ctx, args); err == nil {
		t.Fatal("migrate passou sem a fase \"antes\"")
	} else {
		t.Logf("migrate sem preparar: %v", err)
	}
}

func TestPrepararRecusaDSNSemSSLModeEFaseInvalida(t *testing.T) {
	t.Setenv("HUB_TESTE_DSN", "postgres://u:s@localhost:1/banco")
	err := cmdPreparar(context.Background(), []string{"--fase", "antes", "--dsn-env", "HUB_TESTE_DSN"})
	recusa(t, err, "sslmode ausente")
	recusa(t, cmdPreparar(context.Background(), nil), "--fase antes")
}
