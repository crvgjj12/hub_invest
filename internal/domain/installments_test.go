package domain_test

import (
	"testing"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

func TestSplitInstallmentsCasosDoPlano(t *testing.T) {
	casos := []struct {
		nome  string
		total domain.Cents
		n     int
		want  []domain.Cents
	}{
		// Caso obrigatório do critério de aceite: 10000 em 3 → 3334, 3333, 3333.
		{"10000 em 3", 10000, 3, []domain.Cents{3334, 3333, 3333}},
		{"100 em 3", 100, 3, []domain.Cents{34, 33, 33}},
		{"1 em 1", 1, 1, []domain.Cents{1}},
		{"10 em 2", 10, 2, []domain.Cents{5, 5}},
		{"11 em 2", 11, 2, []domain.Cents{6, 5}},
		// 9999 = 833*12 + 3 → primeira leva o resto.
		{"9999 em 12", 9999, 12, []domain.Cents{836, 833, 833, 833, 833, 833, 833, 833, 833, 833, 833, 833}},
		// 100000 = 16666*6 + 4 → primeira 16670.
		{"100000 em 6", 100000, 6, []domain.Cents{16670, 16666, 16666, 16666, 16666, 16666}},
		{"2 em 2", 2, 2, []domain.Cents{1, 1}},
		{"7 em 7", 7, 7, []domain.Cents{1, 1, 1, 1, 1, 1, 1}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got, err := domain.SplitInstallments(c.total, c.n)
			if err != nil {
				t.Fatalf("erro: %v", err)
			}
			if len(got) != len(c.want) {
				t.Fatalf("len = %d, quer %d", len(got), len(c.want))
			}
			for i := range c.want {
				if got[i].Amount != c.want[i] {
					t.Errorf("parcela %d = %d, quer %d", i+1, got[i].Amount, c.want[i])
				}
				if got[i].Number != i+1 {
					t.Errorf("número da parcela %d = %d", i, got[i].Number)
				}
			}
			if soma := domain.SumInstallments(got); soma != c.total {
				t.Errorf("soma = %d, quer %d", soma, c.total)
			}
		})
	}
}

func TestSplitInstallmentsSomaSempreIgualAoTotal(t *testing.T) {
	// Varredura: centenas de combinações, invariante soma == total.
	for total := domain.Cents(1); total <= 500; total++ {
		for n := 1; n <= int(total) && n <= 40; n++ {
			got, err := domain.SplitInstallments(total, n)
			if err != nil {
				t.Fatalf("total=%d n=%d: %v", total, n, err)
			}
			if soma := domain.SumInstallments(got); soma != total {
				t.Fatalf("total=%d n=%d: soma %d != total", total, n, soma)
			}
			if got[0].Amount < got[len(got)-1].Amount {
				t.Fatalf("total=%d n=%d: resto deveria ir para a primeira", total, n)
			}
			for _, p := range got {
				if p.Amount <= 0 {
					t.Fatalf("total=%d n=%d: parcela zerada %d", total, n, p.Amount)
				}
			}
		}
	}
}

func TestSplitInstallmentsRecusa(t *testing.T) {
	casos := []struct {
		nome  string
		total domain.Cents
		n     int
	}{
		{"zero parcelas", 1000, 0},
		{"negativo", 1000, -1},
		{"total zero", 0, 3},
		{"total negativo", -100, 2},
		{"mais parcelas que centavos", 5, 6},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if _, err := domain.SplitInstallments(c.total, c.n); err == nil {
				t.Fatalf("deveria recusar total=%d n=%d", c.total, c.n)
			}
		})
	}
}
