package main

// P4: the chosen design (mockups/CHOICE.md, variant A) and the HTML contract
// from mockups/README.md.

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Variant A reads in IBM Plex Sans and uses JetBrains Mono for the rest.
// Every font the stylesheet loads must be embedded in the binary (fetched by
// scripts/fetch-assets.sh before the build).
func TestStylesheetFontsAreEmbedded(t *testing.T) {
	css, err := fs.ReadFile(staticFS, "static/css/style.css")
	if err != nil {
		t.Fatal(err)
	}
	refs := map[string]bool{}
	for _, m := range regexp.MustCompile(`url\("/(static/vendor/fonts/[^"]+)"\)`).FindAllStringSubmatch(string(css), -1) {
		refs[m[1]] = true
	}
	for _, f := range []string{
		"jetbrains-mono-400.woff2", "jetbrains-mono-700.woff2",
		"ibm-plex-sans-400.woff2", "ibm-plex-sans-400-italic.woff2", "ibm-plex-sans-600.woff2",
	} {
		p := "static/vendor/fonts/" + f
		if !refs[p] {
			t.Errorf("style.css does not load %s", p)
		}
		if _, err := fs.Stat(staticFS, p); err != nil {
			t.Errorf("%s is not embedded (run scripts/fetch-assets.sh): %v", p, err)
		}
	}
}

// Every page has the frame of the mockup: body.page-*, header with the
// brand and the main navigation, main, footer.
func TestPagesUseTheMockupFrame(t *testing.T) {
	out := exportFixture(t, fixtureDir, "https://example.org")
	for _, c := range []struct{ rel, body string }{
		{"index.html", `<body class="page-home">`},
		{"notes/index.html", `<body class="page-list">`},
		{"full/index.html", `<body class="page-note">`},
		{"about/index.html", `<body class="page-page">`},
		{"404.html", `<body class="page-404">`},
	} {
		page := readOut(t, out, c.rel)
		for _, want := range []string{
			c.body,
			`<header class="site-header">`,
			`class="brand"`,
			`>ruben</a>`,
			`<nav class="site-nav" aria-label="main">`,
			`<main class="site-main">`,
			`<footer class="site-footer">`,
		} {
			if !strings.Contains(page, want) {
				t.Errorf("%s lacks %s:\n%s", c.rel, want, page)
			}
		}
	}
}

// The active section is marked with aria-current only; the "> " comes from
// the stylesheet, not from the HTML.
func TestNavMarksTheActiveSection(t *testing.T) {
	out := exportFixture(t, fixtureDir, "https://example.org")
	for _, rel := range []string{"notes/index.html", "full/index.html"} {
		page := readOut(t, out, rel)
		if !strings.Contains(page, `aria-current="page">notes</a>`) {
			t.Errorf("%s: notes is not marked as current:\n%s", rel, page)
		}
		if strings.Contains(page, "&gt;") {
			t.Errorf("%s: the active marker is in the HTML:\n%s", rel, page)
		}
	}
}

