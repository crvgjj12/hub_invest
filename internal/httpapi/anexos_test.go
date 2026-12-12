package httpapi_test

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/crvgjj12/hub_invest/internal/app"
	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
	"github.com/crvgjj12/hub_invest/internal/store"
)

const (
	anexoUserA = "11111111-1111-1111-1111-111111111111"
	anexoUserB = "22222222-2222-2222-2222-222222222222"
)

func subirPostgresAnexo(t *testing.T, ctx context.Context) *pgxpool.Pool {
	t.Helper()
	const (
		dbName   = "hub_app_test"
		dbUser   = "postgres"
		dbPass   = "teste-ficticio"
		senhaApp = "senha-ficticia-app"
	)
	req := testcontainers.ContainerRequest{
		Image: "postgres:17-alpine",
		Env: map[string]string{
			"POSTGRES_PASSWORD": dbPass,
			"POSTGRES_USER":     dbUser,
			"POSTGRES_DB":       dbName,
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
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 10 * time.Second}, "tcp",
		host+":"+porta.Port(), &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12})
	if err != nil {
		t.Fatalf("tls dial: %v", err)
	}
	certs := conn.ConnectionState().PeerCertificates
	_ = conn.Close()
	if len(certs) == 0 {
		t.Fatal("sem certificado")
	}
	rootPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certs[0].Raw})
	poolCA := x509.NewCertPool()
	poolCA.AppendCertsFromPEM(rootPEM)

	novoPool := func(u, s string) *pgxpool.Pool {
		dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=verify-full", u, s, host, porta.Port(), dbName)
		cfg, err := pgxpool.ParseConfig(dsn)
		if err != nil {
			t.Fatalf("parse dsn: %v", err)
		}
		cfg.ConnConfig.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
			RootCAs:    poolCA,
			ServerName: "localhost",
		}
		p, err := pgxpool.NewWithConfig(ctx, cfg)
		if err != nil {
			t.Fatalf("pool %s: %v", u, err)
		}
		t.Cleanup(p.Close)
		return p
	}

	super := novoPool(dbUser, dbPass)
	if _, err := super.Exec(ctx, `
		do $$
		begin
		  if not exists (select 1 from pg_roles where rolname='hub_privacy_owner') then
		    create role hub_privacy_owner nologin noinherit;
		  end if;
		end $$;`); err != nil {
		t.Fatalf("papel: %v", err)
	}
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=verify-full", dbUser, dbPass, host, porta.Port(), dbName)
	if err := store.Migrate(ctx, store.Config{ConnectionString: dsn, RootCertPEM: rootPEM}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := super.Exec(ctx, "grant hub_privacy_owner to hub_migrator"); err != nil {
		t.Fatalf("grant: %v", err)
	}
	if _, err := super.Exec(ctx, fmt.Sprintf("alter role hub_app with login password '%s'", senhaApp)); err != nil {
		t.Fatalf("senha hub_app: %v", err)
	}
	return novoPool("hub_app", senhaApp)
}

func criarTransacaoTeste(t *testing.T, ctx context.Context, pool *pgxpool.Pool, userID string) uuid.UUID {
	t.Helper()
	contas := app.NovoContasService(pool)
	c, err := contas.CriarConta(ctx, userID, app.ContaEntrada{Nome: "Conta", Tipo: "checking"})
	if err != nil {
		t.Fatalf("criar conta: %v", err)
	}
	txs := app.NovoTransacoesService(pool)
	tr, err := txs.CriarTransacao(ctx, userID, app.TransacaoEntrada{
		Tipo: "expense", Valor: 5000, Data: "2026-03-10", ContaID: &c.ID,
	})
	if err != nil {
		t.Fatalf("criar transacao: %v", err)
	}
	return tr.ID
}

func reqMultipartAnexo(t *testing.T, url, token, nomeArquivo, contentType string, conteudo []byte) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, nomeArquivo))
	if contentType != "" {
		h.Set("Content-Type", contentType)
	}
	part, err := mw.CreatePart(h)
	if err != nil {
		t.Fatalf("create part: %v", err)
	}
	if _, err := part.Write(conteudo); err != nil {
		t.Fatalf("write part: %v", err)
	}
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, url, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	return req
}

