// Package domain contém as regras financeiras puras do hub_invest.
//
// Tudo aqui é determinístico e sem I/O: entram valores, saem valores. Dinheiro é
// sempre inteiro em centavos (Cents); nenhum float participa de cálculo.
package domain

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Erros do domínio. São sentinelas para o chamador poder distingui-los.
var (
	ErrInvalidAmount    = errors.New("valor inválido")
	ErrOverflow         = errors.New("estouro de valor")
	ErrInstallmentCount = errors.New("número de parcelas inválido")
	ErrZeroInstallment  = errors.New("parcela zerada")
	ErrInvalidDay       = errors.New("dia do mês inválido")
	ErrUnknownKind      = errors.New("tipo de lançamento desconhecido")
)

// Cents é um valor monetário em centavos inteiros.
type Cents int64

// MaxSafeCents é o maior valor que o JavaScript representa sem perder precisão
// (Number.MAX_SAFE_INTEGER = 2^53-1). Valores acima disso não podem ir ao front.
const MaxSafeCents Cents = 1<<53 - 1

// IsJSSafe informa se o valor sobrevive à serialização para JSON no navegador.
func (c Cents) IsJSSafe() bool {
	return c >= -MaxSafeCents && c <= MaxSafeCents
}

// addChecked soma com detecção de estouro.
func addChecked(a, b Cents) (Cents, error) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, ErrOverflow
	}
	if b < 0 && a < math.MinInt64-b {
		return 0, ErrOverflow
	}
	return a + b, nil
}

// ParseBRL lê um valor em reais no formato brasileiro e devolve centavos.
//
// Aceita "R$ 1.234,56", "1234,56", "1234.56", "1.234", "-50" e "+3,5".
// Ponto seguido de exatamente três dígitos é tratado como separador de milhar.
func ParseBRL(s string) (Cents, error) {
	orig := s
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "\u00a0", "")
	s = strings.TrimPrefix(s, "R$")
	s = strings.TrimPrefix(s, "r$")
	if s == "" {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmount, orig)
	}

	negative := false
	switch {
	case strings.HasPrefix(s, "-"):
		negative = true
		s = s[1:]
	case strings.HasPrefix(s, "+"):
		s = s[1:]
	}
	if s == "" {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmount, orig)
	}

	intPart, fracPart, err := splitNumber(s, orig)
	if err != nil {
		return 0, err
	}

	reais, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrOverflow, orig)
	}
	if reais > (math.MaxInt64-99)/100 {
		return 0, fmt.Errorf("%w: %q", ErrOverflow, orig)
	}
	total := reais * 100

	centavos, err := strconv.ParseInt(fracPart, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrOverflow, orig)
	}
	total += centavos

	if negative {
		total = -total
	}
	return Cents(total), nil
}

// splitNumber separa parte inteira e fração, validando separadores.
//
// Vírgula é o separador decimal e só pode aparecer uma vez, com 1 ou 2 dígitos
// depois. Sem vírgula, um ponto seguido de exatamente 3 dígitos (com 1 a 3
// dígitos antes) é milhar; 1 ou 2 dígitos depois é decimal. Vários pontos só
// valem como milhar, com todos os grupos de exatamente 3 dígitos.
func splitNumber(s, orig string) (intPart, fracPart string, err error) {
	fail := func() (string, string, error) {
		return "", "", fmt.Errorf("%w: %q", ErrInvalidAmount, orig)
	}

	if strings.Contains(s, ",") {
		if strings.Count(s, ",") != 1 {
			return fail()
		}
		i := strings.IndexByte(s, ',')
		intPart, fracPart = s[:i], s[i+1:]
		if len(fracPart) < 1 || len(fracPart) > 2 || !allDigits(fracPart) {
			return fail()
		}
		if !validThousands(intPart, true) {
			return fail()
		}
		intPart = strings.ReplaceAll(intPart, ".", "")
		if intPart == "" {
			intPart = "0"
		}
		for len(fracPart) < 2 {
			fracPart += "0"
		}
		return intPart, fracPart, nil
	}

	switch strings.Count(s, ".") {
	case 0:
		if !allDigits(s) {
			return fail()
		}
		return s, "00", nil

	case 1:
		i := strings.IndexByte(s, '.')
		head, tail := s[:i], s[i+1:]
		if !allDigits(tail) {
			return fail()
		}
		// "1.234" é milhar quando a cabeça tem 1 a 3 dígitos.
		if len(tail) == 3 && allDigits(head) && len(head) >= 1 && len(head) <= 3 {
			return head + tail, "00", nil
		}
		if len(tail) < 1 || len(tail) > 2 {
			return fail()
		}
		if !allDigits(head) {
			return fail()
		}
		for len(tail) < 2 {
			tail += "0"
		}
		return head, tail, nil

	default:
		// Vários pontos: todos são separadores de milhar.
		if !validThousands(s, false) {
			return fail()
		}
		return strings.ReplaceAll(s, ".", ""), "00", nil
	}
}

// validThousands confere se a parte inteira tem grupos de milhar válidos.
// Com allowEmpty, a parte pode vir vazia (",50"). Sem ponto, qualquer tamanho
// de dígitos vale; com ponto, o primeiro grupo tem 1 a 3 e os demais 3.
func validThousands(s string, allowEmpty bool) bool {
	if s == "" {
		return allowEmpty
	}
	if !strings.Contains(s, ".") {
		return allDigits(s)
	}
	groups := strings.Split(s, ".")
	if !allDigits(groups[0]) || len(groups[0]) < 1 || len(groups[0]) > 3 {
		return false
	}
	for _, g := range groups[1:] {
		if !allDigits(g) || len(g) != 3 {
			return false
		}
	}
	return true
}

// FormatBRL escreve o valor no formato brasileiro: "R$ 1.234,56", "-R$ 0,05".
func FormatBRL(c Cents) string {
	var magnitude uint64
	if c < 0 {
		// -(c+1) fica em [0, MaxInt64] para todo c < 0 (inclusive MinInt64),
		// entao a checagem abaixo sempre vale; ela existe para o cast ser provado.
		neg := -(c + 1)
		if neg < 0 {
			return "R$ 0,00"
		}
		magnitude = uint64(neg) + 1
	} else {
		magnitude = uint64(c)
	}
	reais := magnitude / 100
	centavos := magnitude % 100

	digits := strconv.FormatUint(reais, 10)
	var b strings.Builder
	if c < 0 {
		b.WriteByte('-')
	}
	b.WriteString("R$ ")
	for i, ch := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(ch)
	}
	b.WriteByte(',')
	if centavos < 10 {
		b.WriteByte('0')
	}
	b.WriteString(strconv.FormatUint(centavos, 10))
	return b.String()
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
