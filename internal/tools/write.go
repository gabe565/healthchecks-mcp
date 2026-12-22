package tools

import (
	"context"
	"errors"

	"gabe565.com/healthchecks-mcp/internal/healthchecks"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var (
	ErrTimeoutAndSchedule = errors.New("timeout and schedule can't be combined")
	ErrNothingToUpdate    = errors.New("no settings to update were given")
)

type createCheckOut struct {
	Created bool                `json:"created" jsonschema:"false if an existing check matched unique and was updated instead"`
	Check   *healthchecks.Check `json:"check"`
}

type updateCheckIn struct {
	checkIn
	healthchecks.CheckParams
}

func (r *Registry) registerWrite() {
	AddWrite(r, &mcp.Tool{
		Name: "healthchecks_create_check",
		Description: "Create a check, and get the URL its job should ping. Set timeout for a job that runs at a " +
			"regular interval, or schedule and tz for a cron or OnCalendar job. All integrations are notified " +
			"unless channels is set. If unique is set, a matching check is updated instead, and channels isn't " +
			"defaulted, so set it if the check may be new.",
	}, true, r.createCheck)

	AddWrite(r, &mcp.Tool{
		Name: "healthchecks_update_check",
		Description: "Change settings of a check. Settings that aren't given stay the same. tags and channels replace " +
			"the current values instead of adding to them.",
	}, true, r.updateCheck)

	AddWrite(r, &mcp.Tool{
		Name: "healthchecks_pause_check",
		Description: "Pause a check. It won't alert until it is resumed, or until its next ping if manual_resume " +
			"is off.",
	}, false, r.checkAction(r.client.PauseCheck))

	AddWrite(r, &mcp.Tool{
		Name:        "healthchecks_resume_check",
		Description: "Resume a paused check. Its status becomes new until its next ping. Fails if it isn't paused.",
	}, false, r.checkAction(r.client.ResumeCheck))

	AddWrite(r, &mcp.Tool{
		Meta: requireApproval(),
		Name: "healthchecks_delete_check",
		Description: "Permanently delete a check, along with its history and ping URL. This can't be undone, so " +
			"confirm with the user first. To stop alerts temporarily, use healthchecks_pause_check.",
	}, true, r.checkAction(r.client.DeleteCheck))
}

func (r *Registry) createCheck(
	ctx context.Context, _ *mcp.CallToolRequest, in healthchecks.CreateCheckRequest,
) (*mcp.CallToolResult, *createCheckOut, error) {
	if in.Timeout != nil && in.Schedule != nil {
		return nil, nil, ErrTimeoutAndSchedule
	}
	// The API assigns no integrations by default, so the check would never alert anyone.
	// With unique, a default could overwrite the integrations of an existing check.
	if in.Channels == nil && len(in.Unique) == 0 {
		in.Channels = new("*")
	}
	check, created, err := r.client.CreateCheck(ctx, in)
	if err != nil {
		return nil, nil, err
	}
	return nil, &createCheckOut{Created: created, Check: check}, nil
}

func (r *Registry) updateCheck(
	ctx context.Context, _ *mcp.CallToolRequest, in updateCheckIn,
) (*mcp.CallToolResult, *healthchecks.Check, error) {
	switch {
	case in.CheckParams == healthchecks.CheckParams{}:
		return nil, nil, ErrNothingToUpdate
	case in.Timeout != nil && in.Schedule != nil:
		return nil, nil, ErrTimeoutAndSchedule
	}
	out, err := r.client.UpdateCheck(ctx, in.Check, in.CheckParams)
	return nil, out, err
}

func (r *Registry) checkAction(
	action func(ctx context.Context, id string) (*healthchecks.Check, error),
) mcp.ToolHandlerFor[checkIn, *healthchecks.Check] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in checkIn) (*mcp.CallToolResult, *healthchecks.Check, error) {
		out, err := action(ctx, in.Check)
		return nil, out, err
	}
}
