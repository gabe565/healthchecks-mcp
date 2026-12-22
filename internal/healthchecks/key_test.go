package healthchecks

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_KeyInfo(t *testing.T) {
	tests := []struct {
		name     string
		channels int
		badges   int
		want     KeyAccess
		wantErr  bool
	}{
		{"read-write", http.StatusOK, http.StatusOK, KeyReadWrite, false},
		{"read-only", http.StatusUnauthorized, http.StatusOK, KeyReadOnly, false},
		{"invalid", http.StatusUnauthorized, http.StatusUnauthorized, KeyInvalid, false},
		{"server error", http.StatusInternalServerError, http.StatusOK, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, "/channels/") {
					w.WriteHeader(tt.channels)
				} else {
					w.WriteHeader(tt.badges)
				}
			})
			info, err := c.KeyInfo(t.Context())
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, &KeyInfo{URL: c.baseURL.String(), Key: "********", Access: tt.want}, info)
		})
	}
}

func TestMaskKey(t *testing.T) {
	assert.Empty(t, maskKey(""))
	assert.Equal(t, strings.Repeat("*", 8), maskKey("12345678"))
	assert.Equal(t, "hcw_abcd"+strings.Repeat("*", 24), maskKey("hcw_abcd"+strings.Repeat("x", 24)))
}
