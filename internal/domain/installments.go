package domain

import "fmt"

// Installment é uma parcela do parcelamento de uma compra.
type Installment struct {
	// Number é o número da parcela, começando em 1.
	Number int
	// Amount é o valor da parcela, em centavos.
	Amount Cents
}

// SplitInstallments divide um total em n parcelas iguais, em centavos.
//
// A soma das parcelas é sempre igual ao total: o resto da divisão vai para a
// primeira parcela (10000 em 3 → 3334, 3333, 3333). O total deve ser positivo.
func SplitInstallments(total Cents, n int) ([]Installment, error) {
	if n < 1 {
		return nil, fmt.Errorf("%w: %d", ErrInstallmentCount, n)
	}
	if total <= 0 {
		return nil, fmt.Errorf("%w: total deve ser positivo, veio %d", ErrInvalidAmount, total)
	}
	if int64(n) > int64(total) {
		return nil, fmt.Errorf("%w: %d parcelas para %d centavos gerariam parcela zero", ErrZeroInstallment, n, total)
	}

	base := total / Cents(n)
	resto := total % Cents(n)

	out := make([]Installment, n)
	for i := range out {
		amount := base
		if i == 0 {
			amount += resto
		}
		out[i] = Installment{Number: i + 1, Amount: amount}
	}
	return out, nil
}

// SumInstallments devolve a soma das parcelas, para conferência.
func SumInstallments(parts []Installment) Cents {
	var total Cents
	for _, p := range parts {
		total += p.Amount
	}
	return total
}
