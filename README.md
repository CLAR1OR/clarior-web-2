# clarior

A minimal, terminal-flavoured personal blog. White-on-black, monospace, no
JavaScript frameworks, no tracking. Articles are plain markdown files you `scp`
to the server; a file-watcher rebuilds within a second.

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

Each article is a `.md` file with YAML frontmatter:

```markdown
---
title: On Clarity
date: 2026-05-28
tags: [thoughts]        # "thoughts" or "stories" decides the section
blurb: A one-line teaser shown in the list.
draft: false           # true (or a future date) hides it
---

# On Clarity

Your words here...
```

Layout of the content directory:

```
content/
  about.md              # the /about page
  projects.md           # the /projects page
  thoughts/
    on-clarity.md       # appears under /thoughts
  stories/
    the-cartographer.md # appears under /stories
```

Notes:

- The **section** comes from the `tags` field (`thoughts` / `stories`). The
  folder is just for your own tidiness; a thoughts article can live anywhere.
- The **URL** is `/<section>/<slug>`, where the slug is the filename (or a
  `slug:` field).
- **Images**: drop them in `content/` and reference them as
  `![alt](/media/path/to/image.png)` — anything under `content/` is served at
  `/media/` (except the raw `.md` files).
- **Drafts**: set `draft: true`, or give it a future `date`, to keep it hidden
  until you're ready.

## Run locally (Docker)

```sh
docker compose up --build
# open http://localhost:8080
```

`docker-compose.yml` bind-mounts `./content` into the container, so editing or
adding a file under `content/` updates the live site within ~1 second.

## Deploy to your server

1. Copy this repo to the server (or just build the image there):

   ```sh
   git clone <repo> ~/clarior && cd ~/clarior
   ```

2. Set your domain in `docker-compose.yml`:

   ```yaml
   environment:
     BASE_URL: "https://your-domain.tld"
   ```

3. Start it:

   ```sh
   docker compose up -d --build
   ```

4. Point your reverse proxy at `127.0.0.1:8080`. Example (Caddy):

   ```
   your-domain.tld {
       reverse_proxy 127.0.0.1:8080
   }
   ```

   Nginx:

   ```nginx
   location / {
       proxy_pass http://127.0.0.1:8080;
       proxy_set_header Host $host;
   }
   ```

### Publishing a new post

```sh
scp my-new-post.md user@server:~/clarior/content/thoughts/
```

That's it — the watcher picks it up and the post is live on refresh. No restart,
no rebuild command.

## Configuration

| Env var       | Default                   | Purpose                              |
|---------------|---------------------------|--------------------------------------|
| `CONTENT_DIR` | `/content`                | Where the markdown lives             |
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
and KaTeX are embedded into the binary at build time; only your `content/`
directory lives outside. The runtime image is `distroless/static`, so the
container is tiny and has no shell or package manager to worry about.
