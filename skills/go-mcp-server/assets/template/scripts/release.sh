#!/usr/bin/env bash
# Builds the release packages into release/:
#
#   release/
#     VERSION.txt                               version, commit and build date
#     manifest.json                             the same, plus every file's size and SHA-256
#     SHA256SUMS                                checksums (sha256sum -c SHA256SUMS)
#     __NAME__-<version>-<os>-<arch>.tar.gz     linux and darwin: binary + install.sh + README
#     __NAME__-<version>-windows-amd64.zip      windows: binary + README
#
# The version comes from the VERSION file; the commit is marked "-dirty" when the
# working tree has uncommitted changes. Usage: make release (or scripts/release.sh).
set -euo pipefail

NAME="__NAME__"
TARGETS=("linux amd64" "linux arm64" "darwin arm64" "darwin amd64" "windows amd64")

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
[[ -f go.mod && -d "cmd/$NAME" ]] || { echo "Run from the $NAME repository." >&2; exit 1; }

VERSION="$(tr -d '[:space:]' < VERSION)"
COMMIT="$(git rev-parse --short HEAD 2>/dev/null || echo unknown)"
# release/ is the output of this script, so it does not make the source dirty.
if [[ -n "$(git status --porcelain -- . ':!release' 2>/dev/null)" ]]; then
  COMMIT="$COMMIT-dirty"
  echo "Warning: uncommitted changes; the build is marked commit $COMMIT." >&2
fi
DATE="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
LDFLAGS="-s -w -X main.version=$VERSION -X main.commit=$COMMIT -X main.date=$DATE"
OUT="$ROOT/release"
STAGE="$OUT/.stage"

# Only this script's own outputs are replaced: plain files matched by name.
mkdir -p "$OUT"
find "$OUT" -maxdepth 1 -type f \( -name "$NAME-*.tar.gz" -o -name "$NAME-*.zip" \) -delete

readme() { # $1 = os
  local bin="$NAME"
  [[ "$1" == windows ]] && bin="$NAME.exe"
  cat <<EOF
$NAME $VERSION (commit $COMMIT, built $DATE) — $1

MCP server for __DESC__.

CLAUDE CODE
  Keep this folder where it will stay, then run ./install.sh (Linux/macOS) or:
    claude mcp add __SERVER__ --scope user -e __ENV___TOKEN=<token> -- <absolute path to $bin>

OTHER MCP CLIENTS (JSON configuration)
  { "mcpServers": { "__SERVER__": {
      "command": "<absolute path to $bin>",
      "env": { "__ENV___TOKEN": "<token>" } } } }

  Optional: __ENV___READ_ONLY=1 disables the tools that change data.

VERIFY
  $bin --version
EOF
}

for target in "${TARGETS[@]}"; do
  read -r os arch <<<"$target"
  ext=""
  [[ "$os" == windows ]] && ext=".exe"
  pkg="$NAME-$VERSION-$os-$arch"
  dir="$STAGE/$pkg"
  mkdir -p "$dir"

  echo "Building $os/$arch…"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" \
    go build -trimpath -ldflags "$LDFLAGS" -o "$dir/$NAME$ext" "./cmd/$NAME"

  if [[ "$os" == windows ]]; then
    readme "$os" | sed 's/$/\r/' > "$dir/README.txt" # CRLF for Notepad
    (cd "$STAGE" && python3 -I -c 'import shutil,sys; shutil.make_archive(sys.argv[1], "zip", ".", sys.argv[2])' "$OUT/$pkg" "$pkg")
  else
    install -m 0755 scripts/install.sh "$dir/install.sh"
    readme "$os" > "$dir/README.txt"
    tar -C "$STAGE" -czf "$OUT/$pkg.tar.gz" "$pkg"
  fi
done
find "$STAGE" -mindepth 1 -delete && rmdir "$STAGE"

echo "$NAME $VERSION (commit $COMMIT, built $DATE)" > "$OUT/VERSION.txt"
(cd "$OUT" && sha256sum "$NAME"-*.tar.gz "$NAME"-*.zip > SHA256SUMS)

python3 -I - "$OUT" "$NAME" "$VERSION" "$COMMIT" "$DATE" "$(go env GOVERSION)" <<'PY'
import json, os, sys
out, name, version, commit, date, gover = sys.argv[1:]
files = {}
for line in open(os.path.join(out, "SHA256SUMS")):
    digest, fname = line.split(None, 1)
    fname = fname.strip()
    files[fname] = {"sha256": digest, "size": os.path.getsize(os.path.join(out, fname))}
with open(os.path.join(out, "manifest.json"), "w") as f:
    json.dump({"name": name, "version": version, "commit": commit, "buildDate": date,
               "goVersion": gover, "files": files}, f, indent=2)
    f.write("\n")
PY

echo
echo "Release $VERSION (commit $COMMIT) written to release/:"
ls -la "$OUT" | sed 's/^/  /'
