// Package upstream calls the configured external HTTP service.
package upstream

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

// maxBodySize limits how much of the upstream response is read.
const maxBodySize = 1 << 20 // 1 MiB

// Client fetches the body of a single upstream URL.
type Client struct {
	http *http.Client
	url  string
}

// New returns a Client that sends GET requests to url using httpClient.
// The caller is responsible for configuring a timeout on httpClient.
func New(httpClient *http.Client, url string) *Client {
	return &Client{http: httpClient, url: url}
}

// Fetch performs a GET request and returns the response body.
// Non-2xx responses are returned as errors.
func (c *Client) Fetch(ctx context.Context) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call upstream: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("upstream returned %s", resp.Status)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodySize))
	if err != nil {
		return nil, fmt.Errorf("read upstream body: %w", err)
	}
	return body, nil
}
