package main

// P5.2: sidenotes. Every footnote is repeated as a <span class="sidenote">
// right after its first reference; the footnote list stays for narrow
// screens. The stylesheet decides which one is visible.

import (
	"io/fs"
	"strings"
	"testing"
)

func renderedFootnotes(t *testing.T, src string) string {
	t.Helper()
	initRenderer()
	h, err := renderMarkdown([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return string(h)
}

func TestSidenoteFollowsItsReference(t *testing.T) {
	html := renderedFootnotes(t, "Text with a note[^1] in it.\n\n[^1]: The *note* with a [link](https://example.org).\n")
	got := addSidenotes(html)
	want := `<sup id="fnref:1"><a href="#fn:1" class="footnote-ref" role="doc-noteref">1</a></sup>` +
		`<span class="sidenote" role="note">The <em>note</em> with a <a href="https://example.org">link</a>.</span> in it.`
	if !strings.Contains(got, want) {
		t.Errorf("want %s in:\n%s", want, got)
	}
	if !strings.Contains(got, `<li id="fn:1">`) || !strings.Contains(got, `class="footnote-backref"`) {
		t.Errorf("the footnote list must stay in the HTML:\n%s", got)
	}
	if n := strings.Count(got, `class="sidenote"`); n != 1 {
		t.Errorf("want 1 sidenote, got %d:\n%s", n, got)
	}
}

// A footnote referenced twice gets one sidenote, after the first
// reference: the margin counter numbers sidenotes, so a second copy would
// shift every number after it.
func TestSidenoteOnlyAfterTheFirstOfTwoRefs(t *testing.T) {
	html := renderedFootnotes(t, "First[^a] and again[^a], then[^b].\n\n[^a]: Note A.\n[^b]: Note B.\n")
	got := addSidenotes(html)
	if n := strings.Count(got, `class="sidenote"`); n != 2 {
		t.Fatalf("want 2 sidenotes (a once, b once), got %d:\n%s", n, got)
	}
	first := strings.Index(got, `<span class="sidenote" role="note">Note A.</span>`)
	again := strings.Index(got, "and again")
	second := strings.Index(got, `<span class="sidenote" role="note">Note B.</span>`)
	then := strings.Index(got, ", then")
	if first < 0 || again < 0 || first > again {
		t.Errorf("Note A must follow the first reference:\n%s", got)
	}
	if second < then {
		t.Errorf("Note B must follow its own reference:\n%s", got)
	}
}

// A footnote with two paragraphs stays one inline span (a <p> inside a
// <span> inside a <p> would break the paragraph): the paragraphs are
// joined with a line break.
func TestSidenoteJoinsParagraphs(t *testing.T) {
	html := renderedFootnotes(t, "Text[^1].\n\n[^1]: First paragraph.\n\n    Second paragraph.\n")
	got := addSidenotes(html)
	want := `<span class="sidenote" role="note">First paragraph.<br>Second paragraph.</span>`
	if !strings.Contains(got, want) {
		t.Errorf("want %s in:\n%s", want, got)
	}
}

// Block content (list, code, quote) cannot live in an inline span. Then
// the note gets no sidenotes at all, so the footnote list stays visible on
// every screen and nothing is lost.
func TestFootnoteWithBlockContentKeepsTheList(t *testing.T) {
	html := renderedFootnotes(t, "One[^1] two[^2].\n\n[^1]: Plain.\n[^2]: A list:\n\n    - x\n    - y\n")
	if got := addSidenotes(html); got != html {
		t.Errorf("want the HTML unchanged:\n%s", got)
	}
}

func TestHTMLWithoutFootnotesIsUnchanged(t *testing.T) {
	html := renderedFootnotes(t, "Plain text, a <sup>2</sup> and a [link](#x).\n")
	if got := addSidenotes(html); got != html {
		t.Errorf("changed HTML without footnotes:\n%s\n->\n%s", html, got)
	}
}

// The stylesheet shows sidenotes only from 1100px and then hides the
// footnote list (only when the note has sidenotes); below it is the other
// way round. No JavaScript involved.
func TestStylesheetSwitchesSidenotesAndFootnotesAt1100px(t *testing.T) {
	css, err := fs.ReadFile(staticFS, "static/css/style.css")
	if err != nil {
		t.Fatal(err)
	}
	s := string(css)
	if !strings.Contains(s, ".sidenote { display: none; }") {
		t.Error("sidenotes must be hidden by default (narrow screens)")
	}
	i := strings.Index(s, "@media (min-width: 1100px) {\n  .sidenote {")
	if i < 0 {
		t.Fatal("no 1100px block for .sidenote in style.css")
	}
	wide := s[i:]
	wide = wide[:strings.Index(wide, "\n}\n")]
	for _, want := range []string{"display: block;", "float: right;", ".note-body:has(.sidenote) .footnotes { display: none; }"} {
		if !strings.Contains(wide, want) {
			t.Errorf("the 1100px block lacks %q:\n%s", want, wide)
		}
	}
}

// The exported note and pages carry the sidenotes plus the footnote list.
func TestExportedPagesHaveSidenotes(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "n.md", "---\ntitle: N\ndate: 2026-01-01\n---\nClaim[^1].\n\n[^1]: Source.\n")
	writeNote(t, dir, "about.md", "About[^1].\n\n[^1]: Aside.\n")
	out := exportFixture(t, dir, "https://example.org")
	for _, c := range []struct{ rel, note string }{
		{"n/index.html", "Source."},
		{"about/index.html", "Aside."},
	} {
		page := readOut(t, out, c.rel)
		if !strings.Contains(page, `</sup><span class="sidenote" role="note">`+c.note+`</span>`) {
			t.Errorf("%s lacks the sidenote %q:\n%s", c.rel, c.note, page)
		}
		if !strings.Contains(page, `<div class="footnotes" role="doc-endnotes">`) {
			t.Errorf("%s lost the footnote list:\n%s", c.rel, page)
		}
	}
}
