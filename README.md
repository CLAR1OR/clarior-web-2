# rubenheller.com

Ruben's digital garden: notes and essays from one folder of his Obsidian
vault, rendered by a small Go generator and served by GitHub Pages at
https://rubenheller.com. No tracking, no third-party requests, no JavaScript
except KaTeX (only on pages with math) and the search page.

A markdown file saved into the folder is live after 2 to 3 minutes. Nothing
else to do.

## Writing

The source is `GARDEN_DIR` = `/home/clarior/Syncthing/0 vault/garden/` on
heimdall (Syncthing brings it there from the other devices). Every `.md` file
in it, in any subfolder, is published as a note. **The folder is public**,
attachments included.

A file with one sentence and no frontmatter is a valid note. Everything below
is optional.

```markdown
---
title: How calibrated are you?
type: essay
status: budding
tags: [knowledge]
blurb: One line for lists, search, feed and link previews.
---

Your words here...
```

| Field | Values | Default |
|---|---|---|
| `title` | text | the first `# heading` (outside code blocks), else the filename without `.md` |
| `type` | `note`, `essay` | `note` |
| `status` | `seedling`, `budding`, `evergreen` (`complete` = `evergreen`) | `seedling` |
| `tags` | list `[a, b]` or text `a, b`; `tag` takes a single one | none |
| `blurb` | one line (`description` works too) | none |
| `date` | `2026-12-24`, `2026-12-24 18:30`, RFC 3339 (`pubDatetime`, `pubDate` work too) | the file's modification day when the publisher first saw it, then fixed |
| `updated` | same formats | the last day with a counted edit (see below), else `date` |
| `lang` | `en`, `de` | `en` |
| `slug` | used as given: write it lowercase with hyphens | from the filename |
| `draft` | `true` hides the note | `false` |

An unknown `type`, `status` or `lang` is a warning in the log and falls back
to the default; a typo never drops a note. Broken YAML does not stop the
publish either: the note goes out with the frontmatter block as text at the
top. **Careful: then `draft: true` does not apply either.** For anything
private, the `_` prefix (below) is the safer brake.

What the fields do:

- **Status** shows as a small grey plant symbol directly in front of the
  date: a sprout with two leaves (seedling), a stem with leaves and a bud
  (budding), a conifer (evergreen). The word is the tooltip. In lists the
  date is the last edit, on the note itself the symbol stands in front of
  "started <date>". The stream on the start page has no symbol.
- **Tags** become topics: `/topics/<tag>/`, counted on `/topics/`. Case and
  umlaut spelling do not matter (`Wissen` and `wissen` are one topic).
- **Edits:** the publisher remembers every note in
  `GARDEN_DIR/.garden/state.json` (never published). When the length of the
  text changed by at least 40 characters since the last counted edit, the day
  counts as edited: the note shows "last edited <date>" and the stream on the
  start page gets a `~` line. Small fixes add up until they reach 40
  characters. One edit per day at most, days in Europe/Berlin.
- **Slug and URL:** `Über Größe.md` becomes `/ueber-groesse/` (lowercase,
  umlauts transliterated, spaces and `_` become `-`, other characters
  dropped). Subfolders do not show up in the URL.

### Markdown

- GitHub-flavoured markdown, tables, highlighted code blocks, raw HTML.
- **Wikilinks** as in Obsidian: `[[Note]]`, `[[Note|label]]`,
  `[[Note#Section]]`, `[[#Section]]`. The target is a filename, slug or title
  (case does not matter). A target that does not exist or is not published
  shows as dotted-underlined text, never as a dead link. The linked note
  lists the linking paragraph under "links to this note".
- **Embeds:** `![[image.png]]`, `![[image.png|300]]` (width),
  `![[image.png|300x200]]`. The file is found by name anywhere in the folder
  (several with the same name: the shortest path wins). `![[file.xlsx]]` and
  `![[Note]]` become links; there is no transclusion.
- **Images the markdown way:** `![alt](/media/images/palstek.jpg)`. Every
  file that is not `.md` is published under `/media/<path in the folder>`.
- **Footnotes** `[^1]` stand in the right margin on screens from 1100 px
  wide and as a list at the end below that. A footnote that contains a list,
  code or a quote turns the margin notes off for the whole note (the list at
  the end stays).
- **Math:** `$…$`, `$$…$$`, `\(…\)`, `\[…\]`, rendered by KaTeX, which is
  only loaded on pages that contain math.
- **Comments:** `%%…%%` (also over several lines) is removed before
  rendering. An unclosed `%%` hides the rest of the note.
- A first `# heading` equal to the title is not shown twice.

### Special files (top level of the folder only)

| File | Becomes |
|---|---|
| `home.md` | intro text at the top of the start page |
| `about.md` | `/about/`, in the navigation |
| `projects.md` | `/projects/`, in the navigation |

