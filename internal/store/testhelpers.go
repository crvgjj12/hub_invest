package store

import (
	"context"
	"database/sql"
	"embed"
	"os"
	"strings"
)

// Helpers de teste usados pelos testes de migração que rodam como o papel de
// DDL real (hub_migrator), em vez do superusuário do container. Existir aqui,
// e não no _test, permite que um teste externo (store_test) exercite o mesmo
// caminho de produção.

// AbrirSQLParaTeste abre uma conexão database/sql pelo mesmo openSQLComTLS da
// API de migração. Devolve a conexão e uma função de limpeza dos arquivos
// temporários de CA.
func AbrirSQLParaTeste(ctx context.Context, cfg Config) (*sql.DB, func(), error) {
	return openSQLComTLS(ctx, cfg)
}

// LerDownDaMigration devolve o bloco `+goose Down` de uma migration embutida.
//
// O goose executa o Down em produção (`hubctl migrate --down`), mas não há
// como pedir só o SQL dele pela API do goose sem desfazer a versão. Ler o
// texto embutido e rodar direto é o que prova que o Down funciona — que é o
// que faltava no SEG-1: o Down falhava com "role cannot be dropped".
func LerDownDaMigration(nome string) (string, error) {
	conteudo, err := migrationsFS.ReadFile(nome)
	if err != nil {
		return "", err
	}
	texto := string(conteudo)

	const marcador = "-- +goose Down"
	i := strings.Index(texto, marcador)
	if i < 0 {
		return "", os.ErrNotExist
	}
	corpo := texto[i+len(marcador):]

	// Remove as diretivas do goose; sobra o SQL puro.
	linhas := make([]string, 0, 32)
	for _, ln := range strings.Split(corpo, "\n") {
		t := strings.TrimSpace(ln)
		if strings.HasPrefix(t, "-- +goose") {
			continue
		}
		linhas = append(linhas, ln)
	}
	return strings.Join(linhas, "\n"), nil
}

// migracoesFS expõe o embed para o teste sem duplicar o //go:embed.
var _ embed.FS = migrationsFS
