package domain

// Regra D10 do épico de dívidas: consórcio em função pura.
//
// Consórcio não tem juros: o total é o crédito mais a taxa de administração e o
// fundo de reserva. Sem reajuste da carta e sem lance — a tela diz isso. O
// valor que vale é o da administradora; isto é estimativa.

// SimulacaoConsorcio é a resposta do simulador de consórcio.
type SimulacaoConsorcio struct {
	Parcela    Cents
	Ultima     Cents
	TotalPago  Cents
	CustoTotal Cents
}

// SimularConsorcio calcula parcela e total de uma carta de consórcio.
func SimularConsorcio(credito Cents, admBp, reservaBp int, meses int) (SimulacaoConsorcio, error) {
	if credito <= 0 || credito > MaxSafeCents {
		return SimulacaoConsorcio{}, ErrInvalidAmount
	}
	if admBp < 0 || admBp > maxTaxaBp || reservaBp < 0 || reservaBp > maxTaxaBp {
		return SimulacaoConsorcio{}, ErrTaxaInvalida
	}
	if meses < 1 || meses > 480 {
		return SimulacaoConsorcio{}, ErrPrazoInvalido
	}

	total, err := totalConsorcio(credito, admBp, reservaBp)
	if err != nil {
		return SimulacaoConsorcio{}, err
	}
	// Parcela truncada: a última fecha a conta com a sobra.
	parcela := total / Cents(meses)
	if parcela <= 0 {
		return SimulacaoConsorcio{}, ErrParcelaNaoCobreJuros
	}
	ultima := total - parcela*Cents(meses-1)
	return SimulacaoConsorcio{
		Parcela:    parcela,
		Ultima:     ultima,
		TotalPago:  total,
		CustoTotal: total - credito,
	}, nil
}
