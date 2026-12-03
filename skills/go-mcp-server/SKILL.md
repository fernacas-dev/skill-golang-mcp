---
name: go-mcp-server
description: Build Model Context Protocol (MCP) servers in Go with the official github.com/modelcontextprotocol/go-sdk, using a proven layout (thin main, API client package, one tools file per domain), safe write tools with preview/confirm, in-memory end-to-end tests and a multi-platform release. Use this skill whenever the user wants to create, scaffold, extend, test, review or package an MCP server written in Go/Golang — including wrapping a REST/HTTP API, an internal panel or a database as MCP tools for Claude Code, Claude Desktop or other MCP clients — even if they only say "make an MCP for X" and Go is the project's language, or ask to add a tool to an existing Go MCP server.
---

# Go MCP servers

This skill packages the architecture of a Go MCP server that is in production: a stdio
server that wraps an HTTP API and exposes it as tools. It gives you a template that
compiles and passes its tests on day one, and the rules that kept that server safe and
easy for a model to use. Follow the workflow; read a reference when you reach its step.

## When the request is…

- **A new server** → follow the whole workflow below, starting with the scaffold.
- **A new tool in an existing server** → read `references/tool-design.md` (and
  `references/safety.md` if it changes data), add it to the right domain file, add an
  end-to-end test.
- **A review of a Go MCP server** → check it against the checklist at the end.
- **Something the template does not cover** (HTTP transport, resources, prompts,
  OAuth) → `references/architecture.md` has notes on each.

## Workflow for a new server

### 1. Understand the API before writing code

Find out, from the user or from docs/HAR files/the frontend they give you:
how it authenticates, its base URL, whether responses come in an envelope
(`{"data": …}`, `{"result": …, "statusCode": …}`), and which endpoints the user actually
needs. Classify every endpoint as **read** or **write** — and be suspicious: some GET
endpoints send emails or change state, and some return other people's personal data.
For an undocumented API, write what you learn to an `ENDPOINTS.md` at the repo root;
it becomes the contract the client and tests are built against.

### 2. Scaffold from the template

Pick the names with the user (or derive them sensibly from the API's name) and run the
skill's scaffold script — this exact path, through `bash`:

```bash
bash "${CLAUDE_SKILL_DIR}/scripts/scaffold.sh" --dir ./acme-mcp \
  --module github.com/acme/acme-mcp --name acme-mcp --server acme --env ACME \
  --desc "the Acme ticketing API"
```

- `--name` is the binary, `--server` the short name used in MCP registrations, `--env`
  the prefix of `ACME_TOKEN`, `ACME_API_BASE`, `ACME_READ_ONLY`; `--desc` is a noun
  phrase that completes "MCP server for …", e.g. "the Acme ticketing API" (one plain line).
- The script never prompts and refuses to write into a non-empty directory. It needs
  only bash and Go ≥ 1.25; it runs `go mod tidy`, `go vet` and `go test`, so exit 0
  means the new project builds and passes. If it fails, read its one-line error: a bad
  argument, an old Go, or no network for `go mod tidy` (retry, or `--no-tidy` when the
  SDK is already in the module cache).
- Do not recreate the template by hand: the script and template are tested together.

Then `cd acme-mcp && make check build` before changing anything.

What you get (read `references/architecture.md` for the why of each part):

```
cmd/<name>/main.go        env config, logs to stderr, --version, signal handling, stdio
internal/api/client.go    bearer auth, base-URL confinement, concurrency limit,
                          retries for reads only, typed APIError, envelope unwrap
internal/tools/server.go  Options{ReadOnly, BuildInfo} + Register(): one registerX per domain
internal/tools/helpers.go addTool[In] (schema from tags, errors → IsError), gather, previewID
internal/tools/items*.go  example read tools and a preview/confirm write tool
internal/tools/e2e_test.go real server + real client in memory + fake API (httptest)
Makefile, VERSION, scripts/release.sh, scripts/install.sh, README.md
CLAUDE.md                 the project's conventions, for later Claude Code sessions
```

### 3. Adapt the API client

In `internal/api/client.go`: set `DefaultBaseURL`, adapt `unwrap` to the real envelope
(or make it the identity), and change auth if it is not a bearer token. Keep the
properties that matter: writes go through `Write` and are never retried; reads may be;
`resolve` refuses paths that escape the base URL. If the token carries useful claims
(user id, expiry), decode them once in `New` and warn on stderr when expired — but let
the server still start, so the tools can tell the user what is wrong.

### 4. Write the tools

The scaffold ships example tools (`list_items`, `get_item`, `create_item` in
`items.go` / `items_write.go`, exercised by `e2e_test.go`) that call endpoints the real
API does not have. If the user only asked for a skeleton, leave them as a working
reference and say so; as soon as you write real tools, delete the examples together with
their tests and the fake API routes, so no tool points at a nonexistent endpoint.

Replace the `items` examples with the real domains: one file per domain
(`projects.go`, `billing.go`…), each with a `registerX(s *mcp.Server)` called from
`Register`. Read `references/tool-design.md` first — tool names, descriptions and input
schemas are what the model sees, and they decide whether it uses the tools well.

For every tool that changes data, read `references/safety.md` and use the
preview → confirm flow from `items_write.go`. Register write tools in the
`if !opts.ReadOnly` block so `*_READ_ONLY=1` really removes them.

### 5. Test

Read `references/testing.md`. At minimum: one end-to-end test per write tool proving
that a preview writes nothing, a mismatched `previewId` is rejected, and the confirmed
call writes exactly once; plus client tests for retries and path confinement. Run
`make check` (vet, gofmt, staticcheck, `go test -race`).

### 6. Ship

`references/distribution.md` covers versioning with ldflags, `make release`
(Linux/macOS/Windows packages + checksums + manifest), `make install` (registers the
binary in Claude Code with the token read from stdin) and the JSON config for other
clients. Update the README's tool table whenever tools change, and `CLAUDE.md` when a
convention changes.

## Rules that matter most

These come from real problems; each is explained in the references.

- **stdout is the JSON-RPC channel.** Log only to stderr (`log.SetOutput(os.Stderr)`);
  a stray `fmt.Println` corrupts the protocol.
- **Tool failures are results, not protocol errors.** Return `IsError: true` with a
  message the model can act on ("previewId does not match… call without previewId");
  `addTool` does this for any error the handler returns.
- **Never retry a write.** A timeout after the server acted would do it twice.
- **Writes need a preview the user approved.** The `previewId` hash binds the
  approval to the exact payload.
- **Read-only mode removes write tools entirely**, rather than having them refuse.
- **Secrets come from the environment**, are never logged, never put in URLs, and
  install scripts read them from stdin, not argv.
- **Partial failures stay partial.** Tools that combine several endpoints use `gather`,
  which reports each failure in place.

## Review checklist

- [ ] Nothing writes to stdout except the transport; `--version` works.
- [ ] Every tool has a Title, a Description written for the model, `jsonschema` tags on
      its input fields, and correct annotations (`Write: true` for anything that changes data).
- [ ] Write tools: preview/confirm with `previewId`, registered only when not read-only,
      use `api.Write`, covered by an end-to-end test.
- [ ] Generic passthrough tools (if any) are guarded (see `references/safety.md`).
- [ ] The client confines paths to the base URL and limits concurrency.
- [ ] `make check` passes with `-race`; the README tool table matches `Register`.
