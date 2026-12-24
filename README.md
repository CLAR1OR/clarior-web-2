# clarior

A minimal, terminal-flavoured personal blog. White-on-black, monospace, no
JavaScript frameworks, no tracking. Articles are plain markdown files in one
folder of an Obsidian vault (`GARDEN_DIR`); a timer on heimdall publishes
changes to https://rubenheller.com within 2 to 3 minutes.

## What it does

- **Landing page** — an ASCII circle and the name `clarior`, which swaps to
  `ruben` on hover (desktop) or tap (mobile).
- **Sections** — `thoughts`, `stories`, `projects`, `about`.
- **thoughts / stories** — lists of articles (newest first) with date + blurb.
- **projects / about** — single markdown pages.
- **RSS** — `/feed.xml` (everything), `/thoughts.xml`, `/stories.xml`.
- **Markdown** — GitHub-flavoured, syntax-highlighted code, images, footnotes,
  and LaTeX math (rendered with bundled KaTeX). Everything is served locally;
  the browser makes no third-party requests.

## Writing

Content lives in `GARDEN_DIR` (on heimdall:
`/home/clarior/Syncthing/0 vault/garden/`), not in this repo. Every `.md` file
in it (recursively) is a note. Frontmatter is optional:

```markdown
---
title: On Clarity       # default: first "# heading", else the filename
date: 2026-05-28        # default: file modification time
tags: [knowledge]
blurb: A one-line teaser shown in the list.
draft: false            # true (or a future date) hides it
---

Your words here...
```

A file with just one sentence and no frontmatter is published too.

Layout of `GARDEN_DIR`:

```
garden/
  about.md              # the /about page
  on-clarity.md         # /thoughts/on-clarity/
  images/palstek.jpg    # /media/images/palstek.jpg
  _wip/draft.md         # never published (leading "_")
```

Notes:

- The **URL** is `/thoughts/<slug>/`; the slug is the filename (umlauts
  transliterated: `Über Größe.md` → `ueber-groesse`) or a `slug:` field. A
  `stories` tag puts a note under `/stories/` instead.
- A leading `# heading` equal to the title is not repeated in the body.
- **Never published:** `draft: true`, a future `date`, any file or folder
  starting with `_` or `.`, Syncthing conflict copies (`.sync-conflict-`), and
  Obsidian comments `%%...%%`.
- **Media**: every other file in `GARDEN_DIR` is public under
  `/media/<path>` (same exceptions). The folder is public, attachments too.

## Local preview (server mode)

```sh
CONTENT_DIR="/home/clarior/Syncthing/0 vault/garden" ~/go-toolchain/bin/go run .
# open http://localhost:8080, edits show up within ~1 second
```

## Run with Docker

```sh
docker compose up --build
# open http://localhost:8080
```

`docker-compose.yml` bind-mounts `GARDEN_DIR` read-only into the container.

## Configuration

| Env var       | Default                   | Purpose                              |
|---------------|---------------------------|--------------------------------------|
| `CONTENT_DIR` | `./content`               | Where the markdown lives (`GARDEN_DIR`) |
| `ADDR`        | `:8080`                   | Listen address                       |
| `BASE_URL`    | `http://localhost:8080`   | Absolute base for RSS links          |

## Static export (GitHub Pages)

The site is live at https://rubenheller.com (GitHub Pages, `gh-pages` branch).
GitHub Pages cannot run the Go server, so the binary renders the whole site
to static files instead:

```sh
bash scripts/fetch-assets.sh          # fonts + KaTeX (once)
BASE_URL=https://rubenheller.com go run . -export out
```

`out/` contains the full site (directory-per-page layout, relative links so it
works under any base path, `?tag=` filters as real pages, feeds, media, and a
`CNAME` file when `BASE_URL` is a custom domain).

`bash scripts/deploy-pages.sh` runs the export and replaces the `gh-pages`
branch with it (finds `go` on PATH or in `~/go-toolchain/bin/go`).

DNS for `rubenheller.com` is at Cloudflare. Keep both records (`@`, `www`) on
"DNS only" (proxy off), otherwise GitHub cannot issue or renew the TLS
certificate.

## How it's built

A single small Go binary (≈ a few MB) serves everything. Templates, CSS, fonts,
and KaTeX are embedded into the binary at build time; only `GARDEN_DIR` lives
outside. The runtime image is `distroless/static`, so the
container is tiny and has no shell or package manager to worry about.
