package healthchecks

import (
	"context"
	"errors"
	"net/http"
	"strings"
)

// visibleKeyLen matches how much of a key the Healthchecks web UI shows.
const visibleKeyLen = 8

type KeyAccess string

const (
	KeyInvalid   KeyAccess = "invalid"
	KeyReadOnly  KeyAccess = "read-only"
	KeyReadWrite KeyAccess = "read-write"
)

type KeyInfo struct {
	URL    string    `json:"url"     jsonschema:"Healthchecks API URL the key is sent to"`
	Key    string    `json:"api_key" jsonschema:"API key with all but the first 8 characters hidden"`
	Access KeyAccess `json:"access"  jsonschema:"read-write, read-only, or invalid if this instance rejects the key"`
}

// KeyInfo reports which instance and API key are configured, and what the key can access.
func (c *Client) KeyInfo(ctx context.Context) (*KeyInfo, error) {
	info := &KeyInfo{URL: c.baseURL.Redacted(), Key: maskKey(c.apiKey), Access: KeyInvalid}

	// Only read-write keys can list integrations, but either kind can list badges.
	for _, probe := range []struct {
		path   string
		access KeyAccess
	}{
		{"channels/", KeyReadWrite},
		{"badges/", KeyReadOnly},
	} {
		resp, err := c.send(ctx, http.MethodGet, probe.path, nil, nil)
		if err != nil {
			if apiErr, ok := errors.AsType[*APIError](err); ok && apiErr.StatusCode == http.StatusUnauthorized {
				continue
			}
			return nil, err
		}
		_ = resp.Body.Close()
		info.Access = probe.access
		break
	}
	return info, nil
}

func maskKey(key string) string {
	if len(key) <= visibleKeyLen {
		return strings.Repeat("*", len(key))
	}
	return key[:visibleKeyLen] + strings.Repeat("*", len(key)-visibleKeyLen)
}
