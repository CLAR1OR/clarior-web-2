package main

// The page list of the site, shared by the static export and the preview
// server, so both always serve the same URLs.

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"html/template"
	"sort"
	"strings"
	"time"
)

// Meta is embedded into every page's view-model so the base layout can render
// the <title>, the navigation and the active-menu marker.
type Meta struct {
	Title  string
	Page   string // body class page-<Page>: "home" | "list" | "note" | "page" | "search" | "404"
	Active string // "writing" | "topics" | "about" | "projects" | "search" | ""
	Math   bool   // the page has math and loads KaTeX
	Desc   string // meta description (the note's blurb)
	Nav    []NavLink
}

// NavLink is one entry of the main navigation.
type NavLink struct{ Name, Href string }

// listData is the view-model of a plain note list (one topic).
type listData struct {
	Meta
	Parent   *NavLink // shown in front of the title, e.g. topics / <tag>
	Articles []*Article
}

// reservedSlugs are top-level paths the site itself uses (or will use, or
// used before). A note with one of these slugs would shadow a page.
var reservedSlugs = map[string]bool{
	"writing": true, "notes": true, "essays": true, "topics": true, "about": true, "projects": true,
	"static": true, "media": true, "thoughts": true, "stories": true, "search": true,
	"feed": true, "index": true, "404": true, "home": true,
}

// legacyCutoff: notes dated before it existed under /thoughts/<slug>/ and
// keep a redirect stub (and their old feed GUID) there.
var legacyCutoff = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

func hasLegacyURL(a *Article) bool { return a.Date.Before(legacyCutoff) }

// legacyTags had tag pages under /thoughts/<tag>/ on the old site.
var legacyTags = []string{"knowledge", "pedagogy", "essay", "short"}

// writingHref is the section of one note type ("note", "essay") on /writing/.
func writingHref(typ string) string { return "/writing/#" + typ + "s" }

// legacyTagTarget is where an old tag page leads now: the section of
// /writing/ for the old type tags, else the topic, else (tag no longer
// used) /topics/.
func legacyTagTarget(tag string, topics []Topic) string {
	switch tag {
	case "essay":
		return writingHref("essay")
	case "short":
		return writingHref("note")
	}
	for _, t := range topics {
		if t.Slug == tagSlug(tag) {
			return t.Href()
		}
	}
	return "/topics/"
}

// siteFile is one generated file: an HTML page rendered from a template
// (kind = template name) or raw bytes (redirect stubs, feeds, sitemap).
type siteFile struct {
	path string // relative to the site root, e.g. "writing/index.html"
	kind string
	data any
	raw  []byte
}

// depth is the directory depth below the site root.
func (f siteFile) depth() int { return strings.Count(f.path, "/") }

// render returns the file contents. Template pages keep root-absolute links;
// the export rewrites them per depth, the server serves them unchanged.
func (f siteFile) render() ([]byte, error) {
	if f.kind == "" {
		return f.raw, nil
	}
	var buf bytes.Buffer
	if err := templates[f.kind].ExecuteTemplate(&buf, "base", f.data); err != nil {
		return nil, fmt.Errorf("render %s: %w", f.path, err)
	}
	return buf.Bytes(), nil
}

// navLinks lists only sections and pages that have content.
func navLinks(s *Store, topics []Topic) []NavLink {
	var nav []NavLink
	if len(s.Notes()) > 0 {
		nav = append(nav, NavLink{"writing", "/writing/"})
	}
	if len(topics) > 0 {
		nav = append(nav, NavLink{"topics", "/topics/"})
	}
	for _, name := range []string{"about", "projects"} {
		if s.Page(name) != nil {
			nav = append(nav, NavLink{name, "/" + name + "/"})
		}
	}
	return append(nav, NavLink{"search", "/search/"})
}

// indexLimit is how many notes per type the start page lists.
const indexLimit = 5

