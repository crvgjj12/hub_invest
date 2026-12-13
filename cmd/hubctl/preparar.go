package main

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/crvgjj12/hub_invest/internal/store"
)

// `preparar` faz o que o administrador do banco precisa fazer em volta do
// primeiro `migrate` num banco novo:
//
//	antes   cria hub_privacy_owner (se faltar) e o concede a quem vai migrar
//	depois  concede hub_privacy_owner a hub_migrator, criado pela 00001
//
// As duas fases podem ser repetidas. Nenhuma mensagem leva DSN, host, usuário
// ou senha.

const sqlCriarDono = `
do $$ begin
  if not exists (select 1 from pg_roles where rolname = 'hub_privacy_owner') then
    create role hub_privacy_owner nologin noinherit;
  end if;
end $$`

func cmdPreparar(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("preparar", flag.ContinueOnError)
	env := fs.String("dsn-env", "", "variável de ambiente com a connection string")
	ca := fs.String("ca-file", "", "arquivo PEM com a CA do servidor")
	fase := fs.String("fase", "", "antes ou depois do migrate")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *fase != "antes" && *fase != "depois" {
		return errors.New("informe --fase antes ou --fase depois")
	}

	dsn, err := lerDSN(*env)
	if err != nil {
		return err
	}
	if err := exigirSSLVerifyFull(dsn); err != nil {
		return err
	}
	caPEM, err := lerCA(*ca)
	if err != nil {
		return err
	}

	pool, err := store.NewPool(ctx, store.Config{
		ConnectionString: dsn, RootCertPEM: caPEM, MaxConns: 1,
	})
	if err != nil {
		return err
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		return falhaSQL("abrir transação", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	fazer := prepararAntes
	if *fase == "depois" {
		fazer = prepararDepois
	}
	if err := fazer(ctx, tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return falhaSQL("gravar a preparação", err)
	}
	fmt.Printf("fase %q concluída\n", *fase)
	return nil
}

func prepararAntes(ctx context.Context, tx pgx.Tx) error {
	var podeCriarPapel bool
	if err := tx.QueryRow(ctx,
		`select rolcreaterole from pg_roles where rolname = current_user`).Scan(&podeCriarPapel); err != nil {
		return falhaSQL("conferir o papel conectado", err)
	}
	if !podeCriarPapel {
		return errors.New("a conexão não é de administrador (falta CREATEROLE)")
	}

	// Banco "vazio da app": nenhuma tabela em app e nenhuma migration aplicada.
	// A tabela do goose só com a versão 0 é resto de um `status` e não conta.
	var temTabela, temGoose, migrado bool
	if err := tx.QueryRow(ctx, `
		select exists (select 1 from pg_class c join pg_namespace n on n.oid = c.relnamespace
		                where n.nspname = 'app' and c.relkind in ('r', 'p')),
		       to_regclass('public.goose_db_version') is not null`).Scan(&temTabela, &temGoose); err != nil {
		return falhaSQL("conferir se o banco está vazio", err)
	}
	if temGoose {
		if err := tx.QueryRow(ctx,
			`select exists (select 1 from public.goose_db_version where version_id > 0)`).Scan(&migrado); err != nil {
			return falhaSQL("ler o histórico de migrations", err)
		}
	}
	if temTabela || migrado {
		return errors.New("o banco não está vazio: a fase \"antes\" só roda em banco sem tabelas nem migrations da app")
	}

	if _, err := tx.Exec(ctx, sqlCriarDono); err != nil {
		return falhaSQL("criar hub_privacy_owner", err)
	}
	if _, err := tx.Exec(ctx, "grant hub_privacy_owner to current_user"); err != nil {
		return falhaSQL("conceder hub_privacy_owner a quem vai migrar", err)
	}
	return nil
}

func prepararDepois(ctx context.Context, tx pgx.Tx) error {
	var temMigrator bool
	if err := tx.QueryRow(ctx,
		`select exists (select 1 from pg_roles where rolname = 'hub_migrator')`).Scan(&temMigrator); err != nil {
		return falhaSQL("conferir o papel hub_migrator", err)
	}
	if !temMigrator {
		return errors.New("hub_migrator não existe: rode 'hubctl migrate' antes da fase \"depois\"")
	}
	if _, err := tx.Exec(ctx, "grant hub_privacy_owner to hub_migrator"); err != nil {
		return falhaSQL("conceder hub_privacy_owner a hub_migrator", err)
	}
	return nil
}

// falhaSQL devolve só a etapa e o SQLSTATE: a mensagem do servidor pode citar
// o usuário ou o host.
func falhaSQL(etapa string, err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return fmt.Errorf("falha ao %s (SQLSTATE %s)", etapa, pg.Code)
	}
	return fmt.Errorf("falha ao %s", etapa)
}
