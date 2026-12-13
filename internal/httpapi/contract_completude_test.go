package httpapi_test

// HUB-CONTRATO-GUARDA (#2477): operação sem `responses` ou com schema vazio no
// contrato publicado.
//
// Por que esta guarda: o `check-gen` só compara o contrato com o código gerado.
// Se um pouso corta o contrato, o gerado sai cortado junto e tudo fica verde —
// foi assim que o PUT de assinaturas (1b74567) e o PUT de IR (138d6ba)
// passaram sem `responses` e com `schema:` vazio. Aqui a fonte é o YAML, não o
// gerado.
//
// Lê o arquivo como os vizinhos (`contract_dto_test.go`): linha a linha, sem
// dependência nova.

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

var metodosDoContrato = map[string]bool{
	"get": true, "put": true, "post": true, "patch": true,
	"delete": true, "head": true, "options": true, "trace": true,
}

// linhaContrato é uma linha do YAML que importa: sem branco, sem comentário e
// sem o texto de `description: |`.
type linhaContrato struct {
	numero int
	recuo  int
	texto  string
}

// lerContratoEmLinhas devolve as linhas do contrato com o recuo de cada uma.
//
// O conteúdo de bloco de texto (`|` e `>`, e as variantes com - e +) é pulado:
// dentro dele qualquer coisa pode parecer chave, inclusive "responses:".
func lerContratoEmLinhas(t *testing.T) []linhaContrato {
	t.Helper()
	spec, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatalf("ler contrato: %v", err)
	}

	var linhas []linhaContrato
	recuoDoBloco := -1
	for i, bruta := range strings.Split(string(spec), "\n") {
		semFim := strings.TrimRight(bruta, " \t\r")
		recuo := len(semFim) - len(strings.TrimLeft(semFim, " "))
		texto := strings.TrimSpace(semFim)

		if recuoDoBloco >= 0 {
			if texto == "" || recuo > recuoDoBloco {
				continue
			}
			recuoDoBloco = -1
		}
		if texto == "" || strings.HasPrefix(texto, "#") {
			continue
		}
		linhas = append(linhas, linhaContrato{numero: i + 1, recuo: recuo, texto: texto})

		if iniciaBlocoDeTexto(texto) {
			recuoDoBloco = recuo
		}
	}
	return linhas
}

func iniciaBlocoDeTexto(texto string) bool {
	for _, fim := range []string{"|", ">", "|-", ">-", "|+", ">+"} {
		if strings.HasSuffix(texto, fim) {
			return true
		}
	}
	return false
}

// operacaoContrato é uma operação publicada: método, caminho e a faixa de
// linhas que pertence a ela (inicio inclusivo, fim exclusivo).
type operacaoContrato struct {
	metodo  string
	caminho string
	numero  int
	inicio  int
	fim     int
}

// operacoesDoContrato acha cada método sob cada caminho de `paths`.
//
// O contrato é escrito com recuo fixo de 2 espaços: caminho em 2, método em 4,
// chaves da operação em 6.
func operacoesDoContrato(linhas []linhaContrato) []operacaoContrato {
	var ops []operacaoContrato
	var caminho string
	var atual *operacaoContrato

	fecha := func(fim int) {
		if atual != nil {
			atual.fim = fim
			ops = append(ops, *atual)
			atual = nil
		}
	}

	for i, l := range linhas {
		if l.recuo == 2 && strings.HasPrefix(l.texto, "/") && strings.HasSuffix(l.texto, ":") {
			fecha(i)
			caminho = strings.TrimSuffix(l.texto, ":")
			continue
		}
		if l.recuo == 4 && strings.HasSuffix(l.texto, ":") {
			metodo := strings.TrimSuffix(l.texto, ":")
			if metodosDoContrato[metodo] && caminho != "" {
				fecha(i)
				atual = &operacaoContrato{
					metodo:  strings.ToUpper(metodo),
					caminho: caminho,
					numero:  l.numero,
					inicio:  i + 1,
				}
			}
		}
	}
	fecha(len(linhas))
	return ops
}

// fimDoBloco devolve o primeiro índice (antes de fim) cuja linha tem recuo
// menor ou igual a recuoBase: é onde o bloco aberto em inicio termina.
func fimDoBloco(linhas []linhaContrato, inicio, fim, recuoBase int) int {
	for j := inicio; j < fim; j++ {
		if linhas[j].recuo <= recuoBase {
			return j
		}
	}
	return fim
}

