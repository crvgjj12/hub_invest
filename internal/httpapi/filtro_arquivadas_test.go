package httpapi_test

import (
	"net/http"
	"os"
	"strings"
	"testing"
)

// TestFiltroIncludeArchivedNoHandler prova a semântica decidida no ADR, na
// borda: omissão e `false` mandam "só não arquivadas"; `true` manda "sem
// filtro".
//
// O dublê captura o filtro que o handler montou, então o teste mede a decisão
// do handler, não a do banco (essa está no teste de integração).
func TestFiltroIncludeArchivedNoHandler(t *testing.T) {
	casos := []struct {
		nome        string
		query       string
		querFiltro  bool
		valorFiltro bool
	}{
		{nome: "omitido", query: "", querFiltro: true, valorFiltro: false},
		{nome: "false", query: "?includeArchived=false", querFiltro: true, valorFiltro: false},
		{nome: "true", query: "?includeArchived=true", querFiltro: false},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			svc := &contaFalsa{}
			h, token := servidorComTudo(t, svc, &categoriaFalsa{}, true)

			rec := fazer(t, h, http.MethodGet, "/api/v1/accounts"+c.query, token, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
			}

			if c.querFiltro {
				if svc.filtros.Arquivada == nil {
					t.Fatalf("handler não filtrou: esperava filtro arquivada=%v", c.valorFiltro)
				}
				if *svc.filtros.Arquivada != c.valorFiltro {
					t.Fatalf("filtro arquivada = %v, quer %v", *svc.filtros.Arquivada, c.valorFiltro)
				}
				return
			}
			if svc.filtros.Arquivada != nil {
				t.Fatalf("includeArchived=true filtrou arquivada=%v; deveria trazer as duas",
					*svc.filtros.Arquivada)
			}
		})
	}
}

// TestContratoNaoTemIncludeDeleted trava o ADR no contrato publicado.
//
// Exclusão não volta: o parâmetro antigo não pode existir como filtro em
// nenhuma rota. Ele pode aparecer apenas em texto que diz que não existe.
func TestContratoNaoTemIncludeDeleted(t *testing.T) {
	spec, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatalf("ler contrato: %v", err)
	}

	linhas := strings.Split(string(spec), "\n")
	for i, linha := range linhas {
		if !strings.Contains(linha, "includeDeleted") {
			continue
		}
		// Só é aceitável se for comentário/documentação dizendo que não existe.
		contexto := strings.ToLower(linha)
		if strings.Contains(contexto, "não existe") || strings.Contains(contexto, "nao existe") {
			continue
		}
		t.Errorf("openapi.yaml:%d tem includeDeleted como parâmetro: %s", i+1, strings.TrimSpace(linha))
	}

	// E o novo parâmetro existe, com padrão false.
	if !strings.Contains(string(spec), "name: includeArchived") {
		t.Error("contrato sem includeArchived")
	}
}

// TestParametroAntigoNaoMudaComportamento prova que mandar o parâmetro antigo
// não tem efeito: ele não existe no contrato e o handler não o lê.
func TestParametroAntigoNaoMudaComportamento(t *testing.T) {
	svc := &contaFalsa{}
	h, token := servidorComTudo(t, svc, &categoriaFalsa{}, true)

	rec := fazer(t, h, http.MethodGet, "/api/v1/accounts?includeDeleted=true", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	// Sem `includeArchived`, o handler aplica o padrão: arquivada = false.
	if svc.filtros.Arquivada == nil || *svc.filtros.Arquivada != false {
		t.Fatalf("includeDeleted influenciou o filtro: %+v", svc.filtros.Arquivada)
	}
}
