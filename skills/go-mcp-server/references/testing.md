# Testing

Three layers, all run by `make check` (`go test -race ./...` plus vet, gofmt, staticcheck).
No test touches the real API or needs a token.

## 1. Pure functions — table tests

Formatting and parsing (`internal/format`: H:MM ↔ decimal, dates, HTML → text), the
guard (`internal/guard`: allowed vs blocked paths), payload builders, `previewID`
stability (same content in different Go types → same id). Fast, many cases.

## 2. API client — `httptest.Server`

Template: `internal/api/client_test.go`. Prove the properties tools rely on:
- reads are retried on 5xx (`maxRetries+1` attempts), writes exactly once;
- paths that escape the base URL are rejected; nil query values are skipped;
- the `Bearer ` prefix is normalized; the envelope is unwrapped; 401 gives the
  friendly message.

## 3. End to end — real server, real client, fake API

Template: `internal/tools/e2e_test.go`. The pattern:

```go
srv := httptest.NewServer(fakeAPI)                     // canned responses, records writes
client, _ := api.New("test-token", srv.URL)
server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "0"}, nil)
Register(server, client, opts)
st, ct := mcp.NewInMemoryTransports()
server.Connect(ctx, st, nil)
cs, _ := mcp.NewClient(&mcp.Implementation{Name: "client", Version: "0"}, nil).Connect(ctx, ct, nil)
res, _ := cs.CallTool(ctx, &mcp.CallToolParams{Name: "create_item", Arguments: args})
```

This exercises everything the model will hit: schema validation of arguments,
annotations, the error → `IsError` path, JSON output, and the HTTP calls actually made.

The fake API:
- a `switch` on the path for GETs, returning realistic JSON (copy shapes from real
  responses, including the envelope and awkward fields);
- records every non-GET as `"METHOD path"` plus the decoded body, behind a mutex;
- can be put into states (`statusSent bool`) to test duplicate protection.

What to cover:
- **Every write tool**: preview writes nothing; wrong/stale `previewId` → `IsError`
  and no write; confirmed call → exactly one write with the expected method, path
  and body; duplicate/already-done states are refused.
- **Read-only mode**: `ListTools` with `Options{ReadOnly: true}` has no write tools.
- **Every tool** has a description and annotations (loop over `ListTools`).
- **Partial failures** in `gather` tools are reported in place.
- Argument validation errors are readable.

## Manual smoke test over stdio

```bash
make build
(printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}' \
  '{"jsonrpc":"2.0","method":"notifications/initialized"}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/list"}'; sleep 1) | PREFIX_TOKEN=x ./<name>
```

Keep stdin open (the `sleep`) — the server exits on EOF, possibly before answering.
Only JSON-RPC lines should appear on stdout; the startup log goes to stderr.
The MCP Inspector (`npx @modelcontextprotocol/inspector ./<name>`) gives a UI for the same.
