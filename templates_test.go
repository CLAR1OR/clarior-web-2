package main

import (
	"strings"
	"testing"
)

// P2.7: the article page shows type, status, start date, last edit (only
// when it differs), reading time and carries the note's language.
func TestArticleShowsMetaLine(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "e.md", "---\ntitle: Ein Essay\ntype: essay\nstatus: budding\nlang: de\ndate: 2026-01-02\nupdated: 2026-03-04\n---\n"+strings.Repeat("Wort ", 700)+"\n")
	page := readOut(t, exportFixture(t, dir, "https://example.org"), "e/index.html")
	for _, want := range []string{
		`<article class="note" data-type="essay" data-status="budding" lang="de">`,
		`<span class="item-type">essay</span>`,
		`<span class="item-status" title="budding">budding</span>`,
		`<span class="note-started">started <time datetime="2026-01-02">2026-01-02</time></span>`,
		`<span class="note-edited">last edited <time datetime="2026-03-04">2026-03-04</time></span>`,
		`<span class="item-read">3 min read</span>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("article lacks %s:\n%s", want, page)
		}
	}
}

func TestArticleHidesLastEditedWhenSameAsStarted(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "n.md", "---\ndate: 2026-01-02\n---\nShort.\n")
	page := readOut(t, exportFixture(t, dir, "https://example.org"), "n/index.html")
	if !strings.Contains(page, `lang="en"`) || !strings.Contains(page, "started") {
		t.Errorf("article lacks lang=en or the start date:\n%s", page)
	}
	if strings.Contains(page, "last edited") {
		t.Errorf("last edited shown although it equals the start date:\n%s", page)
	}
}

// The stream and lists show type and status too, so every note is
// reachable from / and from its list.
func TestListShowsStatusAndBlurb(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "n.md", "---\ntitle: A Note\nstatus: evergreen\nblurb: what it is about\ndate: 2026-01-02\n---\nShort.\n")
	page := readOut(t, exportFixture(t, dir, "https://example.org"), "notes/index.html")
	for _, want := range []string{
		`<span class="item-status" title="evergreen">evergreen</span>`,
		`href="../n/"`,
		"what it is about",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("list lacks %s:\n%s", want, page)
		}
	}
}
