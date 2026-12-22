package tools

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"gabe565.com/healthchecks-mcp/internal/healthchecks"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const defaultLimit = 50

var (
	ErrInvalidStatus = errors.New("status must be one of new, up, grace, down, paused")
	ErrInvalidRange  = errors.New("start is after end")
)

type checkIn struct {
	Check string `json:"check" jsonschema:"check uuid from healthchecks_list_checks"`
}

// checkAnyIn is used by endpoints that also work with read-only API keys.
type checkAnyIn struct {
	Check string `json:"check" jsonschema:"check uuid or unique_key from healthchecks_list_checks"`
}

type listChecksIn struct {
	Tags     []string `json:"tags,omitempty"     jsonschema:"only checks that have all of these tags"`
	Slug     string   `json:"slug,omitempty"     jsonschema:"only checks with this slug"`
	Statuses []string `json:"statuses,omitempty" jsonschema:"only these statuses: new, up, grace, down, paused"`
}

type listChecksOut struct {
	Checks []healthchecks.CheckSummary `json:"checks"`
}

type listPingsIn struct {
	checkIn

	Type  string `json:"type,omitempty"  jsonschema:"only this type of ping: success, start, fail, log or ign"`
	Limit int    `json:"limit,omitempty" jsonschema:"maximum pings to return (default: 50)"`
}

type listPingsOut struct {
	Pings []healthchecks.Ping `json:"pings"`
	Total int                 `json:"total" jsonschema:"matching pings before the limit was applied"`
}

type getPingBodyIn struct {
	checkIn

	N int `json:"n" jsonschema:"ping number from healthchecks_list_pings"`
}

type listFlipsIn struct {
	checkAnyIn

	Seconds int    `json:"seconds,omitempty" jsonschema:"only flips from the last N seconds"`
	Start   string `json:"start,omitempty"   jsonschema:"only flips after this RFC 3339 time, e.g. 2026-01-31T00:00:00Z"`
	End     string `json:"end,omitempty"     jsonschema:"only flips before this RFC 3339 time"`
}

type listFlipsOut struct {
	Flips []healthchecks.Flip `json:"flips"`
}

type listIntegrationsOut struct {
	Integrations []healthchecks.Integration `json:"integrations"`
}

type listBadgesOut struct {
	Badges map[string]healthchecks.Badges `json:"badges" jsonschema:"badge URLs by tag; * covers the whole project"`
}

type getStatusOut struct {
	OK bool `json:"ok"`
}

type getKeyInfoOut struct {
	healthchecks.KeyInfo

	WritesEnabled bool `json:"writes_enabled" jsonschema:"whether this server exposes tools that change data"`
}

func (r *Registry) registerRead() {
	AddRead(r, &mcp.Tool{
		Name: "healthchecks_list_checks",
		Description: "List the project's checks with their status, schedule, and last and next ping. " +
			"Use healthchecks_get_check for a check's description and other settings.",
	}, r.listChecks)

	AddRead(r, &mcp.Tool{
		Name:        "healthchecks_get_check",
		Description: "Get every setting of a check, along with its status.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in checkAnyIn) (*mcp.CallToolResult, *healthchecks.Check, error) {
		out, err := r.client.GetCheck(ctx, in.Check)
		return nil, out, err
	})

	AddRead(r, &mcp.Tool{
		Name: "healthchecks_list_pings",
		Description: "List the pings a check received, newest first. Healthchecks only keeps the most recent " +
			"pings. Needs a read-write API key.",
	}, r.listPings)

	AddRead(r, &mcp.Tool{
		Name: "healthchecks_get_ping_body",
		Description: "Get the body logged with a ping, which is usually the job's output. Useful for finding out why " +
			"a job failed. Only pings with a body_url have one. Needs a read-write API key.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getPingBodyIn) (*mcp.CallToolResult, *healthchecks.PingBody, error) {
		out, err := r.client.GetPingBody(ctx, in.Check, in.N)
		return nil, out, err
	})

	AddRead(r, &mcp.Tool{
		Name: "healthchecks_list_flips",
		Description: "List when a check's status changed. Healthchecks keeps the current month and the two before " +
			"it. Returns all available flips unless filtered.",
	}, r.listFlips)

	AddRead(r, &mcp.Tool{
		Name: "healthchecks_list_integrations",
		Description: "List the project's integrations (notification methods), whose ids can be assigned to checks " +
			"as channels. Needs a read-write API key.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, *listIntegrationsOut, error) {
		integrations, err := r.client.ListIntegrations(ctx)
		if err != nil {
			return nil, nil, err
		}
		return nil, &listIntegrationsOut{Integrations: integrations}, nil
	})

	AddRead(r, &mcp.Tool{
		Name:        "healthchecks_list_badges",
		Description: "List status badge URLs for each tag in the project.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, *listBadgesOut, error) {
		badges, err := r.client.ListBadges(ctx)
		if err != nil {
			return nil, nil, err
		}
		return nil, &listBadgesOut{Badges: badges}, nil
	})

	AddRead(r, &mcp.Tool{
		Name: "healthchecks_get_status",
		Description: "Check that the Healthchecks instance itself is reachable and its database works. This doesn't " +
			"test the API key or report on any checks.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, *getStatusOut, error) {
		if err := r.client.CheckStatus(ctx); err != nil {
			return nil, nil, err
		}
		return nil, &getStatusOut{OK: true}, nil
	})

	AddRead(r, &mcp.Tool{
		Name: "healthchecks_get_key_info",
		Description: "Show which Healthchecks instance and masked API key this server uses, and whether the key is " +
			"read-write, read-only or invalid. Use this to find out why other tools return 401.",
	}, r.getKeyInfo)
}

