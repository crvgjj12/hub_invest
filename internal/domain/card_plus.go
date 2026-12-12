package domain

import (
	"fmt"
	"math/big"
	"time"
)

// Card+ (HX5): simulador de rotativo/parcelamento, alerta de fechamento e
// limite compartilhado entre titular e adicionais. Tudo puro, em centavos.

// RevolvingInput é a entrada do simulador de rotativo (R1).
type RevolvingInput struct {
	InvoiceTotal Cents
	// PaidNow é o pagamento feito agora. Zero manda usar MinPercentBp.
	PaidNow      Cents
	MinPercentBp int64
	RateBp       int64
	Months       int
}

// RevolvingResult é o resultado do rotativo: saldo ao fim de cada mês,
// juros acumulados e total pago (pagamento inicial + saldo final).
type RevolvingResult struct {
	Balances      []Cents
	TotalInterest Cents
	TotalPaid     Cents
}

// InstallmentSimInput é a entrada do parcelamento da fatura (R2).
type InstallmentSimInput struct {
	InvoiceTotal Cents
	DownPayment  Cents
	Count        int
	RateBp       int64
}

// InstallmentSimResult é o resultado do parcelamento: valores das parcelas,
// juros de cada uma, total pago, juros totais e saldo final (sempre zero).
type InstallmentSimResult struct {
	Installments  []Cents
	Interest      []Cents
	TotalPaid     Cents
	TotalInterest Cents
	BalanceAfter  Cents
}

// ChildUsage é o gasto e o sublimite de um cartão adicional (R5).
type ChildUsage struct {
	ID       string
	Spent    Cents
	Sublimit Cents
}

// AlertWindow é a janela de fechamento de um cartão.
type AlertWindow struct {
	ClosingDate time.Time
	DueDate     time.Time
	DaysUntil   int
}

// SimulateRevolving projeta o saldo do rotativo mês a mês, com juros
// capitalizados e arredondamento half-up.
func SimulateRevolving(in RevolvingInput) (RevolvingResult, error) {
	if in.InvoiceTotal <= 0 {
		return RevolvingResult{}, fmt.Errorf("%w: total da fatura deve ser positivo", ErrInvalidAmount)
	}
	if in.Months < 1 || in.Months > 36 {
		return RevolvingResult{}, fmt.Errorf("%w: meses fora de 1..36", ErrInstallmentCount)
	}
	if in.RateBp < 0 || in.RateBp > 10000 {
		return RevolvingResult{}, fmt.Errorf("%w: taxa fora de 0..10000 bp", ErrInvalidAmount)
	}
	paid := in.PaidNow
	if paid < 0 || paid >= in.InvoiceTotal {
		return RevolvingResult{}, fmt.Errorf("%w: pagamento deve ficar entre 0 e o total", ErrInvalidAmount)
	}
	if paid == 0 {
		if in.MinPercentBp < 100 || in.MinPercentBp > 9900 {
			return RevolvingResult{}, fmt.Errorf("%w: percentual mínimo fora de 100..9900 bp", ErrInvalidAmount)
		}
		// Teto do pagamento mínimo: (total*pct+9999)/10000.
		paid = Cents((int64(in.InvoiceTotal)*in.MinPercentBp + 9999) / 10000)
		if paid >= in.InvoiceTotal {
			return RevolvingResult{}, fmt.Errorf("%w: pagamento mínimo cobre a fatura inteira", ErrInvalidAmount)
		}
	}

	financed := in.InvoiceTotal - paid
	balance := big.NewInt(int64(financed))
	rate := big.NewInt(10000 + in.RateBp)
	divisor := big.NewInt(10000)

	balances := make([]Cents, 0, in.Months)
	for i := 0; i < in.Months; i++ {
		// half-up: (saldo*(10000+rate)+5000)/10000.
		next := new(big.Int).Mul(balance, rate)
		next.Add(next, big.NewInt(5000))
		next.Quo(next, divisor)
		if !next.IsInt64() || next.Int64() > int64(MaxSafeCents) {
			return RevolvingResult{}, fmt.Errorf("%w: saldo simulado estoura o limite", ErrOverflow)
		}
		balance = next
		balances = append(balances, Cents(balance.Int64()))
	}

	final := Cents(balance.Int64())
	return RevolvingResult{
		Balances:      balances,
		TotalInterest: final - financed,
		TotalPaid:     paid + final,
	}, nil
}

