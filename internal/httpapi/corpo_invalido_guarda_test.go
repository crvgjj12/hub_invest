package httpapi_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCorpoInvalidoSoEmRespond guarda a regra: o literal "corpo_invalido" só
// aparece em respond.go. Qualquer outra rota usa responderCorpoInvalido ou
// codigoCorpoInvalido; uma rota futura que copie o texto para aqui.
func TestCorpoInvalidoSoEmRespond(t *testing.T) {
	arquivos, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("listar fontes: %v", err)
	}
	for _, nome := range arquivos {
		if strings.HasSuffix(nome, "_test.go") || nome == "api.gen.go" || nome == "respond.go" {
			continue
		}
		fonte, err := os.ReadFile(nome)
		if err != nil {
			t.Fatalf("ler %s: %v", nome, err)
		}
		for i, linha := range strings.Split(string(fonte), "\n") {
			if strings.Contains(linha, `"corpo_invalido"`) {
				t.Errorf("%s:%d: use responderCorpoInvalido ou codigoCorpoInvalido: %s",
					nome, i+1, strings.TrimSpace(linha))
			}
		}
	}
}
