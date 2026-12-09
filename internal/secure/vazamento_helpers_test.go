package secure_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

const (
	sentinelaSenha = "SENTINELA-b08-6f1c2a9e-4b7d-4e10-9c3a-1d2e3f4a5b6c"
	sentinelaHost  = "sentinela-b08.invalid"
	sentinelaUser  = "usuario_b08"

	pgTestDB   = "hub_test"
	pgTestUser = "postgres"
	pgTestPass = "teste-ficticio"
)

type bufferSeguro struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *bufferSeguro) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *bufferSeguro) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type canaisCapturados struct {
	logger *slog.Logger
	buf    *bufferSeguro
}

// capturarCanais cria um slog.Logger em memória (JSON) e o define como padrão
// durante o teste, além de expor um middleware WithRequestLog ligado a ele.
func capturarCanais(t *testing.T) *canaisCapturados {
	t.Helper()

	buf := &bufferSeguro{}
	logger := slog.New(slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	anterior := slog.Default()
	slog.SetDefault(logger)
	t.Cleanup(func() {
		slog.SetDefault(anterior)
	})

	return &canaisCapturados{
		logger: logger,
		buf:    buf,
	}
}

func (c *canaisCapturados) executarComRequestLog(status int, acao func()) {
	h := httpapi.WithRequestLog(c.logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if acao != nil {
			acao()
		}
		w.WriteHeader(status)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/teste-vazamento", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
}

func (c *canaisCapturados) texto() string {
	return c.buf.String()
}

// procurarSentinela falha imediatamente se a sentinela, sua forma URL-encoded,
// password=, o host ou o usuário aparecerem no texto capturado.
func procurarSentinela(t *testing.T, canal, texto string) {
	t.Helper()

	alvos := []string{
		sentinelaSenha,
		url.QueryEscape(sentinelaSenha),
		"password=",
		sentinelaHost,
		sentinelaUser,
	}

	for _, alvo := range alvos {
		if alvo == "" {
			continue
		}
		idx := strings.Index(texto, alvo)
		if idx < 0 {
			continue
		}
		ini := idx - 20
		if ini < 0 {
			ini = 0
		}
		fim := idx + len(alvo) + 20
		if fim > len(texto) {
			fim = len(texto)
		}
		trecho := strings.ReplaceAll(texto[ini:fim], sentinelaSenha, "***")
		t.Fatalf("vazamento detectado no canal %q: trecho %q", canal, trecho)
	}
}

func gerarCertificadoTeste(t *testing.T) []byte {
	t.Helper()

	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("gerar chave de teste: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
		IsCA:         true,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("criar certificado de teste: %v", err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

type postgresTeste struct {
	host     string
	port     string
	dsnAdmin string
	rootPEM  []byte
}

func subirPostgresTeste(t *testing.T, ctx context.Context) *postgresTeste {
	t.Helper()

	req := testcontainers.ContainerRequest{
		Image: "postgres:17-alpine",
		Env: map[string]string{
			"POSTGRES_PASSWORD": pgTestPass,
			"POSTGRES_USER":     pgTestUser,
			"POSTGRES_DB":       pgTestDB,
		},
		ExposedPorts: []string{"5432/tcp"},
		WaitingFor: wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).
			WithStartupTimeout(120 * time.Second),
		Entrypoint: []string{"sh", "-c", `
			set -e
			command -v openssl >/dev/null 2>&1 || apk add --no-cache openssl >/dev/null 2>&1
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
			t.Fatalf("Docker indisponível para teste de vazamento: %v", err)
		}
		t.Skipf("Docker indisponível para teste de vazamento: %v", err)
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

	rootPEM := lerCertificadoTLS(t, host, porta.Port())
	dsnAdmin := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=verify-full",
		pgTestUser, pgTestPass, host, porta.Port(), pgTestDB)

	poolCfg, err := pgxpool.ParseConfig(dsnAdmin)
	if err != nil {
		t.Fatalf("parse dsn admin: %v", err)
	}
	ca := x509.NewCertPool()
	if !ca.AppendCertsFromPEM(rootPEM) {
		t.Fatalf("CA de teste inválida")
	}
	poolCfg.ConnConfig.TLSConfig = &tls.Config{
		MinVersion: tls.VersionTLS12,
		RootCAs:    ca,
		ServerName: host,
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		t.Fatalf("pool admin: %v", err)
	}
	defer pool.Close()

	// Cria o papel usuario_b08 com a senha sentinela para que o caso de banco
	// inexistente passe pela autenticação e falhe exatamente no nome do banco.
	sqlRole := fmt.Sprintf("CREATE ROLE %s WITH LOGIN PASSWORD '%s'", sentinelaUser, sentinelaSenha)
	if _, err := pool.Exec(ctx, sqlRole); err != nil {
		t.Fatalf("criar role de teste: %v", err)
	}

	return &postgresTeste{
		host:     host,
		port:     porta.Port(),
		dsnAdmin: dsnAdmin,
		rootPEM:  rootPEM,
	}
}

func (p *postgresTeste) definirSenhaSentinela(t *testing.T, ctx context.Context, novaSenha string) {
	t.Helper()

	poolCfg, err := pgxpool.ParseConfig(p.dsnAdmin)
	if err != nil {
		t.Fatalf("parse dsn admin: %v", err)
	}
	ca := x509.NewCertPool()
	if !ca.AppendCertsFromPEM(p.rootPEM) {
		t.Fatalf("CA de teste inválida")
	}
	poolCfg.ConnConfig.TLSConfig = &tls.Config{
		MinVersion: tls.VersionTLS12,
		RootCAs:    ca,
		ServerName: p.host,
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		t.Fatalf("pool admin: %v", err)
	}
	defer pool.Close()

	sqlAlter := fmt.Sprintf("ALTER ROLE %s WITH PASSWORD '%s'", sentinelaUser, novaSenha)
	if _, err := pool.Exec(ctx, sqlAlter); err != nil {
		t.Fatalf("alterar senha de teste: %v", err)
	}
}

func lerCertificadoTLS(t *testing.T, host, port string) []byte {
	t.Helper()

	// Em Postgres, a conexão TCP começa em texto claro e negocia SSLRequest.
	raw, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 5*time.Second)
	if err != nil {
		t.Fatalf("conectar ao Postgres para ler cert: %v", err)
	}
	defer func() { _ = raw.Close() }()

	// SSLRequest (8 bytes: length=8, code=80877103).
	if _, err := raw.Write([]byte{0, 0, 0, 8, 4, 210, 22, 47}); err != nil {
		t.Fatalf("enviar SSLRequest: %v", err)
	}
	resp := make([]byte, 1)
	if _, err := raw.Read(resp); err != nil {
		t.Fatalf("ler resposta SSLRequest: %v", err)
	}
	if resp[0] != 'S' {
		t.Fatalf("servidor recusou SSLRequest: %q", resp[0])
	}

	tlsConn := tls.Client(raw, &tls.Config{
		InsecureSkipVerify: true, //nolint:gosec // apenas para capturar o certificado público do container de teste
	})
	if err := tlsConn.Handshake(); err != nil {
		t.Fatalf("handshake TLS para ler cert: %v", err)
	}
	defer func() { _ = tlsConn.Close() }()

	certs := tlsConn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		t.Fatal("nenhum certificado retornado pelo servidor")
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certs[0].Raw})
}