// SimulateInstallmentPlan projeta o parcelamento da fatura pela Tabela Price.
// A última parcela quita o saldo, então o saldo final é sempre zero.
func SimulateInstallmentPlan(in InstallmentSimInput) (InstallmentSimResult, error) {
	if in.InvoiceTotal <= 0 {
		return InstallmentSimResult{}, fmt.Errorf("%w: total da fatura deve ser positivo", ErrInvalidAmount)
	}
	if in.DownPayment < 0 || in.DownPayment >= in.InvoiceTotal {
		return InstallmentSimResult{}, fmt.Errorf("%w: entrada deve ficar entre 0 e o total", ErrInvalidAmount)
	}
	if in.Count < 2 || in.Count > 36 {
		return InstallmentSimResult{}, fmt.Errorf("%w: parcelas fora de 2..36", ErrInstallmentCount)
	}
	if in.RateBp < 0 || in.RateBp > 10000 {
		return InstallmentSimResult{}, fmt.Errorf("%w: taxa fora de 0..10000 bp", ErrInvalidAmount)
	}

	financed := in.InvoiceTotal - in.DownPayment
	if in.RateBp == 0 {
		parts, err := SplitInstallments(financed, in.Count)
		if err != nil {
			return InstallmentSimResult{}, err
		}
		out := InstallmentSimResult{
			Installments: make([]Cents, len(parts)),
			Interest:     make([]Cents, len(parts)),
			TotalPaid:    in.DownPayment + financed,
		}
		for i, p := range parts {
			out.Installments[i] = p.Amount
		}
		return out, nil
	}

	r := big.NewRat(in.RateBp, 10000)
	factor := new(big.Rat).SetInt64(1)
	one := big.NewRat(1, 1)
	for i := 0; i < in.Count; i++ {
		factor.Mul(factor, new(big.Rat).Add(one, r))
	}
	// P = financed * r * F / (F-1).
	num := new(big.Rat).Mul(new(big.Rat).SetInt64(int64(financed)), r)
	num.Mul(num, factor)
	den := new(big.Rat).Sub(factor, one)
	payment, err := roundHalfUpRat(new(big.Rat).Quo(num, den))
	if err != nil {
		return InstallmentSimResult{}, err
	}

	out := InstallmentSimResult{
		Installments: make([]Cents, in.Count),
		Interest:     make([]Cents, in.Count),
	}
	balance := financed
	for i := 0; i < in.Count; i++ {
		interest, err := roundHalfUpRat(new(big.Rat).Mul(new(big.Rat).SetInt64(int64(balance)), r))
		if err != nil {
			return InstallmentSimResult{}, err
		}
		var amount Cents
		if i == in.Count-1 {
			amount = balance + interest
		} else {
			amount = payment
			if amount > balance+interest {
				amount = balance + interest
			}
		}
		out.Installments[i] = amount
		out.Interest[i] = interest
		balance = balance + interest - amount
		out.TotalPaid += amount
		out.TotalInterest += interest
	}
	out.TotalPaid += in.DownPayment
	out.BalanceAfter = balance
	return out, nil
}

// ClosingAlert diz se o cartão fecha dentro de alertDays a partir de asOf e
// devolve a próxima data de fechamento e o vencimento da fatura.
//
// alertDays <= 0 desliga o alerta. O dia do fechamento conta (daysUntil==0).
func ClosingAlert(card Card, asOf time.Time, alertDays int) (AlertWindow, bool) {
	if err := card.validate(); err != nil || alertDays <= 0 {
		return AlertWindow{}, false
	}
	asOf = time.Date(asOf.Year(), asOf.Month(), asOf.Day(), 0, 0, 0, 0, time.UTC)
	month := Calendar{Year: asOf.Year(), Month: asOf.Month()}
	day, err := month.ClampDay(card.ClosingDay)
	if err != nil {
		return AlertWindow{}, false
	}
	closing := time.Date(month.Year, month.Month, day, 0, 0, 0, 0, time.UTC)
	if closing.Before(asOf) {
		month = month.Next()
		day, _ = month.ClampDay(card.ClosingDay)
		closing = time.Date(month.Year, month.Month, day, 0, 0, 0, 0, time.UTC)
	}

	dueMonth := month
	if card.DueDay <= card.ClosingDay {
		dueMonth = dueMonth.Next()
	}
	dueDay, err := dueMonth.ClampDay(card.DueDay)
	if err != nil {
		return AlertWindow{}, false
	}
	due := time.Date(dueMonth.Year, dueMonth.Month, dueDay, 0, 0, 0, 0, time.UTC)

	daysUntil := int(closing.Sub(asOf).Hours() / 24)
	if daysUntil > alertDays {
		return AlertWindow{}, false
	}
	return AlertWindow{ClosingDate: closing, DueDate: due, DaysUntil: daysUntil}, true
}

// SharedAvailableLimit reparte o limite entre titular e adicionais (R5).
//
// O disponível do titular é limit - (gasto do titular + gasto dos adicionais).
// O do adicional é min(disponível do titular, sublimite - gasto); sublimite 0
// significa sem sublimite.
func SharedAvailableLimit(parentLimit, parentSpent Cents, children []ChildUsage) (Cents, map[string]Cents, error) {
	if parentLimit < 0 || parentSpent < 0 {
		return 0, nil, fmt.Errorf("%w: limite e gasto não podem ser negativos", ErrInvalidAmount)
	}
	shared := parentLimit - parentSpent
	for _, c := range children {
		if c.Spent < 0 || c.Sublimit < 0 {
			return 0, nil, fmt.Errorf("%w: gasto e sublimite não podem ser negativos", ErrInvalidAmount)
		}
		shared -= c.Spent
	}
	if shared < 0 {
		shared = 0
	}

	childAvail := make(map[string]Cents, len(children))
	for _, c := range children {
		avail := shared
		if c.Sublimit > 0 {
			own := c.Sublimit - c.Spent
			if own < 0 {
				own = 0
			}
			if own < avail {
				avail = own
			}
		}
		childAvail[c.ID] = avail
	}
	return shared, childAvail, nil
}

// roundHalfUpRat arredonda uma fração não-negativa para o inteiro mais próximo,
// com .5 para cima.
func roundHalfUpRat(r *big.Rat) (Cents, error) {
	if r.Sign() < 0 {
		return 0, fmt.Errorf("%w: valor negativo na simulação", ErrInvalidAmount)
	}
	num := new(big.Int).Mul(r.Num(), big.NewInt(2))
	num.Add(num, r.Denom())
	den := new(big.Int).Mul(r.Denom(), big.NewInt(2))
	num.Quo(num, den)
	if !num.IsInt64() || num.Int64() > int64(MaxSafeCents) {
		return 0, fmt.Errorf("%w: valor simulado estoura o limite", ErrOverflow)
	}
	return Cents(num.Int64()), nil
}
