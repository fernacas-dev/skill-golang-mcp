package tools

// Example read tools. Replace "items" with the API's real resources: one file per
// domain, each with its own registerX, input structs and handlers.

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"__MODULE__/internal/api"
)

type listItemsInput struct {
	Search string `json:"search,omitempty" jsonschema:"Text to search in the item name."`
	Limit  *int   `json:"limit,omitempty" jsonschema:"1..200, defaults to 50."`
}

type itemIDInput struct {
	ID int `json:"id" jsonschema:"Item id, as returned by list_items."`
}

func (t *toolset) registerItems(s *mcp.Server) {
	addTool(s, spec{Name: "list_items", Title: "List items",
		Description: "Lists items, newest first, optionally filtered by text. Returns id, name and status of each."},
		t.listItems)
	addTool(s, spec{Name: "get_item", Title: "Item detail",
		Description: "Full details of one item by its id, together with its comments."},
		t.getItem)
}

func (t *toolset) listItems(ctx context.Context, in listItemsInput) (any, error) {
	return t.api.Get(ctx, "items", api.Query{
		"search": nilIfEmpty(in.Search),
		"limit":  clamp(intOr(in.Limit, 50), 1, 200),
	})
}

// getItem shows the gather pattern: related endpoints fetched in parallel, each
// result (or its error) under its own key.
func (t *toolset) getItem(ctx context.Context, in itemIDInput) (any, error) {
	return gather(ctx, t.api, map[string]call{
		"item":     {path: "items/" + itoa(in.ID)},
		"comments": {path: "items/" + itoa(in.ID) + "/comments"},
	}), nil
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