func TestAnexosFluxoCompletoRLS(t *testing.T) {
	ctx := context.Background()
	pool := subirPostgresAnexo(t, ctx)
	amb := novoAmbienteAuthLog(t)
	tokenA := amb.token(t, anexoUserA, "aal2", time.Now())
	tokenB := amb.token(t, anexoUserB, "aal2", time.Now())
	srv := httpapi.New().ComAnexos(httpapi.NovoPostgresAnexoStore(pool))
	h := httpapi.NewHandler(srv, httpapi.Opcoes{Auth: amb.cfg(t, true)})

	txID := criarTransacaoTeste(t, ctx, pool, anexoUserA)
	baseURL := "http://127.0.0.1/api/v1/transactions/" + txID.String() + "/attachments"

	png := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x01}

	// Upload válido.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqMultipartAnexo(t, baseURL, tokenA, "nota.png", "application/octet-stream", png))
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload = %d (%s); esperado 201", rec.Code, rec.Body.String())
	}
	var criado httpapi.Attachment
	if err := json.Unmarshal(rec.Body.Bytes(), &criado); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if criado.ContentType != "image/png" {
		t.Fatalf("ContentType = %q; esperado image/png", criado.ContentType)
	}

	// Listar (A vê 1, B recebe 404).
	rec = httptest.NewRecorder()
	reqListA := httptest.NewRequest(http.MethodGet, baseURL, nil)
	reqListA.Header.Set("Authorization", "Bearer "+tokenA)
	h.ServeHTTP(rec, reqListA)
	if rec.Code != http.StatusOK {
		t.Fatalf("list A = %d", rec.Code)
	}
	var lista httpapi.AttachmentList
	_ = json.Unmarshal(rec.Body.Bytes(), &lista)
	if len(lista.Items) != 1 {
		t.Fatalf("list A len = %d; esperado 1", len(lista.Items))
	}

	rec = httptest.NewRecorder()
	reqListB := httptest.NewRequest(http.MethodGet, baseURL, nil)
	reqListB.Header.Set("Authorization", "Bearer "+tokenB)
	h.ServeHTTP(rec, reqListB)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("list B = %d; esperado 404", rec.Code)
	}

	// Baixar (A recebe headers seguros; B recebe 404).
	attURL := baseURL + "/" + uuid.UUID(criado.Id).String()
	rec = httptest.NewRecorder()
	reqGetA := httptest.NewRequest(http.MethodGet, attURL, nil)
	reqGetA.Header.Set("Authorization", "Bearer "+tokenA)
	h.ServeHTTP(rec, reqGetA)
	if rec.Code != http.StatusOK {
		t.Fatalf("get A = %d", rec.Code)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q; esperado nosniff", got)
	}
	if got := rec.Header().Get("Content-Disposition"); got != `attachment; filename="comprovante.png"` {
		t.Fatalf("Content-Disposition = %q", got)
	}
	if !bytes.Equal(rec.Body.Bytes(), png) {
		t.Fatalf("conteudo baixado difere")
	}

	rec = httptest.NewRecorder()
	reqGetB := httptest.NewRequest(http.MethodGet, attURL, nil)
	reqGetB.Header.Set("Authorization", "Bearer "+tokenB)
	h.ServeHTTP(rec, reqGetB)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get B = %d; esperado 404", rec.Code)
	}

	// Apagar físico (B recebe 404, A recebe 204 e depois 404).
	rec = httptest.NewRecorder()
	reqDelB := httptest.NewRequest(http.MethodDelete, attURL, nil)
	reqDelB.Header.Set("Authorization", "Bearer "+tokenB)
	h.ServeHTTP(rec, reqDelB)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("del B = %d; esperado 404", rec.Code)
	}

	rec = httptest.NewRecorder()
	reqDelA := httptest.NewRequest(http.MethodDelete, attURL, nil)
	reqDelA.Header.Set("Authorization", "Bearer "+tokenA)
	h.ServeHTTP(rec, reqDelA)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("del A = %d; esperado 204", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqGetA)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get apos apagar = %d; esperado 404", rec.Code)
	}
}

