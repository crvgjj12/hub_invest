package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/crvgjj12/hub_invest/internal/authadmin"
)

// configurarRemocaoDeLogin liga a remoção de auth.users pela Admin API (D39 A).
// A chave service_role vem só do ambiente do servidor (HUB_SUPABASE_SERVICE_ROLE);
// nunca é gravada em código nem vai ao cliente. Sem as variáveis, devolve nil e
// a exclusão atinge só o schema app, como documentado no README.
func configurarRemocaoDeLogin() *authadmin.Cliente {
	base := os.Getenv("SUPABASE_URL")
	chave := os.Getenv("HUB_SUPABASE_SERVICE_ROLE")
	if base == "" || chave == "" {
		slog.Warn("remoção de auth.users desligada: defina SUPABASE_URL e HUB_SUPABASE_SERVICE_ROLE")
		return nil
	}
	cliente, err := authadmin.Novo(base, chave, &http.Client{Timeout: 10 * time.Second}, slog.Default())
	if err != nil {
		slog.Error("configuração da Admin API inválida", "erro", err)
		os.Exit(1)
	}
	return cliente
}
