package healthchecks

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

type Status string

const (
	StatusNew    Status = "new"
	StatusUp     Status = "up"
	StatusGrace  Status = "grace"
	StatusDown   Status = "down"
	StatusPaused Status = "paused"
)

// CheckSummary has the fields needed to identify a check and see how it is doing.
type CheckSummary struct {
	UUID      string     `json:"uuid,omitempty"       jsonschema:"check id; omitted when using a read-only API key"`
	UniqueKey string     `json:"unique_key,omitempty" jsonschema:"check id used in place of uuid when using a read-only API key"`
	Name      string     `json:"name"`
	Slug      string     `json:"slug"`
	Tags      string     `json:"tags"                 jsonschema:"space-delimited tags"`
	Status    Status     `json:"status"               jsonschema:"one of new, up, grace, down, paused"`
	Started   bool       `json:"started"              jsonschema:"whether a run is currently in progress"`
	LastPing  *time.Time `json:"last_ping"`
	NextPing  *time.Time `json:"next_ping"            jsonschema:"when the next ping is expected"`
	Timeout   *int       `json:"timeout,omitempty"    jsonschema:"expected period in seconds; only set for simple checks"`
	Schedule  string     `json:"schedule,omitempty"   jsonschema:"cron or OnCalendar expression; only set for scheduled checks"`
	TZ        string     `json:"tz,omitempty"         jsonschema:"time zone of the schedule"`
	Grace     int        `json:"grace"                jsonschema:"grace period in seconds"`
}

type Check struct {
	CheckSummary

	Desc              string  `json:"desc"`
	NPings            int     `json:"n_pings"                 jsonschema:"total pings received"`
	LastDuration      *int    `json:"last_duration,omitempty" jsonschema:"duration of the last run in seconds"`
	ManualResume      bool    `json:"manual_resume"`
	Methods           string  `json:"methods"`
	StartKeywords     string  `json:"start_kw"`
	SuccessKeywords   string  `json:"success_kw"`
	FailureKeywords   string  `json:"failure_kw"`
	FilterSubject     bool    `json:"filter_subject"`
	FilterBody        bool    `json:"filter_body"`
	FilterHTTPBody    bool    `json:"filter_http_body"`
	FilterDefaultFail bool    `json:"filter_default_fail"`
	Channels          *string `json:"channels,omitempty"      jsonschema:"comma-separated ids of notified integrations; empty if none, and omitted when using a read-only API key"`
	PingURL           string  `json:"ping_url,omitempty"      jsonschema:"URL that the monitored job should ping"`
	BadgeURL          string  `json:"badge_url,omitempty"`
}

// CheckParams are the settings of a check. Fields left nil use the default when creating a check,
// and are left unchanged when updating one.
type CheckParams struct {
	Name              *string `json:"name,omitempty"                jsonschema:"check name, up to 100 characters"`
	Slug              *string `json:"slug,omitempty"                jsonschema:"slug for ping URLs; only a-z, 0-9, hyphens and underscores. It is not generated from the name"`
	Tags              *string `json:"tags,omitempty"                jsonschema:"space-delimited tags"`
	Desc              *string `json:"desc,omitempty"                jsonschema:"description"`
	Timeout           *int    `json:"timeout,omitempty"             jsonschema:"expected period between pings in seconds, 60 to 31536000. Can't be combined with schedule"`
	Schedule          *string `json:"schedule,omitempty"            jsonschema:"cron or systemd OnCalendar expression. Can't be combined with timeout"`
	TZ                *string `json:"tz,omitempty"                  jsonschema:"IANA time zone of the schedule, e.g. America/Chicago"`
	Grace             *int    `json:"grace,omitempty"               jsonschema:"how long to wait after a missed ping before alerting, in seconds, 60 to 31536000"`
	ManualResume      *bool   `json:"manual_resume,omitempty"       jsonschema:"ignore pings while paused instead of resuming automatically"`
	Methods           *string `json:"methods,omitempty"             jsonschema:"allowed ping methods: POST, or empty to allow HEAD, GET and POST"`
	Channels          *string `json:"channels,omitempty"            jsonschema:"integrations to notify, as comma-separated ids or exact names from healthchecks_list_integrations. * assigns all and an empty string assigns none"`
	StartKeywords     *string `json:"start_kw,omitempty"            jsonschema:"comma-separated, case-sensitive keywords that mark a ping as a start signal"`
	SuccessKeywords   *string `json:"success_kw,omitempty"          jsonschema:"comma-separated, case-sensitive keywords that mark a ping as a success"`
	FailureKeywords   *string `json:"failure_kw,omitempty"          jsonschema:"comma-separated, case-sensitive keywords that mark a ping as a failure"`
	FilterSubject     *bool   `json:"filter_subject,omitempty"      jsonschema:"look for keywords in email subjects"`
	FilterBody        *bool   `json:"filter_body,omitempty"         jsonschema:"look for keywords in email bodies"`
	FilterHTTPBody    *bool   `json:"filter_http_body,omitempty"    jsonschema:"look for keywords in HTTP request bodies"`
	FilterDefaultFail *bool   `json:"filter_default_fail,omitempty" jsonschema:"when filtering is on and no keyword matches, treat the ping as a failure instead of ignoring it"`
}

