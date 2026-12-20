// Package server wires the HTTP routes of the service.
package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

// Fetcher returns the raw JSON body of the external service.
type Fetcher interface {
	Fetch(ctx context.Context) ([]byte, error)
}

type server struct {
	logger  *slog.Logger
	fetcher Fetcher
	spec    []byte
}

// New returns the HTTP handler of the service.
func New(logger *slog.Logger, fetcher Fetcher, spec []byte) http.Handler {
	s := &server{logger: logger, fetcher: fetcher, spec: spec}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.openAPI)
	mux.HandleFunc("GET /api", s.openAPI)
	mux.HandleFunc("GET /api/{$}", s.openAPI)
	mux.HandleFunc("GET /api/external", s.external)
	mux.HandleFunc("GET /healthz", healthz)

	return logRequests(logger, mux)
}

func (s *server) openAPI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml")
	if _, err := w.Write(s.spec); err != nil {
		s.logger.Debug("write response", "err", err)
	}
}

func (s *server) external(w http.ResponseWriter, r *http.Request) {
	body, err := s.fetcher.Fetch(r.Context())
	if err != nil {
		s.logger.ErrorContext(r.Context(), "fetch external", "err", err)
		http.Error(w, http.StatusText(http.StatusBadGateway), http.StatusBadGateway)
		return
	}
	if !json.Valid(body) {
		s.logger.ErrorContext(r.Context(), "external returned invalid JSON")
		http.Error(w, http.StatusText(http.StatusBadGateway), http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write(body); err != nil {
		s.logger.Debug("write response", "err", err)
	}
}

func healthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

// logRequests logs one line per request.
func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		logger.InfoContext(r.Context(), "request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start),
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }
