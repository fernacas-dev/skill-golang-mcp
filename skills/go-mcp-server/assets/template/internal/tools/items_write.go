package tools

// Tools that change data follow a two-step flow:
//  1. Called without previewId they only validate and compute a preview plus a
//     previewId (a hash of exactly what would be sent). Nothing is written.
//  2. Called again with the same arguments and that previewId they act. The payload is
//     recomputed; if anything changed the hash no longer matches and the call is
//     rejected, asking for a new preview.
//
// This lets the model show the user what will happen and get approval first, and makes
// it impossible to approve one thing and send another. Writes are never retried (see
// api.Client.Write).

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const approvalNote = " Never pass previewId without first showing the preview to the user and getting their explicit approval in the conversation."

type createItemInput struct {
	Name      string `json:"name" jsonschema:"Item name."`
	Notes     string `json:"notes,omitempty" jsonschema:"Optional free text."`
	PreviewID string `json:"previewId,omitempty" jsonschema:"Omit to get a preview. Pass the previewId of that preview, with the same arguments, to create the item."`
}

func (t *toolset) registerItemWrites(s *mcp.Server) {
	addTool(s, spec{Name: "create_item", Title: "Create item", Write: true,
		Description: "Creates an item. Two steps: call without previewId to get a preview (nothing is saved), then call again with the same arguments and its previewId to save." + approvalNote},
		t.createItem)
}

func (t *toolset) createItem(ctx context.Context, in createItemInput) (any, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, errors.New("name is required")
	}
	payload := map[string]any{"name": name, "notes": strings.TrimSpace(in.Notes)}
	id := previewID(payload)

	if in.PreviewID == "" {
		return map[string]any{
			"saved":     false,
			"preview":   payload,
			"previewId": id,
			"next":      "Show this preview to the user. If they approve, call create_item again with the same arguments and this previewId.",
		}, nil
	}
	if in.PreviewID != id {
		return nil, errors.New("previewId does not match these arguments (they changed since the preview). Call without previewId to get a new preview")
	}
	res, err := t.api.Write(ctx, http.MethodPost, "items", nil, payload)
	if err != nil {
		return nil, err
	}
	return map[string]any{"saved": true, "result": res}, nil
}
