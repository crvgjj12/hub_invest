package domain

import (
	"fmt"
	"math/big"
	"time"
)

// Status possíveis de uma conta no mês (contrato HX4, R4).
const (
	BillPago      = "pago"
	BillAgendado  = "agendado"
	BillAtrasado  = "atrasado"
	BillPendente  = "pendente"
	maxDiasAtraso = 3650
)

// BillStatus devolve o status de uma conta pela data de hoje (R4).
//
// A conta só compara dias: hora e fuso do valor recebido não importam.
func BillStatus(posted bool, vencimento time.Time, agendadoPara *time.Time, hoje time.Time) string {
	if posted {
		return BillPago
	}
	h := normalizarDia(hoje)
	if agendadoPara != nil && !h.After(normalizarDia(*agendadoPara)) {
		return BillAgendado
	}
	if h.After(normalizarDia(vencimento)) {
		return BillAtrasado
	}
	return BillPendente
}

// DiasAtraso conta os dias entre o vencimento e a referência (R5).
//
// Mínimo 0 (conta em dia) e teto de 3650 dias.
func DiasAtraso(vencimento, referencia time.Time) int {
	d := int(normalizarDia(referencia).Sub(normalizarDia(vencimento)) / (24 * time.Hour))
	if d < 0 {
		return 0
	}
	if d > maxDiasAtraso {
		return maxDiasAtraso
	}
	return d
}

// Encargos calcula multa e juros simples de uma conta atrasada (R5).
//
// multa = valor × lateFeeBp / 10000 (só com dias > 0);
// juros = valor × interestMonthBp × dias / (10000 × 30).
// Tudo truncado para baixo, com math/big na conta intermediária; total acima do
// teto seguro de JS devolve ErrOverflow.
func Encargos(valor Cents, lateFeeBp, interestMonthBp, dias int) (multa, juros, total Cents, err error) {
	if valor < 0 {
		return 0, 0, 0, fmt.Errorf("%w: valor negativo", ErrInvalidAmount)
	}
	if lateFeeBp < 0 || lateFeeBp > 2000 {
		return 0, 0, 0, fmt.Errorf("%w: multa fora de 0..2000 bp", ErrInvalidAmount)
	}
	if interestMonthBp < 0 || interestMonthBp > 1000 {
		return 0, 0, 0, fmt.Errorf("%w: juros fora de 0..1000 bp", ErrInvalidAmount)
	}
	if dias < 0 {
		dias = 0
	}
	if dias > maxDiasAtraso {
		dias = maxDiasAtraso
	}

	v := big.NewInt(int64(valor))
	if dias > 0 {
		m := new(big.Int).Mul(v, big.NewInt(int64(lateFeeBp)))
		m.Quo(m, big.NewInt(10000))
		if multa, err = centsDoBig(m); err != nil {
			return 0, 0, 0, err
		}

		j := new(big.Int).Mul(v, big.NewInt(int64(interestMonthBp)))
		j.Mul(j, big.NewInt(int64(dias)))
		j.Quo(j, big.NewInt(300000))
		if juros, err = centsDoBig(j); err != nil {
			return 0, 0, 0, err
		}
	}

	total, err = addChecked(valor, multa)
	if err != nil {
		return 0, 0, 0, err
	}
	if total, err = addChecked(total, juros); err != nil {
		return 0, 0, 0, err
	}
	if total > MaxSafeCents {
		return 0, 0, 0, ErrOverflow
	}
	return multa, juros, total, nil
}

// centsDoBig converte a conta intermediária, recusando o que não cabe em Cents
// nem no teto seguro de JS.
func centsDoBig(n *big.Int) (Cents, error) {
	if !n.IsInt64() {
		return 0, ErrOverflow
	}
	v := n.Int64()
	if v > int64(MaxSafeCents) {
		return 0, ErrOverflow
	}
	return Cents(v), nil
}

// normalizarDia zera hora, minuto e segundo em UTC para comparar só o dia.
func normalizarDia(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