func TestAnexosLimitesETipoPorBytes(t *testing.T) {
	ctx := context.Background()
	pool := subirPostgresAnexo(t, ctx)
	amb := novoAmbienteAuthLog(t)
	tokenA := amb.token(t, anexoUserA, "aal2", time.Now())
	srv := httpapi.New().ComAnexos(httpapi.NovoPostgresAnexoStore(pool))
	h := httpapi.NewHandler(srv, httpapi.Opcoes{Auth: amb.cfg(t, true)})

	txID := criarTransacaoTeste(t, ctx, pool, anexoUserA)
	baseURL := "http://127.0.0.1/api/v1/transactions/" + txID.String() + "/attachments"

	// .png que na verdade é texto -> 422.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqMultipartAnexo(t, baseURL, tokenA, "falso.png", "image/png", []byte("nao sou png")))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("png texto = %d; esperado 422", rec.Code)
	}

	// 5 MB + 1 -> 413.
	grande := make([]byte, domain.MaxAnexoBytes+1)
	copy(grande, []byte("%PDF-1.4"))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqMultipartAnexo(t, baseURL, tokenA, "grande.pdf", "application/pdf", grande))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("5MB+1 = %d; esperado 413", rec.Code)
	}

	// Máximo 3 por lançamento; 4º -> 422.
	pdf := []byte("%PDF-1.4\n%%EOF")
	for i := 0; i < 3; i++ {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, reqMultipartAnexo(t, baseURL, tokenA, "ok.pdf", "application/pdf", pdf))
		if rec.Code != http.StatusCreated {
			t.Fatalf("anexo %d = %d; esperado 201", i+1, rec.Code)
		}
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqMultipartAnexo(t, baseURL, tokenA, "quarto.pdf", "application/pdf", pdf))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("4o anexo = %d; esperado 422", rec.Code)
	}

	// Lançamento apagado: anexos não são mais servidos (404).
	if err := app.NovoTransacoesService(pool).ExcluirTransacao(ctx, anexoUserA, txID); err != nil {
		t.Fatalf("excluir transacao: %v", err)
	}
	rec = httptest.NewRecorder()
	reqList := httptest.NewRequest(http.MethodGet, baseURL, nil)
	reqList.Header.Set("Authorization", "Bearer "+tokenA)
	h.ServeHTTP(rec, reqList)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("list apos excluir lancamento = %d; esperado 404", rec.Code)
	}
}

// uploadsSimultaneos dispara um upload por URL, todos liberados ao mesmo tempo,
// e devolve quantas respostas houve de cada status.
func uploadsSimultaneos(t *testing.T, h http.Handler, token string, urls []string, conteudo []byte) map[int]int {
	t.Helper()
	reqs := make([]*http.Request, len(urls))
	for i, u := range urls {
		reqs[i] = reqMultipartAnexo(t, u, token, "c.pdf", "application/pdf", conteudo)
	}
	largada := make(chan struct{})
	codigos := make(chan int, len(reqs))
	for _, req := range reqs {
		go func() {
			<-largada
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			codigos <- rec.Code
		}()
	}
	close(largada)
	total := map[int]int{}
	for range reqs {
		total[<-codigos]++
	}
	return total
}

func TestAnexosConcorrenciaECota(t *testing.T) {
	ctx := context.Background()
	pool := subirPostgresAnexo(t, ctx)
	amb := novoAmbienteAuthLog(t)
	tokenA := amb.token(t, anexoUserA, "aal2", time.Now())
	srv := httpapi.New().ComAnexos(httpapi.NovoPostgresAnexoStore(pool))
	h := httpapi.NewHandler(srv, httpapi.Opcoes{Auth: amb.cfg(t, true)})

	novaURL := func() (uuid.UUID, string) {
		id := criarTransacaoTeste(t, ctx, pool, anexoUserA)
		return id, "http://127.0.0.1/api/v1/transactions/" + id.String() + "/attachments"
	}
	cheio := make([]byte, domain.MaxAnexoBytes)
	copy(cheio, []byte("%PDF-1.4"))

	// 8 uploads simultâneos no mesmo lançamento: só 3 entram.
	primeiroID, primeiro := novaURL()
	mesma := make([]string, 8)
	for i := range mesma {
		mesma[i] = primeiro
	}
	got := uploadsSimultaneos(t, h, tokenA, mesma, cheio)
	if got[http.StatusCreated] != 3 || got[http.StatusUnprocessableEntity] != 5 {
		t.Fatalf("mesmo lancamento = %v; esperado 3x201 e 5x422", got)
	}

	// Completa 45 MB (9 arquivos de 5 MB).
	for range 2 {
		_, u := novaURL()
		for range 3 {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, reqMultipartAnexo(t, u, tokenA, "c.pdf", "application/pdf", cheio))
			if rec.Code != http.StatusCreated {
				t.Fatalf("semear cota = %d; esperado 201", rec.Code)
			}
		}
	}

	// Sobra 5 MB: 8 uploads simultâneos em lançamentos distintos, só 1 entra.
	distintas := make([]string, 8)
	for i := range distintas {
		_, distintas[i] = novaURL()
	}
	got = uploadsSimultaneos(t, h, tokenA, distintas, cheio)
	if got[http.StatusCreated] != 1 || got[http.StatusUnprocessableEntity] != 7 {
		t.Fatalf("cota concorrente = %v; esperado 1x201 e 7x422", got)
	}

	// Exatamente 50 MB usados: qualquer byte a mais é recusado pela cota.
	_, extra := novaURL()
	pdf := []byte("%PDF-1.4\n%%EOF")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqMultipartAnexo(t, extra, tokenA, "c.pdf", "application/pdf", pdf))
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "cota_anexos") {
		t.Fatalf("acima de 50MB = %d %s; esperado 422 cota_anexos", rec.Code, rec.Body.String())
	}

	// Lançamento excluído libera a cota dos anexos dele.
	if err := app.NovoTransacoesService(pool).ExcluirTransacao(ctx, anexoUserA, primeiroID); err != nil {
		t.Fatalf("excluir transacao: %v", err)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqMultipartAnexo(t, extra, tokenA, "c.pdf", "application/pdf", pdf))
	if rec.Code != http.StatusCreated {
		t.Fatalf("apos excluir lancamento = %d %s; esperado 201", rec.Code, rec.Body.String())
	}
}

