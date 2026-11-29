package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"

	_ "github.com/jackc/pgx/v5/stdlib" // driver "pgx" para database/sql
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// ErrNoMigrations: o binário foi compilado sem a pasta de migrations.
var ErrNoMigrations = errors.New("nenhuma migration embutida")

// Migrate aplica as migrations pendentes usando `hub_migrator` (DDL).
//
// A connection string do migrator é pedida ao usuário na hora e nunca é
// guardada (P8). Repetir a chamada não muda nada: o goose registra a versão
// aplicada na tabela `goose_db_version`.
func Migrate(ctx context.Context, migratorDSN string) error {
	if err := applyMigrations(ctx, migratorDSN, true); err != nil {
		return err
	}
	return nil
}

// MigrateStatus devolve as versões pendentes, sem aplicar nada.
func MigrateStatus(ctx context.Context, migratorDSN string) ([]int64, error) {
	db, err := openSQL(migratorDSN)
	if err != nil {
		return nil, err
	}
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

func applyMigrations(ctx context.Context, dsn string, up bool) error {
	db, err := openSQL(dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	provider, err := newProvider(db)
	if err != nil {
		return err
	}
	defer func() { _ = provider.Close() }()

	if !up {
		return nil
	}
	if _, err := provider.Up(ctx); err != nil {
		return sanitize(err)
	}
	return nil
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

func openSQL(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, sanitize(err)
	}
	return db, nil
}
