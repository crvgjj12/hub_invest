// Package store concentra o acesso ao Postgres: conexão, migrations, papéis e
// políticas. Nada aqui decide regra de negócio; isso é do `domain`.
package store

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Erros sentinela da camada de conexão.
var (
	// ErrTLSRequired: a conexão pediu algo menos que verify-full.
	ErrTLSRequired = errors.New("a conexão exige sslmode=verify-full")
	// ErrNoRootCert: não há CA para validar o servidor.
	ErrNoRootCert = errors.New("CA do servidor ausente")
	// ErrBadRootCert: a CA recebida não é um certificado válido.
	ErrBadRootCert = errors.New("CA do servidor inválida")
)

// Config é o necessário para abrir o pool. A connection string vem do
// armazenamento local cifrado (B02); aqui ela é só usada, nunca logada.
type Config struct {
	// ConnectionString no formato do libpq/pgx.
	ConnectionString string
	// RootCertPEM é a CA que valida o servidor (Supabase ou a CA de teste).
	RootCertPEM []byte
	// MaxConns limita o pool. Zero usa o padrão do pgxpool.
	MaxConns int32
	// AceitarPooler permite conectar a hosts *.pooler.supabase.com verificando
	// o TLS no cliente (sem exigir pg_stat_ssl=true no servidor).
	AceitarPooler bool
}

// sanitize remove usuário, senha e host de qualquer mensagem de erro.
//
// O pgx monta a mensagem com `user=<usuario> database=<db>` e o endereço de
// destino. Nenhum dos dois pode aparecer num log ou numa resposta.
func sanitize(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s", sanitizeText(err.Error()))
}

// sanitizeText é a regra pura, testável sem erro do pgx.
func sanitizeText(msg string) string {
	// 1. DSN inteira.
	if i := strings.Index(msg, "postgres://"); i >= 0 {
		msg = msg[:i] + "[connection string removida]"
	} else if i := strings.Index(msg, "postgresql://"); i >= 0 {
		msg = msg[:i] + "[connection string removida]"
	}

	// 2. `user=<nome>`, `database=<nome>`, e formato do Postgres `user "<nome>"` / `database "<nome>"`.
	for _, chave := range []string{"user=", "database="} {
		if i := strings.Index(msg, chave); i >= 0 {
			ini := i + len(chave)
			fim := ini
			for fim < len(msg) && msg[fim] != ' ' && msg[fim] != '`' && msg[fim] != ',' && msg[fim] != ')' {
				fim++
			}
			msg = msg[:ini] + "redacted" + msg[fim:]
		}
	}
	for _, chave := range []string{`user "`, `database "`} {
		if i := strings.Index(msg, chave); i >= 0 {
			ini := i + len(chave)
			if relFim := strings.IndexByte(msg[ini:], '"'); relFim >= 0 {
				msg = msg[:ini] + "redacted" + msg[ini+relFim:]
			}
		}
	}

	// 3. `lookup <host>:` de erros de resolução DNS (`net.DNSError`).
	if i := strings.Index(msg, "lookup "); i >= 0 {
		ini := i + len("lookup ")
		fim := ini
		for fim < len(msg) && msg[fim] != ':' && msg[fim] != ' ' {
			fim++
		}
		if fim > ini {
			msg = msg[:ini] + "redacted" + msg[fim:]
		}
	}

	// 4. Endereços host:porta (IPv4/dns) e (host) entre parênteses.
	msg = redigirHostPorta(msg)

	return msg
}

func ehDigito(c byte) bool { return c >= '0' && c <= '9' }

