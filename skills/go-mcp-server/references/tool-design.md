# Designing tools the model uses well

The model chooses and calls tools from three things only: the name, the description
and the input schema. Write them for a reader who has never seen the API.

## Granularity: tasks, not endpoints

Map tools to what a user asks for, not one-to-one to endpoints. "How many hours did I
bill this period?" may need four endpoints; make one `get_billing_summary` tool that
fetches them in parallel with `gather` and returns them under clear keys. Conversely,
do not merge unrelated actions into one tool with a `mode` switch — separate tools get
separate descriptions and annotations.

A useful set for an API wrapper usually has:
- `list_*` / `search_*` with filters and a bounded `limit` (default ~50, clamp the max);
- `get_*` by id, returning the detail plus closely related data;
- a few task-shaped summaries (`get_*_summary`, `get_*_overview`);
- write tools, each with a preview step (see `safety.md`);
- a `server_info` / `get_session` tool (build version, read-only mode, who the token
  belongs to, token expiry) — the first thing to call when something fails.

## Names and descriptions

- `snake_case`, verb first: `list_my_tasks`, `get_task`, `log_work`.
- `Title` is short and human ("Task detail").
- `Description` says what it returns, in the user's vocabulary, and anything that is
  not obvious: units and formats ("hours in H:MM"), ordering ("newest first"), what
  defaults mean ("period 1 = current"), and how it relates to other tools ("ids come
  from list_items"). For write tools, describe the two-step flow and append the
  approval note.
- Mention where the same data appears in the product UI ("the dashboard Performance
  chart") — users describe what they see, and this lets the model match it.

## Input structs

```go
type tasksInput struct {
    From      string `json:"from,omitempty" jsonschema:"Start date (inclusive), YYYY-MM-DD."`
    ProjectID *int   `json:"projectId,omitempty"`
    Limit     *int   `json:"limit,omitempty" jsonschema:"1..500, defaults to 50."`
}
```

- `omitempty` makes a field optional in the schema; without it the field is required.
- The `jsonschema` tag is the field's description: give the format, range and default.
- Use pointers (`*int`, `*bool`) when 0/false is a meaningful value different from
  "not given", and resolve defaults with `intOr`/`boolOr`, then `clamp`.
- Accept the formats people type: dates as `YYYY-MM-DD` defaulting to today; durations
  as `H:MM`; enum-like strings mapped through a `map[string]int` with a clear error
  listing the valid values.
- Tools with no input take `struct{}`.

## Results

- Return JSON the model can read: keep the API's field names unless they are cryptic,
  drop noise (internal ids nobody asked for, huge blobs), convert machine formats
  (decimal hours like `6.30` meaning 6:30, HTML descriptions) to what a person reads.
  Put such conversions in `internal/format` with unit tests.
- Encode nil slices as `[]`, not `null`.
- Include totals and counts when users will ask for them; the model is worse at
  adding numbers than Go is.
- Large lists: honour `limit`, and say in the result when it was truncated.

## Errors

Return an `error` from the handler; `addTool` turns it into an `IsError` result whose
text the model reads. Make that text say what to do next:
- validation: "type must be billable, unbillable or total";
- state: "previewId does not match these arguments… call without previewId";
- auth: "Unauthorized: the token is invalid or expired. Copy a fresh one from…".

Protocol errors (the third return of an `mcp.AddTool` handler) are for bugs only.
