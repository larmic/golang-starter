package main

import (
	"bufio"
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/larmic/golang-starter/internal/server"
)

type okFetcher struct{}

func (okFetcher) Fetch(context.Context) ([]byte, error) { return []byte(`{}`), nil }

var (
	specPathLine   = regexp.MustCompile(`^  (/\S*):\s*$`)
	specMethodLine = regexp.MustCompile(`^    (get|put|post|delete|patch|head|options):\s*$`)
	specPathParam  = regexp.MustCompile(`\{[^}]+\}`)
)

type operation struct{ method, path string }

// specOperations extracts all operations from the "paths" section of the
// OpenAPI spec. It relies on the 2-space indentation used in api/open-api-3.yaml.
func specOperations(t *testing.T, spec []byte) []operation {
	t.Helper()
	var ops []operation
	var inPaths bool
	var path string

	sc := bufio.NewScanner(bytes.NewReader(spec))
	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == "paths:":
			inPaths = true
		case line != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "#"):
			inPaths = false
		case !inPaths:
		case specPathLine.MatchString(line):
			path = specPathLine.FindStringSubmatch(line)[1]
		case specMethodLine.MatchString(line) && path != "":
			m := strings.ToUpper(specMethodLine.FindStringSubmatch(line)[1])
			ops = append(ops, operation{method: m, path: specPathParam.ReplaceAllString(path, "x")})
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return ops
}

// TestSpecOperationsAreRouted fails when the OpenAPI spec documents an
// operation that the server does not serve.
func TestSpecOperationsAreRouted(t *testing.T) {
	ops := specOperations(t, openAPISpec)
	if len(ops) == 0 {
		t.Fatal("no operations found in api/open-api-3.yaml; did the indentation change?")
	}

	h := server.New(slog.New(slog.DiscardHandler), okFetcher{}, openAPISpec)
	for _, op := range ops {
		t.Run(op.method+" "+op.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), op.method, op.path, nil))
			if rec.Code == http.StatusNotFound || rec.Code == http.StatusMethodNotAllowed {
				t.Errorf("%s %s is in the spec but not routed (status %d)", op.method, op.path, rec.Code)
			}
		})
	}
}
