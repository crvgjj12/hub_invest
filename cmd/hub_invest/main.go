package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/crvgjj12/hub_invest/internal/httpapi"
	"github.com/crvgjj12/hub_invest/internal/webui"
)

func main() {
	addr := flag.String("addr", defaultAddr(), "endereço de escuta (somente loopback)")
	flag.Parse()

	if err := run(*addr); err != nil {
		slog.Error("falha ao iniciar", "err", err)
		os.Exit(1)
	}
}

func defaultAddr() string {
	if p := os.Getenv("HUB_PORT"); p != "" {
		return "127.0.0.1:" + p
	}
	return "127.0.0.1:3333"
}

var errNotLoopback = errors.New("o servidor só pode escutar em 127.0.0.1")

func run(addr string) error {
	// Só loopback: o app nunca escuta fora de 127.0.0.1.
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if host != "127.0.0.1" && host != "localhost" {
		return errNotLoopback
	}

	httpapi.Version = version

	mux := http.NewServeMux()
	mux.Handle("/api/", httpapi.NewHandler(httpapi.New()))

	ui, ok := webui.Handler()
	if ok {
		mux.Handle("/", ui)
	} else {
		slog.Warn("front não embutido: rode 'task build' para gerar internal/webui/dist")
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "front não compilado", http.StatusNotFound)
		})
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		slog.Info("servidor no ar", "addr", addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
