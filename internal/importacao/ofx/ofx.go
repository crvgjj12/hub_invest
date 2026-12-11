// Package ofx le extratos OFX (SGML e XML) de conta corrente e cartao, so com a stdlib.
//
// Valores viram centavos inteiros direto da string (nunca ponto flutuante). O arquivo
// original nao e guardado: este pacote so devolve linhas em memoria.
package ofx

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/crvgjj12/hub_invest/internal/domain"
)

// Erros sentinela para o chamador distinguir a causa.
var (
	ErrSemSecao    = errors.New("ofx: arquivo sem secao de conta ou cartao")
	ErrFITID       = errors.New("ofx: lancamento sem FITID")
	ErrValor       = errors.New("ofx: TRNAMT invalido")
	ErrData        = errors.New("ofx: DTPOSTED invalida")
	ErrTamanho     = errors.New("ofx: arquivo grande demais")
	ErrSemLinhas   = errors.New("ofx: nenhum lancamento no arquivo")
	ErrValorZerado = errors.New("ofx: lancamento com valor zero")
)

// LinhaOFX e um lancamento ja normalizado.
type LinhaOFX struct {
	FITID     string
	Data      time.Time
	Valor     domain.Cents // sempre >= 0; o sinal esta em Kind
	Kind      domain.Kind  // income | expense
	Descricao string
	Memorando string
	DocNum    string
}

// ParseValor converte "-123.45", "-123,45", "1.234,56" ou "10" em centavos
// (valor absoluto) e o sinal, sem ponto flutuante. Mais de 2 casas so se as extras forem zero.
func ParseValor(s string) (domain.Cents, bool, error) {
	orig := s
	s = strings.ReplaceAll(strings.TrimSpace(s), " ", "")
	if s == "" {
		return 0, false, fmt.Errorf("%w: vazio", ErrValor)
	}
	neg := false
	switch s[0] {
	case '-':
		neg, s = true, s[1:]
	case '+':
		s = s[1:]
	}
	// O ultimo separador e o decimal; o outro tipo, se houver, e milhar.
	pos := strings.LastIndexAny(s, ".,")
	inteiro, frac := s, ""
	if pos >= 0 {
		inteiro, frac = s[:pos], s[pos+1:]
	}
	inteiro = strings.NewReplacer(".", "", ",", "").Replace(inteiro)
	if inteiro == "" && frac == "" {
		return 0, false, fmt.Errorf("%w: %q", ErrValor, orig)
	}
	if len(inteiro) > 15 {
		return 0, false, fmt.Errorf("%w: %q (grande demais)", ErrValor, orig)
	}
	if len(frac) > 2 {
		if strings.Trim(frac[2:], "0") != "" {
			return 0, false, fmt.Errorf("%w: %q (mais de 2 casas)", ErrValor, orig)
		}
		frac = frac[:2]
	}
	for len(frac) < 2 {
		frac += "0"
	}
	var total int64
	for _, d := range inteiro + frac {
		if d < '0' || d > '9' {
			return 0, false, fmt.Errorf("%w: %q", ErrValor, orig)
		}
		total = total*10 + int64(d-'0')
	}
	return domain.Cents(total), neg, nil
}

// parseData le YYYYMMDD[HHMMSS[.XXX]][offset]; hora e offset sao ignorados.
func parseData(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if len(s) < 8 {
		return time.Time{}, fmt.Errorf("%w: %q", ErrData, s)
	}
	t, err := time.Parse("20060102", s[:8])
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %q", ErrData, s)
	}
	return t, nil
}
