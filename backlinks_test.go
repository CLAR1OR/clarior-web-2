package main

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

// Three notes: a and b link to c, b also links to a, c links to itself.
func backlinkGarden(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeNote(t, dir, "a.md", "---\ntitle: Alpha\n---\nIntro of a.\n\nSome **bold** and [a link](https://example.org) to [[c|the C note]].\n")
	writeNote(t, dir, "b.md", "---\ntitle: Beta\n---\nFirst [[c]] mention\nover two lines.\n\nSecond [[c]] mention.\n\nAnd [[a]].\n")
	writeNote(t, dir, "c.md", "---\ntitle: Gamma\n---\nMyself: [[c]].\n")
	return dir
}

func TestBacklinksAreInvertedLinksWithTheirParagraph(t *testing.T) {
	s := loadStore(t, backlinkGarden(t))
	got := s.Note("c").Backlinks
	want := []Backlink{
		{Slug: "a", Title: "Alpha", Excerpt: "Some bold and a link to the C note."},
		{Slug: "b", Title: "Beta", Excerpt: "First c mention over two lines."},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("c backlinks = %+v\nwant %+v", got, want)
	}
	if got := s.Note("a").Backlinks; len(got) != 1 || got[0].Slug != "b" || got[0].Excerpt != "And a." {
		t.Errorf("a backlinks = %+v, want one from b with excerpt %q", got, "And a.")
	}
	if got := s.Note("b").Backlinks; len(got) != 0 {
		t.Errorf("b backlinks = %+v, want none", got)
	}
}

func TestBacklinkExcerptIsShortened(t *testing.T) {
	dir := t.TempDir()
	long := strings.Repeat("lorem ipsum ", 40) // 480 characters
	writeNote(t, dir, "src.md", long+"[[dst]] end.\n")
	writeNote(t, dir, "dst.md", "Target.\n")
	ex := loadStore(t, dir).Note("dst").Backlinks[0].Excerpt
	if n := utf8.RuneCountInString(ex); n > 201 || !strings.HasSuffix(ex, "…") || strings.HasSuffix(ex, " …") {
		t.Errorf("excerpt (%d chars) = %q, want <= 200 chars cut at a word, ending in …", n, ex)
	}
}

func TestArticleShowsLinksToThisNote(t *testing.T) {
	out := exportFixture(t, backlinkGarden(t), "https://example.org")
	c := readOut(t, out, "c/index.html")
	for _, want := range []string{
		"links to this note",
		`<a class="item-title" href="../a/">Alpha</a>`,
		`<p class="backlink-excerpt">Some bold and a link to the C note.</p>`,
	} {
		if !strings.Contains(c, want) {
			t.Errorf("c page lacks %s:\n%s", want, c)
		}
	}
	if b := readOut(t, out, "b/index.html"); strings.Contains(b, "links to this note") {
		t.Errorf("b has no backlinks but shows the section:\n%s", b)
	}
}