// Lists: the status dot is its own column in front of the title.
func TestListItemsFollowTheContract(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "n.md", "---\ntitle: A Note\nstatus: budding\nblurb: what it is about\ntags: [knowledge]\ndate: 2026-01-02\n---\nShort.\n")
	page := readOut(t, exportFixture(t, dir, "https://example.org"), "notes/index.html")
	for _, want := range []string{
		`<header class="page-header">`,
		`<h1 class="page-title">notes <span class="count">1</span></h1>`,
		`<ul class="note-list">`,
		`<li class="note-item" data-type="note" data-status="budding">`,
		`<p class="item-blurb">what it is about</p>`,
		`<span class="item-read">1 min</span>`,
		`<time class="item-date" datetime="2026-01-02">2026-01-02</time>`,
		`<span class="item-tags"><a class="tag" href="../topics/knowledge/">knowledge</a></span>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("list lacks %s:\n%s", want, page)
		}
	}
	li := page[strings.Index(page, `<li class="note-item"`):]
	if s, a := strings.Index(li, `class="item-status"`), strings.Index(li, `class="item-title"`); s < 0 || a < 0 || s > a {
		t.Errorf("item-status must come before item-title:\n%s", li)
	}
}

// Article: header with title and meta line, body, backlinks inside.
func TestArticleFollowsTheContract(t *testing.T) {
	page := readOut(t, exportFixture(t, fixtureDir, "https://example.org"), "full/index.html")
	for _, want := range []string{
		`<article class="note" data-type="note" data-status="seedling" lang="en">`,
		`<header class="note-header">`,
		`<h1 class="note-title">Full Note</h1>`,
		`<p class="note-meta">`,
		`<div class="note-body">`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("article lacks %s:\n%s", want, page)
		}
	}
}

// P4: the start page has the stream with a counter and below it compact
// lists of essays and notes (newest edit first, at most 5, counter, link
// to the full list when there are more).
func TestHomeHasStreamCountAndCompactLists(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 6; i++ {
		n := strconv.Itoa(i)
		writeNote(t, dir, "e"+n+".md", "---\ntitle: Essay "+n+"\ntype: essay\nstatus: evergreen\ndate: 2026-01-1"+n+"\n---\nE.\n")
	}
	writeNote(t, dir, "n1.md", "---\ntitle: Note 1\ndate: 2026-02-01\n---\nN.\n")
	writeNote(t, dir, "n2.md", "---\ntitle: Note 2\nstatus: budding\ndate: 2026-02-02\n---\nN.\n")
	home := readOut(t, exportFixture(t, dir, "https://example.org"), "index.html")
	for _, want := range []string{
		`<h2 class="section-title">stream <span class="count">8</span></h2>`,
		`<div class="home-index">`,
		`<section class="index-block" data-type="essay">`,
		`<h2 class="section-title"><a href="./essays/">essays</a> <span class="count">6</span></h2>`,
		`<a class="more" href="./essays/">all essays</a>`,
		`<section class="index-block" data-type="note">`,
		`<h2 class="section-title"><a href="./notes/">notes</a> <span class="count">2</span></h2>`,
		`<li class="index-item" data-type="note" data-status="budding">`,
		`<span class="item-status" title="budding">budding</span>`,
	} {
		if !strings.Contains(home, want) {
			t.Errorf("home lacks %s:\n%s", want, home)
		}
	}
	i, j := strings.Index(home, `data-type="essay">`), strings.Index(home, `<section class="index-block" data-type="note">`)
	if i < 0 || j < 0 || i > j {
		t.Fatalf("want the essays block before the notes block:\n%s", home)
	}
	essays, notes := home[i:j], home[j:]
	if n := strings.Count(essays, `class="index-item"`); n != 5 {
		t.Errorf("essays block lists %d items, want 5", n)
	}
	if !strings.Contains(essays, "Essay 5") || strings.Contains(essays, "Essay 0") {
		t.Errorf("essays block must show the 5 newest:\n%s", essays)
	}
	if strings.Contains(notes, "all notes") {
		t.Errorf("no 'all notes' link when every note is listed:\n%s", notes)
	}
	if s, a := strings.Index(notes, `class="item-status"`), strings.Index(notes, `class="item-title"`); s < 0 || a < 0 || s > a {
		t.Errorf("item-status must come before item-title:\n%s", notes)
	}
}

// Empty sections stay out of the start page.
func TestHomeOmitsEmptyIndexBlocks(t *testing.T) {
	home := readOut(t, exportFixture(t, fixtureDir, "https://example.org"), "index.html")
	if strings.Contains(home, `data-type="essay">`) || !strings.Contains(home, `<section class="index-block" data-type="note">`) {
		t.Errorf("fixture has only notes: want a notes block and no essays block:\n%s", home)
	}
}

// The brand is plain "ruben": no hover swap script, no landing ring.
func TestBrandHasNoHoverEffect(t *testing.T) {
	out := exportFixture(t, fixtureDir, "https://example.org")
	if _, err := fs.Stat(staticFS, "static/js/name.js"); err == nil {
		t.Error("static/js/name.js is still embedded")
	}
	assertMissing(t, out, "static/js/name.js")
	css := readOut(t, out, "static/css/style.css")
	for _, old := range []string{".ring", ".name", ".landing", ".circle", ".cursor"} {
		if strings.Contains(css, old) {
			t.Errorf("style.css still has the old %s styles", old)
		}
	}
	if home := readOut(t, out, "index.html"); !strings.Contains(home, `<a class="brand" href="./">ruben</a>`) || strings.Contains(home, "name.js") {
		t.Errorf("brand must be a plain link \"ruben\":\n%s", home)
	}
}

func assertMissing(t *testing.T, out string, rels ...string) {
	t.Helper()
	for _, rel := range rels {
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("%s must not be in the export (stat err = %v)", rel, err)
		}
	}
}

// KaTeX (CSS + ~280 kB JS) loads only on pages whose HTML has math.
func TestKatexLoadsOnlyOnPagesWithMath(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "inline.md", "---\ntitle: Inline\ndate: 2026-01-01\n---\nThe score $f_t - o_t$ squared.\n")
	writeNote(t, dir, "block.md", "---\ntitle: Block\ndate: 2026-01-02\n---\n$$\nBS = \\frac{1}{N}\n$$\n")
	writeNote(t, dir, "plain.md", "---\ntitle: Plain\ndate: 2026-01-03\n---\nNo math here, it costs 5 dollars.\n")
	writeNote(t, dir, "about.md", "About with $x$.\n")
	out := exportFixture(t, dir, "https://example.org")
	for _, rel := range []string{"inline/index.html", "block/index.html", "about/index.html"} {
		page := readOut(t, out, rel)
		for _, want := range []string{"katex.min.css", "katex.min.js", "auto-render.min.js"} {
			if !strings.Contains(page, want) {
				t.Errorf("%s has math but does not load %s", rel, want)
			}
		}
	}
	for _, rel := range []string{"plain/index.html", "index.html", "notes/index.html", "essays/index.html", "404.html"} {
		if page := readOut(t, out, rel); strings.Contains(page, "katex") {
			t.Errorf("%s has no math but loads KaTeX:\n%s", rel, page)
		}
	}
}

// Link previews and search results: description from the blurb,
// OpenGraph title and type; every page has the favicon.
func TestHeadHasDescriptionOpenGraphAndFavicon(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "with.md", "---\ntitle: A \"Quoted\" Note\nblurb: what it is about\ndate: 2026-01-01\n---\nText.\n")
	writeNote(t, dir, "without.md", "---\ntitle: No Blurb\ndate: 2026-01-02\n---\nText.\n")
	out := exportFixture(t, dir, "https://example.org")

	with := readOut(t, out, "with/index.html")
	for _, want := range []string{
		`<meta name="description" content="what it is about">`,
		`<meta property="og:title" content="A &#34;Quoted&#34; Note">`,
		`<meta property="og:description" content="what it is about">`,
		`<meta property="og:type" content="article">`,
	} {
		if !strings.Contains(with, want) {
			t.Errorf("note with blurb lacks %s:\n%s", want, with)
		}
	}
	without := readOut(t, out, "without/index.html")
	if strings.Contains(without, `name="description"`) || strings.Contains(without, "og:description") {
		t.Errorf("note without blurb must not have a description:\n%s", without)
	}
	home := readOut(t, out, "index.html")
	for _, want := range []string{`<meta property="og:title" content="ruben">`, `<meta property="og:type" content="website">`} {
		if !strings.Contains(home, want) {
			t.Errorf("home lacks %s:\n%s", want, home)
		}
	}
	for _, c := range []struct{ rel, href string }{
		{"index.html", "./static/favicon.svg"},
		{"with/index.html", "../static/favicon.svg"},
		{"notes/index.html", "../static/favicon.svg"},
	} {
		if page := readOut(t, out, c.rel); !strings.Contains(page, `<link rel="icon" href="`+c.href+`" type="image/svg+xml">`) {
			t.Errorf("%s lacks the favicon link to %s:\n%s", c.rel, c.href, page)
		}
	}
	assertExists(t, out, "static/favicon.svg")
}

// Code blocks use a dark Chroma style in the palette of variant A: the
// panel background of the stylesheet, green strings, amber types.
func TestCodeHighlightingMatchesTheVariant(t *testing.T) {
	initRenderer()
	h, err := renderMarkdown([]byte("```go\npackage main\n\nfunc main() { var s string = \"x\"; _ = s }\n```\n"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(h)
	for _, want := range []string{"background-color:#0d0d0d", "color:#8fd694", "color:#e6c07b"} {
		if !strings.Contains(html, want) {
			t.Errorf("highlighted code lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, "#0d1117") {
		t.Errorf("still github-dark:\n%s", html)
	}
}

// GitHub Pages serves 404.html for every missing path at any depth, so its
// links cannot be relative to the site root like the other pages'. They
// are root-absolute, below the path of the base URL.
func TestNotFoundPageWorksAtAnyDepth(t *testing.T) {
	for _, c := range []struct{ baseURL, prefix string }{
		{"https://example.org", ""},
		{"https://example.org/blog", "/blog"},
		{"https://example.org/blog/", "/blog"},
	} {
		page := readOut(t, exportFixture(t, fixtureDir, c.baseURL), "404.html")
		for _, want := range []string{
			`href="` + c.prefix + `/static/css/style.css"`,
			`<a class="brand" href="` + c.prefix + `/">ruben</a>`,
			`href="` + c.prefix + `/notes/"`,
		} {
			if !strings.Contains(page, want) {
				t.Errorf("%s: 404.html lacks %s:\n%s", c.baseURL, want, page)
			}
		}
		if strings.Contains(page, `="./`) || strings.Contains(page, `="../`) {
			t.Errorf("%s: 404.html has relative links:\n%s", c.baseURL, page)
		}
	}
}
