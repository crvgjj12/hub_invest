package httpapi_test

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/domain"
	"github.com/crvgjj12/hub_invest/internal/httpapi"
)

// camposDeControle são nomes que, se aparecessem num DTO de escrita, permitiriam
// mass assignment: o cliente mandaria o `user_id` de outra pessoa ou forjaria
// `id`/`createdAt`. O contrato não pode ter nenhum deles.
var camposDeControle = []string{"id", "userId", "user_id", "createdAt", "deletedAt", "updatedAt"}

// TestDTOsDeEscritaNaoTemCampoDeControle inspeciona o struct gerado: nenhum DTO
// de escrita pode declarar um campo de controle. Esta é a prova real de que
// mass assignment não passa — não basta o JSON ignorar campo desconhecido.
func TestDTOsDeEscritaNaoTemCampoDeControle(t *testing.T) {
	dtos := []struct {
		nome      string
		instancia any
	}{
		{"AccountCreate", httpapi.AccountCreate{}},
		{"AccountUpdate", httpapi.AccountUpdate{}},
		{"CategoryCreate", httpapi.CategoryCreate{}},
		{"CategoryUpdate", httpapi.CategoryUpdate{}},
		{"TransactionCreate", httpapi.TransactionCreate{}},
		{"TransactionUpdate", httpapi.TransactionUpdate{}},
		{"CardCreate", httpapi.CardCreate{}},
		{"CardUpdate", httpapi.CardUpdate{}},
		{"RecurrenceCreate", httpapi.RecurrenceCreate{}},
		{"RecurrenceUpdate", httpapi.RecurrenceUpdate{}},
		{"InstallmentCreate", httpapi.InstallmentCreate{}},
		{"LegacyImportRequest", httpapi.LegacyImportRequest{}},
		{"DeleteUserDataRequest", httpapi.DeleteUserDataRequest{}},
	}

	for _, dto := range dtos {
		tipo := reflect.TypeOf(dto.instancia)
		for i := 0; i < tipo.NumField(); i++ {
			campo := tipo.Field(i)
			nomeJSON := campo.Tag.Get("json")
			nomeJSON = strings.Split(nomeJSON, ",")[0]
			for _, proibido := range camposDeControle {
				if nomeJSON == proibido {
					t.Errorf("%s declara campo de controle %q (Go: %s)", dto.nome, nomeJSON, campo.Name)
				}
			}
		}
	}
}

// TestDTOsDeEscritaRejeitamCorpoComCampoExtra garante que o corpo com campo
// desconhecido não é aceito silenciosamente quando o handler usa decodificação
// estrita (DisallowUnknownFields). Documenta a obrigação do handler da B05+.
func TestDTOsDeEscritaRejeitamCorpoComCampoExtra(t *testing.T) {
	corpo := `{"name":"Conta","kind":"checking","userId":"11111111-1111-1111-1111-111111111111"}`

	dec := json.NewDecoder(strings.NewReader(corpo))
	dec.DisallowUnknownFields()

	var v httpapi.AccountCreate
	if err := dec.Decode(&v); err == nil {
		t.Fatal("decodificação estrita deveria recusar campo desconhecido userId")
	}
}

// TestCentsLimitadosAoInteiroSeguroDoJS garante que o contrato publica o
// limite de 2^53-1, o mesmo que o domínio usa.
func TestCentsLimitadosAoInteiroSeguroDoJS(t *testing.T) {
	if domain.MaxSafeCents != 9007199254740991 {
		t.Fatalf("MaxSafeCents = %d, quer 9007199254740991", domain.MaxSafeCents)
	}

	spec, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatalf("ler contrato: %v", err)
	}
	s := string(spec)
	if !strings.Contains(s, "maximum: 9007199254740991") {
		t.Error("contrato sem maximum de Cents em 9007199254740991")
	}
	if !strings.Contains(s, "minimum: -9007199254740991") {
		t.Error("contrato sem minimum de Cents em -9007199254740991")
	}
}

// TestContratoExigeAutenticacaoEmTodasAsRotasDeDados confere o contrato.
func TestContratoExigeAutenticacaoEmTodasAsRotasDeDados(t *testing.T) {
	spec, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatalf("ler contrato: %v", err)
	}
	if !strings.Contains(string(spec), "security:\n  - bearerAuth: []") {
		t.Error("contrato sem security global")
	}
}

// TestContratoTemPaginacaoComLimiteMaximo garante o requisito de paginação.
func TestContratoTemPaginacaoComLimiteMaximo(t *testing.T) {
	spec, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatalf("ler contrato: %v", err)
	}
	s := string(spec)
	// O nome do parâmetro no YAML é minúsculo; o gerador é que cria Limit/Cursor.
	if !strings.Contains(s, "name: limit") {
		t.Error("contrato sem parâmetro limit")
	}
	if !strings.Contains(s, "maximum: 200") {
		t.Error("contrato sem limite máximo de 200 itens por página")
	}
	if !strings.Contains(s, "name: cursor") {
		t.Error("contrato sem parâmetro cursor")
	}
}

// TestTodasAsRotasV1TemOperationId garante que o gerador produz nome estável
// para cada rota: sem operationId, o cliente TS fica com nome inventado.
func TestTodasAsRotasV1TemOperationId(t *testing.T) {
	spec, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatalf("ler contrato: %v", err)
	}
	linhas := strings.Split(string(spec), "\n")
	rotas := 0
	for i, l := range linhas {
		if strings.HasPrefix(l, "  /api/v1/") {
			rotas++
			// A operação está nas próximas linhas do bloco.
			bloco := strings.Join(linhas[i:min(i+12, len(linhas))], "\n")
			if !strings.Contains(bloco, "operationId:") {
				t.Errorf("rota %s sem operationId", strings.TrimSpace(l))
			}
		}
	}
	if rotas == 0 {
		t.Fatal("nenhuma rota /api/v1 encontrada")
	}
	t.Logf("%d rotas /api/v1 verificadas", rotas)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
