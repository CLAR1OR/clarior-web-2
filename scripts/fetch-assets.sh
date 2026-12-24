#!/usr/bin/env bash
# Downloads JetBrains Mono, IBM Plex Sans + KaTeX into static/vendor/ so the browser never
# makes third-party requests. They are embedded into the binary, so run this
# before `go build` / `go run .`; install/install-publisher.sh runs it when
# a file is missing.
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

echo ">> IBM Plex Sans"
for f in 400-normal:400 400-italic:400-italic 600-normal:600; do
  curl -fsSL "https://cdn.jsdelivr.net/npm/@fontsource/ibm-plex-sans@5/files/ibm-plex-sans-latin-${f%%:*}.woff2" \
    -o "$FONTS/ibm-plex-sans-${f#*:}.woff2"
done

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
