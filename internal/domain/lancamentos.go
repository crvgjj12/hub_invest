package domain

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Regras de lançamentos+ (R2, R3, R5, R6, R7 do épico HX1). Tudo aqui é puro:
// sem banco, sem HTTP e sem float.

// Limites do contrato de lançamentos+.
const (
	MinPartesDivisao = 2
	MaxPartesDivisao = 20
	MaxTagsPorLanc   = 10
	MaxTagRunes      = 30
	MaxLoteIDs       = 200
	MaxAnexoBytes    = 5242880
)

var (
	ErrDivisaoInvalida     = errors.New("divisão inválida")
	ErrTagInvalida         = errors.New("tag inválida")
	ErrNecessidadeInvalida = errors.New("necessidade inválida")
	ErrLoteInvalido        = errors.New("lote inválido")
	ErrAnexoInvalido       = errors.New("anexo inválido")
)

// Parte é uma fatia da divisão de uma transação: categoria e valor em centavos.
type Parte struct {
	CategoriaID uuid.UUID
	Valor       Cents
}

// ValidarDivisao confere a divisão de uma transação (R2): de 2 a 20 partes,
// cada uma com pelo menos 1 centavo, sem categoria repetida e soma exata igual
// ao total. A soma usa addChecked para não estourar em valores no limite.
func ValidarDivisao(total Cents, partes []Parte) error {
	if len(partes) < MinPartesDivisao || len(partes) > MaxPartesDivisao {
		return fmt.Errorf("%w: %d partes", ErrDivisaoInvalida, len(partes))
	}
	vistas := make(map[uuid.UUID]struct{}, len(partes))
	var soma Cents
	for _, p := range partes {
		if p.Valor < 1 {
			return fmt.Errorf("%w: parte menor que 1 centavo", ErrDivisaoInvalida)
		}
		if _, repetida := vistas[p.CategoriaID]; repetida {
			return fmt.Errorf("%w: categoria repetida", ErrDivisaoInvalida)
		}
		vistas[p.CategoriaID] = struct{}{}
		var err error
		soma, err = addChecked(soma, p.Valor)
		if err != nil {
			return err
		}
	}
	if soma != total {
		return fmt.Errorf("%w: soma difere do total", ErrDivisaoInvalida)
	}
	return nil
}

// NormalizarTag deixa a tag com trim, minúsculas e espaços internos simples
// (R3). A tag precisa ter de 1 a 30 caracteres depois de normalizada.
func NormalizarTag(s string) (string, error) {
	tag := strings.ToLower(strings.Join(strings.Fields(s), " "))
	if tag == "" || utf8.RuneCountInString(tag) > MaxTagRunes {
		return "", ErrTagInvalida
	}
	return tag, nil
}

// NormalizarTags normaliza cada tag, remove repetidas mantendo a primeira
// ocorrência e recusa mais de 10 tags distintas (R3).
func NormalizarTags(tags []string) ([]string, error) {
	out := make([]string, 0, len(tags))
	vistas := make(map[string]struct{}, len(tags))
	for _, bruta := range tags {
		tag, err := NormalizarTag(bruta)
		if err != nil {
			return nil, err
		}
		if _, repetida := vistas[tag]; repetida {
			continue
		}
		vistas[tag] = struct{}{}
		out = append(out, tag)
	}
	if len(out) > MaxTagsPorLanc {
		return nil, ErrTagInvalida
	}
	return out, nil
}

// ValidarNecessidade aceita "essencial", "superfluo" ou nulo (R5).
func ValidarNecessidade(s *string) error {
	if s == nil {
		return nil
	}
	switch *s {
	case "essencial", "superfluo":
		return nil
	}
	return ErrNecessidadeInvalida
}

// ValidarLote confere a lista de ids da edição em lote (R6): de 1 a 200, sem id
// repetido.
func ValidarLote(ids []uuid.UUID) error {
	if len(ids) < 1 || len(ids) > MaxLoteIDs {
		return fmt.Errorf("%w: %d ids", ErrLoteInvalido, len(ids))
	}
	vistos := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		if _, repetido := vistos[id]; repetido {
			return fmt.Errorf("%w: id repetido", ErrLoteInvalido)
		}
		vistos[id] = struct{}{}
	}
	return nil
}

// TipoAnexo descobre o tipo pelo conteúdo, não pela extensão (R7): aceita só
// PDF, JPEG e PNG com a assinatura certa e até 5 MB. Devolve o MIME.
func TipoAnexo(cabecalho []byte, tamanho int64) (string, error) {
	if tamanho <= 0 || tamanho > MaxAnexoBytes {
		return "", fmt.Errorf("%w: %d bytes", ErrAnexoInvalido, tamanho)
	}
	switch {
	case bytes.HasPrefix(cabecalho, []byte("%PDF-")):
		return "application/pdf", nil
	case bytes.HasPrefix(cabecalho, []byte{0xFF, 0xD8, 0xFF}):
		return "image/jpeg", nil
	case bytes.HasPrefix(cabecalho, []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}):
		return "image/png", nil
	}
	return "", ErrAnexoInvalido
}
