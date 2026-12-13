// Comando hubctl: operações de manutenção do hub_invest.
//
// Subcomandos:
//
//	preparar  passos de administrador antes e depois do primeiro migrate
//	migrate   aplica as migrations pendentes (usa hub_migrator)
//	status    lista as migrations pendentes, sem aplicar
//	check     confere que o banco está acessível e com o esquema esperado
//	config    grava a connection string do app cifrada por DPAPI
//
// A conexão do migrator é pedida na hora e nunca é guardada em disco (P8).
// Todo caminho de conexão exige TLS `verify-full` com a CA — inclusive
// migrate e status, que antes abriam `database/sql` sem verificar nada.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/crvgjj12/hub_invest/internal/secure"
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
	case "preparar":
		err = cmdPreparar(ctx, os.Args[2:])
	case "status":
		err = cmdStatus(ctx, os.Args[2:])
	case "check":
		err = cmdCheck(ctx, os.Args[2:])
	case "config":
		err = cmdConfig(ctx, os.Args[2:])
	case "version":
		fmt.Print(formatarVersao("hubctl", version))
		return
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

  hubctl preparar --fase antes|depois --dsn-env HUB_MIGRATOR_DSN --ca-file NOME
                 banco novo: rodar "antes" e "depois" do primeiro migrate
  hubctl migrate --dsn-env HUB_MIGRATOR_DSN --ca-file NOME [--aceitar-pooler]   aplica migrations
  hubctl status  --dsn-env HUB_MIGRATOR_DSN --ca-file NOME [--aceitar-pooler]   lista pendentes
  hubctl check   --dsn-env HUB_APP_DSN --ca-file NOME [--aceitar-pooler]        confere conexão
  hubctl config                                              grava a DSN do app
  hubctl version                                             imprime a versão

Toda conexão exige sslmode=verify-full e a CA do servidor em --ca-file (ou na
variável HUB_DB_CA_FILE).

