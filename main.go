// Command golang-starter is a minimal HTTP service that serves its OpenAPI spec
// and proxies a configured external JSON API.
package main

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/larmic/golang-starter/internal/server"
	"github.com/larmic/golang-starter/internal/upstream"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

//go:embed api/open-api-3.yaml
var openAPISpec []byte

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Getenv, nil); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

// run starts the HTTP server and blocks until ctx is cancelled or the server fails.
// If ready is non-nil, the bound address is sent to it once the server is listening.
func run(ctx context.Context, getenv func(string) string, ready chan<- string) error {
	cfg, err := loadConfig(getenv)
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)

	client := &http.Client{Timeout: cfg.ClientTimeout}
	spec := bytes.ReplaceAll(openAPISpec, []byte("${VERSION}"), []byte(version))

	srv := &http.Server{
		Handler:           server.New(logger, upstream.New(client, cfg.ExternalURL.String()), spec),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      cfg.ClientTimeout + 5*time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ln, err := listen(ctx, cfg.Addr)
	if err != nil {
		return err
	}

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()

	logger.Info("server started",
		"addr", ln.Addr().String(),
		"version", version,
		"external_url", cfg.ExternalURL.Redacted(),
	)
	if ready != nil {
		ready <- ln.Addr().String()
	}

	select {
	case err := <-errCh:
		return fmt.Errorf("server: %w", err)
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server: %w", err)
	}
	return nil
}
