package domain

import (
	"errors"
	"fmt"
	"time"
)

// Calendar é o calendário usado no cálculo de faturas: mês e ano, sem fuso.
type Calendar struct {
	Year  int
	Month time.Month
}

func (c Calendar) String() string {
	return fmt.Sprintf("%04d-%02d", c.Year, int(c.Month))
}

// Next devolve o mês seguinte, virando o ano quando preciso.
func (c Calendar) Next() Calendar {
	if c.Month == time.December {
		return Calendar{Year: c.Year + 1, Month: time.January}
	}
	return Calendar{Year: c.Year, Month: c.Month + 1}
}

// Prev devolve o mês anterior.
func (c Calendar) Prev() Calendar {
	if c.Month == time.January {
		return Calendar{Year: c.Year - 1, Month: time.December}
	}
	return Calendar{Year: c.Year, Month: c.Month - 1}
}

// LastDay devolve o último dia do mês (28, 29, 30 ou 31).
func (c Calendar) LastDay() int {
	// Dia zero do mês seguinte é o último dia deste.
	return time.Date(c.Year, c.Month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// ClampDay ajusta um dia ao maior dia existente no mês.
//
// 31 em fevereiro vira 28 (ou 29 em ano bissexto); 31 em abril vira 30.
func (c Calendar) ClampDay(day int) (int, error) {
	if day < 1 || day > 31 {
		return 0, fmt.Errorf("%w: %d", ErrInvalidDay, day)
	}
	if last := c.LastDay(); day > last {
		return last, nil
	}
	return day, nil
}

// IsLeapYear informa se o ano é bissexto pela regra gregoriana.
func IsLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

// Card é um cartão de crédito: fechamento e vencimento em dias do mês.
type Card struct {
	// ClosingDay é o dia em que a fatura fecha.
	ClosingDay int
	// DueDay é o dia de vencimento da fatura.
	DueDay int
}

// ErrPriceDay nao existe; erros de cartão usam ErrInvalidDay.

// InvoiceRef identifica uma fatura pelo mês de vencimento.
type InvoiceRef struct {
	// Competencia é o mês de vencimento (D2: competência = vencimento).
	Competencia Calendar
}

// Purchase é uma compra com data.
type Purchase struct {
	Date time.Time
}

// InvoiceFor devolve a fatura (mês de vencimento) de uma compra.
//
// D1: compra com dia igual ou posterior ao fechamento vai para a próxima fatura.
// D2: a competência é o mês de vencimento da fatura.
//
// O cálculo parte do mês de fechamento (mês da compra, ou o seguinte quando o
// dia da compra alcança o fechamento) e soma um mês quando o vencimento é
// antes do fechamento no mês.
func InvoiceFor(card Card, purchase Purchase) (InvoiceRef, error) {
	if err := card.validate(); err != nil {
		return InvoiceRef{}, err
	}
	compra := Calendar{Year: purchase.Date.Year(), Month: purchase.Date.Month()}

	closing, err := compra.ClampDay(card.ClosingDay)
	if err != nil {
		return InvoiceRef{}, err
	}

	// Mês em que a fatura desta compra fecha.
	fechamento := compra
	if purchase.Date.Day() >= closing {
		fechamento = compra.Next()
	}

	// O vencimento cai no mês do fechamento quando o dia de vencimento é
	// posterior ao dia de fechamento; senão, no mês seguinte.
	vencimento := fechamento
	if card.DueDay <= card.ClosingDay {
		vencimento = fechamento.Next()
	}
	return InvoiceRef{Competencia: vencimento}, nil
}

func (c Card) validate() error {
	if c.ClosingDay < 1 || c.ClosingDay > 31 {
		return fmt.Errorf("%w: fechamento %d", ErrInvalidDay, c.ClosingDay)
	}
	if c.DueDay < 1 || c.DueDay > 31 {
		return fmt.Errorf("%w: vencimento %d", ErrInvalidDay, c.DueDay)
	}
	return nil
}

// DueDate devolve a data de vencimento da fatura, ajustada ao mês.
func (ref InvoiceRef) DueDate(card Card) (time.Time, error) {
	if err := card.validate(); err != nil {
		return time.Time{}, err
	}
	day, err := ref.Competencia.ClampDay(card.DueDay)
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(ref.Competencia.Year, ref.Competencia.Month, day, 0, 0, 0, 0, time.UTC), nil
}

// BestPurchaseDay devolve o melhor dia de compra do cartão no mês `hoje`: o
// dia do fechamento (ajustado ao mês). Uma compra nesse dia ou depois cai na
// fatura seguinte, que é o maior prazo de pagamento.
//
// A competência sai de InvoiceFor, para a regra D1 existir num lugar só.
// Função pura: o handler passa o mês atual.
func BestPurchaseDay(card Card, hoje Calendar) (day int, next Calendar, err error) {
	if err := card.validate(); err != nil {
		return 0, Calendar{}, err
	}
	dia, err := hoje.ClampDay(card.ClosingDay)
	if err != nil {
		return 0, Calendar{}, err
	}
	compra := time.Date(hoje.Year, hoje.Month, dia, 0, 0, 0, 0, time.UTC)
	ref, err := InvoiceFor(card, Purchase{Date: compra})
	if err != nil {
		return 0, Calendar{}, err
	}
	return dia, ref.Competencia, nil
}

// Kind é o tipo de um lançamento.
type Kind string

const (
	KindIncome   Kind = "income"
	KindExpense  Kind = "expense"
	KindRefund   Kind = "refund"
	KindTransfer Kind = "transfer"
)

// ErrUnknownKind já é declarado em money.go.

// Transaction é um lançamento, em forma mínima para os cálculos.
type Transaction struct {
	Kind   Kind
	Amount Cents
	// Competencia é o mês de referência (YYYY-MM).
	Competencia Calendar
	// AccountID e CardID: no máximo um é preenchido (conta ou cartão).
	AccountID string
	CardID    string
	// InvoiceID é a fatura paga por um pagamento de fatura (transfer conta -> cartão).
	InvoiceID string
	// TransferAccountID é o destino de uma transferência entre contas.
	TransferAccountID string
	Status            Status
}

// Status é o estado do lançamento (D4).
type Status string

const (
	StatusPlanned Status = "planned"
	StatusPosted  Status = "posted"
)

// Validate confere as invariantes de um lançamento.
func (t Transaction) Validate() error {
	switch t.Kind {
	case KindIncome, KindExpense, KindRefund, KindTransfer:
	default:
		return fmt.Errorf("%w: %q", ErrUnknownKind, t.Kind)
	}
	if t.Amount < 0 {
		return fmt.Errorf("%w: valor negativo %d (use KindRefund)", ErrInvalidAmount, t.Amount)
	}
	switch t.Status {
	case StatusPlanned, StatusPosted:
	default:
		return fmt.Errorf("%w: status %q", ErrUnknownKind, t.Status)
	}
	if t.Kind == KindTransfer {
		if t.AccountID == "" {
			return errors.New("transferência exige conta de origem")
		}
		// Pagamento de fatura: conta -> cartão, com a fatura paga.
		if t.CardID != "" {
			if t.TransferAccountID != "" {
				return errors.New("pagamento de fatura não tem conta de destino")
			}
			if t.InvoiceID == "" {
				return errors.New("pagamento de fatura exige a fatura")
			}
			return nil
		}
		// Transferência entre contas.
		if t.InvoiceID != "" {
			return errors.New("transferência entre contas não aponta fatura")
		}
		if t.TransferAccountID == "" {
			return errors.New("transferência exige conta de destino")
		}
		if t.AccountID == t.TransferAccountID {
			return errors.New("transferência exige contas diferentes")
		}
		return nil
	}
	if t.AccountID != "" && t.CardID != "" {
		return errors.New("lançamento não pode ter conta e cartão ao mesmo tempo")
	}
	if t.AccountID == "" && t.CardID == "" {
		return errors.New("lançamento exige conta ou cartão")
	}
	return nil
}

// SignedAmount devolve o efeito do lançamento no total, por tipo.
//
// Receita soma, despesa subtrai, estorno soma de volta e transferência não
// altera receita nem despesa.
func (t Transaction) SignedAmount() Cents {
	switch t.Kind {
	case KindIncome, KindRefund:
		return t.Amount
	case KindExpense:
		return -t.Amount
	default:
		return 0
	}
}
