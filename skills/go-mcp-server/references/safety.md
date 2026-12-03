# Safety: tools that change data, secrets and passthroughs

An MCP server acts with the user's credentials on behalf of a model that can be wrong
or be manipulated by text it reads. Design so that a single mistaken tool call cannot
do damage the user did not approve.

## Classify every endpoint

Before writing a tool, decide whether its endpoint changes anything. Do not trust the
HTTP method: real APIs have GETs that send emails, sync integrations or mark things as
read. Anything that writes, sends, notifies, deletes, approves or spends is a write.

## Write tools: preview → confirm

Template: `internal/tools/items_write.go`.

1. **Validate and build the exact payload** from the arguments (and any data you need
   to fetch, e.g. the title of the ticket being logged against).
2. **Without `previewId`**: return `{saved: false, preview, previewId, next}`. Write nothing.
   The preview should show what the user cares about — what will be sent, to whom,
   totals after the change, warnings (duplicate entry, already sent today).
3. **With `previewId`**: rebuild the payload from the arguments, recompute
   `previewID(payload)`, and refuse if it differs. Only then call `api.Write`, once.

The hash binds the approval to the exact content: the model cannot preview one thing
and send another, and stale approvals expire by themselves when anything changes. Also:

- End the description with the approval note: never pass `previewId` without showing
  the preview to the user and getting explicit approval in the conversation.
- Refuse obvious duplicates and irreversible repeats in the tool itself (an email
  already sent today, an entry already logged for that key and day) — check the
  current state before writing, in both steps.
- Annotate with `Write: true` (→ `ReadOnlyHint: false`); set `DestructiveHint` true for
  deletes and overwrites so clients can ask for confirmation too.
- Register write tools only when `!opts.ReadOnly`. `*_READ_ONLY=1` is the switch a
  cautious user or a shared deployment flips; absent tools are safer than refusing ones.
- Never retry writes (`api.Write` does not).

Test all of it end to end (see `testing.md`): a preview writes nothing; a changed
argument with an old `previewId` is rejected and writes nothing; the confirmed call
writes exactly once with the expected body.

## Generic passthrough tools

A tool like `api_get(path, query)` lets the model explore endpoints you have not wrapped
yet. It is also the easiest way to leak data or trigger actions. If you add one:

- GET only, through `api.Get`, so base-URL confinement applies.
- A `guard.Check(path)` that runs before the request and blocks:
  - paths that look like actions — a regex on path segments such as
    `(^|/|-)(send|sync|import|generate|approve|notify|mark-read|upload|delete|remove)(-|/|$)`;
  - endpoints that return **other people's** personal data (salaries, profiles, staff
    lists, payroll, candidates, raw SQL/report endpoints) — a list of regexes;
  - an id-scoped profile (`account/{id}`) unless the id is the token's own user.
- Normalize before matching: trim, strip leading `/` and an `api/` prefix, lowercase,
  drop the trailing `/`, parse with `net/url` to ignore the query string.
- Unit-test the guard with a table of allowed and blocked paths.
- The error explains why and points to the dedicated tool.

## Secrets

- The token comes from an environment variable set in the MCP client config. Accept it
  with or without `Bearer `.
- Never log it, never include it in errors or tool results, never put it in a URL.
- Decode claims (user id, name, expiry) locally if the token is a JWT, to identify the
  user and to warn about expiry — but do not treat local decoding as verification.
- Install scripts read the token from stdin or a hidden prompt (not argv, which shows
  in `ps` and shell history), validate its shape (e.g. reject a JWT from the wrong
  issuer), and pass it to `claude mcp add -e`.
- `.gitignore` covers `.env`; README examples use placeholders.

## Data minimization

Return what the user asked for. If an endpoint returns teammates' salaries or full
profiles alongside the data you need, filter them out in the tool rather than relaying
the whole response.
