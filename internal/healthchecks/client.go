// Package healthchecks is a client for the Healthchecks Management API v3.
//
// See https://healthchecks.io/docs/api/.
package healthchecks

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"gabe565.com/utils/httpx"
)

const maxErrorBody = 1024

var ErrInvalidURL = errors.New("healthchecks URL must be an absolute http or https URL")

type Client struct {
	baseURL *url.URL
	apiKey  string
	http    *http.Client
}

type Option func(*Client)

func WithUserAgent(ua string) Option {
	return func(c *Client) {
		c.http.Transport = httpx.NewUserAgentTransport(c.http.Transport, ua)
	}
}

func New(baseURL, apiKey string, opts ...Option) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parsing Healthchecks URL: %w", err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("%w: %q", ErrInvalidURL, baseURL)
	}

	// Accept a URL copied from the API docs.
	u.Path = strings.TrimRight(u.Path, "/")
	for _, suffix := range []string{"/api/v1", "/api/v2", "/api/v3"} {
		u.Path = strings.TrimSuffix(u.Path, suffix)
	}

	c := &Client{
		baseURL: u.JoinPath("api/v3"),
		apiKey:  apiKey,
		http: &http.Client{
			Timeout:   30 * time.Second,
			Transport: http.DefaultTransport,
			// Go forwards custom headers across hosts, so a redirect could leak the API key.
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

// APIError is a non-2xx response from Healthchecks.
type APIError struct {
	Method     string
	Path       string
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	s := fmt.Sprintf("healthchecks: %s %s: %d %s", e.Method, e.Path, e.StatusCode, http.StatusText(e.StatusCode))
	if e.Message != "" {
		s += ": " + e.Message
	}
	if e.StatusCode == http.StatusUnauthorized {
		// Healthchecks returns the same error for invalid keys, keys from another instance,
		// and read-only keys on endpoints that need a read-write key.
		s += " (check the API key and HEALTHCHECKS_URL; read-only keys are also rejected on endpoints that need a read-write key)"
	}
	return s
}

func newAPIError(resp *http.Response, method, path string) *APIError {
	e := &APIError{Method: method, Path: path, StatusCode: resp.StatusCode}
	if loc := resp.Header.Get("Location"); loc != "" {
		e.Message = "refusing to follow redirect to " + loc + "; check HEALTHCHECKS_URL"
		return e
	}

	b, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(b, &body); err == nil {
		e.Message = body.Error
	} else if !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
		e.Message = strings.ToValidUTF8(strings.TrimSpace(string(b)), "")
	}
	return e
}

// send makes a request and returns the response if it is successful. The caller must close the body.
// path is relative to the API root, and must keep its trailing slash if the endpoint has one.
func (c *Client) send(ctx context.Context, method, path string, query url.Values, in any) (*http.Response, error) {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(b)
	}

	u := c.baseURL.JoinPath(path) //nolint:gosec // Paths are constants, and ids in them are validated.
	u.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Api-Key", c.apiKey)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer func() { _ = resp.Body.Close() }()
		return nil, newAPIError(resp, method, path)
	}
	return resp, nil
}

// do makes a request, decodes the JSON response into out, and returns the status code.
func (c *Client) do(ctx context.Context, method, path string, query url.Values, in, out any) (int, error) {
	resp, err := c.send(ctx, method, path, query, in)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return resp.StatusCode, fmt.Errorf("decoding %s %s response: %w", method, path, err)
	}
	return resp.StatusCode, nil
}
