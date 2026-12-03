# go-mcp — Claude Code plugin

A skill for building [MCP](https://modelcontextprotocol.io) servers in Go with the
official [go-sdk](https://github.com/modelcontextprotocol/go-sdk), distilled from a
production server (NTSprint MCP).

When you ask Claude Code to create, extend, test or review a Go MCP server, the
`go-mcp-server` skill gives it:

- **A template that compiles and passes its tests** — scaffolded with
  `scripts/scaffold.sh`: thin `main`, an API client package, a `tools` package with one
  file per domain, end-to-end tests over in-memory transports, Makefile, multi-platform
  release script and a Claude Code install script.
- **Design rules for tools** — names, descriptions and input schemas written for the model.
- **Safety rules** — preview → confirm for anything that changes data, read-only mode,
  no retried writes, guarded passthrough tools, secret handling.

## Install

```bash
/plugin marketplace add <git URL or local path of this repository>
/plugin install go-mcp@go-mcp-marketplace
```

Then just ask, e.g. *"Create an MCP server in Go for our ticketing API"*.

## Contents

```
.claude-plugin/plugin.json, marketplace.json
skills/go-mcp-server/
  SKILL.md                 workflow, key rules, review checklist
  references/              architecture, tool-design, safety, testing, distribution
  scripts/scaffold.sh      creates a new project from the template
  assets/template/         the project template (placeholders __MODULE__, __NAME__, …)
```

## Updating the template

Scaffold a throwaway project and make sure it still passes:

```bash
skills/go-mcp-server/scripts/scaffold.sh --dir /tmp/t --module example.com/t \
  --name t-mcp --server t --env T --desc "a test API" && (cd /tmp/t && make check build)
```
