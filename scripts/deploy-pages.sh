#!/usr/bin/env bash
# Export the static site and publish it to the gh-pages branch (GitHub Pages).
# Use this until .github/workflows/deploy.yml can be pushed — pushing workflow
# files needs a gh token with the `workflow` scope (gh auth refresh -s workflow).
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

BASE_URL="${BASE_URL:-https://clar1or.github.io/clarior-web-2}"
OUT="out"

command -v go >/dev/null || { echo "go not on PATH"; exit 1; }
[ -d static/vendor/katex ] || bash scripts/fetch-assets.sh

rm -rf "$OUT"
BASE_URL="$BASE_URL" go run . -export "$OUT"

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
cp -a "$OUT/." "$TMP/"
git -C "$TMP" init -q -b gh-pages
git -C "$TMP" remote add origin "$(git remote get-url origin)"
git -C "$TMP" add -A
git -C "$TMP" -c user.name="$(git config user.name || echo clarior)" \
              -c user.email="$(git config user.email || echo clarior@users.noreply.github.com)" \
    commit -q -m "Static export $(date -u +%Y-%m-%dT%H:%M)Z"
git -C "$TMP" push -q --force origin gh-pages
echo "deployed to $BASE_URL"
