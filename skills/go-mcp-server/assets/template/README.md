# __NAME__

MCP server (stdio) for __DESC__, written in Go with the official
[MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk).

## Configuration

| Variable | Meaning |
|---|---|
| `__ENV___TOKEN` | API token, with or without `Bearer ` (required) |
| `__ENV___API_BASE` | API base URL (optional) |
| `__ENV___READ_ONLY` | `1` registers only the tools that do not change data |

## Build and register

```bash
make check build      # lint, tests, ./__NAME__
make install          # registers it in Claude Code (asks for the token)
```

Other MCP clients:

```json
{ "mcpServers": { "__SERVER__": {
    "command": "/absolute/path/to/__NAME__",
    "env": { "__ENV___TOKEN": "<token>" } } } }
```

## Tools

| Tool | Changes data | What it does |
|---|---|---|
| `server_info` | no | Build and read-only mode |
| `list_items` | no | Lists items |
| `get_item` | no | One item with its comments |
| `create_item` | yes (preview → confirm) | Creates an item |

Tools that change data work in two steps: without `previewId` they return a preview
and a `previewId`; called again with the same arguments and that `previewId` they act.

## Layout

```
cmd/__NAME__/main.go      env config, logging to stderr, --version, stdio transport
internal/api/             HTTP client: auth, concurrency limit, read retries, errors
internal/tools/           one file per domain; server.go registers them all
scripts/                  release.sh (multi-platform packages), install.sh
```

## Release

Bump `VERSION`, commit, then `make release` → `release/`.