// IndexBlock is the list of one note type: a section of /writing/ (every
// note) or a compact list on the start page (the newest indexLimit).
type IndexBlock struct {
	Type  string
	Href  string     // the type's section on /writing/
	Count int        // all notes of the type
	Items []*Article // last updated first
	More  bool       // /writing/ has more than Items
}

// writingSections builds the lists of /writing/: essays first, then notes,
// each last updated first, empty types left out.
func writingSections(notes []*Article) []IndexBlock {
	var blocks []IndexBlock
	for _, t := range []string{"essay", "note"} {
		if all := notesOfType(notes, t); len(all) > 0 {
			blocks = append(blocks, IndexBlock{Type: t, Href: writingHref(t), Count: len(all), Items: all})
		}
	}
	return blocks
}

// homeIndex cuts the lists of /writing/ down to the newest indexLimit each.
func homeIndex(notes []*Article) []IndexBlock {
	blocks := writingSections(notes)
	for i := range blocks {
		if b := &blocks[i]; len(b.Items) > indexLimit {
			b.Items, b.More = b.Items[:indexLimit], true
		}
	}
	return blocks
}

// notesOfType returns the notes of one type, last updated first.
func notesOfType(notes []*Article, typ string) []*Article {
	var out []*Article
	for _, a := range notes {
		if a.Type == typ {
			out = append(out, a)
		}
	}
	return sortByUpdated(out)
}

// sortByUpdated sorts notes in place, last updated first, and returns them.
func sortByUpdated(out []*Article) []*Article {
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Updated.Equal(out[j].Updated) {
			return out[i].Title < out[j].Title
		}
		return out[i].Updated.After(out[j].Updated)
	})
	return out
}

// siteFiles lists every generated file of the site (not static/ and media/).
func siteFiles(s *Store, baseURL string) []siteFile {
	notes := s.Notes()
	topics := buildTopics(notes)
	nav := navLinks(s, topics)
	meta := func(page, title, active string) Meta { return Meta{Title: title, Page: page, Active: active, Nav: nav} }

	var intro template.HTML
	if p := s.Page("home"); p != nil {
		intro = p.HTML
	}
	stream := buildStream(notes)
	if len(stream) > streamLimit {
		stream = stream[:streamLimit]
	}
	files := []siteFile{
		{path: "index.html", kind: "home", data: struct {
			Meta
			Intro  template.HTML
			Stream []Event
			Index  []IndexBlock
		}{meta("home", "", ""), intro, stream, homeIndex(notes)}},
		{path: "404.html", kind: "notfound", data: struct{ Meta }{meta("404", "404", "")}},
		{path: "search/index.html", kind: "search", data: struct{ Meta }{meta("search", "search", "search")}},
	}
	files = append(files, siteFile{path: "writing/index.html", kind: "writing", data: struct {
		Meta
		Sections []IndexBlock
	}{meta("list", "writing", "writing"), writingSections(notes)}})
	files = append(files, siteFile{path: "topics/index.html", kind: "topics", data: struct {
		Meta
		Topics []Topic
	}{meta("list", "topics", "topics"), topics}})
	for _, t := range topics {
		files = append(files, siteFile{path: "topics/" + t.Slug + "/index.html", kind: "list", data: listData{
			Meta: meta("list", t.Name, "topics"), Parent: &NavLink{"topics", "/topics/"}, Articles: t.Notes,
		}})
	}
	for _, a := range notes {
		m := meta("note", a.Title, "writing")
		m.Math, m.Desc = a.Math, a.Blurb
		files = append(files, siteFile{path: a.Slug + "/index.html", kind: "article", data: struct {
			Meta
			Article *Article
		}{m, a}})
	}
	for _, name := range []string{"about", "projects"} {
		if p := s.Page(name); p != nil {
			m := meta("page", name, name)
			m.Math = p.Math
			files = append(files, siteFile{path: name + "/index.html", kind: "page", data: struct {
				Meta
				HTML template.HTML
			}{m, p.HTML}})
		}
	}

	// Old URLs: the type lists, now sections of /writing/ ...
	for _, t := range noteTypes {
		files = append(files, redirectStub(t+"s/index.html", writingHref(t), baseURL))
	}
	// ... and the thoughts/stories sections of the first site.
	stubbed := map[string]bool{}
	for _, a := range notes {
		if hasLegacyURL(a) {
			path := "thoughts/" + a.Slug + "/index.html"
			stubbed[path] = true
			files = append(files, redirectStub(path, "/"+a.Slug+"/", baseURL))
		}
	}
	for _, tag := range legacyTags {
		if path := "thoughts/" + tag + "/index.html"; !stubbed[path] {
			files = append(files, redirectStub(path, legacyTagTarget(tag, topics), baseURL))
		}
	}
	files = append(files,
		redirectStub("thoughts/index.html", writingHref("note"), baseURL),
		redirectStub("stories/index.html", "/", baseURL),
	)

	feed := []byte(s.Feed())
	files = append(files,
		siteFile{path: "feed.xml", raw: feed},
		siteFile{path: "thoughts.xml", raw: feed}, // old subscribers
		siteFile{path: "sitemap.xml", raw: sitemap(s, baseURL, topics)},
		siteFile{path: "search-index.json", raw: searchIndex(notes)},
		siteFile{path: "robots.txt", raw: []byte("User-agent: *\nAllow: /\n\nSitemap: " + baseURL + "/sitemap.xml\n")},
	)
	return files
}