Their frontmatter is ignored (also `draft`). Without the file, the page and
its navigation entry do not exist.

### Never published

- `draft: true`, and a `date` in the future. A future note appears with the
  first deploy after its date, and a deploy only runs when something in the
  folder changed (or with `FORCE=1`, see below).
- Any file or folder whose name starts with `_` or `.` (`_wip/`, `_idea.md`,
  `.obsidian/`, `.garden/`).
- Syncthing conflict copies (`.sync-conflict-` in the name).

### Reserved slugs

`writing` `notes` `essays` `topics` `about` `projects` `static` `media`
`thoughts` `stories` `search` `feed` `index` `404` `home` are pages of the
site (or redirects from old ones). A note with one of these slugs, or two
notes with the same slug, stop the publish with a message naming the files
(HUD notification); the live site stays as it was until it is fixed.

## Taking a note down

Delete it, move it into a `_` folder (`_wip/`) or set `draft: true`. The
next publish removes the page, within 1 to 3 minutes (a deletion is faster:
it skips the quiet period).

What the site cannot take back:

- GitHub Pages caches pages for up to 10 minutes
  (`cache-control: max-age=600`), so a page someone just opened can stay
  reachable that long.
- Every deploy replaces `gh-pages` with one fresh commit, so old versions are
  not in the branch history. GitHub still serves a replaced commit to anyone
  who knows its hash (checked: an export commit replaced 15 minutes earlier
  was still there). Something that must be gone for sure needs GitHub
  support.
- Feed readers and search engines may have kept a copy.

## Preview (server mode)

```sh
cd "/home/clarior/Syncthing/1 projects/clarior-web-2"
CONTENT_DIR="/home/clarior/Syncthing/0 vault/garden" ~/go-toolchain/bin/go run . \
  -state "/home/clarior/Syncthing/0 vault/garden/.garden/state.json"
# open http://localhost:8080 (from the tailnet: http://heimdall:8080)
```

The server serves the same pages as the export and reloads within a second
after a change. With `-state` it only reads the state file (dates as on the
live site); without it, dates come from the frontmatter and the file times.
Drafts are not shown. `CONTENT_DIR` is required: its default `./content` is
the folder of the old repo layout and no longer exists. Fonts and KaTeX must
be in `static/vendor/` first (`bash scripts/fetch-assets.sh`; the installer
does it too).

Export into a folder, to look at the files:

```sh
CONTENT_DIR="/home/clarior/Syncthing/0 vault/garden" BASE_URL=https://rubenheller.com \
  ~/go-toolchain/bin/go run . -export /tmp/site
```

Without `-state` this writes nothing back into the vault.

## How publishing works

The user timer `clarior-publish.timer` on heimdall runs `scripts/publish.sh`
every minute:

1. Fingerprint of all publishable files (size, mtime, path), the installed
   binary and the target. Same as at the last deploy: exit.
2. A file arrived less than 45 s ago (`QUIET_SECS`, measured by ctime,
   because Syncthing keeps the mtime of the device the file came from):
   exit, Syncthing may still be busy. The next tick tries again.
3. Export with the installed binary `~/.local/share/clarior/clarior`, which
   also updates `GARDEN_DIR/.garden/state.json`.
4. Safety net: no deploy when the export has no `index.html`, no notes, or
   fewer than half the notes of the last deploy (a half-synced or wrong
   folder). `FORCE=1` overrides the last check.
5. Push the export as one fresh commit to `gh-pages`; GitHub Pages builds it
   in 30 to 60 s.

Measured: a new note was live after 107 s, a deleted one gone after 76 s.

Errors go to the HUD ("Blog-Publish fehlgeschlagen") once per distinct
error, not every minute. A successful deploy, or a tick that finds the folder
unchanged, resets that, so an error that comes back is reported again.

## Deploying code

Changes to the Go code, templates or CSS go live only through the installer:

```sh
bash install/install-publisher.sh
```

It fetches fonts and KaTeX when one is missing, runs `go test ./...` and
`go vet ./...` (stops on red), builds `~/.local/share/clarior/clarior`,
creates `~/.config/clarior/publish.env` if missing, installs and enables the
timer from `install/systemd/`, then publishes once with `FORCE=1`. A half-done
working tree therefore cannot break the live site.

Exception: the timer runs `scripts/publish.sh` straight from this checkout,
so a change to that script is live with the next tick, without the
installer. Do not save it in the middle of a tick (once a minute, a few
seconds long).

Tests: `~/go-toolchain/bin/go test ./... && ~/go-toolchain/bin/go vet ./...`.
`publish_test.go` runs the real `publish.sh` against a temporary home and a
local bare repo (no network); `readme_test.go` checks that this README names
every frontmatter field, allowed value and reserved slug.