func (r *Registry) getKeyInfo(
	ctx context.Context, _ *mcp.CallToolRequest, _ struct{},
) (*mcp.CallToolResult, *getKeyInfoOut, error) {
	info, err := r.client.KeyInfo(ctx)
	if err != nil {
		return nil, nil, err
	}
	return nil, &getKeyInfoOut{KeyInfo: *info, WritesEnabled: r.allowWrites}, nil
}

func (r *Registry) listChecks(
	ctx context.Context, _ *mcp.CallToolRequest, in listChecksIn,
) (*mcp.CallToolResult, *listChecksOut, error) {
	statuses, err := parseStatuses(in.Statuses)
	if err != nil {
		return nil, nil, err
	}
	checks, err := r.client.ListChecks(ctx, healthchecks.ListChecksOptions{Slug: in.Slug, Tags: in.Tags})
	if err != nil {
		return nil, nil, err
	}

	out := &listChecksOut{Checks: make([]healthchecks.CheckSummary, 0, len(checks))}
	for _, check := range checks {
		if len(statuses) == 0 || slices.Contains(statuses, check.Status) {
			out.Checks = append(out.Checks, check.CheckSummary)
		}
	}
	return nil, out, nil
}

func (r *Registry) listPings(
	ctx context.Context, _ *mcp.CallToolRequest, in listPingsIn,
) (*mcp.CallToolResult, *listPingsOut, error) {
	pings, err := r.client.ListPings(ctx, in.Check)
	if err != nil {
		return nil, nil, err
	}

	if in.Type != "" {
		pings = slices.DeleteFunc(pings, func(p healthchecks.Ping) bool { return p.Type != in.Type })
	}
	limit := in.Limit
	if limit <= 0 {
		limit = defaultLimit
	}
	return nil, &listPingsOut{Pings: pings[:min(limit, len(pings))], Total: len(pings)}, nil
}

func (r *Registry) listFlips(
	ctx context.Context, _ *mcp.CallToolRequest, in listFlipsIn,
) (*mcp.CallToolResult, *listFlipsOut, error) {
	start, end, err := parseRange(in.Start, in.End)
	if err != nil {
		return nil, nil, err
	}
	flips, err := r.client.ListFlips(ctx, in.Check, healthchecks.ListFlipsOptions{
		Seconds: in.Seconds, Start: start, End: end,
	})
	if err != nil {
		return nil, nil, err
	}
	return nil, &listFlipsOut{Flips: flips}, nil
}

func parseStatuses(vals []string) ([]healthchecks.Status, error) {
	statuses := make([]healthchecks.Status, 0, len(vals))
	for _, v := range vals {
		switch s := healthchecks.Status(strings.ToLower(v)); s {
		case healthchecks.StatusNew, healthchecks.StatusUp, healthchecks.StatusGrace,
			healthchecks.StatusDown, healthchecks.StatusPaused:
			statuses = append(statuses, s)
		default:
			return nil, fmt.Errorf("%w: %q", ErrInvalidStatus, v)
		}
	}
	return statuses, nil
}

func parseRange(start, end string) (time.Time, time.Time, error) {
	parse := func(name, s string) (time.Time, error) {
		if s == "" {
			return time.Time{}, nil
		}
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			return time.Time{}, fmt.Errorf("%s must be an RFC 3339 time: %w", name, err)
		}
		return t, nil
	}
	s, err := parse("start", start)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	e, err := parse("end", end)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if !s.IsZero() && !e.IsZero() && s.After(e) {
		return time.Time{}, time.Time{}, ErrInvalidRange
	}
	return s, e, nil
}
