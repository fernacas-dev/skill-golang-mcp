// Package tools defines the MCP tools of the __SERVER__ server.
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"__MODULE__/internal/api"
)

// Options configures which tools are registered.
type Options struct {
	// ReadOnly skips the tools that change data.
	ReadOnly bool
	// BuildInfo identifies the server build (version, commit, date) in server_info.
	BuildInfo string
}

// toolset holds what the tool handlers share.
type toolset struct {
	api  *api.Client
	opts Options
}

// Register adds every tool to the server. Each domain file has its own registerX;
// tools that change data are only registered when the server is not read-only.
func Register(s *mcp.Server, client *api.Client, opts Options) {
	t := &toolset{api: client, opts: opts}
	t.registerInfo(s)
	t.registerItems(s)
	if !opts.ReadOnly {
		t.registerItemWrites(s)
	}
}