## Troubleshooting

| Look at | For |
|---|---|
| `~/.local/state/clarior/publish.log` | one line per deploy (`deployed published=<n> commit=<sha>`) and per new error; idle ticks write nothing |
| `journalctl --user -u clarior-publish -n 20` | whether the ticks run and how they end |
| `systemctl --user list-timers clarior-publish.timer` | is the timer active, when is the next tick |
| `FORCE=1 bash scripts/publish.sh` | deploy now, also when unchanged or shrunk |
| `gh api repos/CLAR1OR/clarior-web-2/pages/builds/latest --jq .status` | GitHub's build (`built`) |

The export's warnings (unknown values, ambiguous embeds) are not in the log;
run the export above to see them.

Common errors:

- **Reserved or duplicate slug:** rename one file or set `slug:`.
- **`state.json` broken** (not JSON, wrong version): the export stops instead
  of resetting all dates. Repair the file or delete it; then every note gets
  its date again from the frontmatter or the file time, and the edit history
  starts over.
- **Safety net** after a big clean-up: `FORCE=1 bash scripts/publish.sh`.
- **Binary missing:** `bash install/install-publisher.sh`.

State files in `~/.local/state/clarior/`: `last-fingerprint`, `last-count`,
`last-error`, `publish.lock`, `publish.log`.

## URLs

| URL | Content |
|---|---|
| `/` | intro (`home.md`), essays and notes (5 each, last edited first), stream (`+` new, `~` edited, newest 30) |
| `/<slug>/` | a note or essay |
| `/writing/` | all essays (`#essays`), then all notes (`#notes`), each last edited first; a type without notes has no section |
| `/topics/`, `/topics/<tag>/` | tags with counts, notes per tag |
| `/search/` | full-text search over a static index (`/search-index.json`); `/` focuses the field, `?q=` works as a link |
| `/about/`, `/projects/` | only when the file exists |
| `/feed.xml` | RSS with every note (title, link, blurb); `/thoughts.xml` is a copy for old subscribers. No visible link: feed readers find it through `<link rel="alternate">` in the head of every page |
| `/sitemap.xml`, `/robots.txt` | for search engines |
| `/media/<path>` | files from the folder |
| `/notes/`, `/essays/` | redirects to `/writing/#notes` and `/writing/#essays` (the lists had their own pages before) |
| `/thoughts/<slug>/`, `/thoughts/`, `/thoughts/<tag>/`, `/stories/` | redirects from the old site |

The navigation is `writing` (as soon as one note or essay exists), `topics`
(as soon as one tag exists), `about` and `projects` (when the file exists)
and `search`. A note or essay marks `writing` as the current entry. There is
no footer.

## Domain and DNS

DNS for `rubenheller.com` is at Cloudflare: four A records `@` →
`185.199.108.153` to `185.199.111.153`, CNAME `www` → `clar1or.github.io`.
Keep both on "DNS only" (proxy off), otherwise GitHub cannot renew the TLS
certificate. `www` redirects to the apex domain, http to https.

Every export writes a `CNAME` file from `BASE_URL`: each deploy replaces the
whole `gh-pages` branch, and without the file the custom domain would be
dropped. Setting the custom domain again in the Pages settings turns
"Enforce HTTPS" off; switch it back on.

## Configuration

Binary (`clarior`):

| Setting | Default | Purpose |
|---|---|---|
| `CONTENT_DIR` | `./content` (gone, always set it) | the notes (`GARDEN_DIR`) |
| `BASE_URL` | `http://localhost:8080` | absolute links in feed, sitemap, `CNAME` |
| `ADDR` | `:8080` | listen address of the server mode |
| `-export DIR` | off | write the static site into DIR and exit |
| `-state FILE` | off | first-seen and edit dates; the export updates the file, the server only reads it |

Publisher (`~/.config/clarior/publish.env`): `GARDEN_DIR`, `BASE_URL`
(`https://rubenheller.com`), `REPO_URL`
(`https://github.com/CLAR1OR/clarior-web-2.git`), `QUIET_SECS` (`45`).

## Repo layout

```
*.go, *_test.go          generator, server mode and tests (package main)
templates/               html/template pages; base.html is the frame
static/                  CSS, favicon, search.js; vendor/ (fonts, KaTeX) is fetched, not committed
scripts/publish.sh       the publisher the timer runs
scripts/fetch-assets.sh  fonts and KaTeX into static/vendor/
install/                 installer and systemd user units
testdata/garden/         fixture folder for the tests
mockups/                 design mockups the current design was chosen from (not exported)
```

Templates, CSS, fonts and KaTeX are embedded into the binary; only the
folder lives outside.
