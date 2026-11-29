package app

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Paginação por cursor.
//
// O cursor é opaco para o cliente: ele é um par (nome, id) em base64. O cliente
// não deve montar nem interpretar; se montasse, mudar a ordenação quebraria a
// paginação dele.
//
// Por que cursor e não `offset`: com `offset`, uma inserção no meio da lista
// empurra itens para a página seguinte e o cliente perde ou repete registro.
// Com cursor sobre (nome, id), a ordem é estável.

// Pagina é o pedido de página.
type Pagina struct {
	Cursor string
	Limite int
}

// ProximoCursor indica como pedir a próxima página.
type ProximoCursor struct {
	Cursor  string
	TemMais bool
}

// FiltrosCategoria são os filtros opcionais da listagem de categorias.
type FiltrosCategoria struct {
	Tipo  *string
	PaiID *uuid.UUID
}

// FiltrosConta são os filtros opcionais da listagem de contas.
type FiltrosConta struct {
	Arquivada *bool
}

// ErrCursorInvalido indica cursor que o cliente inventou ou corrompeu.
var ErrCursorInvalido = errors.New("cursor inválido")

// normalizarLimite aplica o teto e o padrão.
func normalizarLimite(pedido int) int {
	if pedido <= 0 {
		return 50
	}
	if pedido > TetoDePagina {
		return TetoDePagina
	}
	return pedido
}

// codificarCursor monta o cursor a partir do último item.
func codificarCursor(nome string, id uuid.UUID) string {
	// Separador que não aparece em nome digitado por gente.
	bruto := nome + "\x00" + id.String()
	return base64.RawURLEncoding.EncodeToString([]byte(bruto))
}

// decodificarCursor lê o cursor; vazio significa primeira página.
func decodificarCursor(cursor string) (pgtype.Text, pgtype.UUID, error) {
	if strings.TrimSpace(cursor) == "" {
		return pgtype.Text{}, pgtype.UUID{}, nil
	}
	bruto, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return pgtype.Text{}, pgtype.UUID{}, ErrCursorInvalido
	}
	partes := strings.SplitN(string(bruto), "\x00", 2)
	if len(partes) != 2 {
		return pgtype.Text{}, pgtype.UUID{}, ErrCursorInvalido
	}
	id, err := uuid.Parse(partes[1])
	if err != nil {
		return pgtype.Text{}, pgtype.UUID{}, ErrCursorInvalido
	}
	return pgtype.Text{String: partes[0], Valid: true},
		pgtype.UUID{Bytes: id, Valid: true}, nil
}

// validarLimiteExplicito recusa limite acima do teto, em vez de cortar em
// silêncio. O cliente que pediu 500 precisa saber que não vai receber 500.
func validarLimiteExplicito(pedido int) error {
	if pedido > TetoDePagina {
		return fmt.Errorf("%w: limite máximo é %d", ErrCampoInvalido, TetoDePagina)
	}
	return nil
}
