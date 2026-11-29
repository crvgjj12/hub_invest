package domain_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDomainNaoImportaIOPortaO proibe que internal/domain dependa de I/O.
//
// O domínio tem que ser puro: se ele importar net/http, database/sql, os ou
// time.Now, deixa de ser testável de forma determinística e arrasta a stack
// inteira para a regra de negócio.
func TestDomainNaoImportaIOPortaO(t *testing.T) {
	proibidos := []string{
		"net", "net/http", "net/url", "net/smtp",
		"database/sql", "os", "os/exec", "os/signal",
		"io", "io/ioutil", "io/fs",
		"embed", "log", "log/slog", "syscall",
		"github.com/jackc/pgx", "context", "encoding/json",
		"math/rand", "crypto/rand",
	}

	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("nenhum arquivo Go no pacote")
	}

	fset := token.NewFileSet()
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("ler %s: %v", f, err)
		}
		parsed, err := parser.ParseFile(fset, f, src, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parsear %s: %v", f, err)
		}
		for _, imp := range parsed.Imports {
			path := strings.Trim(imp.Path.Value, `"`)
			for _, p := range proibidos {
				if path == p || strings.HasPrefix(path, p+"/") {
					t.Errorf("%s importa %q: o domínio deve ser puro", f, path)
				}
			}
		}

		// time.Now() tornaria o cálculo não determinístico.
		if strings.Contains(string(src), "time.Now(") {
			t.Errorf("%s usa time.Now(): o domínio recebe a data, não a lê", f)
		}
	}
}
