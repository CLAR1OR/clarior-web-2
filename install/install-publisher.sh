#!/usr/bin/env bash
# Install or update the publisher on heimdall. Builds the binary from this
# checkout (only with green tests), installs the systemd user timer and
# publishes once. Afterwards content deploys by itself; code changes go live
# only through this script, so a half-done working tree cannot break the site.
#
#   bash install/install-publisher.sh
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

GO="${GO:-$(command -v go || echo "$HOME/go-toolchain/bin/go")}"
SHARE="$HOME/.local/share/clarior"
ENV_FILE="$HOME/.config/clarior/publish.env"
UNITS="$HOME/.config/systemd/user"
EXPECTED="$HOME/Syncthing/1 projects/clarior-web-2"

[ -x "$GO" ] || { echo "go not found: $GO (set GO=/path/to/go)" >&2; exit 1; }
if [ "$(pwd -P)" != "$(cd "$EXPECTED" 2>/dev/null && pwd -P)" ]; then
    echo "warning: the service runs $EXPECTED/scripts/publish.sh, not this checkout ($(pwd))" >&2
fi

# 1. Fonts and KaTeX must exist before the build: they are embedded.
#    Re-fetch when any of them is missing (a checkout from before a font
#    was added has katex/ but not the new font).
echo ">> assets"
for f in katex/katex.min.js katex/auto-render.min.js \
    fonts/jetbrains-mono-400.woff2 fonts/jetbrains-mono-700.woff2 \
    fonts/ibm-plex-sans-400.woff2 fonts/ibm-plex-sans-400-italic.woff2 fonts/ibm-plex-sans-600.woff2; do
    if [ ! -f "static/vendor/$f" ]; then
        bash scripts/fetch-assets.sh
        break
    fi
done

# 2. Only a green tree gets installed.
echo ">> tests"
"$GO" test ./...
"$GO" vet ./...

# 3. Build next to the target and rename, so a running tick never sees a
#    half-written binary.
echo ">> build $SHARE/clarior"
mkdir -p "$SHARE"
"$GO" build -o "$SHARE/clarior.new" .
mv -f "$SHARE/clarior.new" "$SHARE/clarior"

if [ ! -f "$ENV_FILE" ]; then
    echo ">> config $ENV_FILE"
    mkdir -p "$(dirname "$ENV_FILE")"
    cat >"$ENV_FILE" <<EOF
# clarior publisher (scripts/publish.sh)
GARDEN_DIR="$HOME/Syncthing/0 vault/garden"
BASE_URL=https://rubenheller.com
REPO_URL=https://github.com/CLAR1OR/clarior-web-2.git
QUIET_SECS=45
EOF
fi

# 4. Timer: every minute, 2 min after boot.
echo ">> systemd"
mkdir -p "$UNITS"
cp install/systemd/clarior-publish.service install/systemd/clarior-publish.timer "$UNITS/"
systemctl --user daemon-reload
systemctl --user enable --now clarior-publish.timer

# 5. Publish once with the new binary.
echo ">> publish"
FORCE=1 bash scripts/publish.sh
echo ">> done. last log line: $(tail -n 1 "$HOME/.local/state/clarior/publish.log" 2>/dev/null || echo none)"
