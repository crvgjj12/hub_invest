package domain

// MonthBalance é o resumo financeiro de um mês (competência).
type MonthBalance struct {
	Competencia Calendar
	// Income é o total de receitas, em centavos.
	Income Cents
	// Expense é o total de despesas, em centavos (positivo).
	Expense Cents
	// Refund é o total de estornos, em centavos (positivo).
	Refund Cents
}

// Net é o resultado do mês: receitas + estornos - despesas.
func (m MonthBalance) Net() (Cents, error) {
	entradas, err := addChecked(m.Income, m.Refund)
	if err != nil {
		return 0, err
	}
	return addChecked(entradas, -m.Expense)
}

// BalanceMonth soma os lançamentos de uma competência.
//
// Só considera lançamentos posted: previstos (planned) não entram no saldo real.
// Transferências não entram como receita nem despesa (D3).
func BalanceMonth(competencia Calendar, txs []Transaction) (MonthBalance, error) {
	out := MonthBalance{Competencia: competencia}
	for _, t := range txs {
		if t.Competencia != competencia {
			continue
		}
		if t.Status == StatusPlanned {
			continue
		}
		if err := t.Validate(); err != nil {
			return MonthBalance{}, err
		}
		var err error
		switch t.Kind {
		case KindIncome:
			out.Income, err = addChecked(out.Income, t.Amount)
		case KindExpense:
			out.Expense, err = addChecked(out.Expense, t.Amount)
		case KindRefund:
			out.Refund, err = addChecked(out.Refund, t.Amount)
		case KindTransfer:
			// Transferência move dinheiro entre contas: não afeta o resultado.
		}
		if err != nil {
			return MonthBalance{}, err
		}
	}
	return out, nil
}

// AccountBalance devolve o saldo de uma conta.
//
// Receita soma, despesa subtrai, estorno soma e transferência sai da origem e
// entra no destino. Só lançamentos posted contam.
func AccountBalance(accountID string, txs []Transaction) (Cents, error) {
	var balance Cents
	for _, t := range txs {
		if t.Status == StatusPlanned {
			continue
		}
		if err := t.Validate(); err != nil {
			return 0, err
		}

		var delta Cents
		switch t.Kind {
		case KindTransfer:
			switch accountID {
			case t.AccountID:
				delta = -t.Amount
			case t.TransferAccountID:
				delta = t.Amount
			}
		default:
			if t.AccountID != accountID {
				continue
			}
			delta = t.SignedAmount()
		}

		var err error
		balance, err = addChecked(balance, delta)
		if err != nil {
			return 0, err
		}
	}
	return balance, nil
}

// AvailableLimit devolve o limite ainda disponível de um cartão.
//
// É o limite menos a soma das compras posted do cartão; estornos liberam limite
// e compras previstas não consomem.
func AvailableLimit(limit Cents, cardID string, txs []Transaction) (Cents, error) {
	if limit < 0 {
		return 0, ErrInvalidAmount
	}
	usado := Cents(0)
	for _, t := range txs {
		if t.CardID != cardID || t.Status == StatusPlanned {
			continue
		}
		if err := t.Validate(); err != nil {
			return 0, err
		}
		var delta Cents
		switch t.Kind {
		case KindExpense:
			delta = t.Amount
		case KindRefund:
			delta = -t.Amount
		case KindTransfer:
			// Pagamento de fatura devolve o limite usado do cartão.
			delta = -t.Amount
		default:
			continue
		}
		var err error
		usado, err = addChecked(usado, delta)
		if err != nil {
			return 0, err
		}
	}
	return addChecked(limit, -usado)
}

// InvoicePaid devolve quanto de uma fatura já foi pago numa competência.
//
// Soma os pagamentos de fatura (transfer conta -> cartão), só posted.
// O "em aberto" não é função: é max(total - pago, 0), calculado no serviço.
func InvoicePaid(cardID string, competencia Calendar, txs []Transaction) (Cents, error) {
	var pago Cents
	for _, t := range txs {
		if t.Kind != KindTransfer || t.CardID != cardID || t.Competencia != competencia || t.Status == StatusPlanned {
			continue
		}
		if err := t.Validate(); err != nil {
			return 0, err
		}
		var err error
		pago, err = addChecked(pago, t.Amount)
		if err != nil {
			return 0, err
		}
	}
	return pago, nil
}

// InvoiceTotal devolve o total da fatura de um cartão numa competência.
//
// Compras menos estornos, só posted.
func InvoiceTotal(cardID string, competencia Calendar, txs []Transaction) (Cents, error) {
	var total Cents
	for _, t := range txs {
		if t.CardID != cardID || t.Competencia != competencia || t.Status == StatusPlanned {
			continue
		}
		if err := t.Validate(); err != nil {
			return 0, err
		}
		var delta Cents
		switch t.Kind {
		case KindExpense:
			delta = t.Amount
		case KindRefund:
			delta = -t.Amount
		default:
			continue
		}
		var err error
		total, err = addChecked(total, delta)
		if err != nil {
			return 0, err
		}
	}
	return total, nil
}
