package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{name: "valid", env: map[string]string{"EXTERNAL_URL": "https://example.com/fact"}},
		{name: "missing url", env: map[string]string{}, wantErr: "EXTERNAL_URL is required"},
		{name: "relative url", env: map[string]string{"EXTERNAL_URL": "/fact"}, wantErr: "not an absolute"},
		{name: "bad timeout", env: map[string]string{"EXTERNAL_URL": "http://x", "HTTP_CLIENT_TIMEOUT": "soon"}, wantErr: "HTTP_CLIENT_TIMEOUT"},
		{name: "bad log level", env: map[string]string{"EXTERNAL_URL": "http://x", "LOG_LEVEL": "loud"}, wantErr: "LOG_LEVEL"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loadConfig(func(k string) string { return tt.env[k] })
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

// TestRun starts the real server against a fake upstream and shuts it down again.
func TestRun(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"fact":"x","length":1}`))
	}))
	defer upstream.Close()

	env := map[string]string{"ADDR": "127.0.0.1:0", "EXTERNAL_URL": upstream.URL, "LOG_LEVEL": "error"}
	ctx, cancel := context.WithCancel(t.Context())
	ready := make(chan string, 1)
	done := make(chan error, 1)
	go func() { done <- run(ctx, func(k string) string { return env[k] }, ready) }()

	var addr string
	select {
	case addr = <-ready:
	case err := <-done:
		t.Fatalf("run returned early: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("server did not start")
	}

	for path, want := range map[string]string{
		"/api/external": `{"fact":"x","length":1}`,
		"/api":          "version: dev",
	} {
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr+path, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), want) {
			t.Errorf("GET %s = %d %q, want 200 containing %q", path, resp.StatusCode, body, want)
		}
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("run: %v", err)
	}
}