func TestAnexosCicloEnviarExcluirNaoCresce(t *testing.T) {
	ctx := context.Background()
	pool := subirPostgresAnexo(t, ctx)
	amb := novoAmbienteAuthLog(t)
	tokenA := amb.token(t, anexoUserA, "aal2", time.Now())
	tokenB := amb.token(t, anexoUserB, "aal2", time.Now())
	srv := httpapi.New().ComAnexos(httpapi.NovoPostgresAnexoStore(pool))
	h := httpapi.NewHandler(srv, httpapi.Opcoes{Auth: amb.cfg(t, true)})
	txs := app.NovoTransacoesService(pool)
	cheio := make([]byte, domain.MaxAnexoBytes)
	copy(cheio, []byte("%PDF-1.4"))

	subir := func(token string, id uuid.UUID, volta int) {
		t.Helper()
		rec := httptest.NewRecorder()
		url := "http://127.0.0.1/api/v1/transactions/" + id.String() + "/attachments"
		h.ServeHTTP(rec, reqMultipartAnexo(t, url, token, "c.pdf", "application/pdf", cheio))
		if rec.Code != http.StatusCreated {
			t.Fatalf("volta %d: upload = %d %s; esperado 201", volta, rec.Code, rec.Body.String())
		}
	}
	// Soma crua do que esta gravado (RLS do usuario, sem filtrar excluidos).
	gravado := func(userID string) (total int64) {
		t.Helper()
		err := store.WithUser(ctx, pool, userID, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, "select coalesce(sum(size_bytes), 0)::bigint from app.transaction_attachments").Scan(&total)
		})
		if err != nil {
			t.Fatalf("somar gravado: %v", err)
		}
		return total
	}

	idB := criarTransacaoTeste(t, ctx, pool, anexoUserB)
	subir(tokenB, idB, 0)
	if err := txs.ExcluirTransacao(ctx, anexoUserB, idB); err != nil {
		t.Fatalf("excluir transacao B: %v", err)
	}

	for volta := 1; volta <= 5; volta++ {
		id := criarTransacaoTeste(t, ctx, pool, anexoUserA)
		for range 3 {
			subir(tokenA, id, volta)
		}
		if err := txs.ExcluirTransacao(ctx, anexoUserA, id); err != nil {
			t.Fatalf("excluir transacao: %v", err)
		}
		if got := gravado(anexoUserA); got > 50<<20 {
			t.Fatalf("volta %d: gravado = %d; teto de 50 MB", volta, got)
		}
	}
	if got := gravado(anexoUserA); got != 3*int64(domain.MaxAnexoBytes) {
		t.Fatalf("gravado no fim = %d; esperado 15 MB", got)
	}
	if got := gravado(anexoUserB); got != int64(domain.MaxAnexoBytes) {
		t.Fatalf("gravado do B = %d; upload do A nao pode apagar o dele", got)
	}
}
