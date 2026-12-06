package app

import (
	"context"
	"errors"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

// tipoParaKind: as quatro naturezas de transação passam; fixa e variavel não são
// tipo de recorrência (são natureza de categoria, D51 A).
func TestTipoParaKind(t *testing.T) {
	aceitos := map[string]domain.Kind{
		"income":   domain.KindIncome,
		"expense":  domain.KindExpense,
		"refund":   domain.KindRefund,
		"transfer": domain.KindTransfer,
	}
	for entrada, quer := range aceitos {
		got, err := tipoParaKind(entrada)
		if err != nil {
			t.Fatalf("%s: erro %v", entrada, err)
		}
		if got != quer {
			t.Fatalf("%s: kind = %q, quer %q", entrada, got, quer)
		}
	}

	for _, recusado := range []string{"fixa", "variavel", "semanal", ""} {
		if _, err := tipoParaKind(recusado); !errors.Is(err, ErrCampoInvalido) {
			t.Fatalf("%q: erro = %v, quer campo inválido", recusado, err)
		}
	}
}

// Transferência não pode ser recorrente: não há conta de destino no contrato.
// A recusa acontece antes do banco, então o serviço sem pool basta.
func TestCriarRecorrenciaRecusaTransferencia(t *testing.T) {
	svc := NovoRecorrenciasService(nil)
	_, err := svc.CriarRecorrencia(context.Background(), "11111111-1111-1111-1111-111111111111", RecorrenciaEntrada{
		Kind: "transfer", Valor: 100, DiaDoMes: 5, InicioCompetencia: "2026-03",
	})
	if !errors.Is(err, ErrRegraDeNegocio) {
		t.Fatalf("transferência recorrente: erro = %v, quer regra de negócio", err)
	}
}

// fixa/variavel no lugar do kind é erro de campo, sem chegar ao banco.
func TestCriarRecorrenciaRecusaFixaComoTipo(t *testing.T) {
	svc := NovoRecorrenciasService(nil)
	_, err := svc.CriarRecorrencia(context.Background(), "11111111-1111-1111-1111-111111111111", RecorrenciaEntrada{
		Kind: "fixa", Valor: 100, DiaDoMes: 5, InicioCompetencia: "2026-03",
	})
	if !errors.Is(err, ErrCampoInvalido) {
		t.Fatalf("fixa como tipo: erro = %v, quer campo inválido", err)
	}
}
