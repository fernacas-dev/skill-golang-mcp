package tools

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"__MODULE__/internal/api"
)

// spec describes a tool. Write marks tools that change data.
type spec struct {
	Name, Title, Description string
	Write                    bool
}

var (
	readAnnotations  = &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: ptr(true)}
	writeAnnotations = &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: ptr(false), OpenWorldHint: ptr(true)}
)

// addTool registers a tool whose handler returns JSON-able data. The input schema is
// generated from In (json + jsonschema tags). Handler errors become tool errors
// (IsError) carrying the error text, which the model can read and act on, instead of
// protocol errors, which it cannot.
func addTool[In any](s *mcp.Server, sp spec, fn func(context.Context, In) (any, error)) {
	ann := readAnnotations
	if sp.Write {
		ann = writeAnnotations
	}
	mcp.AddTool(s, &mcp.Tool{Name: sp.Name, Title: sp.Title, Description: sp.Description, Annotations: ann},
		func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
			data, err := fn(ctx, in)
			if err != nil {
				return textResult(err.Error(), true), nil, nil
			}
			return textResult(toJSON(data), false), nil, nil
		})
}

func textResult(text string, isError bool) *mcp.CallToolResult {
	return &mcp.CallToolResult{IsError: isError, Content: []mcp.Content{&mcp.TextContent{Text: text}}}
}

// toJSON pretty-prints without escaping <, > and & (API text often contains HTML).
func toJSON(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
	return strings.TrimRight(buf.String(), "\n")
}

// call is one request of a gather.
type call struct {
	path  string
	query api.Query
	post  func(any) any // optional transform of the result
}

// gather runs GET requests in parallel and returns their results by key. A failed
// request is reported in place as {"error": "..."} instead of failing the whole tool,
// so one broken endpoint does not hide the others.
func gather(ctx context.Context, c *api.Client, calls map[string]call) map[string]any {
	out := make(map[string]any, len(calls))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for key, cl := range calls {
		wg.Go(func() {
			v, err := c.Get(ctx, cl.path, cl.query)
			var res any
			switch {
			case err != nil:
				res = map[string]any{"error": err.Error()}
			case cl.post != nil:
				res = cl.post(v)
			default:
				res = v
			}
			mu.Lock()
			out[key] = res
			mu.Unlock()
		})
	}
	wg.Wait()
	return out
}

// previewID hashes a value's canonical JSON form (object keys sorted), so the same
// content always yields the same id whatever Go type holds it. Write tools return it
// with their preview and require it back to act (see items_write.go).
func previewID(v any) string {
	b, _ := json.Marshal(v)
	var canonical any
	if json.Unmarshal(b, &canonical) == nil {
		b, _ = json.Marshal(canonical)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])[:16]
}

func intOr(p *int, def int) int {
	if p == nil {
		return def
	}
	return *p
}

func clamp(v, lo, hi int) int { return max(lo, min(hi, v)) }

func ptr[T any](v T) *T { return &v }

func itoa(n int) string { return strconv.Itoa(n) }
