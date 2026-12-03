# __NAME__

MCP server (stdio, Go, official go-sdk) for __DESC__. Scaffolded from the go-mcp-server
skill; if that skill is available, use it for any change to tools, the API client,
tests or releases.

## Commands

- `make check` — go vet, gofmt check, staticcheck (if installed), `go test -race`. Run before every commit.
- `make build` — `./__NAME__` with version info; `./__NAME__ --version` to verify.
- `make release` — packages into `release/`; bump `VERSION` first.

## Layout

- `cmd/__NAME__/main.go` — config from env (`__ENV___TOKEN`, `__ENV___API_BASE`, `__ENV___READ_ONLY`), stdio transport. Keep it thin.
- `internal/api/` — the only code that does HTTP. Reads: `Get`/`Query` (retried). Writes: `Write` (never retried).
- `internal/tools/` — one file per domain with its `registerX`, called from `Register` in `server.go`.

## Rules

- stdout is the JSON-RPC channel: log only to stderr, never `fmt.Print*` outside `--version`.
- Register tools with `addTool` and a `spec`; set `Write: true` on anything that changes data.
- Every input field has a `json` tag (`omitempty` when optional) and a `jsonschema` description.
- Tools that change data: preview → confirm with `previewId` (see `items_write.go`), registered
  only inside `if !opts.ReadOnly`, covered by an end-to-end test in `e2e_test.go` proving that
  the preview writes nothing, a stale `previewId` is rejected and the confirmed call writes once.
- Handler errors are returned as errors (they become `IsError` results the model can read);
  write them as instructions for what to do next.
- Never log, return or put in a URL the token.
- Keep the README tool table in sync with `Register`.