type CreateCheckRequest struct {
	CheckParams

	Unique []string `json:"unique,omitempty" jsonschema:"update the existing check that matches on these fields, if any, instead of creating another: name, slug, tags, timeout, grace"`
}

type ListChecksOptions struct {
	Slug string
	// Tags only returns checks that have every tag.
	Tags []string
}

func (c *Client) ListChecks(ctx context.Context, opts ListChecksOptions) ([]Check, error) {
	query := url.Values{"tag": opts.Tags}
	if opts.Slug != "" {
		query.Set("slug", opts.Slug)
	}
	var out struct {
		Checks []Check `json:"checks"`
	}
	_, err := c.do(ctx, http.MethodGet, "checks/", query, nil, &out)
	return out.Checks, err
}

// GetCheck fetches a check by its UUID or unique key.
func (c *Client) GetCheck(ctx context.Context, id string) (*Check, error) {
	if err := validateCheckID(id); err != nil {
		return nil, err
	}
	return c.check(ctx, http.MethodGet, "checks/"+id, nil)
}

// CreateCheck reports whether a check was created. It is false when an existing check matched
// req.Unique and was updated.
func (c *Client) CreateCheck(ctx context.Context, req CreateCheckRequest) (*Check, bool, error) {
	var out Check
	status, err := c.do(ctx, http.MethodPost, "checks/", nil, req, &out)
	if err != nil {
		return nil, false, err
	}
	return &out, status == http.StatusCreated, nil
}

func (c *Client) UpdateCheck(ctx context.Context, id string, params CheckParams) (*Check, error) {
	if err := validateUUID(id); err != nil {
		return nil, err
	}
	return c.check(ctx, http.MethodPost, "checks/"+id, params)
}

func (c *Client) PauseCheck(ctx context.Context, id string) (*Check, error) {
	if err := validateUUID(id); err != nil {
		return nil, err
	}
	return c.check(ctx, http.MethodPost, "checks/"+id+"/pause", nil)
}

func (c *Client) ResumeCheck(ctx context.Context, id string) (*Check, error) {
	if err := validateUUID(id); err != nil {
		return nil, err
	}
	return c.check(ctx, http.MethodPost, "checks/"+id+"/resume", nil)
}

// DeleteCheck permanently deletes a check and returns the deleted check.
func (c *Client) DeleteCheck(ctx context.Context, id string) (*Check, error) {
	if err := validateUUID(id); err != nil {
		return nil, err
	}
	return c.check(ctx, http.MethodDelete, "checks/"+id, nil)
}

func (c *Client) check(ctx context.Context, method, path string, in any) (*Check, error) {
	var out Check
	if _, err := c.do(ctx, method, path, nil, in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
