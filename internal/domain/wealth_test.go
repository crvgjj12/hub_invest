package domain_test

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

func ativo(c domain.ClasseAtivo, v domain.Cents) domain.AtivoPatrimonio {
	return domain.AtivoPatrimonio{Classe: c, Valor: v}
}

func TestPatrimonioLiquidoAceite(t *testing.T) {
	got, err := domain.PatrimonioLiquido(
		[]domain.Cents{150000, -20000},
		[]domain.AtivoPatrimonio{
			ativo(domain.ClasseRendaFixa, 1000000),
			ativo(domain.ClasseAcao, 500000),
			ativo(domain.ClasseVeiculo, 3000000),
		},
		[]domain.Cents{1230050},
	)
	if err != nil {
		t.Fatal(err)
	}
	quer := domain.Patrimonio{Contas: 130000, Investimentos: 1500000, Bens: 3000000, Dividas: 1230050, Total: 3399950}
	if got != quer {
		t.Fatalf("patrimônio = %+v, quer %+v", got, quer)
	}
}

func TestPatrimonioNegativoEstouroEClasse(t *testing.T) {
	got, err := domain.PatrimonioLiquido(nil, nil, []domain.Cents{100})
	if err != nil || got.Total != -100 {
		t.Fatalf("total negativo = %+v, %v", got, err)
	}
	_, err = domain.PatrimonioLiquido([]domain.Cents{math.MaxInt64, 1}, nil, nil)
	if !errors.Is(err, domain.ErrOverflow) {
		t.Fatalf("estouro: %v", err)
	}
	_, err = domain.PatrimonioLiquido(nil, []domain.AtivoPatrimonio{ativo("ouro", 1)}, nil)
	if !errors.Is(err, domain.ErrUnknownKind) {
		t.Fatalf("classe desconhecida: %v", err)
	}
}

func TestAlocacao(t *testing.T) {
	casos := []struct {
		nome   string
		ativos []domain.AtivoPatrimonio
		quer   []domain.FatiaAlocacao
	}{
		{"maior resto, empate por classe", []domain.AtivoPatrimonio{
			ativo(domain.ClasseAcao, 10000), ativo(domain.ClasseFundo, 10000), ativo(domain.ClasseCripto, 10000),
		}, []domain.FatiaAlocacao{
			{Classe: domain.ClasseCripto, Valor: 10000, ShareBp: 3334},
			{Classe: domain.ClasseFundo, Valor: 10000, ShareBp: 3333},
			{Classe: domain.ClasseAcao, Valor: 10000, ShareBp: 3333},
		}},
		{"classe única sem o carro", []domain.AtivoPatrimonio{
			ativo(domain.ClasseAcao, 1), ativo(domain.ClasseAcao, 2), ativo(domain.ClasseVeiculo, 900),
		}, []domain.FatiaAlocacao{{Classe: domain.ClasseAcao, Valor: 3, ShareBp: 10000}}},
		{"vazia", nil, []domain.FatiaAlocacao{}},
		{"só bens", []domain.AtivoPatrimonio{ativo(domain.ClasseImovel, 1)}, []domain.FatiaAlocacao{}},
	}
	for _, c := range casos {
		got, err := domain.Alocacao(c.ativos)
		if err != nil || !reflect.DeepEqual(got, c.quer) {
			t.Errorf("%s: %+v, %v; quer %+v", c.nome, got, err, c.quer)
		}
	}
}

func TestGanho(t *testing.T) {
	casos := []struct {
		nome              string
		atual, investido  domain.Cents
		querValor, querBp int64
		semPercentual     bool
	}{
		{"ganho", 1075000, 1000000, 75000, 750, false},
		{"perda", 900000, 1000000, -100000, -1000, false},
		{"arredonda para cima", 5, 3, 2, 6667, false},
		{"meio negativo", 19999, 20000, -1, -1, false},
		{"investido zero", 100, 0, 100, 0, true},
	}
	for _, c := range casos {
		g, err := domain.Ganho(c.atual, &c.investido)
		if err != nil || g == nil || int64(g.Valor) != c.querValor || (g.Bp == nil) != c.semPercentual {
			t.Errorf("%s: %+v, %v", c.nome, g, err)
			continue
		}
		if g.Bp != nil && *g.Bp != c.querBp {
			t.Errorf("%s: bp = %d, quer %d", c.nome, *g.Bp, c.querBp)
		}
	}
	if g, err := domain.Ganho(100, nil); g != nil || err != nil {
		t.Errorf("investido ausente: %+v, %v", g, err)
	}
	um := domain.Cents(1)
	if _, err := domain.Ganho(math.MaxInt64, &um); !errors.Is(err, domain.ErrOverflow) {
		t.Errorf("estouro: %v", err)
	}
}