A connection string NÃO deve ir por argumento de linha de comando: use
--dsn-env com o nome de uma variável de ambiente, ou omita para digitar
sem eco no terminal.
`)
}

// lerDSN obtém a connection string sem eco e sem argumento de linha de comando.
func lerDSN(envName string) (string, error) {
	if envName != "" {
		v := os.Getenv(envName)
		if v == "" {
			return "", fmt.Errorf("variável de ambiente %q está vazia", envName)
		}
		return v, nil
	}
	if !isTerminal() {
		return "", errors.New("informe --dsn-env NOME (sem terminal interativo para digitar a connection string)")
	}
	fmt.Fprint(os.Stderr, "connection string (não aparece na tela): ")
	return lerSemEco()
}

// lerCA carrega a CA do arquivo indicado, ou de HUB_DB_CA_FILE.
func lerCA(flagValue string) ([]byte, error) {
	caminho := flagValue
	if caminho == "" {
		caminho = os.Getenv("HUB_DB_CA_FILE")
	}
	if caminho == "" {
		return nil, errors.New("informe --ca-file (ou HUB_DB_CA_FILE) com a CA do servidor")
	}
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return nil, fmt.Errorf("ler CA %q: %w", caminho, err)
	}
	return dados, nil
}

// exigirSSLVerifyFull garante que a DSN explicita sslmode=verify-full antes
// de qualquer tentativa de conexão ou abertura de pool.
func exigirSSLVerifyFull(dsn string) error {
	sslmode := extrairSSLMode(dsn)
	if !strings.EqualFold(sslmode, "verify-full") {
		if sslmode == "" {
			return fmt.Errorf("%w: sslmode ausente", store.ErrTLSRequired)
		}
		return fmt.Errorf("%w: veio %q", store.ErrTLSRequired, sslmode)
	}
	return nil
}

func extrairSSLMode(dsn string) string {
	trimmed := strings.TrimSpace(dsn)
	if strings.Contains(trimmed, "://") {
		u, err := url.Parse(trimmed)
		if err == nil {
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

func cmdMigrate(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("migrate", flag.ContinueOnError)
	env := fs.String("dsn-env", "", "variável de ambiente com a connection string")
	ca := fs.String("ca-file", "", "arquivo PEM com a CA do servidor")
	aceitarPooler := fs.Bool("aceitar-pooler", false, "aceita pooler do Supabase (.pooler.supabase.com) com TLS verificado no cliente")
	if err := fs.Parse(args); err != nil {
		return err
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

	cfg := store.Config{ConnectionString: dsn, RootCertPEM: caPEM, MaxConns: 2, AceitarPooler: *aceitarPooler}

	pendentes, err := store.MigrateStatus(ctx, cfg)
	if err != nil {
		return err
	}
	if *aceitarPooler {
		fmt.Println("TLS verificado ate o pooler; o trecho pooler-banco nao e verificado")
	}
	if len(pendentes) == 0 {
		fmt.Println("nenhuma migration pendente")
		return nil
	}
	fmt.Printf("aplicando %d migration(s) pendente(s)\n", len(pendentes))

	ini := time.Now()
	if err := store.Migrate(ctx, cfg); err != nil {
		return err
	}
	depois, err := store.MigrateStatus(ctx, cfg)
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
	env := fs.String("dsn-env", "", "variável de ambiente com a connection string")
	ca := fs.String("ca-file", "", "arquivo PEM com a CA do servidor")
	aceitarPooler := fs.Bool("aceitar-pooler", false, "aceita pooler do Supabase (.pooler.supabase.com) com TLS verificado no cliente")
	if err := fs.Parse(args); err != nil {
		return err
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

	pendentes, err := store.MigrateStatus(ctx, store.Config{
		ConnectionString: dsn, RootCertPEM: caPEM, MaxConns: 2, AceitarPooler: *aceitarPooler,
	})
	if err != nil {
		return err
	}
	if *aceitarPooler {
		fmt.Println("TLS verificado ate o pooler; o trecho pooler-banco nao e verificado")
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
	env := fs.String("dsn-env", "", "variável de ambiente com a connection string")
	ca := fs.String("ca-file", "", "arquivo PEM com a CA do servidor")
	aceitarPooler := fs.Bool("aceitar-pooler", false, "aceita pooler do Supabase (.pooler.supabase.com) com TLS verificado no cliente")
	if err := fs.Parse(args); err != nil {
		return err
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
		ConnectionString: dsn, RootCertPEM: caPEM, MaxConns: 1, AceitarPooler: *aceitarPooler,
	})
	if err != nil {
		return err
	}
	defer pool.Close()
	if *aceitarPooler {
		fmt.Println("TLS verificado ate o pooler; o trecho pooler-banco nao e verificado")
	}

	var tabelas int
	if err := pool.QueryRow(ctx,
		`select count(*) from information_schema.tables where table_schema = 'app'`).Scan(&tabelas); err != nil {
		return fmt.Errorf("consultar esquema: %w", err)
	}
	fmt.Printf("conexão ok (TLS verificado); %d tabela(s) no schema app\n", tabelas)
	if tabelas == 0 {
		return errors.New("schema app vazio: rode 'hubctl migrate'")
	}
	return nil
}

// cmdConfig grava a connection string do app cifrada por DPAPI.
//
// Nunca aceita a DSN por argumento nem por variável de ambiente: o valor é
// digitado sem eco e imediatamente cifrado.
func cmdConfig(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("config", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}

	if !isTerminal() {
		return errors.New("config exige terminal interativo para digitar a connection string sem eco")
	}

	fmt.Fprint(os.Stderr, "connection string do hub_app (não aparece na tela): ")
	dsn, err := lerSemEco()
	if err != nil {
		return err
	}
	if strings.TrimSpace(dsn) == "" {
		return errors.New("connection string vazia")
	}

	if err := secure.Salvar(dsn); err != nil {
		return err
	}
	caminho, _ := secure.CaminhoDoCofre()
	fmt.Printf("segredo gravado cifrado em %s\n", caminho)
	return nil
}
