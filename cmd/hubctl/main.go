// Comando hubctl: operações de manutenção do hub_invest.
//
// Subcomandos:
//
//	migrate   aplica as migrations pendentes (usa hub_migrator)
//	status    lista as migrations pendentes, sem aplicar
//	check     confere que o banco está acessível e com o esquema esperado
//
// A conexão do migrator é pedida na hora e nunca é guardada em disco (P8).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/crvgjj12/hub_invest/internal/store"
)

func main() {
	if len(os.Args) < 2 {
		uso()
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var err error
	switch os.Args[1] {
	case "migrate":
		err = cmdMigrate(ctx, os.Args[2:])
	case "status":
		err = cmdStatus(ctx, os.Args[2:])
	case "check":
		err = cmdCheck(ctx, os.Args[2:])
	case "help", "-h", "--help":
		uso()
		return
	default:
		fmt.Fprintf(os.Stderr, "subcomando desconhecido: %s\n\n", os.Args[1])
		uso()
		os.Exit(2)
	}

	if err != nil {
		// A mensagem já vem sanitizada pela camada store.
		fmt.Fprintf(os.Stderr, "erro: %v\n", err)
		os.Exit(1)
	}
}

func uso() {
	fmt.Fprint(os.Stderr, `hubctl — manutenção do hub_invest

  hubctl migrate --dsn-env HUB_MIGRATOR_DSN   aplica migrations pendentes
  hubctl status  --dsn-env HUB_MIGRATOR_DSN   lista migrations pendentes
  hubctl check   --dsn-env HUB_APP_DSN        confere conexão e esquema

A connection string NÃO deve ir por argumento de linha de comando: use
--dsn-env com o nome de uma variável de ambiente, ou omita para digitar
sem eco no terminal.
`)
}

// lerDSN obtém a connection string sem eco e sem argumento de linha de comando.
//
// Nunca aceita a DSN como argumento: ela ficaria no histórico do shell e na
// lista de processos.
func lerDSN(envName string) (string, error) {
	if envName != "" {
		v := os.Getenv(envName)
		if v == "" {
			return "", fmt.Errorf("variável de ambiente %q está vazia", envName)
		}
		return v, nil
	}
	// Sem terminal interativo no teste/CI: recusa em vez de travar esperando.
	if !isTerminal() {
		return "", errors.New("informe --dsn-env NOME (sem terminal interativo para digitar a connection string)")
	}
	fmt.Fprint(os.Stderr, "connection string do migrator (não aparece na tela): ")
	return lerSemEco()
}

func cmdMigrate(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("migrate", flag.ContinueOnError)
	env := fs.String("dsn-env", "", "nome da variável de ambiente com a connection string")
	if err := fs.Parse(args); err != nil {
		return err
	}

	dsn, err := lerDSN(*env)
	if err != nil {
		return err
	}

	pendentes, err := store.MigrateStatus(ctx, dsn)
	if err != nil {
		return err
	}
	if len(pendentes) == 0 {
		fmt.Println("nenhuma migration pendente")
		return nil
	}
	fmt.Printf("aplicando %d migration(s) pendente(s)\n", len(pendentes))

	ini := time.Now()
	if err := store.Migrate(ctx, dsn); err != nil {
		return err
	}
	depois, err := store.MigrateStatus(ctx, dsn)
	if err != nil {
		return err
	}
	if len(depois) != 0 {
		return fmt.Errorf("ainda há %d migration(s) pendente(s) após aplicar", len(depois))
	}
	fmt.Printf("migrations aplicadas em %s\n", time.Since(ini).Round(time.Millisecond))
	return nil
}

func cmdStatus(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	env := fs.String("dsn-env", "", "nome da variável de ambiente com a connection string")
	if err := fs.Parse(args); err != nil {
		return err
	}

	dsn, err := lerDSN(*env)
	if err != nil {
		return err
	}
	pendentes, err := store.MigrateStatus(ctx, dsn)
	if err != nil {
		return err
	}
	if len(pendentes) == 0 {
		fmt.Println("tudo aplicado")
		return nil
	}
	partes := make([]string, 0, len(pendentes))
	for _, v := range pendentes {
		partes = append(partes, fmt.Sprintf("%d", v))
	}
	fmt.Printf("pendentes: %s\n", strings.Join(partes, ", "))
	return nil
}

func cmdCheck(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	env := fs.String("dsn-env", "", "nome da variável de ambiente com a connection string")
	cert := fs.String("ca-file", "", "arquivo PEM com a CA do servidor")
	if err := fs.Parse(args); err != nil {
		return err
	}

	dsn, err := lerDSN(*env)
	if err != nil {
		return err
	}
	if *cert == "" {
		return errors.New("informe --ca-file com a CA do servidor")
	}
	ca, err := os.ReadFile(*cert)
	if err != nil {
		return fmt.Errorf("ler CA: %w", err)
	}

	pool, err := store.NewPool(ctx, store.Config{ConnectionString: dsn, RootCertPEM: ca, MaxConns: 1})
	if err != nil {
		return err
	}
	defer pool.Close()

	var tabelas int
	if err := pool.QueryRow(ctx,
		`select count(*) from information_schema.tables where table_schema = 'app'`).Scan(&tabelas); err != nil {
		return fmt.Errorf("consultar esquema: %w", err)
	}
	fmt.Printf("conexão ok; %d tabela(s) no schema app\n", tabelas)
	if tabelas == 0 {
		return errors.New("schema app vazio: rode 'hubctl migrate'")
	}
	return nil
}
