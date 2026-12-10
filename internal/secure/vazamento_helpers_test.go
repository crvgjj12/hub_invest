package secure_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/auth"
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
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "localhost"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
		IsCA:                  true,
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

// ---------------------------------------------------------------------------
// Parte B: servidor HTTP real (roteador do contrato + defesas de borda) com o
// banco caído atrás da DSN sentinela.
// ---------------------------------------------------------------------------

const (
	emissorB08     = "https://sem-supabase.b08.test/auth/v1"
	audienciaB08   = "authenticated"
	subB08         = "0b080b08-0000-4000-8000-000000000b08"
	idRecursoB08   = "0b080b08-0000-4000-8000-0000000000aa"
	competenciaB08 = "2026-12"
)

// dsnSentinela é a connection string que o app usaria, com host inexistente:
// todo acesso ao banco falha de verdade no driver (DNS), sem simulação.
func dsnSentinela() string {
	return fmt.Sprintf("postgres://%s:%s@%s:5432/%s?sslmode=require&connect_timeout=2",
		sentinelaUser, sentinelaSenha, sentinelaHost, pgTestDB)
}

// servidorComBancoCaido liga os serviços reais (mesma montagem do main) num
// pool do pgx apontado para a DSN sentinela. pgxpool.New não conecta na hora:
// o erro aparece na primeira consulta, dentro do handler.
func servidorComBancoCaido(t *testing.T) *httpapi.Server {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), dsnSentinela())
	if err != nil {
		t.Fatalf("pool lazy deveria abrir sem conectar (erro redigido): %T", err)
	}
	t.Cleanup(pool.Close)
	return httpapi.NewComQuatroServicos(
		app.NovoContasService(pool),
		app.NovoCategoriasService(pool),
		app.NovoTransacoesService(pool),
		app.NovoRecorrenciasService(pool),
	).WithPrivacidade(app.NovoPrivacidadeService(pool)).
		ComCartoes(app.NovoCartoesService(pool)).
		ComFaturas(app.NovoFaturasService(pool))
}

// servidorQuePanica é o roteador real com uma rota que dá panic(dsn).
type servidorQuePanica struct {
	*httpapi.Server
	dsn string
}

func (s servidorQuePanica) GetHealth(http.ResponseWriter, *http.Request) {
	panic(s.dsn)
}

// ambienteHTTP é um httptest.Server com o handler de produção e um token válido.
type ambienteHTTP struct {
	srv   *httptest.Server
	token string
}

// subirAmbienteHTTP monta o mesmo handler do main (requestlog por fora de
// NewHandler) sobre `si`. O logger é o slog padrão do momento: chame
// capturarCanais antes.
func subirAmbienteHTTP(t *testing.T, si httpapi.ServerInterface) *ambienteHTTP {
	t.Helper()

	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("gerar chave: %v", err)
	}
	const kid = "b08-k1"
	jwks, err := json.Marshal(map[string]any{
		"keys": []map[string]any{{
			"kty": "RSA", "kid": kid, "use": "sig", "alg": "RS256",
			"n": base64.RawURLEncoding.EncodeToString(priv.PublicKey.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(priv.PublicKey.E)).Bytes()),
		}},
	})
	if err != nil {
		t.Fatalf("jwks: %v", err)
	}
	jwksSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(jwks)
	}))
	t.Cleanup(jwksSrv.Close)

	agora := time.Now()
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"sub": subB08, "iss": emissorB08, "aud": audienciaB08,
		"exp": agora.Add(time.Hour).Unix(), "iat": agora.Unix(),
		"aal": "aal2", "auth_time": agora.Unix(),
	})
	tok.Header["kid"] = kid
	token, err := tok.SignedString(priv)
	if err != nil {
		t.Fatalf("assinar: %v", err)
	}

	op := httpapi.Opcoes{
		Auth: httpapi.AuthConfig{
			Verifier: auth.NewVerifier(auth.Config{
				Issuer: emissorB08, Audience: audienciaB08, RequireAAL2: true,
			}, jwksSrv.URL, nil),
		},
		ReauthWindow: 5 * time.Minute,
	}
	h := httpapi.WithRequestLog(slog.Default(), httpapi.NewHandler(si, op))
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return &ambienteHTTP{srv: srv, token: token}
}

