package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fetcherFunc func(ctx context.Context) ([]byte, error)

func (f fetcherFunc) Fetch(ctx context.Context) ([]byte, error) { return f(ctx) }

func TestServer(t *testing.T) {
	const spec = "openapi: 3.1.2\n"
	const fact = `{"fact":"Cats sleep a lot.","length":17}`

	tests := []struct {
		name        string
		path        string
		fetch       fetcherFunc
		wantStatus  int
		wantBody    string
		wantContent string
	}{
		{name: "spec at /api", path: "/api", wantStatus: http.StatusOK, wantBody: spec, wantContent: "application/yaml"},
		{name: "spec at /api/", path: "/api/", wantStatus: http.StatusOK, wantBody: spec, wantContent: "application/yaml"},
		{name: "spec at /", path: "/", wantStatus: http.StatusOK, wantBody: spec, wantContent: "application/yaml"},
		{name: "health", path: "/healthz", wantStatus: http.StatusNoContent},
		{name: "unknown path", path: "/nope", wantStatus: http.StatusNotFound},
		{
			name:        "external passes JSON through unchanged",
			path:        "/api/external",
			fetch:       func(context.Context) ([]byte, error) { return []byte(fact), nil },
			wantStatus:  http.StatusOK,
			wantBody:    fact,
			wantContent: "application/json",
		},
		{
			name:       "external upstream error",
			path:       "/api/external",
			fetch:      func(context.Context) ([]byte, error) { return nil, errors.New("boom") },
			wantStatus: http.StatusBadGateway,
		},
		{
			name:       "external invalid JSON",
			path:       "/api/external",
			fetch:      func(context.Context) ([]byte, error) { return []byte("<html>"), nil },
			wantStatus: http.StatusBadGateway,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := New(slog.New(slog.DiscardHandler), tt.fetch, []byte(spec))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, nil))

			res := rec.Result()
			body, _ := io.ReadAll(res.Body)

			if res.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %q)", res.StatusCode, tt.wantStatus, body)
			}
			if tt.wantBody != "" && string(body) != tt.wantBody {
				t.Errorf("body = %q, want %q", body, tt.wantBody)
			}
			if tt.wantContent != "" && res.Header.Get("Content-Type") != tt.wantContent {
				t.Errorf("Content-Type = %q, want %q", res.Header.Get("Content-Type"), tt.wantContent)
			}
		})
	}
}

func TestMethodNotAllowed(t *testing.T) {
	h := New(slog.New(slog.DiscardHandler), nil, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/external", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