// semConteudo diz se o valor depois dos dois-pontos é vazio: nada, `{}` ou
// `null`. Valor inline com algo dentro (`{type: object}`) conta como conteúdo.
func semConteudo(inline string) bool {
	switch strings.TrimSpace(inline) {
	case "", "{}", "null", "~":
		return true
	}
	return false
}

// TestContratoTemResponsesESchemaEmTodaOperacao reprova, listando todos os
// casos de uma vez:
//  1. operação sem `responses` ou com `responses` vazio;
//  2. `content` (de requestBody ou de response) sem `schema` ou com schema
//     vazio.
func TestContratoTemResponsesESchemaEmTodaOperacao(t *testing.T) {
	linhas := lerContratoEmLinhas(t)
	ops := operacoesDoContrato(linhas)

	// Não passa vazio: se o parser quebrar, o teste tem de gritar, não aprovar.
	if len(ops) == 0 {
		t.Fatal("nenhuma operação encontrada no contrato: o parser ou o arquivo mudou de forma")
	}
	ids := 0
	for _, l := range linhas {
		if l.recuo == 6 && strings.HasPrefix(l.texto, "operationId:") {
			ids++
		}
	}
	if ids != len(ops) {
		t.Fatalf("achei %d operações mas %d operationId: o parser ou o contrato está inconsistente", len(ops), ids)
	}

	var problemas []string
	anota := func(op operacaoContrato, formato string, args ...any) {
		caso := op.metodo + " " + op.caminho + ": "
		problemas = append(problemas, caso+fmt.Sprintf(formato, args...))
	}

	for _, op := range ops {
		temResponses := false
		for j := op.inicio; j < op.fim; j++ {
			l := linhas[j]
			if l.recuo != 6 {
				continue
			}
			switch {
			case strings.HasPrefix(l.texto, "responses:"):
				temResponses = true
				inline := strings.TrimPrefix(l.texto, "responses:")
				vazioInline := strings.TrimSpace(inline) == "{}" || strings.TrimSpace(inline) == "null"
				temFilho := j+1 < op.fim && linhas[j+1].recuo > l.recuo
				if vazioInline || (semConteudo(inline) && !temFilho) {
					anota(op, "responses vazio (linha %d)", l.numero)
				}
			}
		}
		if !temResponses {
			anota(op, "sem responses")
		}

		// Todo `content` da operação precisa de `schema` com conteúdo.
		for j := op.inicio; j < op.fim; j++ {
			l := linhas[j]
			if l.recuo < 6 || l.texto != "content:" {
				continue
			}
			fim := fimDoBloco(linhas, j+1, op.fim, l.recuo)
			rotulo := rotuloDoContent(linhas, op, j, fim)

			schema := -1
			for k := j + 1; k < fim; k++ {
				if strings.HasPrefix(linhas[k].texto, "schema:") {
					schema = k
					break
				}
			}
			if schema < 0 {
				anota(op, "%s: content sem schema (linha %d)", rotulo, l.numero)
				continue
			}
			s := linhas[schema]
			inline := strings.TrimPrefix(s.texto, "schema:")
			temFilho := schema+1 < fim && linhas[schema+1].recuo > s.recuo
			if semConteudo(inline) && !temFilho {
				anota(op, "%s: schema vazio (linha %d)", rotulo, s.numero)
			}
		}
	}

	if len(problemas) > 0 {
		t.Errorf("contrato incompleto (%d caso(s)):\n%s", len(problemas), strings.Join(problemas, "\n"))
	}
}

// rotuloDoContent nomeia o `content` na mensagem: o pai (requestBody ou o
// código da resposta) e o tipo de mídia.
func rotuloDoContent(linhas []linhaContrato, op operacaoContrato, inicio, fim int) string {
	pai := "content"
	for k := inicio - 1; k >= op.inicio; k-- {
		if linhas[k].recuo < linhas[inicio].recuo {
			pai = strings.TrimSuffix(linhas[k].texto, ":")
			break
		}
	}
	if inicio+1 < fim {
		midia := strings.TrimSuffix(linhas[inicio+1].texto, ":")
		return pai + " " + midia
	}
	return pai
}
