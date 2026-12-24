#!/usr/bin/env bash
# Export the static site and publish it to the gh-pages branch (GitHub Pages).
# Each run replaces gh-pages with a single fresh commit. With a custom-domain
# BASE_URL the export contains the CNAME file GitHub Pages needs.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

BASE_URL="${BASE_URL:-https://rubenheller.com}"
GO="${GO:-$(command -v go || echo "$HOME/go-toolchain/bin/go")}"
OUT="out"

[ -x "$GO" ] || { echo "go not found: $GO (set GO=/path/to/go)"; exit 1; }
[ -d static/vendor/katex ] || bash scripts/fetch-assets.sh

rm -rf "$OUT"
BASE_URL="$BASE_URL" "$GO" run . -export "$OUT"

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
