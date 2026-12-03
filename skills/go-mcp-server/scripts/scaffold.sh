#!/usr/bin/env bash
# Creates a new Go MCP server project from the skill's template.
#
#   bash scaffold.sh --dir ./acme-mcp --module github.com/acme/acme-mcp \
#                    --name acme-mcp --server acme --env ACME \
#                    --desc "the Acme ticketing API"
#
#   --dir      target directory (must not exist, or be empty)
#   --module   Go module path
#   --name     binary / command name (cmd/<name>), e.g. acme-mcp
#   --server   short MCP server name used in registrations, e.g. acme
#   --env      prefix of the environment variables, e.g. ACME -> ACME_TOKEN
#   --desc     what the server talks to, completing "MCP server for ..."
#   --no-tidy  skip `go mod tidy` (offline, without the SDK in the module cache)
#   --no-check skip the final `go vet` + `go test` run
#
# Non-interactive and safe to run from an agent: it never prompts, refuses to
# overwrite anything, needs only bash, coreutils and Go (>= 1.25), and ends with
# a summary of what it did. Exit code 0 means the project builds and its tests pass
# (unless --no-check).
set -euo pipefail

usage() { sed -n '2,21p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; exit "${1:-0}"; }
die() { echo "scaffold: $*" >&2; exit 1; }

DIR="" MODULE="" NAME="" SERVER="" ENVP="" DESC="" TIDY=1 CHECK=1
while [[ $# -gt 0 ]]; do
  case "$1" in
    --dir|--module|--name|--server|--env|--desc)
      [[ $# -ge 2 ]] || die "$1 needs a value"
      case "$1" in
        --dir) DIR="$2" ;; --module) MODULE="$2" ;; --name) NAME="$2" ;;
        --server) SERVER="$2" ;; --env) ENVP="$2" ;; --desc) DESC="$2" ;;
      esac
      shift 2 ;;
    --no-tidy) TIDY=0; shift ;;
    --no-check) CHECK=0; shift ;;
    -h|--help) usage 0 ;;
    *) echo "scaffold: unknown argument: $1" >&2; usage 1 ;;
  esac
done

missing=()
[[ -n "$DIR" ]] || missing+=(--dir)
[[ -n "$MODULE" ]] || missing+=(--module)
[[ -n "$NAME" ]] || missing+=(--name)
[[ -n "$SERVER" ]] || missing+=(--server)
[[ -n "$ENVP" ]] || missing+=(--env)
[[ -n "$DESC" ]] || missing+=(--desc)
[[ ${#missing[@]} -eq 0 ]] || die "missing ${missing[*]} (see --help)"

[[ "$NAME" =~ ^[a-z][a-z0-9-]*$ ]] || die "--name must be lowercase letters, digits and dashes"
[[ "$SERVER" =~ ^[a-z][a-z0-9_-]*$ ]] || die "--server must be lowercase letters, digits, _ and -"
[[ "$ENVP" =~ ^[A-Z][A-Z0-9_]*$ ]] || die "--env must be UPPER_SNAKE_CASE"
[[ "$MODULE" =~ ^[A-Za-z0-9._~-]+(/[A-Za-z0-9._~-]+)*$ ]] || die "--module is not a valid module path"
# The description lands in Go comments, Markdown and shell heredocs: keep it plain.
[[ "$DESC" != *[$'\n\r'\$\`\\\"]* ]] || die "--desc must be one line without \$, \`, \\ or \""

if [[ -e "$DIR" && ! -d "$DIR" ]]; then
  die "$DIR exists and is not a directory"
fi
if [[ -d "$DIR" && -n "$(ls -A "$DIR")" ]]; then
  die "$DIR exists and is not empty; refusing to overwrite"
fi

command -v go >/dev/null 2>&1 || die "Go is not installed (https://go.dev/dl/)"
gover="$(go env GOVERSION)" # e.g. go1.26.8
if [[ "$gover" =~ ^go1\.([0-9]+) ]] && (( BASH_REMATCH[1] < 25 )); then
  die "Go $gover is too old; the template needs Go 1.25 or newer"
fi

SKILL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TEMPLATE="$SKILL_DIR/assets/template"
[[ -f "$TEMPLATE/go.mod.tmpl" ]] || die "template not found at $TEMPLATE"

mkdir -p "$DIR"
DIR="$(cd "$DIR" && pwd)"
cp -R "$TEMPLATE/." "$DIR/"
mv "$DIR/cmd/__NAME__" "$DIR/cmd/$NAME"
mv "$DIR/go.mod.tmpl" "$DIR/go.mod"
mv "$DIR/gitignore.tmpl" "$DIR/.gitignore"

# Replace the placeholders in every file, in pure bash. The replacement is quoted, so
# characters such as & or / in the values are taken literally.
replace_all() { # $1 = file
  local s
  s="$(cat "$1"; printf x)"; s="${s%x}" # keep trailing newlines
  s="${s//__MODULE__/"$MODULE"}"
  s="${s//__NAME__/"$NAME"}"
  s="${s//__SERVER__/"$SERVER"}"
  s="${s//__ENV__/"$ENVP"}"
  s="${s//__DESC__/"$DESC"}"
  printf '%s' "$s" > "$1"
}
while IFS= read -r -d '' f; do
  replace_all "$f"
done < <(find "$DIR" -type f -print0)
if leftover="$(grep -rlE '__(MODULE|NAME|SERVER|ENV|DESC)__' "$DIR")"; then
  die "placeholders left in: $leftover"
fi
chmod +x "$DIR/scripts/"*.sh

cd "$DIR"
if [[ "$TIDY" == 1 ]]; then
  go mod tidy || die "go mod tidy failed (offline? retry with network, or pass --no-tidy if the SDK is in the module cache)"
fi
gofmt -w cmd internal
if [[ ! -d .git ]] && command -v git >/dev/null 2>&1; then
  git init -q || true
fi

status="not checked (--no-check)"
if [[ "$CHECK" == 1 ]]; then
  go vet ./... || die "go vet failed in $DIR"
  go test ./... >/dev/null || die "tests failed in $DIR (run: cd $DIR && go test ./...)"
  status="go vet and go test pass"
fi

cat <<EOF
Created $NAME ($MODULE) in $DIR — $status.

  cmd/$NAME/main.go       config from ${ENVP}_TOKEN, ${ENVP}_API_BASE, ${ENVP}_READ_ONLY
  internal/api/           HTTP client (set DefaultBaseURL and unwrap first)
  internal/tools/         example tools: server_info, list_items, get_item, create_item
  CLAUDE.md               conventions for Claude Code sessions in this project

Next: cd $DIR && make check build
EOF
