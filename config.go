package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"time"
)

type config struct {
	Addr          string
	ExternalURL   *url.URL
	ClientTimeout time.Duration
	LogLevel      slog.Level
}

// loadConfig reads the configuration from environment variables:
//
//	ADDR                 listen address (default ":8080")
//	EXTERNAL_URL         URL called by /api/external (required, http or https)
//	HTTP_CLIENT_TIMEOUT  timeout for calls to EXTERNAL_URL (default "5s")
//	LOG_LEVEL            debug, info, warn or error (default "info")
func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		Addr:          envOr(getenv, "ADDR", ":8080"),
		ClientTimeout: 5 * time.Second,
		LogLevel:      slog.LevelInfo,
	}
	var errs []error

	if raw := getenv("EXTERNAL_URL"); raw == "" {
		errs = append(errs, errors.New("EXTERNAL_URL is required"))
	} else if u, err := url.ParseRequestURI(raw); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		errs = append(errs, fmt.Errorf("EXTERNAL_URL %q is not an absolute http(s) URL", raw))
	} else {
		cfg.ExternalURL = u
	}

	if raw := getenv("HTTP_CLIENT_TIMEOUT"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			errs = append(errs, fmt.Errorf("HTTP_CLIENT_TIMEOUT %q is not a positive duration", raw))
		} else {
			cfg.ClientTimeout = d
		}
	}

	if raw := getenv("LOG_LEVEL"); raw != "" {
		if err := cfg.LogLevel.UnmarshalText([]byte(raw)); err != nil {
			errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
		}
	}

	return cfg, errors.Join(errs...)
}

func envOr(getenv func(string) string, key, fallback string) string {
	if v := getenv(key); v != "" {
		return v
	}
	return fallback
}

func listen(ctx context.Context, addr string) (net.Listener, error) {
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("listen on %s: %w", addr, err)
	}
	return ln, nil
}
