# Versioning, release and installation

## Version

- `VERSION` holds the semver. Bump it in the commit that changes behaviour.
- The Makefile and `release.sh` inject `version`, `commit` (marked `-dirty` when the
  tree has uncommitted changes, ignoring `release/`) and `date` with `-ldflags -X`.
- The build shows up in `--version`, in the startup log on stderr, in the MCP
  `Implementation.Version`, and in the `server_info` tool — so "which build is the user
  running?" always has an answer.

## Build

`make build` → `./<name>` with `-trimpath -ldflags "-s -w …"`. `CGO_ENABLED=0` (in
release) gives static binaries that run anywhere — keep dependencies pure Go.

## Release

`make release` runs `make check`, then `scripts/release.sh`:
- cross-compiles for the `TARGETS` list (linux/darwin amd64+arm64, windows amd64 — edit to taste);
- packages each as `<name>-<version>-<os>-<arch>.tar.gz` (binary, `install.sh`,
  README.txt) or `.zip` for Windows (CRLF README);
- writes `SHA256SUMS`, `VERSION.txt` and `manifest.json` (version, commit, date, Go
  version, size + SHA-256 of every file).

Options for committing release artifacts: keep `release/` ignored and attach packages
to a GitHub release (`gh release create v$(cat VERSION) release/*`), or, for internal
tools distributed from the repo, commit `release/` in a separate "Release x.y.z (built
from <commit>)" commit so the build is traceable.

If the user's team is on Windows, add a PowerShell `install.ps1` that does what
`install.sh` does (read the token with `Read-Host -AsSecureString`, run `claude mcp add`).

## Installing in Claude Code

`make install` / `install.sh` (next to the binary in a package):

```bash
claude mcp remove <server> --scope user
claude mcp add <server> --scope user -e PREFIX_TOKEN="$token" -- /abs/path/to/<name>
```

- `--scope user` makes it available in every project; `--scope project` writes
  `.mcp.json` in the repo (do not use that with a secret in `-e`).
- The token is read from stdin or a hidden prompt, never from argv.
- Point the registration at a stable absolute path — moving the binary breaks it.
- After registering, a new Claude Code session picks it up; `claude mcp list` shows status.

## Other MCP clients

```json
{ "mcpServers": { "<server>": {
    "command": "/abs/path/to/<name>",
    "env": { "PREFIX_TOKEN": "<token>", "PREFIX_READ_ONLY": "1" } } } }
```

(Claude Desktop: `claude_desktop_config.json`; Cursor, VS Code and others use the same shape.)

## Shipping it as part of a Claude Code plugin

A plugin can declare the server in its `.mcp.json` (or `mcpServers` in `plugin.json`)
with `"command": "${CLAUDE_PLUGIN_ROOT}/bin/<name>"`. Binaries are per-platform, so
either ship a small launcher script that picks the right one, or document
`go install <module>/cmd/<name>@latest` and use `"command": "<name>"`.
