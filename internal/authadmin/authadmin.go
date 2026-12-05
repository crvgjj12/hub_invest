// Package authadmin remove o usuário do Supabase Auth (auth.users) pela Admin
// API (decisão D39 A do CEO). A chave service_role entra só por parâmetro,
// vinda do gerenciador de segredos do servidor: nunca é gravada em código,
// nunca vai ao cliente e nunca é logada.
package authadmin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// ErrUUIDInvalido recusa qualquer id que não seja UUID antes de sair do processo.
var ErrUUIDInvalido = errors.New("authadmin: id de usuário inválido")

// Cliente chama a Admin API do Supabase Auth.
type Cliente struct {
	base  string
	chave string
	http  *http.Client
	log   *slog.Logger
}

// Novo valida a URL base (https, ou http só em loopback para teste) e a chave.
func Novo(baseURL, chaveServiceRole string, h *http.Client, log *slog.Logger) (*Cliente, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("authadmin: URL base inválida")
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && ehLoopback(u.Hostname())) {
		return nil, fmt.Errorf("authadmin: URL base precisa ser https")
	}
	if strings.TrimSpace(chaveServiceRole) == "" {
		return nil, fmt.Errorf("authadmin: chave service_role ausente")
	}
	if h == nil {
		h = http.DefaultClient
	}
	if log == nil {
		log = slog.Default()
	}
	return &Cliente{base: strings.TrimRight(baseURL, "/"), chave: chaveServiceRole, http: h, log: log}, nil
}

// ApagarUsuario remove o usuário em auth.users. 404 conta como já removido
// (idempotente). Em qualquer caso gera uma linha de auditoria sem PII.
func (c *Cliente) ApagarUsuario(ctx context.Context, userID string) error {
	if !uuidRe.MatchString(userID) {
		return ErrUUIDInvalido
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.base+"/auth/v1/admin/users/"+userID, nil)
	if err != nil {
		return fmt.Errorf("authadmin: montar requisição: %w", err)
	}
	req.Header.Set("apikey", c.chave)
	req.Header.Set("Authorization", "Bearer "+c.chave)

	resp, err := c.http.Do(req)
	if err != nil {
		auditar(c.log, "apagar_auth_user", userID, "erro_transporte")
		return fmt.Errorf("authadmin: chamada à Admin API falhou")
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusOK, resp.StatusCode == http.StatusNoContent:
		auditar(c.log, "apagar_auth_user", userID, "removido")
		return nil
	case resp.StatusCode == http.StatusNotFound:
		auditar(c.log, "apagar_auth_user", userID, "ja_removido")
		return nil
	default:
		auditar(c.log, "apagar_auth_user", userID, "erro_http")
		return fmt.Errorf("authadmin: Admin API respondeu status %d", resp.StatusCode)
	}
}

// auditar registra evento e resultado. O id do titular entra só como hash
// truncado, para não gravar UUID nem e-mail no log.
func auditar(log *slog.Logger, evento, userID, resultado string) {
	soma := sha256.Sum256([]byte(userID))
	log.Info("auditoria",
		"evento", evento,
		"titular_hash", hex.EncodeToString(soma[:])[:12],
		"resultado", resultado,
	)
}

func ehLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
