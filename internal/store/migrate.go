package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	_ "github.com/jackc/pgx/v5/stdlib" // driver "pgx" para database/sql
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// ErrNoMigrations: o binário foi compilado sem a pasta de migrations.
var ErrNoMigrations = errors.New("nenhuma migration embutida")

// Migrate aplica as migrations pendentes usando `hub_migrator` (DDL).
func Migrate(ctx context.Context, cfg Config) error {
	db, limpar, err := openSQLComTLS(ctx, cfg)
	if err != nil {
		return err
	}
	defer limpar()
	defer db.Close()

	provider, err := newProvider(db)
	if err != nil {
		return err
	}
	defer func() { _ = provider.Close() }()

	if _, err := provider.Up(ctx); err != nil {
		return sanitize(err)
	}
	return nil
}

// MigrateStatus devolve as versões pendentes, sem aplicar nada.
func MigrateStatus(ctx context.Context, cfg Config) ([]int64, error) {
	db, limpar, err := openSQLComTLS(ctx, cfg)
	if err != nil {
		return nil, err
	}
	defer limpar()
	defer db.Close()

	provider, err := newProvider(db)
	if err != nil {
		return nil, err
	}
	defer func() { _ = provider.Close() }()

	status, err := provider.Status(ctx)
	if err != nil {
		return nil, sanitize(err)
	}
	var pendentes []int64
	for _, s := range status {
		if s.State != goose.StateApplied && s.Source != nil {
			pendentes = append(pendentes, s.Source.Version)
		}
	}
	return pendentes, nil
}

func newProvider(db *sql.DB) (*goose.Provider, error) {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return nil, ErrNoMigrations
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, sub)
	if err != nil {
		return nil, fmt.Errorf("preparar migrations: %w", sanitize(err))
	}
	return provider, nil
}

// openSQLComTLS abre o banco para migrations sem afrouxar o TLS.
//
// O `database/sql` não aceita `tls.Config`, mas aceita `sslrootcert`: a CA vai
// para um arquivo temporário restrito, `sslmode` é forçado para `verify-full`
// e, antes de qualquer migration, a sessão é conferida em `pg_stat_ssl`.
//
// O furo que isto fecha: antes, `sql.Open` usava a DSN crua, e uma DSN com
// `sslmode=disable` aplicaria migrations sem TLS sem ninguém notar.
func openSQLComTLS(ctx context.Context, cfg Config) (*sql.DB, func(), error) {
	if len(cfg.RootCertPEM) == 0 {
		return nil, nil, ErrNoRootCert
	}
	// Valida a DSN e o modo TLS antes de abrir qualquer conexão.
	poolCfg, err := parseConfig(cfg)
	if err != nil {
		return nil, nil, err
	}

	dir, err := os.MkdirTemp("", "hub_invest_ca_")
	if err != nil {
		return nil, nil, sanitize(err)
	}
	limpar := func() { _ = os.RemoveAll(dir) }

	caminhoCA := filepath.Join(dir, "ca.pem")
	if err := os.WriteFile(caminhoCA, cfg.RootCertPEM, 0o600); err != nil {
		limpar()
		return nil, nil, sanitize(err)
	}

	dsn := poolCfg.ConnString()
	dsn = forcarParametro(dsn, "sslmode", "verify-full")
	dsn = forcarParametro(dsn, "sslrootcert", caminhoCA)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		limpar()
		return nil, nil, sanitize(err)
	}

	// Confere que a sessão está em TLS antes de aplicar qualquer coisa.
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		limpar()
		return nil, nil, sanitize(err)
	}
	var emTLS bool
	if err := db.QueryRowContext(ctx,
		"select coalesce((select ssl from pg_stat_ssl where pid = pg_backend_pid()), false)").
		Scan(&emTLS); err != nil {
		_ = db.Close()
		limpar()
		return nil, nil, sanitize(err)
	}
	if !emTLS {
		_ = db.Close()
		limpar()
		return nil, nil, ErrTLSRequired
	}

	return db, limpar, nil
}

// forcarParametro troca ou acrescenta um parâmetro na query da DSN.
func forcarParametro(dsn, chave, valor string) string {
	alvo := chave + "="
	// Remove a ocorrência existente.
	for {
		i := indexOfStr(dsn, alvo)
		if i < 0 {
			break
		}
		fim := i
		for fim < len(dsn) && dsn[fim] != '&' && dsn[fim] != ' ' {
			fim++
		}
		ini := i
		if ini > 0 && (dsn[ini-1] == '&' || dsn[ini-1] == '?') {
			ini--
		}
		dsn = dsn[:ini] + dsn[fim:]
	}

	// Anexa com o separador certo para o formato.
	if temEsquemaURL(dsn) {
		if temInterrogacao(dsn) {
			if len(dsn) > 0 && (dsn[len(dsn)-1] == '&' || dsn[len(dsn)-1] == '?') {
				return dsn + chave + "=" + valor
			}
			return dsn + "&" + chave + "=" + valor
		}
		return dsn + "?" + chave + "=" + valor
	}
	// Formato `key=value` separado por espaço.
	return dsn + " " + chave + "=" + valor
}

func temEsquemaURL(s string) bool {
	return len(s) >= 11 && (s[:11] == "postgres://" || s[:11] == "postgresql:")
}

func temInterrogacao(s string) bool {
	return indexOfStr(s, "?") >= 0
}

func indexOfStr(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
