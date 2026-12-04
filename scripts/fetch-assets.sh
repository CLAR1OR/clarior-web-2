#!/usr/bin/env bash
# Downloads JetBrains Mono + KaTeX into static/vendor/ so the browser never
# makes third-party requests. Run automatically during the Docker build; you
# can also run it locally before `go build`.
set -euo pipefail

KATEX_VERSION="0.16.11"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VENDOR="$ROOT/static/vendor"
FONTS="$VENDOR/fonts"
KATEX="$VENDOR/katex"

mkdir -p "$FONTS" "$KATEX"

echo ">> JetBrains Mono"
curl -fsSL "https://cdn.jsdelivr.net/npm/@fontsource/jetbrains-mono@5/files/jetbrains-mono-latin-400-normal.woff2" \
  -o "$FONTS/jetbrains-mono-400.woff2"
curl -fsSL "https://cdn.jsdelivr.net/npm/@fontsource/jetbrains-mono@5/files/jetbrains-mono-latin-700-normal.woff2" \
  -o "$FONTS/jetbrains-mono-700.woff2"

echo ">> KaTeX $KATEX_VERSION"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
curl -fsSL "https://registry.npmjs.org/katex/-/katex-${KATEX_VERSION}.tgz" -o "$TMP/katex.tgz"
tar -xzf "$TMP/katex.tgz" -C "$TMP"
cp "$TMP/package/dist/katex.min.css" "$KATEX/"
cp "$TMP/package/dist/katex.min.js" "$KATEX/"
cp "$TMP/package/dist/contrib/auto-render.min.js" "$KATEX/"
rm -rf "$KATEX/fonts"
cp -r "$TMP/package/dist/fonts" "$KATEX/fonts"

echo ">> assets ready in $VENDOR"
