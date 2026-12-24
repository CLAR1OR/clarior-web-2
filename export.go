package main

// Static site export for GitHub Pages (or any static host).
//
// Renders every page into <dir> using the directory/index.html URL layout,
// then rewrites root-absolute URLs (href="/...", src="/...") to relative
// ones based on each page's depth, so the site works under any base path
// (e.g. https://user.github.io/clarior-web-2/ or a custom domain at root).

import (
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	rootLinkRE = regexp.MustCompile(`(href|src)="/"`)
	absLinkRE  = regexp.MustCompile(`(href|src)="/`)
	cssURLRE   = regexp.MustCompile(`url\("/static/`)
)

// exportSite writes the full static site from contentDir into dir and
// returns the number of published notes. initRenderer() and
// parseTemplates() must have run already. baseURL is used for the RSS feeds.
// With a statePath the state file is read before and written after a
// successful export; without one nothing is persisted.
func exportSite(dir, contentDir, baseURL, statePath string) (int, error) {
	store := NewStore(contentDir, baseURL)
	if statePath != "" {
		st, err := loadState(statePath)
		if err != nil {
			return 0, err
		}
		store.base = st
	}
	if err := store.Reload(); err != nil {
		return 0, fmt.Errorf("load content: %w", err)
	}
	if err := writeSite(dir, contentDir, baseURL, store); err != nil {
		return 0, err
	}
	if statePath != "" {
		if err := saveState(statePath, store.State()); err != nil {
			return 0, fmt.Errorf("save state: %w", err)
		}
	}
	return len(store.Notes()), nil
}

func writeSite(dir, contentDir, baseURL string, store *Store) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	files := siteFiles(store, baseURL)
	for _, f := range files {
		data, err := f.render()
		if err != nil {
			return err
		}
		if f.path == "404.html" {
			// Served by GitHub Pages for any missing path at any depth:
			// root-absolute links below the base URL's path instead.
			data = []byte(prefixRootLinks(string(data), basePath(baseURL)))
		} else if strings.HasSuffix(f.path, ".html") {
			data = []byte(rewriteRootLinks(string(data), f.depth()))
		}
		if err := writeFile(filepath.Join(dir, filepath.FromSlash(f.path)), data); err != nil {
			return err
		}
	}

	// Static assets (css/js/fonts/katex) from the embedded staticFS, so the
	// binary works from any working directory. Absolute url() refs in CSS are
	// rewritten relative to the stylesheet's own location (static/css/).
	if err := fs.WalkDir(staticFS, "static", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(staticFS, path)
		if err != nil {
			return err
		}
		if strings.HasSuffix(path, ".css") {
			data = cssURLRE.ReplaceAll(data, []byte(`url("../`))
		}
		return writeFile(filepath.Join(dir, filepath.FromSlash(path)), data)
	}); err != nil {
		return fmt.Errorf("copy static: %w", err)
	}

	// Author media next to the .md files (served under /media/ by the server).
	if err := filepath.WalkDir(contentDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(contentDir, path)
		if err != nil {
			return err
		}
		if skipPath(rel) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() || strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return writeFile(filepath.Join(dir, "media", filepath.FromSlash(rel)), data)
	}); err != nil {
		return fmt.Errorf("copy media: %w", err)
	}

	// GitHub Pages: skip Jekyll processing entirely.
	if err := writeFile(filepath.Join(dir, ".nojekyll"), []byte("")); err != nil {
		return err
	}

	// GitHub Pages custom domain. Every deploy replaces the whole gh-pages
	// branch, so the CNAME file must be part of the export or the domain
	// setting is dropped on the next push.
	if host := cnameFor(baseURL); host != "" {
		if err := writeFile(filepath.Join(dir, "CNAME"), []byte(host+"\n")); err != nil {
			return err
		}
	}

	log.Printf("exported %d files to %s", len(files), dir)
	return nil
}

// rewriteRootLinks turns root-absolute URLs into relative ones for a page at
// the given directory depth.
func rewriteRootLinks(html string, depth int) string {
	up := strings.Repeat("../", depth)
	if up == "" {
		up = "./"
	}
	html = rootLinkRE.ReplaceAllString(html, `$1="`+up+`"`)
	html = absLinkRE.ReplaceAllString(html, `${1}="`+up)
	return html
}

// prefixRootLinks puts prefix (a path like "/blog", or "") in front of
// root-absolute URLs.
func prefixRootLinks(html, prefix string) string {
	if prefix == "" {
		return html
	}
	return absLinkRE.ReplaceAllString(html, `${1}="`+prefix+`/`)
}

// basePath is the path of baseURL without the trailing slash ("" at the
// domain root).
func basePath(baseURL string) string {
	u, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil {
		return ""
	}
	return strings.TrimRight(u.Path, "/")
}

// cnameFor returns the custom-domain host for GitHub Pages' CNAME file, or ""
// when baseURL is not a custom domain served at its root (github.io project
// sites, localhost, subpaths, unparsable input).
func cnameFor(baseURL string) string {
	u, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || u.Hostname() == "" {
		return ""
	}
	if strings.Trim(u.Path, "/") != "" {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || net.ParseIP(host) != nil || strings.HasSuffix(host, ".github.io") {
		return ""
	}
	return host
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
