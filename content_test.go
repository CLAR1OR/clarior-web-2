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
	a := s.Note("bare")
	if a == nil {
		t.Fatalf("bare.md (no frontmatter, outside thoughts/) was skipped")
	}
	if a.Title != "Bare Note" {
		t.Errorf("title = %q, want %q (from the first H1)", a.Title, "Bare Note")
	}
}

func TestH1UsedAsTitleIsRemovedFromBody(t *testing.T) {
	a := loadStore(t, fixtureDir).Note("bare")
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
	a := loadStore(t, dir).Note("c")
	if a == nil || strings.Contains(string(a.HTML), "<h1") {
		t.Fatalf("matching H1 not removed: %+v", a)
	}
}

func TestH1DifferentFromTitleStays(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "d.md", "---\ntitle: On Clarity\n---\n# Something Else\n\nBody.\n")
	a := loadStore(t, dir).Note("d")
	if a == nil || !strings.Contains(string(a.HTML), "Something Else</h1>") {
		t.Fatalf("non-matching H1 was removed: %+v", a)
	}
}

func TestTitleFallsBackToFilenameNotSlug(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "My First Note.md", "Just one sentence.\n")
	a := loadStore(t, dir).Note("my-first-note")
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
	a := loadStore(t, dir).Note("sub")
	if a == nil || a.Title != "sub" {
		t.Fatalf("got %+v, want title %q (only an H1 is a title)", a, "sub")
	}
}

func TestTitleIgnoresHashLinesInCodeBlocks(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "script.md", "Run this:\n\n```sh\n# install deps\nmake\n```\n")
	a := loadStore(t, dir).Note("script")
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
	a := loadStore(t, dir).Note("ueber-groesse")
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
	a := loadStore(t, dir).Note("c")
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

// P2.1 data model: type, status, lang with defaults.

func TestNoteDefaultsToSeedlingNoteInEnglish(t *testing.T) {
	a := loadStore(t, fixtureDir).Note("bare")
	if a == nil {
		t.Fatal("bare not found")
	}
	if a.Type != "note" || a.Status != "seedling" || a.Lang != "en" {
		t.Errorf("type/status/lang = %q/%q/%q, want note/seedling/en", a.Type, a.Status, a.Lang)
	}
}

func TestNoteReadsTypeStatusLangFromFrontmatter(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "e.md", "---\ntype: essay\nstatus: budding\nlang: de\n---\nText.\n")
	a := loadStore(t, dir).Note("e")
	if a == nil {
		t.Fatal("e not found")
	}
	if a.Type != "essay" || a.Status != "budding" || a.Lang != "de" {
		t.Errorf("type/status/lang = %q/%q/%q, want essay/budding/de", a.Type, a.Status, a.Lang)
	}
}

func TestStatusCompleteMeansEvergreen(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "c.md", "---\nstatus: Complete\n---\nText.\n")
	if a := loadStore(t, dir).Note("c"); a == nil || a.Status != "evergreen" {
		t.Fatalf("got %+v, want status evergreen", a)
	}
}

// Unknown values are a warning, never a reason to drop the note.
func TestUnknownTypeStatusLangFallBackToDefaults(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "u.md", "---\ntype: poem\nstatus: ripe\nlang: fr\n---\nText.\n")
	a := loadStore(t, dir).Note("u")
	if a == nil {
		t.Fatal("note with unknown values was dropped")
	}
	if a.Type != "note" || a.Status != "seedling" || a.Lang != "en" {
		t.Errorf("type/status/lang = %q/%q/%q, want note/seedling/en", a.Type, a.Status, a.Lang)
	}
}

func TestReadingMinutesAreWordsOver220AtLeastOne(t *testing.T) {
	cases := []struct {
		words, want int
	}{{3, 1}, {219, 1}, {440, 2}, {659, 2}, {660, 3}}
	for _, c := range cases {
		dir := t.TempDir()
		writeNote(t, dir, "r.md", strings.Repeat("word ", c.words)+"\n")
		a := loadStore(t, dir).Note("r")
		if a == nil || a.ReadingMin != c.want {
			t.Errorf("%d words: got %+v, want ReadingMin %d", c.words, a, c.want)
		}
	}
}

func TestUpdatedComesFromFrontmatterElseDate(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "u.md", "---\ndate: 2026-01-02\nupdated: 2026-03-04\n---\nText.\n")
	writeNote(t, dir, "d.md", "---\ndate: 2026-01-02\n---\nText.\n")
	s := loadStore(t, dir)
	if a := s.Note("u"); a == nil || a.Updated.Format("2006-01-02") != "2026-03-04" {
		t.Errorf("u: got %+v, want Updated 2026-03-04", a)
	}
	if a := s.Note("d"); a == nil || a.Updated.Format("2006-01-02") != "2026-01-02" {
		t.Errorf("d: got %+v, want Updated = Date 2026-01-02", a)
	}
}

func TestNotesAreSortedNewestFirst(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "old.md", "---\ndate: 2025-01-01\n---\nA.\n")
	writeNote(t, dir, "new.md", "---\ndate: 2026-01-01\n---\nB.\n")
	writeNote(t, dir, "sub/mid.md", "---\ndate: 2025-06-01\n---\nC.\n")
	var got []string
	for _, a := range loadStore(t, dir).Notes() {
		got = append(got, a.Slug)
	}
	if strings.Join(got, ",") != "new,mid,old" {
		t.Errorf("Notes() = %v, want [new mid old]", got)
	}
}
