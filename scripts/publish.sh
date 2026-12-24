#!/usr/bin/env bash
# Publish GARDEN_DIR to GitHub Pages: export with the installed binary and
# replace the gh-pages branch with one fresh commit. Run every minute by
# clarior-publish.timer; does nothing while the folder is unchanged.
#
#   FORCE=1 bash scripts/publish.sh   # deploy even if unchanged / shrunk
#
# Config: ~/.config/clarior/publish.env (GARDEN_DIR, BASE_URL, REPO_URL,
# QUIET_SECS). State and log: ~/.local/state/clarior/.
set -euo pipefail

ENV_FILE="$HOME/.config/clarior/publish.env"
BIN="$HOME/.local/share/clarior/clarior"
STATE="$HOME/.local/state/clarior"
LOG="$STATE/publish.log"
TMP=""
mkdir -p "$STATE"

# One run at a time; an overlapping tick just leaves.
exec 9>"$STATE/publish.lock"
flock -n 9 || exit 0

log() { printf '%s %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$*" >>"$LOG"; }

# fail REASON: no deploy. Logs and notifies the HUD once per distinct
# reason (the timer retries every minute; no spam), then exits 1.
fail() {
    local hash
    hash="$(printf '%s' "$1" | sha256sum | cut -d' ' -f1)"
    if [ "$hash" != "$(cat "$STATE/last-error" 2>/dev/null)" ]; then
        log "FAILED: $1"
        if hermes-notify --profile coder --kind notification \
            --title "Blog-Publish fehlgeschlagen" "$(tail -n 10 "$LOG")" >/dev/null 2>&1; then
            printf '%s\n' "$hash" >"$STATE/last-error"
        else
            log "hermes-notify failed, will retry on the next failure"
        fi
    fi
    exit 1
}
trap 'fail "unexpected error (exit $?) at line $LINENO: $BASH_COMMAND"' ERR

[ -f "$ENV_FILE" ] || fail "config missing: $ENV_FILE"
# shellcheck source=/dev/null
. "$ENV_FILE"
BASE_URL="${BASE_URL:-https://rubenheller.com}"
REPO_URL="${REPO_URL:-https://github.com/CLAR1OR/clarior-web-2.git}"
[ -d "${GARDEN_DIR:-}" ] || fail "GARDEN_DIR is not a directory: ${GARDEN_DIR:-unset}"
[ -x "$BIN" ] || fail "binary missing: $BIN (run install/install-publisher.sh)"

# Fingerprint: every publishable file (size, mtime, path), the binary and the
# target. Entries starting with "." or "_" are pruned by name like skipPath
# does in the binary: the publisher's own .garden/state.json, Syncthing temp
# files and drafts under _wip/ never trigger a deploy. The path comes last
# because it may contain spaces.
LIST="$(find "$GARDEN_DIR" -mindepth 1 \( -name '.*' -o -name '_*' \) -prune -o -type f -printf '%s %T@ %P\n' | sort)"
FP="$({ printf '%s\n' "$LIST"; sha256sum <"$BIN"; echo "$BASE_URL $REPO_URL"; } | sha256sum | cut -d' ' -f1)"
if [ "${FORCE:-0}" != 1 ] && [ "$FP" = "$(cat "$STATE/last-fingerprint" 2>/dev/null)" ]; then
    rm -f "$STATE/last-error" # live site matches the folder: healthy again
    exit 0
fi

# Quiet period: a file changed less than QUIET_SECS ago means a sync may be
# in progress. Exit; the next tick tries again. Uses the ctime, not the
# mtime: Syncthing keeps the source device's mtime (old, or in the future on
# a skewed clock), the ctime is when the file landed here.
NEWEST="$(find "$GARDEN_DIR" -mindepth 1 \( -name '.*' -o -name '_*' \) -prune -o -type f -printf '%C@\n' | awk '$1 > m { m = $1 } END { printf "%d", m }')"
if [ $(( $(date +%s) - NEWEST )) -lt "${QUIET_SECS:-45}" ]; then
    exit 0
fi

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

if ! CONTENT_DIR="$GARDEN_DIR" BASE_URL="$BASE_URL" "$BIN" -export "$TMP/out" -state "$GARDEN_DIR/.garden/state.json" >"$TMP/stdout" 2>"$TMP/stderr"; then
    # Go log lines start with "YYYY/MM/DD HH:MM:SS "; drop that and the
    # random temp dir so the same failure hashes the same on every tick.
    sed -e 's#^[0-9/]* [0-9:]* ##' -e "s#$TMP#<tmp>#g" "$TMP/stderr" | tail -n 1 >"$TMP/err"
    fail "export failed: $(cat "$TMP/err")"
fi
PUBLISHED="$(sed -n 's/^published=\([0-9][0-9]*\)$/\1/p' "$TMP/stdout")"

# Safety net against a half-synced or empty folder.
[ -f "$TMP/out/index.html" ] || fail "safety: export has no index.html"
[ "${PUBLISHED:-0}" -ge 1 ] || fail "safety: published=${PUBLISHED:-0}, refusing to deploy an empty garden ($GARDEN_DIR)"
LAST="$(cat "$STATE/last-count" 2>/dev/null || echo 0)"
if [ "${FORCE:-0}" != 1 ] && [ $(( PUBLISHED * 2 )) -lt "${LAST:-0}" ]; then
    fail "safety: published=$PUBLISHED is less than half of the last deploy ($LAST); FORCE=1 overrides"
fi

git -C "$TMP/out" init -q -b gh-pages
git -C "$TMP/out" add -A
git -C "$TMP/out" -c user.name=clarior -c user.email=clarior@users.noreply.github.com \
    commit -q -m "Static export $(date -u +%Y-%m-%dT%H:%M:%SZ)"
git -C "$TMP/out" push -q --force "$REPO_URL" HEAD:gh-pages

printf '%s\n' "$FP" >"$STATE/last-fingerprint"
printf '%s\n' "$PUBLISHED" >"$STATE/last-count"
rm -f "$STATE/last-error"
log "deployed published=$PUBLISHED commit=$(git -C "$TMP/out" rev-parse --short HEAD)"
