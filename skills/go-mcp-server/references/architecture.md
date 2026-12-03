# Architecture

The layout separates three concerns so each can change without touching the others:
how the process starts (`cmd`), how the backend is reached (`internal/api`), and what
the model sees (`internal/tools`).

```
cmd/<name>/main.go
internal/api/        client.go, models.go (typed responses), token.go (claims, optional)
internal/tools/      server.go, helpers.go, one file per domain, e2e_test.go, tools_test.go
internal/format/     optional: pure helpers (dates, durations, HTML→text) with unit tests
internal/guard/      optional: allow/deny rules for a generic passthrough tool
scripts/             release.sh, install.sh
ENDPOINTS.md         optional: the API contract, when it was reverse-engineered
```

`internal/` keeps everything private to the module: the binary is the product, not a library.

## main.go — keep it thin

Its only jobs: read configuration from the environment, build the API client, build
the `mcp.Server`, call `tools.Register`, and run the transport until SIGINT/SIGTERM.

- `log.SetOutput(os.Stderr)` first. With the stdio transport, stdout *is* the protocol.
- `--version` / `-v` prints `name version (commit, built date, os/arch)`. The values
  come from `-ldflags "-X main.version=…"`, so a user can always tell which build they run.
- Missing required config → exit with a clear message. A token that is present but
  looks wrong or expired → **warn and start anyway**: the client can then return the
  explanation from every tool call, which the user sees in the chat. A server that
  exits at startup only shows "failed to connect".
- Config is environment variables, `<PREFIX>_TOKEN`, `<PREFIX>_API_BASE`,
  `<PREFIX>_READ_ONLY`. MCP clients pass env per server, so no config files are needed.

## internal/api — one client, safe by construction

- **Read vs write in the method name.** `Get`/`Query` may be retried on network errors
  and 5xx with exponential backoff; `Write` never is. Tool code cannot retry a write by
  accident because there is no option to.
- **Concurrency limit** (a semaphore channel, 4 by default). Tools fan out with
  `gather`, and many backends answer 500 to bursts.
- **Base-URL confinement.** `resolve` joins the path to the base and rejects anything
  that ends outside it (`../`, absolute URLs). This matters as soon as any part of a
  path comes from tool arguments.
- **Typed errors.** `APIError{Status, Path, Body}`; a 401 gets a human message
  ("token invalid or expired…") because that is what users hit most.
- **Envelope unwrap** in one place, so tools see the payload.
- **`GetAs[T]`** decodes into typed models when a tool needs to compute with the data
  (totals, filtering). When a tool only relays data, return the `any` as is: the model
  reads JSON fine, and typed structs silently drop fields the API adds later.

## internal/tools — what the model sees

- `server.go`: `Options` (ReadOnly, BuildInfo, anything else from main) and `Register`,
  which calls one `registerX` per domain and registers write tools only when not
  read-only. Handlers are methods on a `toolset` struct holding the client and options —
  no globals, so tests can build as many servers as they want.
- `helpers.go`: `addTool[In]` wraps `mcp.AddTool`:
  - the input schema is inferred from `In` (`json` names, `omitempty` → optional,
    `jsonschema:"…"` → description);
  - annotations come from `spec.Write` (`ReadOnlyHint`, `DestructiveHint`, `OpenWorldHint`);
  - the handler returns `(any, error)`; data is pretty-printed JSON without HTML
    escaping, errors become `IsError` results with the error text.
  Also `gather` (parallel GETs, partial failures in place), `previewID`, and small
  pointer/clamp helpers for optional inputs (`*int` distinguishes "absent" from 0).
- One file per domain, each starting with its input structs, then `registerX`, then
  the handlers. Keep the domain logic (validation, payload building) in plain functions
  so it can be unit-tested without the protocol.

## Beyond the template

- **Structured output.** `mcp.AddTool` with a concrete `Out` type (instead of `any`)
  makes the SDK infer an output schema and return `structuredContent`. Worth it when
  clients consume the result programmatically; plain JSON text is enough for chat.
- **HTTP transport** (remote/multi-user servers):
  `http.Handle("/mcp", mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, nil))`.
  Then auth is per request: use `github.com/modelcontextprotocol/go-sdk/auth`
  (`auth.RequireBearerToken(verifier, opts)` middleware) and take the user's identity
  from the request instead of a single env token. Keep stdio as the default for
  personal tools — no ports, no auth server.
- **Resources** (`server.AddResource` / `AddResourceTemplate`, handler
  `func(ctx, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error)`) for
  documents the client should be able to attach; **prompts** (`server.AddPrompt`) for
  reusable workflows. Most API wrappers only need tools.
- **Generic passthrough** (`api_get` taking a path): useful for exploration, but only
  behind a guard — see `safety.md`.
