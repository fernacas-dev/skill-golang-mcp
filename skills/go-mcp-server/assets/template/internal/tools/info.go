package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type noInput struct{}

func (t *toolset) registerInfo(s *mcp.Server) {
	addTool(s, spec{Name: "server_info", Title: "Server info",
		Description: "Version of this MCP server and whether it runs read-only (tools that change data disabled)."},
		func(context.Context, noInput) (any, error) {
			return map[string]any{"build": t.opts.BuildInfo, "readOnly": t.opts.ReadOnly}, nil
		})
}
