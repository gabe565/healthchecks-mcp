package config

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

//go:generate go tool envdoc -types Config -output ../../envs.md

type Config struct {
	// Healthchecks URL. Change this for self-hosted instances.
	URL string `env:"HEALTHCHECKS_URL" envDefault:"https://healthchecks.io"`
	// Healthchecks project API key. Required unless HEALTHCHECKS_API_KEY_FILE is set.
	APIKey string `env:"HEALTHCHECKS_API_KEY"`
	// Path to a file containing the API key. Used when HEALTHCHECKS_API_KEY is unset.
	APIKeyFile string `env:"HEALTHCHECKS_API_KEY_FILE,file"`

	// Expose tools that create, change or delete checks. Needs a read-write API key.
	AllowWrites bool `env:"ALLOW_WRITES" envDefault:"false"`
	// Tools to hide, e.g. healthchecks_delete_check. The server won't start if a name is unknown.
	DenyTools []string `env:"DENY_TOOLS"`

	// MCP transport (one of stdio, http).
	Transport Transport `env:"TRANSPORT" envDefault:"stdio"`
	// HTTP transport bind address.
	ListenAddress string `env:"LISTEN_ADDRESS" envDefault:":8080"`
	// Bearer token that clients must send to the HTTP transport. Required when TRANSPORT=http.
	HTTPToken string `env:"HTTP_TOKEN"`
	// Path to a file containing the HTTP bearer token. Used when HTTP_TOKEN is unset.
	HTTPTokenFile string `env:"HTTP_TOKEN_FILE,file"`

	// Log level (one of debug, info, warn, error).
	LogLevel slog.Level `env:"LOG_LEVEL" envDefault:"info"`
}

type Transport string

const (
	TransportStdio Transport = "stdio"
	TransportHTTP  Transport = "http"
)

var (
	ErrInvalidTransport = errors.New("invalid transport")
	ErrNoAPIKey         = errors.New("HEALTHCHECKS_API_KEY or HEALTHCHECKS_API_KEY_FILE is required")
	ErrNoHTTPToken      = errors.New(
		"HTTP_TOKEN or HTTP_TOKEN_FILE is required when TRANSPORT=http, because the server exposes your API key's access",
	)
)

func (t *Transport) UnmarshalText(text []byte) error {
	switch v := Transport(strings.ToLower(string(text))); v {
	case TransportStdio, TransportHTTP:
		*t = v
		return nil
	default:
		return fmt.Errorf("%w: %q", ErrInvalidTransport, text)
	}
}

// Finalize resolves derived values and validates the config.
func (c *Config) Finalize() error {
	c.APIKey = firstNonBlank(c.APIKey, c.APIKeyFile)
	c.APIKeyFile = ""
	if c.APIKey == "" {
		return ErrNoAPIKey
	}

	c.HTTPToken = firstNonBlank(c.HTTPToken, c.HTTPTokenFile)
	c.HTTPTokenFile = ""
	if c.Transport == TransportHTTP && c.HTTPToken == "" {
		return ErrNoHTTPToken
	}
	return nil
}

func firstNonBlank(vals ...string) string {
	for _, v := range vals {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}
