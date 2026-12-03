#!/usr/bin/env bash
# Creates a new Go MCP server project from the skill's template.
#
#   scaffold.sh --dir ./acme-mcp --module github.com/acme/acme-mcp \
#               --name acme-mcp --server acme --env ACME \
#               --desc "the Acme ticketing API"
#
#   --dir     target directory (must not exist, or be empty)
#   --module  Go module path
#   --name    binary / command name (cmd/<name>), e.g. acme-mcp
#   --server  short MCP server name used in registrations, e.g. acme
#   --env     prefix of the environment variables, e.g. ACME → ACME_TOKEN
#   --desc    what the server talks to, completing "MCP server for …"
#   --no-tidy skip `go mod tidy` (e.g. offline without the SDK in the module cache)
#
# Afterwards: cd <dir> && make check build
set -euo pipefail

usage() { sed -n '2,16p' "$0" | sed 's/^# \{0,1\}//'; exit "${1:-0}"; }

DIR="" MODULE="" NAME="" SERVER="" ENVP="" DESC="" TIDY=1
while [[ $# -gt 0 ]]; do
  case "$1" in
    --dir) DIR="$2"; shift 2 ;;
    --module) MODULE="$2"; shift 2 ;;
    --name) NAME="$2"; shift 2 ;;
    --server) SERVER="$2"; shift 2 ;;
    --env) ENVP="$2"; shift 2 ;;
    --desc) DESC="$2"; shift 2 ;;
    --no-tidy) TIDY=0; shift ;;
    -h|--help) usage 0 ;;
    *) echo "Unknown argument: $1" >&2; usage 1 ;;
  esac
done
for v in DIR MODULE NAME SERVER ENVP DESC; do
  [[ -n "${!v}" ]] || { echo "Missing a required argument ($v)." >&2; usage 1; }
done
[[ "$NAME" =~ ^[a-z][a-z0-9-]*$ ]] || { echo "--name must be lowercase letters, digits and dashes" >&2; exit 1; }
[[ "$SERVER" =~ ^[a-z][a-z0-9_-]*$ ]] || { echo "--server must be lowercase letters, digits, _ and -" >&2; exit 1; }
[[ "$ENVP" =~ ^[A-Z][A-Z0-9_]*$ ]] || { echo "--env must be UPPER_SNAKE_CASE" >&2; exit 1; }
[[ "$MODULE" =~ ^[A-Za-z0-9._~/-]+$ ]] || { echo "--module is not a valid module path" >&2; exit 1; }
if [[ -e "$DIR" && -n "$(ls -A "$DIR" 2>/dev/null)" ]]; then
  echo "$DIR exists and is not empty; refusing to overwrite." >&2; exit 1
fi
command -v go >/dev/null 2>&1 || { echo "Go is not installed (https://go.dev/dl/)." >&2; exit 1; }

TEMPLATE="$(cd "$(dirname "$0")/../assets/template" && pwd)"
mkdir -p "$DIR"
DIR="$(cd "$DIR" && pwd)"
cp -R "$TEMPLATE/." "$DIR/"
mv "$DIR/cmd/__NAME__" "$DIR/cmd/$NAME"
mv "$DIR/go.mod.tmpl" "$DIR/go.mod"
mv "$DIR/gitignore.tmpl" "$DIR/.gitignore"

# Replace the placeholders in every file (values passed via env, never via the shell).
MODULE="$MODULE" NAME="$NAME" SERVER="$SERVER" ENVP="$ENVP" DESC="$DESC" \
  python3 -I - "$DIR" <<'PY'
import os, sys
root = sys.argv[1]
subs = {"__MODULE__": os.environ["MODULE"], "__NAME__": os.environ["NAME"],
        "__SERVER__": os.environ["SERVER"], "__ENV__": os.environ["ENVP"],
        "__DESC__": os.environ["DESC"]}
for d, _, files in os.walk(root):
    for f in files:
        p = os.path.join(d, f)
        with open(p, encoding="utf-8") as fh:
            s = fh.read()
        for k, v in subs.items():
            s = s.replace(k, v)
        with open(p, "w", encoding="utf-8") as fh:
            fh.write(s)
PY
chmod +x "$DIR/scripts/"*.sh

cd "$DIR"
if [[ "$TIDY" == 1 ]]; then
  go mod tidy
fi
gofmt -w cmd internal
[[ -d .git ]] || git init -q 2>/dev/null || true

echo "Created $NAME in $DIR"
echo "Next: cd $DIR && make check build"