func ehInicioHost(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

func ehHostByte(c byte) bool {
	return ehInicioHost(c) || c == '-' || c == '.'
}

// redigirHostPorta substitui `host:porta` e `(host)` por marcadores.
//
// Percorre uma vez só, com índice que sempre avança: um laço que não avança é
// pior que um vazamento, porque trava a aplicação.
func redigirHostPorta(s string) string {
	var b strings.Builder
	i := 0
	for i < len(s) {
		// IPv6: [..]:porta
		if s[i] == '[' {
			j := strings.IndexByte(s[i:], ']')
			if j > 0 {
				fim := i + j + 1
				if fim < len(s) && s[fim] == ':' {
					k := fim + 1
					for k < len(s) && ehDigito(s[k]) {
						k++
					}
					b.WriteString("[redacted]")
					i = k
					continue
				}
			}
			b.WriteByte(s[i])
			i++
			continue
		}

		// Candidato a host, sempre no começo de uma palavra.
		if ehInicioHost(s[i]) && (i == 0 || !ehHostByte(s[i-1])) {
			fim := i
			for fim < len(s) && ehHostByte(s[fim]) {
				fim++
			}
			trecho := s[i:fim]
			temPontoOuIp := strings.Contains(trecho, ".") || strings.HasPrefix(trecho, "localhost")

			// host:porta
			if fim < len(s) && s[fim] == ':' && fim+1 < len(s) && ehDigito(s[fim+1]) && temPontoOuIp {
				k := fim + 1
				for k < len(s) && ehDigito(s[k]) {
					k++
				}
				b.WriteString("redacted")
				i = k
				continue
			}
			// host sozinho dentro de parênteses: o pgx escreve "(127.0.0.1)".
			if temPontoOuIp && fim < len(s) && s[fim] == ')' && i > 0 && s[i-1] == '(' {
				b.WriteString("redacted")
				i = fim
				continue
			}
			b.WriteString(trecho)
			i = fim
			continue
		}

		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// parseConfig aplica as regras de TLS sobre a connection string.
func parseConfig(cfg Config) (*pgxpool.Config, error) {
	if strings.TrimSpace(cfg.ConnectionString) == "" {
		return nil, errors.New("connection string vazia")
	}
	if len(cfg.RootCertPEM) == 0 {
		return nil, ErrNoRootCert
	}

	poolCfg, err := pgxpool.ParseConfig(cfg.ConnectionString)
	if err != nil {
		return nil, sanitize(err)
	}

	// A única forma aceita é verificar o certificado contra a CA e o hostname.
	sslmode := strings.ToLower(poolCfg.ConnConfig.RuntimeParams["sslmode"])
	if sslmode != "" && sslmode != "verify-full" {
		return nil, fmt.Errorf("%w: veio %q", ErrTLSRequired, sslmode)
	}
	// pgx não guarda sslmode em RuntimeParams; confere também na config TLS.
	if poolCfg.ConnConfig.TLSConfig == nil {
		return nil, ErrTLSRequired
	}

	poolCA := x509.NewCertPool()
	if !poolCA.AppendCertsFromPEM(cfg.RootCertPEM) {
		return nil, ErrBadRootCert
	}

	serverName := poolCfg.ConnConfig.TLSConfig.ServerName
	if cfg.AceitarPooler && serverName == "" {
		return nil, ErrTLSRequired
	}
	if serverName == "" {
		serverName = poolCfg.ConnConfig.Host
	}

	poolCfg.ConnConfig.TLSConfig = &tls.Config{
		MinVersion: tls.VersionTLS12,
		RootCAs:    poolCA,
		ServerName: serverName,
	}
	// Sem isto o pgx aceita certificado inválido em silêncio.
	poolCfg.ConnConfig.TLSConfig.InsecureSkipVerify = false

	if cfg.AceitarPooler {
		if !strings.EqualFold(extrairSSLModeStore(cfg.ConnectionString), "verify-full") {
			return nil, ErrTLSRequired
		}
		if err := validarHostPooler(poolCfg.ConnConfig.Host); err != nil {
			return nil, err
		}
	}

	if cfg.MaxConns > 0 {
		poolCfg.MaxConns = cfg.MaxConns
	}
	poolCfg.ConnConfig.ConnectTimeout = 10 * time.Second
	return poolCfg, nil
}

func validarHostPooler(host string) error {
	h := strings.ToLower(strings.TrimSpace(host))
	if !strings.HasSuffix(h, ".pooler.supabase.com") || len(h) <= len(".pooler.supabase.com") {
		return errors.New("aceitar-pooler exige host terminado em .pooler.supabase.com")
	}
	return nil
}

func extrairSSLModeStore(dsn string) string {
	trimmed := strings.TrimSpace(dsn)
	if strings.Contains(trimmed, "://") {
		if u, err := url.Parse(trimmed); err == nil {
			return strings.TrimSpace(u.Query().Get("sslmode"))
		}
	}
	for _, campo := range strings.Fields(trimmed) {
		if k, v, ok := strings.Cut(campo, "="); ok && strings.EqualFold(k, "sslmode") {
			return strings.Trim(v, "'\"")
		}
	}
	return ""
}

// NewPool abre o pool e confirma que a conexão funciona.
func NewPool(ctx context.Context, cfg Config) (*pgxpool.Pool, error) {
	poolCfg, err := parseConfig(cfg)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, sanitize(err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, sanitize(err)
	}
	return pool, nil
}

// WithUser executa fn numa transação com `app.user_id` definido localmente.
//
// É aqui que o RLS ganha o sujeito: sem `set_config`, nenhuma política casa e
// nenhuma linha é lida ou gravada.
func WithUser(ctx context.Context, pool *pgxpool.Pool, userID string, fn func(pgx.Tx) error) error {
	if strings.TrimSpace(userID) == "" {
		return errors.New("user_id vazio: sem sujeito, nenhuma linha é acessível")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return sanitize(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// `set_config(..., true)` equivale a SET LOCAL: vale só nesta transação e
	// volta ao valor anterior ao terminar, mesmo com o pool reutilizando a conexão.
	if _, err := tx.Exec(ctx, "select set_config('app.user_id', $1, true)", userID); err != nil {
		return sanitize(err)
	}
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return sanitize(err)
	}
	return nil
}

// RedactDSN troca usuário, senha e host de uma DSN por marcadores.
//
// Usado onde a DSN precisa aparecer (diagnóstico, mensagem de erro de config),
// sem entregar segredo.
func RedactDSN(dsn string) string {
	u, err := url.Parse(dsn)
	if err != nil {
		return "[connection string removida]"
	}
	if u.User != nil {
		u.User = url.UserPassword("redacted", "redacted")
	}
	if u.Host != "" {
		if h, p, splitErr := net.SplitHostPort(u.Host); splitErr == nil {
			u.Host = net.JoinHostPort("redacted", p)
			_ = h
		} else {
			u.Host = "redacted"
		}
	}
	return u.String()
}
