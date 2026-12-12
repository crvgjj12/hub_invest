package auth

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/crvgjj12/hub_invest/internal/authadmin"
)

// RemovedorDeLogin apaga o usuário do Supabase Auth (D39-A) depois que os
// dados do schema app já foram removidos. A chave service_role nunca sai
// daqui: não vai ao cliente, a erro nem a log.
type RemovedorDeLogin interface {
	RemoverLogin(ctx context.Context, userID string) error
}

type removedorHTTP struct {
	cliente *authadmin.Cliente
}

// NovoRemovedorDeLogin monta o removedor HTTP com prazo de 10 s e sem seguir
// redirecionamento (3xx vira erro, não uma chamada para outro host).
func NovoRemovedorDeLogin(baseURL, chaveServiceRole string, log *slog.Logger) (RemovedorDeLogin, error) {
	h := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	c, err := authadmin.Novo(baseURL, chaveServiceRole, h, log)
	if err != nil {
		return nil, err
	}
	return &removedorHTTP{cliente: c}, nil
}

func (r *removedorHTTP) RemoverLogin(ctx context.Context, userID string) error {
	return r.cliente.ApagarUsuario(ctx, userID)
}
