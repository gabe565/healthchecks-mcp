// Package tools registers the Healthchecks MCP tools.
package tools

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"gabe565.com/healthchecks-mcp/internal/healthchecks"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Registry struct {
	server      *mcp.Server
	client      *healthchecks.Client
	allowWrites bool
	denied      []string
	names       []string
}

var ErrUnknownTool = errors.New("unknown tool")

// Register adds every tool that isn't in denied to the server. Write tools are only added when
// allowWrites is set.
func Register(s *mcp.Server, client *healthchecks.Client, allowWrites bool, denied []string) error {
	r := &Registry{server: s, client: client, allowWrites: allowWrites}
	for _, name := range denied {
		if name = strings.TrimSpace(name); name != "" {
			r.denied = append(r.denied, name)
		}
	}
	r.registerRead()
	r.registerWrite()

	// A typo would otherwise leave a tool available that was meant to be hidden.
	for _, name := range r.denied {
		if !slices.Contains(r.names, name) {
			return fmt.Errorf("%w %q, must be one of: %s", ErrUnknownTool, name, strings.Join(r.names, ", "))
		}
	}
	return nil
}

// allowed records that a tool exists, and reports whether it isn't denied.
func (r *Registry) allowed(name string) bool {
	r.names = append(r.names, name)
	return !slices.Contains(r.denied, name)
}

// requireApproval makes Claude Code ask the user before every call, even if they allowed the tool.
// DestructiveHint is only informational, so it can't be relied on for this.
//
// See https://code.claude.com/docs/en/mcp#require-approval-for-a-specific-tool.
func requireApproval() mcp.Meta {
	return mcp.Meta{"anthropic/requiresUserInteraction": true}
}

// AddRead registers a tool that only reads data.
func AddRead[In, Out any](r *Registry, t *mcp.Tool, h mcp.ToolHandlerFor[In, Out]) {
	if !r.allowed(t.Name) {
		return
	}
	t.Annotations = &mcp.ToolAnnotations{
		ReadOnlyHint:  true,
		OpenWorldHint: new(true),
	}
	mcp.AddTool(r.server, t, h)
}

// AddWrite registers a tool that changes data, if writes are allowed.
func AddWrite[In, Out any](r *Registry, t *mcp.Tool, destructive bool, h mcp.ToolHandlerFor[In, Out]) {
	if !r.allowed(t.Name) || !r.allowWrites {
		return
	}
	t.Annotations = &mcp.ToolAnnotations{
		DestructiveHint: new(destructive),
		OpenWorldHint:   new(true),
	}
	mcp.AddTool(r.server, t, h)
}