// requisitar faz a chamada HTTP real e devolve status, corpo e os cabeçalhos
// achatados em texto ("Nome: valor" por linha).
func (a *ambienteHTTP) requisitar(t *testing.T, metodo, caminho, corpo string) (int, string, string) {
	t.Helper()
	var leitor io.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	}
	req, err := http.NewRequest(metodo, a.srv.URL+caminho, leitor)
	if err != nil {
		t.Fatalf("montar requisição: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+a.token)
	req.Header.Set("Idempotency-Key", "b08-supa-chave-idempotente-0001")
	if corpo != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := a.srv.Client().Do(req)
	if err != nil {
		// Conexão derrubada (panic sem recover) também é falha do teste.
		t.Fatalf("%s %s: resposta não chegou: %v", metodo, caminho, err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("ler corpo: %v", err)
	}
	var cab strings.Builder
	for nome, valores := range resp.Header {
		for _, v := range valores {
			fmt.Fprintf(&cab, "%s: %s\n", nome, v)
		}
	}
	return resp.StatusCode, string(b), cab.String()
}

// rotaContrato é uma rota registrada pelo código gerado do contrato.
type rotaContrato struct{ metodo, caminho string }

// rotasDoContrato lê as rotas de api.gen.go: rota nova no contrato entra no
// teste sem ninguém lembrar de atualizar a lista.
func rotasDoContrato(t *testing.T) []rotaContrato {
	t.Helper()
	fonte, err := os.ReadFile("../httpapi/api.gen.go")
	if err != nil {
		t.Fatalf("ler api.gen.go: %v", err)
	}
	re := regexp.MustCompile(`m\.HandleFunc\(http\.Method(\w+)\+" "\+options\.BaseURL\+"([^"]+)"`)
	var rotas []rotaContrato
	for _, m := range re.FindAllStringSubmatch(string(fonte), -1) {
		caminho := strings.NewReplacer("{id}", idRecursoB08, "{competencia}", competenciaB08).Replace(m[2])
		rotas = append(rotas, rotaContrato{metodo: strings.ToUpper(m[1]), caminho: caminho})
	}
	if len(rotas) < 30 {
		t.Fatalf("só %d rotas lidas de api.gen.go: o parser quebrou", len(rotas))
	}
	return rotas
}

// capturarLogPadrao redireciona o pacote `log` (onde o net/http escreve panic
// não recuperado) para um buffer durante o teste.
func capturarLogPadrao(t *testing.T) *bufferSeguro {
	t.Helper()
	buf := &bufferSeguro{}
	saidaAnterior, flagsAnteriores := log.Writer(), log.Flags()
	log.SetOutput(buf)
	t.Cleanup(func() {
		log.SetOutput(saidaAnterior)
		log.SetFlags(flagsAnteriores)
	})
	return buf
}

// capturarStderr troca os.Stderr por um pipe durante o teste. A função
// devolvida fecha o pipe e entrega tudo o que foi escrito.
func capturarStderr(t *testing.T) func() string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	anterior := os.Stderr
	os.Stderr = w
	var buf bytes.Buffer
	pronto := make(chan struct{})
	go func() {
		_, _ = io.Copy(&buf, r)
		close(pronto)
	}()
	var once sync.Once
	ler := func() string {
		once.Do(func() {
			os.Stderr = anterior
			_ = w.Close()
			<-pronto
			_ = r.Close()
		})
		return buf.String()
	}
	t.Cleanup(func() { _ = ler() })
	return ler
}

// writerQueFalha simula disco cheio / pipe fechado no destino do log.
type writerQueFalha struct{ tentativas int }

func (w *writerQueFalha) Write([]byte) (int, error) {
	w.tentativas++
	return 0, errors.New("falha simulada de escrita do log")
}
