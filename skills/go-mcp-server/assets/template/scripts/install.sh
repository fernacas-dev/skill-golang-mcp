#!/usr/bin/env bash
# Registers (or re-registers) the __SERVER__ MCP server in Claude Code (user scope).
# In a release package this script sits next to the binary.
#
# The token is read from stdin, so it never appears in the shell history or in `ps`:
#   ./install.sh                 # prompts for it (input hidden)
#   pass show api/token | ./install.sh
#
# Requires the Claude Code CLI (`claude`). Never prints the token.
set -euo pipefail

NAME="__NAME__"
SERVER="__SERVER__"

# The binary: $BIN, else next to this script (release package), else the repository
# root (scripts/ is one level below it).
HERE="$(cd "$(dirname "$0")" && pwd)"
if [[ -n "${BIN:-}" ]]; then
  :
elif [[ -x "$HERE/$NAME" ]]; then
  BIN="$HERE/$NAME"
else
  BIN="$(cd "$HERE/.." && pwd)/$NAME"
fi
[[ -x "$BIN" ]] || { echo "Binary not found at $BIN (in the repository, run: make build)" >&2; exit 1; }
command -v claude >/dev/null 2>&1 || { echo "Claude Code CLI ('claude') not found in PATH." >&2; exit 1; }

if [[ -t 0 ]]; then
  read -r -s -p "__ENV___TOKEN: " token
  echo
else
  token="$(cat)"
fi
token="$(printf '%s' "$token" | tr -d '[:space:]')"
[[ -n "$token" ]] || { echo "No token given." >&2; exit 1; }

claude mcp remove "$SERVER" --scope user >/dev/null 2>&1 || true
claude mcp add "$SERVER" --scope user -e __ENV___TOKEN="$token" -- "$BIN" >/dev/null
echo "Registered $SERVER MCP in Claude Code (user scope): $("$BIN" --version)"
echo "Start a new Claude Code session to use it."
