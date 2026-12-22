package tools

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"gabe565.com/healthchecks-mcp/internal/healthchecks"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testUUID   = "31365bce-8da9-4729-8ff3-aaa71d56b712"
	createTool = "healthchecks_create_check"
)

// newSession connects an MCP client to the tools, with h acting as the Healthchecks API.
func newSession(t *testing.T, allowWrites bool, h http.HandlerFunc, denied ...string) *mcp.ClientSession {
	t.Helper()
	api := httptest.NewServer(h)
	t.Cleanup(api.Close)
	client, err := healthchecks.New(api.URL, "key")
	require.NoError(t, err)

	s := mcp.NewServer(&mcp.Implementation{Name: "test"}, nil)
	require.NoError(t, Register(s, client, allowWrites, denied))

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	_, err = s.Connect(t.Context(), serverTransport, nil)
	require.NoError(t, err)
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(t.Context(), clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func call(t *testing.T, s *mcp.ClientSession, name, args string) (string, bool) {
	t.Helper()
	res, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: json.RawMessage(args)})
	require.NoError(t, err)
	require.NotEmpty(t, res.Content)
	text, ok := res.Content[0].(*mcp.TextContent)
	require.True(t, ok)
	return text.Text, res.IsError
}

func TestRegister(t *testing.T) {
	const deleteTool = "healthchecks_delete_check"
	list := func(allowWrites bool, denied ...string) map[string]*mcp.Tool {
		res, err := newSession(t, allowWrites, nil, denied...).ListTools(t.Context(), nil)
		require.NoError(t, err)
		tools := make(map[string]*mcp.Tool, len(res.Tools))
		for _, tool := range res.Tools {
			tools[tool.Name] = tool
		}
		return tools
	}

	readOnly := list(false)
	assert.Len(t, readOnly, 9)
	for name, tool := range readOnly {
		assert.True(t, tool.Annotations.ReadOnlyHint, name)
	}

	all := list(true)
	assert.Len(t, all, 14)
	assert.True(t, *all[deleteTool].Annotations.DestructiveHint)
	assert.False(t, all[deleteTool].Annotations.ReadOnlyHint)
	for name, tool := range all {
		want := name == deleteTool
		assert.Equal(t, want, tool.Meta["anthropic/requiresUserInteraction"] == true, name)
	}

	denied := list(true, " "+deleteTool, "healthchecks_get_status", "")
	assert.Len(t, denied, len(all)-2)
	assert.NotContains(t, denied, deleteTool)
	assert.Len(t, list(false, deleteTool), len(readOnly), "denying a disabled write tool is allowed")

	client, err := healthchecks.New("https://example.com", "key")
	require.NoError(t, err)
	err = Register(mcp.NewServer(&mcp.Implementation{}, nil), client, true, []string{"delete_chek"})
	require.ErrorIs(t, err, ErrUnknownTool)
}

func TestListChecks(t *testing.T) {
	s := newSession(t, false, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"checks": [
			{"name": "a", "status": "up", "desc": "long"}, {"name": "b", "status": "down"}
		]}`))
	})

	text, isErr := call(t, s, "healthchecks_list_checks", `{"statuses": ["down"]}`)
	require.False(t, isErr, text)
	assert.NotContains(t, text, `"desc"`)
	var out listChecksOut
	require.NoError(t, json.Unmarshal([]byte(text), &out))
	require.Len(t, out.Checks, 1)
	assert.Equal(t, "b", out.Checks[0].Name)

	text, isErr = call(t, s, "healthchecks_list_checks", `{"statuses": ["bogus"]}`)
	assert.True(t, isErr)
	assert.Contains(t, text, ErrInvalidStatus.Error())
}

func TestGetKeyInfo(t *testing.T) {
	s := newSession(t, true, func(http.ResponseWriter, *http.Request) {})
	text, isErr := call(t, s, "healthchecks_get_key_info", `{}`)
	require.False(t, isErr, text)
	assert.Contains(t, text, `"access":"read-write"`)
	assert.Contains(t, text, `"api_key":"***"`)
	assert.Contains(t, text, `"writes_enabled":true`)
}

func TestListPings(t *testing.T) {
	s := newSession(t, false, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"pings": [
			{"n": 3, "type": "fail", "date": "2020-06-09T14:51:06.113073+00:00", "body_url": null},
			{"n": 2, "type": "success", "date": "2020-06-09T14:51:06.113073+00:00"},
			{"n": 1, "type": "fail", "date": "2020-06-09T14:51:06.113073+00:00"}
		]}`))
	})

	text, isErr := call(t, s, "healthchecks_list_pings", `{"check": "`+testUUID+`", "type": "fail", "limit": 1}`)
	require.False(t, isErr, text)
	var out listPingsOut
	require.NoError(t, json.Unmarshal([]byte(text), &out))
	require.Len(t, out.Pings, 1)
	assert.Equal(t, 3, out.Pings[0].N)
	assert.Equal(t, 2, out.Total)
}

func TestWrites(t *testing.T) {
	tests := []struct {
		name     string
		tool     string
		args     string
		wantBody string
		wantErr  error
	}{
		{
			name:     "create assigns all integrations by default",
			tool:     createTool,
			args:     `{"name": "a", "timeout": 60}`,
			wantBody: `{"name": "a", "timeout": 60, "channels": "*"}`,
		},
		{
			name:     "create keeps explicitly empty channels",
			tool:     createTool,
			args:     `{"channels": ""}`,
			wantBody: `{"channels": ""}`,
		},
		{
			name:     "upsert leaves channels alone",
			tool:     createTool,
			args:     `{"name": "a", "unique": ["name"]}`,
			wantBody: `{"name": "a", "unique": ["name"]}`,
		},
		{
			name:    "create with timeout and schedule",
			tool:    createTool,
			args:    `{"timeout": 60, "schedule": "* * * * *"}`,
			wantErr: ErrTimeoutAndSchedule,
		},
		{
			name:     "update only sends given fields",
			tool:     "healthchecks_update_check",
			args:     `{"check": "` + testUUID + `", "desc": "", "manual_resume": false}`,
			wantBody: `{"desc": "", "manual_resume": false}`,
		},
		{
			name:    "update with no fields",
			tool:    "healthchecks_update_check",
			args:    `{"check": "` + testUUID + `"}`,
			wantErr: ErrNothingToUpdate,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			s := newSession(t, true, func(w http.ResponseWriter, r *http.Request) {
				b, _ := io.ReadAll(r.Body)
				got = string(b)
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"uuid": "` + testUUID + `"}`))
			})

			text, isErr := call(t, s, tt.tool, tt.args)
			if tt.wantErr != nil {
				assert.True(t, isErr)
				assert.Contains(t, text, tt.wantErr.Error())
				assert.Empty(t, got)
				return
			}
			require.False(t, isErr, text)
			assert.JSONEq(t, tt.wantBody, got)
		})
	}
}

func TestParseRange(t *testing.T) {
	start, end, err := parseRange("2026-01-01T00:00:00Z", "")
	require.NoError(t, err)
	assert.Equal(t, 2026, start.Year())
	assert.True(t, end.IsZero())

	_, _, err = parseRange("2026-01-02T00:00:00Z", "2026-01-01T00:00:00Z")
	require.ErrorIs(t, err, ErrInvalidRange)

	_, _, err = parseRange("2026-01-02", "")
	require.Error(t, err)
}
