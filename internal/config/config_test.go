package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/caarlos0/env/v11"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	envAPIKey    = "HEALTHCHECKS_API_KEY"
	envTransport = "TRANSPORT"
	testKey      = "abc"
)

func TestConfig(t *testing.T) {
	keyFile := filepath.Join(t.TempDir(), "key")
	require.NoError(t, os.WriteFile(keyFile, []byte("from-file\n"), 0o600))

	tests := []struct {
		name    string
		env     map[string]string
		wantKey string
		wantErr error
	}{
		{name: "no API key", wantErr: ErrNoAPIKey},
		{name: "API key", env: map[string]string{envAPIKey: testKey}, wantKey: testKey},
		{name: "API key file", env: map[string]string{"HEALTHCHECKS_API_KEY_FILE": keyFile}, wantKey: "from-file"},
		{
			name:    "http without token",
			env:     map[string]string{envAPIKey: testKey, envTransport: string(TransportHTTP)},
			wantErr: ErrNoHTTPToken,
		},
		{
			name: "http with blank token",
			env: map[string]string{
				envAPIKey: testKey, envTransport: string(TransportHTTP), "HTTP_TOKEN": " ",
			},
			wantErr: ErrNoHTTPToken,
		},
		{
			name: "http",
			env: map[string]string{
				envAPIKey: testKey, envTransport: "HTTP", "HTTP_TOKEN": "secret",
			},
			wantKey: testKey,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conf, err := env.ParseAsWithOptions[Config](env.Options{Environment: tt.env})
			require.NoError(t, err)
			err = conf.Finalize()
			require.ErrorIs(t, err, tt.wantErr)
			if tt.wantErr == nil {
				assert.Equal(t, tt.wantKey, conf.APIKey)
				assert.False(t, conf.AllowWrites)
			}
		})
	}
}

func TestTransport_UnmarshalText(t *testing.T) {
	var tr Transport
	require.ErrorIs(t, tr.UnmarshalText([]byte("sse")), ErrInvalidTransport)
}
