#!/usr/bin/env bash
# Downloads the web fonts used by the three mockup variants into mockups/fonts/
# (git-ignored, same convention as static/vendor/fonts/). The mockups make no
# third-party requests once this has run.
#
# P4: copy the lines for the chosen variant into scripts/fetch-assets.sh.
set -euo pipefail

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/fonts"
mkdir -p "$DIR"
FS="https://cdn.jsdelivr.net/npm/@fontsource"
FSV="https://cdn.jsdelivr.net/npm/@fontsource-variable"

get() { curl -fsSL "$1" -o "$DIR/$2"; echo "  $2"; }

echo ">> A terminal: JetBrains Mono + IBM Plex Sans"
get "$FS/jetbrains-mono@5/files/jetbrains-mono-latin-400-normal.woff2" jetbrains-mono-400.woff2
get "$FS/jetbrains-mono@5/files/jetbrains-mono-latin-700-normal.woff2" jetbrains-mono-700.woff2
get "$FS/ibm-plex-sans@5/files/ibm-plex-sans-latin-400-normal.woff2" ibm-plex-sans-400.woff2
get "$FS/ibm-plex-sans@5/files/ibm-plex-sans-latin-400-italic.woff2" ibm-plex-sans-400-italic.woff2
get "$FS/ibm-plex-sans@5/files/ibm-plex-sans-latin-600-normal.woff2" ibm-plex-sans-600.woff2

echo ">> B garden: Fira Sans + Fira Code"
get "$FS/fira-sans@5/files/fira-sans-latin-300-normal.woff2" fira-sans-300.woff2
get "$FS/fira-sans@5/files/fira-sans-latin-400-normal.woff2" fira-sans-400.woff2
get "$FS/fira-sans@5/files/fira-sans-latin-400-italic.woff2" fira-sans-400-italic.woff2
get "$FS/fira-sans@5/files/fira-sans-latin-600-normal.woff2" fira-sans-600.woff2
get "$FS/fira-code@5/files/fira-code-latin-400-normal.woff2" fira-code-400.woff2

echo ">> C paper: Source Serif 4 (variable)"
get "$FSV/source-serif-4@5/files/source-serif-4-latin-wght-normal.woff2" source-serif-4.woff2
get "$FSV/source-serif-4@5/files/source-serif-4-latin-wght-italic.woff2" source-serif-4-italic.woff2

echo ">> fonts ready in $DIR"
