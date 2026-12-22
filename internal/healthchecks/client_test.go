package healthchecks

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testUUID      = "31365bce-8da9-4729-8ff3-aaa71d56b712"
	testUniqueKey = "a6c7b0a8a66bed0df66abfdab3c77736861703ee"
)

func newTestClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c, err := New(srv.URL+"/sub/", "test-key")
	require.NoError(t, err)
	return c
}

func TestNew_invalidURL(t *testing.T) {
	for _, u := range []string{"", "healthchecks.io", "localhost:8000", "ftp://example.com"} {
		_, err := New(u, "key")
		require.ErrorIs(t, err, ErrInvalidURL, u)
	}
}

func TestNew_baseURL(t *testing.T) {
	const host = "https://example.com"
	tests := []struct{ path, wantPrefix string }{
		{"", ""},
		{"/", ""},
		{"/api/v3/", ""},
		{"/sub/api/v1", "/sub"},
		{"/api/v3/hc", "/api/v3/hc"},
	}
	for _, tt := range tests {
		c, err := New(host+tt.path, "key")
		require.NoError(t, err)
		assert.Equal(t, host+tt.wantPrefix+"/api/v3", c.baseURL.String(), tt.path)
	}
}

func TestClient_ListChecks(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/sub/api/v3/checks/", r.URL.Path)
		assert.Equal(t, []string{"a", "b"}, r.URL.Query()["tag"])
		assert.Equal(t, "backups", r.URL.Query().Get("slug"))
		assert.Equal(t, "test-key", r.Header.Get("X-Api-Key"))
		_, _ = w.Write([]byte(`{"checks": [
			{"uuid": "` + testUUID + `", "status": "up", "last_ping": "2020-03-24T14:02:03+00:00", "timeout": 3600},
			{"unique_key": "` + testUniqueKey + `", "status": "down", "next_ping": null, "schedule": "15 5 * * *", "tz": "UTC"}
		]}`))
	})

	checks, err := c.ListChecks(t.Context(), ListChecksOptions{Slug: "backups", Tags: []string{"a", "b"}})
	require.NoError(t, err)
	require.Len(t, checks, 2)
	assert.Equal(t, 3600, *checks[0].Timeout)
	assert.Equal(t, 2020, checks[0].LastPing.Year())
	assert.Nil(t, checks[1].Timeout)
	assert.Nil(t, checks[1].NextPing)
	assert.Equal(t, testUniqueKey, checks[1].UniqueKey)
}

func TestClient_ListFlips(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/sub/api/v3/checks/"+testUniqueKey+"/flips/", r.URL.Path)
		assert.Equal(t, "end=200&start=100", r.URL.RawQuery)
		_, _ = w.Write([]byte(`{"flips": [{"timestamp": "2020-03-23T10:18:23+00:00", "up": 1}]}`))
	})

	flips, err := c.ListFlips(t.Context(), testUniqueKey, ListFlipsOptions{
		Start: time.Unix(100, 0), End: time.Unix(200, 0),
	})
	require.NoError(t, err)
	require.Len(t, flips, 1)
	assert.Equal(t, 1, flips[0].Up)
}

func TestClient_GetPingBody(t *testing.T) {
	body := "failed\xff"
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/sub/api/v3/checks/"+testUUID+"/pings/3/body", r.URL.Path)
		_, _ = w.Write([]byte(body))
	})

	got, err := c.GetPingBody(t.Context(), testUUID, 3)
	require.NoError(t, err)
	assert.Equal(t, &PingBody{Body: "failed\uFFFD"}, got)

	body = strings.Repeat("a", maxPingBody+1)
	got, err = c.GetPingBody(t.Context(), testUUID, 3)
	require.NoError(t, err)
	assert.Len(t, got.Body, maxPingBody)
	assert.True(t, got.Truncated)
}

func TestClient_invalidIDs(t *testing.T) {
	c := newTestClient(t, func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request to %s", r.URL)
	})

	for _, id := range []string{"", "..", "../channels/", "{" + testUUID + "}", strings.Repeat("z", uniqueKeyLen)} {
		_, err := c.GetCheck(t.Context(), id)
		require.ErrorIs(t, err, ErrInvalidCheckID, id)
		_, err = c.DeleteCheck(t.Context(), id)
		require.ErrorIs(t, err, ErrInvalidUUID, id)
	}
	_, err := c.PauseCheck(t.Context(), testUniqueKey)
	require.ErrorIs(t, err, ErrInvalidUUID)
}

func TestClient_errors(t *testing.T) {
	t.Run("json", func(t *testing.T) {
		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error": "wrong api key"}`))
		})
		_, err := c.ListIntegrations(t.Context())
		require.ErrorContains(t, err, "wrong api key")
		require.ErrorContains(t, err, "read-write key")
	})

	t.Run("redirect does not leak the API key", func(t *testing.T) {
		other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Error("redirect was followed")
		}))
		defer other.Close()
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, other.URL, http.StatusFound)
		})
		_, err := c.ListChecks(t.Context(), ListChecksOptions{})
		require.ErrorContains(t, err, other.URL)
	})
}
