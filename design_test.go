package main

// P4: the chosen design (mockups/CHOICE.md, variant A) and the HTML contract
// from mockups/README.md.

import (
	"io/fs"
	"regexp"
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
		`<span class="item-tags"><span class="tag">knowledge</span></span>`,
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
