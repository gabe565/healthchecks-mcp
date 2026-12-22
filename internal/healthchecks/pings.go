package healthchecks

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// maxPingBody is well above the default PING_BODY_LIMIT of 10 kB, which self-hosted instances can raise.
const maxPingBody = 64 * 1024

type Ping struct {
	N          int       `json:"n"                     jsonschema:"ping number, used by healthchecks_get_ping_body"`
	Type       string    `json:"type"                  jsonschema:"kind of signal, e.g. success, start, fail, log or ign (ignored)"`
	Date       time.Time `json:"date"`
	Scheme     string    `json:"scheme"`
	RemoteAddr *string   `json:"remote_addr,omitempty"`
	Method     *string   `json:"method,omitempty"`
	UserAgent  *string   `json:"ua,omitempty"          jsonschema:"user agent"`
	RunID      *string   `json:"rid,omitempty"         jsonschema:"run id that links a start ping to its result"`
	Duration   *float64  `json:"duration,omitempty"    jsonschema:"seconds since the matching start ping"`
	BodyURL    *string   `json:"body_url,omitempty"    jsonschema:"set when the ping has a logged body"`
}

type PingBody struct {
	Body      string `json:"body"`
	Truncated bool   `json:"truncated" jsonschema:"whether the end of the body was cut off"`
}

// ListPings returns the logged pings of a check, newest first.
func (c *Client) ListPings(ctx context.Context, id string) ([]Ping, error) {
	if err := validateUUID(id); err != nil {
		return nil, err
	}
	var out struct {
		Pings []Ping `json:"pings"`
	}
	_, err := c.do(ctx, http.MethodGet, "checks/"+id+"/pings/", nil, nil, &out)
	return out.Pings, err
}

func (c *Client) GetPingBody(ctx context.Context, id string, n int) (*PingBody, error) {
	if err := validateUUID(id); err != nil {
		return nil, err
	}
	resp, err := c.send(ctx, http.MethodGet, "checks/"+id+"/pings/"+strconv.Itoa(n)+"/body", nil, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	b, err := io.ReadAll(io.LimitReader(resp.Body, maxPingBody+1))
	if err != nil {
		return nil, err
	}
	truncated := len(b) > maxPingBody
	if truncated {
		b = b[:maxPingBody]
	}
	return &PingBody{Body: strings.ToValidUTF8(string(b), "\uFFFD"), Truncated: truncated}, nil
}
