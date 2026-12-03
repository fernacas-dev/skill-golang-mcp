// Package api is a client for the __DESC__ HTTP API.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultBaseURL is the production API base. TODO: set the real one.
const DefaultBaseURL = "https://api.example.com/"

const (
	// Many backends fail under bursts of parallel requests, so the client limits
	// concurrency and retries reads (never writes) on network errors and 5xx.
	maxConcurrent = 4
	maxRetries    = 2
	retryBackoff  = 300 * time.Millisecond
)

// Query holds query string parameters; nil values are skipped.
type Query map[string]any

// APIError is returned for non-2xx responses.
type APIError struct {
	Status int
	Path   string
	Body   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API %d on %s: %s", e.Status, e.Path, e.Body)
}

// Client calls the API with a fixed bearer token. Reads (Get, Query) are retried on
// 5xx; writes (Write) never are, so a failure after the server acted cannot repeat it.
type Client struct {
	base       *url.URL
	authHeader string
	http       *http.Client
	sem        chan struct{}
}

// New creates a client for baseURL (DefaultBaseURL when empty) authenticated with rawToken.
func New(rawToken, baseURL string) (*Client, error) {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	if !strings.HasSuffix(baseURL, "/") {
		baseURL += "/"
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid API base URL: %w", err)
	}
	token := strings.TrimSpace(rawToken)
	if len(token) > 7 && strings.EqualFold(token[:7], "bearer ") {
		token = strings.TrimSpace(token[7:])
	}
	return &Client{
		base:       base,
		authHeader: "Bearer " + token,
		http:       &http.Client{Timeout: 60 * time.Second},
		sem:        make(chan struct{}, maxConcurrent),
	}, nil
}

// Get performs a GET and returns the decoded JSON body.
func (c *Client) Get(ctx context.Context, path string, q Query) (any, error) {
	return c.request(ctx, http.MethodGet, path, q, nil, true)
}

// Query performs a POST against a read-only search endpoint that takes its filters as
// a JSON body. Never use it for endpoints that change data: it is retried.
func (c *Client) Query(ctx context.Context, path string, body any) (any, error) {
	return c.request(ctx, http.MethodPost, path, nil, body, true)
}

// Write performs a request that changes data. It is never retried.
func (c *Client) Write(ctx context.Context, method, path string, q Query, body any) (any, error) {
	return c.request(ctx, method, path, q, body, false)
}

// GetAs performs a GET and decodes the result into T.
func GetAs[T any](ctx context.Context, c *Client, path string, q Query) (T, error) {
	var out T
	v, err := c.Get(ctx, path, q)
	if err != nil {
		return out, err
	}
	return out, convert(v, &out, path)
}

// convert re-decodes an already decoded JSON value into a typed destination.
func convert(v, dst any, path string) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, dst); err != nil {
		return fmt.Errorf("unexpected response shape from %s: %w", path, err)
	}
	return nil
}

// resolve joins path to the base URL and refuses paths that escape it (e.g. "../admin"
// or an absolute URL), so tool arguments can never point the token at another host.
func (c *Client) resolve(path string, q Query) (*url.URL, error) {
	rel, err := url.Parse(strings.TrimLeft(path, "/"))
	if err != nil {
		return nil, fmt.Errorf("invalid path %q: %w", path, err)
	}
	u := c.base.ResolveReference(rel)
	if !strings.HasPrefix(u.String(), c.base.String()) {
		return nil, fmt.Errorf("path escapes API base: %s", path)
	}
	vals := u.Query()
	for k, v := range q {
		if v != nil {
			vals.Set(k, fmt.Sprint(v))
		}
	}
	u.RawQuery = vals.Encode()
	return u, nil
}

func (c *Client) request(ctx context.Context, method, path string, q Query, body any, retry bool) (any, error) {
	u, err := c.resolve(path, q)
	if err != nil {
		return nil, err
	}
	var payload []byte
	if body != nil {
		if payload, err = json.Marshal(body); err != nil {
			return nil, fmt.Errorf("encoding request body: %w", err)
		}
	}

	var (
		status int
		raw    []byte
	)
	for attempt := 0; ; attempt++ {
		status, raw, err = c.do(ctx, method, u.String(), payload)
		retryable := err != nil || status >= 500
		if !retry || !retryable || attempt == maxRetries || ctx.Err() != nil {
			break
		}
		select {
		case <-time.After(retryBackoff * time.Duration(1<<attempt)):
		case <-ctx.Done():
		}
	}
	if err != nil {
		return nil, err
	}

	if status == http.StatusUnauthorized {
		return nil, &APIError{Status: status, Path: path, Body: "Unauthorized: the token is invalid or expired."}
	}
	if status < 200 || status >= 300 {
		return nil, &APIError{Status: status, Path: path, Body: string(raw)}
	}
	if len(raw) == 0 {
		return nil, nil
	}
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return string(raw), nil // non-JSON body
	}
	return unwrap(decoded), nil
}

// do performs a single request, holding a concurrency slot for its duration.
func (c *Client) do(ctx context.Context, method, u string, payload []byte) (int, []byte, error) {
	select {
	case c.sem <- struct{}{}:
	case <-ctx.Done():
		return 0, nil, ctx.Err()
	}
	defer func() { <-c.sem }()

	var reqBody io.Reader
	if payload != nil {
		reqBody = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, reqBody)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", c.authHeader)
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := c.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	return res.StatusCode, raw, err
}

// unwrap strips a response envelope, if the API uses one. TODO: adapt to the real API
// (e.g. {"data": …} or {"result": …, "statusCode": …}) or leave it as the identity.
func unwrap(body any) any {
	if m, ok := body.(map[string]any); ok && len(m) == 1 {
		if data, ok := m["data"]; ok {
			return data
		}
	}
	return body
}
