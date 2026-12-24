package main

// Static site export for GitHub Pages (or any static host).
//
// Renders every page into <dir> using the directory/index.html URL layout,
// then rewrites root-absolute URLs (href="/...", src="/...") to relative
// ones based on each page's depth, so the site works under any base path
// (e.g. https://user.github.io/clarior-web-2/ or a custom domain at root).
//
// Query-string tag filters (?tag=x) become real pages: /<section>/<tag>/index.html.

import (
	"bytes"
	"fmt"
	"html/template"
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
	tagLinkRE  = regexp.MustCompile(`href="/(thoughts|stories)\?tag=([^"]+)"`)
	rootLinkRE = regexp.MustCompile(`(href|src)="/"`)
	absLinkRE  = regexp.MustCompile(`(href|src)="/`)
	cssURLRE   = regexp.MustCompile(`url\("/static/`)
)

// exportSite writes the full static site from contentDir into dir and
// returns the number of published notes. initRenderer() and
// parseTemplates() must have run already. baseURL is used for the RSS feeds.
func exportSite(dir, contentDir, baseURL string) (int, error) {
	store := NewStore(contentDir, baseURL)
	if err := store.Reload(); err != nil {
		return 0, fmt.Errorf("load content: %w", err)
	}
	if err := writeSite(dir, contentDir, baseURL, store); err != nil {
		return 0, err
	}
	return len(store.List("thoughts")) + len(store.List("stories")), nil
}

func writeSite(dir, contentDir, baseURL string, store *Store) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	type page struct {
		path  string // relative, e.g. "thoughts/my-post/index.html"
		depth int    // directory depth below site root
		kind  string
		data  any
	}

	var pages []page
	pages = append(pages, page{"index.html", 0, "landing", struct{ Meta }{Meta{Title: "", Active: ""}}})
	pages = append(pages, page{"404.html", 0, "notfound", struct{ Meta }{Meta{Title: "404", Active: ""}}})

	for _, section := range []string{"thoughts", "stories"} {
		all := store.List(section)
		pages = append(pages, page{section + "/index.html", 1, "list", listView(section, all, "")})
		for _, tag := range secondaryTags(all, section) {
			pages = append(pages, page{section + "/" + tag + "/index.html", 2, "list", listView(section, all, tag)})
		}
		for _, a := range all {
			pages = append(pages, page{
				section + "/" + a.Slug + "/index.html", 2, "article",
				struct {
					Meta
					Article *Article
				}{Meta{Title: a.Title, Active: section}, a},
			})
		}
	}
	for _, name := range []string{"about", "projects"} {
		if p := store.Page(name); p != nil {
			pages = append(pages, page{name + "/index.html", 1, "page", struct {
				Meta
				HTML template.HTML
			}{Meta{Title: name, Active: name}, p.HTML}})
		}
	}

	for _, p := range pages {
		var buf bytes.Buffer
		if err := templates[p.kind].ExecuteTemplate(&buf, "base", p.data); err != nil {
			return fmt.Errorf("render %s: %w", p.path, err)
		}
		htmlOut := rewriteRootLinks(buf.String(), p.depth)
		if err := writeFile(filepath.Join(dir, filepath.FromSlash(p.path)), []byte(htmlOut)); err != nil {
			return err
		}
	}

	// RSS feeds with absolute links.
	for section, name := range map[string]string{"": "feed.xml", "thoughts": "thoughts.xml", "stories": "stories.xml"} {
		xml := store.Feed(section)
		if xml == "" {
			continue
		}
		if err := writeFile(filepath.Join(dir, name), []byte(xml)); err != nil {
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

	log.Printf("exported %d pages to %s", len(pages), dir)
	return nil
}

func listView(section string, all []*Article, tag string) any {
	return struct {
		Meta
		Section   string
		Articles  []*Article
		Tags      []string
		ActiveTag string
	}{
		Meta{Title: section, Active: section},
		section,
		filterByTag(all, tag),
		secondaryTags(all, section),
		tag,
	}
}

// rewriteRootLinks turns root-absolute URLs into relative ones for a page at
// the given directory depth, after mapping ?tag= links to real paths.
func rewriteRootLinks(html string, depth int) string {
	html = tagLinkRE.ReplaceAllString(html, `href="/$1/$2/"`)
	up := strings.Repeat("../", depth)
	if up == "" {
		up = "./"
	}
	html = rootLinkRE.ReplaceAllString(html, `$1="`+up+`"`)
	html = absLinkRE.ReplaceAllString(html, `${1}="`+up)
	return html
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