// redirectStub is a page at path that sends the browser on to target
// (root-absolute, may end in a #fragment). The refresh URL is relative to
// the stub's own location, so it works under any base path; the canonical
// link is absolute and names the page, without the fragment.
func redirectStub(path, target, baseURL string) siteFile {
	rel := strings.Repeat("../", strings.Count(path, "/")) + strings.TrimPrefix(target, "/")
	if rel == "" {
		rel = "./"
	}
	page, _, _ := strings.Cut(target, "#")
	abs := template.HTMLEscapeString(baseURL + target)
	canonical := template.HTMLEscapeString(baseURL + page)
	relEsc := template.HTMLEscapeString(rel)
	html := `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>moved</title>
<link rel="canonical" href="` + canonical + `">
<meta http-equiv="refresh" content="0; url=` + relEsc + `">
<meta name="robots" content="noindex">
</head>
<body><p>moved to <a href="` + relEsc + `">` + abs + `</a></p></body>
</html>
`
	return siteFile{path: path, raw: []byte(html)}
}

// sitemap lists the canonical URLs (no stubs) with the last edit date.
func sitemap(s *Store, baseURL string, topics []Topic) []byte {
	type url struct {
		Loc     string `xml:"loc"`
		LastMod string `xml:"lastmod,omitempty"`
	}
	urls := []url{{Loc: baseURL + "/"}, {Loc: baseURL + "/writing/"}}
	for _, a := range s.Notes() {
		urls = append(urls, url{Loc: baseURL + "/" + a.Slug + "/", LastMod: a.UpdatedStr()})
	}
	for _, name := range []string{"about", "projects"} {
		if s.Page(name) != nil {
			urls = append(urls, url{Loc: baseURL + "/" + name + "/"})
		}
	}
	urls = append(urls, url{Loc: baseURL + "/topics/"})
	for _, t := range topics {
		urls = append(urls, url{Loc: baseURL + t.Href()})
	}
	out, err := xml.MarshalIndent(struct {
		XMLName xml.Name `xml:"urlset"`
		NS      string   `xml:"xmlns,attr"`
		URLs    []url    `xml:"url"`
	}{NS: "http://www.sitemaps.org/schemas/sitemap/0.9", URLs: urls}, "", "  ")
	if err != nil {
		return nil
	}
	return append(append([]byte(xml.Header), out...), '\n')
}
