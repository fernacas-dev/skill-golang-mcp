package tools

// End-to-end tests: the real MCP server, connected in memory to a real MCP client,
// talking to a fake API over HTTP. They exercise schemas, annotations, error handling
// and above all the safety rules of the tools that change data.

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"__MODULE__/internal/api"
)

// fakeAPI serves canned responses and records every write it receives.
type fakeAPI struct {
	mu       sync.Mutex
	writes   []string // "METHOD path"
	lastBody map[string]any
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/")
	if r.Method != http.MethodGet {
		f.mu.Lock()
		f.writes = append(f.writes, r.Method+" "+p)
		_ = json.NewDecoder(r.Body).Decode(&f.lastBody)
		f.mu.Unlock()
		io.WriteString(w, `{"data":{"id":99}}`)
		return
	}
	switch p {
	case "items":
		io.WriteString(w, `{"data":[{"id":1,"name":"First","status":"open"}]}`)
	case "items/1":
		io.WriteString(w, `{"data":{"id":1,"name":"First","status":"open"}}`)
	case "items/1/comments":
		http.Error(w, "boom", http.StatusInternalServerError)
	default:
		http.NotFound(w, r)
	}
}

func (f *fakeAPI) writeCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.writes)
}

// connect starts the MCP server against the fake API and returns a client session.
func connect(t *testing.T, f *fakeAPI, opts Options) *mcp.ClientSession {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	client, err := api.New("test-token", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	Register(server, client, opts)
	st, ct := mcp.NewInMemoryTransports()
	ctx := context.Background()
	if _, err := server.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "client", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

// callTool returns the tool's text and whether it was an error.
func callTool(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return res.Content[0].(*mcp.TextContent).Text, res.IsError
}

func toolNames(t *testing.T, cs *mcp.ClientSession) map[string]*mcp.Tool {
	t.Helper()
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]*mcp.Tool{}
	for _, tool := range res.Tools {
		out[tool.Name] = tool
	}
	return out
}

func TestReadOnlyHidesWriteTools(t *testing.T) {
	all := toolNames(t, connect(t, &fakeAPI{}, Options{}))
	ro := toolNames(t, connect(t, &fakeAPI{}, Options{ReadOnly: true}))
	if all["create_item"] == nil || ro["create_item"] != nil {
		t.Errorf("create_item: all=%v readOnly=%v", all["create_item"] != nil, ro["create_item"] != nil)
	}
	for name, tool := range all {
		if tool.Annotations == nil || tool.Description == "" {
			t.Errorf("%s: missing annotations or description", name)
		}
	}
}

func TestGatherReportsPartialFailures(t *testing.T) {
	cs := connect(t, &fakeAPI{}, Options{})
	text, isErr := callTool(t, cs, "get_item", map[string]any{"id": 1})
	if isErr || !strings.Contains(text, `"name": "First"`) || !strings.Contains(text, `"error"`) {
		t.Errorf("get_item: %s", text)
	}
}

func TestCreateItemRequiresMatchingPreview(t *testing.T) {
	f := &fakeAPI{}
	cs := connect(t, f, Options{})
	args := map[string]any{"name": "New <one>"}

	text, isErr := callTool(t, cs, "create_item", args)
	if isErr {
		t.Fatalf("preview failed: %s", text)
	}
	var preview struct {
		Saved     bool   `json:"saved"`
		PreviewID string `json:"previewId"`
	}
	if err := json.Unmarshal([]byte(text), &preview); err != nil {
		t.Fatal(err)
	}
	if preview.Saved || preview.PreviewID == "" || f.writeCount() != 0 {
		t.Fatalf("a preview must not write anything: %s", text)
	}

	changed := map[string]any{"name": "Other", "previewId": preview.PreviewID}
	if text, isErr := callTool(t, cs, "create_item", changed); !isErr || !strings.Contains(text, "does not match") {
		t.Errorf("changed arguments with an old previewId must be rejected: %s", text)
	}
	if f.writeCount() != 0 {
		t.Fatal("rejected calls must not write anything")
	}

	args["previewId"] = preview.PreviewID
	if text, isErr := callTool(t, cs, "create_item", args); isErr {
		t.Fatalf("confirmed save failed: %s", text)
	}
	if f.writeCount() != 1 || f.writes[0] != "POST items" || f.lastBody["name"] != "New <one>" {
		t.Fatalf("writes = %v body = %v; want exactly one POST items", f.writes, f.lastBody)
	}
}

func TestToolErrorsAreReadable(t *testing.T) {
	cs := connect(t, &fakeAPI{}, Options{})
	text, isErr := callTool(t, cs, "get_item", map[string]any{"id": 404})
	if isErr || !strings.Contains(text, "404") {
		t.Errorf("gather should report the 404 in place: %s", text)
	}
	if text, isErr := callTool(t, cs, "create_item", map[string]any{"name": "  "}); !isErr || !strings.Contains(text, "name is required") {
		t.Errorf("validation error: %s", text)
	}
}
