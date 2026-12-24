package main

// P5.3: search. The export writes search-index.json; /search/ loads it with
// static/js/search.js on the first keystroke.

import (
	"encoding/json"
	"strings"
	"testing"
)

type searchDoc struct {
	U string   `json:"u"`
	T string   `json:"t"`
	K string   `json:"k"`
	S string   `json:"s"`
	G []string `json:"g"`
	B string   `json:"b"`
	X string   `json:"x"`
}

func readSearchIndex(t *testing.T, out string) []searchDoc {
	t.Helper()
	var docs []searchDoc
	if err := json.Unmarshal([]byte(readOut(t, out, "search-index.json")), &docs); err != nil {
		t.Fatalf("search-index.json: %v", err)
	}
	return docs
}

func TestSearchIndexHasPublishedNotesAsPlainText(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "calibrated.md", "---\ntitle: How Calibrated\ntype: essay\nstatus: budding\ntags: [knowledge]\nblurb: using brier scores\ndate: 2026-01-02\n---\n"+
		"The *Brier* score[^1] for <b>Tom &amp; Jerry</b>, see [the post](https://example.org).\n\n```go\nx := 1\n```\n\n[^1]: Named after Glenn Brier.\n")
	writeNote(t, dir, "secret.md", "---\ntitle: Secret\ndraft: true\n---\nDo not index.\n")
	writeNote(t, dir, "about.md", "About page.\n")
	docs := readSearchIndex(t, exportFixture(t, dir, "https://example.org"))
	if len(docs) != 1 {
		t.Fatalf("want exactly the one published note (no draft, no page), got %+v", docs)
	}
	d := docs[0]
	if d.U != "/calibrated/" || d.T != "How Calibrated" || d.K != "essay" || d.S != "budding" || d.B != "using brier scores" ||
		len(d.G) != 1 || d.G[0] != "knowledge" {
		t.Errorf("wrong fields: %+v", d)
	}
	want := "The Brier score for Tom & Jerry, see the post. x := 1 Named after Glenn Brier."
	if d.X != want {
		t.Errorf("x =\n%q\nwant\n%q", d.X, want)
	}
}

// /search/ has the input and loads search.js; no other page loads it.
// search is the last entry of the navigation (as in the mockup).
func TestSearchPageLoadsTheScript(t *testing.T) {
	dir := topicsGarden(t)
	writeNote(t, dir, "about.md", "About.\n")
	out := exportFixture(t, dir, "https://example.org")
	page := readOut(t, out, "search/index.html")
	for _, want := range []string{
		`<title>search · ruben</title>`,
		`<body class="page-search">`,
		`aria-current="page">search</a>`,
		`<form class="search-form" role="search">`,
		`<input class="search-input" id="search-input" type="search" name="q"`,
		`<ul class="note-list search-results" id="search-results"></ul>`,
		`<script defer src="../static/js/search.js"></script>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("/search/ lacks %s:\n%s", want, page)
		}
	}
	assertExists(t, out, "static/js/search.js")
	home := readOut(t, out, "index.html")
	if a, s := strings.Index(home, `href="./about/"`), strings.Index(home, `href="./search/"`); a < 0 || s < a {
		t.Errorf("want search after about in the nav:\n%s", home)
	}
	if strings.Contains(home, "search.js") {
		t.Errorf("only /search/ loads search.js:\n%s", home)
	}
}
