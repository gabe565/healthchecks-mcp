package healthchecks

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Flip is a change of a check's status.
type Flip struct {
	Timestamp time.Time `json:"timestamp"`
	Up        int       `json:"up"        jsonschema:"1 if the check went up, 0 if it changed to any other status, including paused or new"`
}

type ListFlipsOptions struct {
	Seconds int
	Start   time.Time
	End     time.Time
}

// ListFlips returns the status changes of a check by its UUID or unique key.
func (c *Client) ListFlips(ctx context.Context, id string, opts ListFlipsOptions) ([]Flip, error) {
	if err := validateCheckID(id); err != nil {
		return nil, err
	}
	query := make(url.Values)
	if opts.Seconds != 0 {
		query.Set("seconds", strconv.Itoa(opts.Seconds))
	}
	if !opts.Start.IsZero() {
		query.Set("start", strconv.FormatInt(opts.Start.Unix(), 10))
	}
	if !opts.End.IsZero() {
		query.Set("end", strconv.FormatInt(opts.End.Unix(), 10))
	}
	// The API docs show a bare array, but the response is actually an object.
	var out struct {
		Flips []Flip `json:"flips"`
	}
	_, err := c.do(ctx, http.MethodGet, "checks/"+id+"/flips/", query, nil, &out)
	return out.Flips, err
}
