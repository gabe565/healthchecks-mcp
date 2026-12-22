package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gabe565.com/healthchecks-mcp/internal/config"
	"gabe565.com/healthchecks-mcp/internal/healthchecks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandler(t *testing.T) {
	conf := &config.Config{HTTPToken: "secret"}
	client, err := healthchecks.New("https://example.com", "key")
	require.NoError(t, err)
	s, err := New(conf, client, "test")
	require.NoError(t, err)
	h := newHandler(conf, s)

	const mcpPath = "/mcp"
	tests := []struct {
		name   string
		method string
		path   string
		token  string
		want   int
	}{
		{"healthz", http.MethodGet, "/healthz", "", http.StatusNoContent},
		{"no token", http.MethodPost, mcpPath, "", http.StatusUnauthorized},
		{"wrong token", http.MethodPost, mcpPath, "wrong", http.StatusUnauthorized},
		{"valid token", http.MethodPost, mcpPath, "secret", http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path,
				strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json, text/event-stream")
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			assert.Equal(t, tt.want, w.Code, w.Body.String())
		})
	}
}
