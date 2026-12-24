package main

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
)

// wikiGarden is a garden with every wikilink form in src.md.
func wikiGarden(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	writeNote(t, dir, "target.md", "---\ntitle: Target Note\n---\nIntro.\n\n## Some Section\n\nText.\n")
	writeNote(t, dir, "draft.md", "---\ndraft: true\n---\nNot yet.\n")
	writeNote(t, dir, "images/pic.png", "png")
	writeNote(t, dir, "archive/old/pic.png", "older png")
	writeNote(t, dir, "other/sheet.xlsx", "xlsx")
	writeNote(t, dir, "src.md", strings.Join([]string{
		"Plain [[target]] link.",
		"",
		"Title [[Target Note|the label]] link.",
		"",
		"Section [[target#Some Section]] link.",
		"",
		"Unknown [[Nowhere]] link.",
		"",
		"Draft [[draft]] link.",
		"",
		"Image ![[pic.png]] here.",
		"",
		"Sized ![[pic.png|300]] here.",
		"",
		"Embedded note ![[target]] here.",
		"",
		"Missing image ![[nope.png]] here.",
		"",
		"Sheet ![[sheet.xlsx]] here.",
		"",
		"Inline `[[target]]` code.",
		"",
		"```",
		"[[target]] in a block",
		"```",
		"",
	}, "\n"))
	return loadStore(t, dir)
}

func TestWikilinkForms(t *testing.T) {
	a := wikiGarden(t).Note("src")
	if a == nil {
		t.Fatal("src not found")
	}
	html := string(a.HTML)
	for _, want := range []string{
		`Plain <a href="/target/">target</a> link.`,
		`Title <a href="/target/">the label</a> link.`,
		`Section <a href="/target/#some-section">target#Some Section</a> link.`,
		`Unknown <span class="wl-missing">Nowhere</span> link.`,
		`Draft <span class="wl-missing">draft</span> link.`,
		`Image <img src="/media/images/pic.png" alt="pic"> here.`,
		`Sized <img src="/media/images/pic.png" alt="pic" width="300"> here.`,
		`Embedded note <a href="/target/">target</a> here.`,
		`Missing image <span class="wl-missing">nope.png</span> here.`,
		`Sheet <a href="/media/other/sheet.xlsx">sheet.xlsx</a> here.`,
		"Inline <code>[[target]]</code> code.",
		"[[target]] in a block",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in:\n%s", want, html)
		}
	}
}

// The anchor of [[note#Heading]] must match the id goldmark gives the
// heading.
func TestHeadingIDMatchesGoldmark(t *testing.T) {
	initRenderer()
	idRE := regexp.MustCompile(`<h2 id="([^"]*)"`)
	for _, h := range []string{"Some Section", "Über Größe 2", "a_b-c  d", "What? Why!"} {
		var buf bytes.Buffer
		if err := md.Convert([]byte("## "+h+"\n"), &buf); err != nil {
			t.Fatal(err)
		}
		m := idRE.FindStringSubmatch(buf.String())
		if m == nil {
			t.Fatalf("no id in %s", buf.String())
		}
		if got := headingID(h); got != m[1] {
			t.Errorf("headingID(%q) = %q, goldmark says %q", h, got, m[1])
		}
	}
}

func TestWikilinksInPagesResolveToo(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "about.md", "See [[n]].\n")
	writeNote(t, dir, "n.md", "Note.\n")
	if p := loadStore(t, dir).Page("about"); p == nil || !strings.Contains(string(p.HTML), `<a href="/n/">n</a>`) {
		t.Errorf("about page: %+v", p)
	}
}
