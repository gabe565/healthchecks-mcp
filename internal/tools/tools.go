// Package tools registers the Healthchecks MCP tools.
package tools

import (
	"gabe565.com/healthchecks-mcp/internal/healthchecks"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Registry struct {
	server      *mcp.Server
	client      *healthchecks.Client
	allowWrites bool
}

// Register adds every tool to the server. Write tools are only added when allowWrites is set.
func Register(s *mcp.Server, client *healthchecks.Client, allowWrites bool) {
	r := &Registry{server: s, client: client, allowWrites: allowWrites}
	r.registerRead()
	r.registerWrite()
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
	t.Annotations = &mcp.ToolAnnotations{
		ReadOnlyHint:  true,
		OpenWorldHint: new(true),
	}
	mcp.AddTool(r.server, t, h)
}

// AddWrite registers a tool that changes data, if writes are allowed.
func AddWrite[In, Out any](r *Registry, t *mcp.Tool, destructive bool, h mcp.ToolHandlerFor[In, Out]) {
	if !r.allowWrites {
		return
	}
	t.Annotations = &mcp.ToolAnnotations{
		DestructiveHint: new(destructive),
		OpenWorldHint:   new(true),
	}
	mcp.AddTool(r.server, t, h)
}
