package domain

import (
	"errors"
	"testing"
)

// TestTrocoJSSeguro é caixa branca de propósito: somar trocos com passos de
// 100, 500 e 1000 nunca chega perto de 2^53-1, então o teto só é alcançável
// chamando a guarda direto.
func TestTrocoJSSeguro(t *testing.T) {
	casos := []struct {
		nome    string
		total   Cents
		querErr bool
	}{
		{"zero", 0, false},
		{"limite do JS", MaxSafeCents, false},
		{"um acima do limite do JS", MaxSafeCents + 1, true},
		{"negativo dentro do limite", -MaxSafeCents, false},
		{"negativo fora do limite", -MaxSafeCents - 1, true},
	}
	for _, c := range casos {
		got, err := trocoJSSeguro(c.total)
		if c.querErr {
			if !errors.Is(err, ErrOverflow) {
				t.Errorf("%s: esperava ErrOverflow, veio %v", c.nome, err)
			}
			if got != 0 {
				t.Errorf("%s: valor = %d, quer 0", c.nome, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: erro inesperado: %v", c.nome, err)
		} else if got != c.total {
			t.Errorf("%s: valor = %d, quer %d", c.nome, got, c.total)
		}
	}
}
