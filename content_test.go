package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// loadStore parses contentDir into a fresh Store.
func loadStore(t *testing.T, contentDir string) *Store {
	t.Helper()
	initRenderer()
	s := NewStore(contentDir, "https://example.org")
	if err := s.Reload(); err != nil {
		t.Fatalf("Reload: %v", err)
	}
	return s
}

// writeNote creates dir/rel with the given content (parents included).
func writeNote(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestNoteWithoutFrontmatterIsPublished(t *testing.T) {
	s := loadStore(t, fixtureDir)
	a := s.Article("thoughts", "bare")
	if a == nil {
		t.Fatalf("bare.md (no frontmatter, outside thoughts/) was skipped")
	}
	if a.Title != "Bare Note" {
		t.Errorf("title = %q, want %q (from the first H1)", a.Title, "Bare Note")
	}
}

func TestH1UsedAsTitleIsRemovedFromBody(t *testing.T) {
	a := loadStore(t, fixtureDir).Article("thoughts", "bare")
	if a == nil {
		t.Fatal("bare not found")
	}
	if strings.Contains(string(a.HTML), "<h1") {
		t.Errorf("title H1 still in body, page would show it twice:\n%s", a.HTML)
	}
}

func TestH1MatchingFrontmatterTitleIsRemovedCaseInsensitive(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "c.md", "---\ntitle: On Clarity\n---\n\n#  on clarity \n\nBody.\n")
	a := loadStore(t, dir).Article("thoughts", "c")
	if a == nil || strings.Contains(string(a.HTML), "<h1") {
		t.Fatalf("matching H1 not removed: %+v", a)
	}
}

func TestH1DifferentFromTitleStays(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "d.md", "---\ntitle: On Clarity\n---\n# Something Else\n\nBody.\n")
	a := loadStore(t, dir).Article("thoughts", "d")
	if a == nil || !strings.Contains(string(a.HTML), "Something Else</h1>") {
		t.Fatalf("non-matching H1 was removed: %+v", a)
	}
}

func TestTitleFallsBackToFilenameNotSlug(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "My First Note.md", "Just one sentence.\n")
	a := loadStore(t, dir).Article("thoughts", "my-first-note")
	if a == nil {
		t.Fatalf("note not found under slug my-first-note")
	}
	if a.Title != "My First Note" {
		t.Errorf("title = %q, want the unchanged filename %q", a.Title, "My First Note")
	}
}

func TestTitleIgnoresLowerLevelHeadings(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "sub.md", "## Only A Subheading\n\nText.\n")
	a := loadStore(t, dir).Article("thoughts", "sub")
	if a == nil || a.Title != "sub" {
		t.Fatalf("got %+v, want title %q (only an H1 is a title)", a, "sub")
	}
}

func TestTitleIgnoresHashLinesInCodeBlocks(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "script.md", "Run this:\n\n```sh\n# install deps\nmake\n```\n")
	a := loadStore(t, dir).Article("thoughts", "script")
	if a == nil || a.Title != "script" {
		t.Fatalf("got %+v, want title %q (a shell comment is no heading)", a, "script")
	}
}

func TestSanitizeSlugTransliterates(t *testing.T) {
	cases := []struct{ name, want string }{
		{"Über Größe.md", "ueber-groesse"},
		{"Café Crème.md", "cafe-creme"},
		{"straussian-readings.md", "straussian-readings"},
		{"Mañana_Ål.md", "manana-al"},
	}
	for _, c := range cases {
		if got := sanitizeSlug(c.name); got != c.want {
			t.Errorf("sanitizeSlug(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestUmlautFilenameKeepsTitleAndGetsTransliteratedSlug(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "Über Größe.md", "Ein Satz.\n")
	a := loadStore(t, dir).Article("thoughts", "ueber-groesse")
	if a == nil || a.Title != "Über Größe" {
		t.Fatalf("got %+v, want slug ueber-groesse with title %q", a, "Über Größe")
	}
}

func TestSkipPath(t *testing.T) {
	cases := []struct {
		rel  string
		want bool
	}{
		{"_wip/x.md", true},
		{"a/_x.md", true},
		{".obsidian/app.json", true},
		{".garden/state.json", true},
		{"x.sync-conflict-20261224-101010-ABC.md", true},
		{"images/a.sync-conflict-20261224-101010-ABC.png", true},
		{"images/a.png", false},
		{"note.md", false},
		{"sub/dir/note_with_underscore.md", false},
		{".", false}, // WalkDir's root entry
	}
	for _, c := range cases {
		if got := skipPath(c.rel); got != c.want {
			t.Errorf("skipPath(%q) = %v, want %v", c.rel, got, c.want)
		}
	}
}

func TestObsidianCommentsAreNotPublished(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "c.md", "Visible %%inline secret%% text.\n\n%%\nblock secret\nover lines\n%%\n\nAfter.\n")
	a := loadStore(t, dir).Article("thoughts", "c")
	if a == nil {
		t.Fatal("note missing")
	}
	html := string(a.HTML)
	for _, leak := range []string{"secret", "over lines", "%%"} {
		if strings.Contains(html, leak) || strings.Contains(a.Body, leak) {
			t.Errorf("comment text %q leaked:\n%s", leak, html)
		}
	}
	for _, keep := range []string{"Visible", "text.", "After."} {
		if !strings.Contains(html, keep) {
			t.Errorf("lost visible text %q:\n%s", keep, html)
		}
	}
}
