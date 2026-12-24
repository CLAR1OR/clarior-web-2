package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func day(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// note builds the parts of an Article that updateState reads.
func stateNote(slug, body string, fmDate, modTime time.Time) *Article {
	return &Article{Slug: slug, Body: body, fmDate: fmDate, modTime: modTime}
}

func TestUpdateStateNewNoteUsesFrontmatterDate(t *testing.T) {
	st := updateState(State{}, []*Article{stateNote("a", "Body.", day(t, "2026-01-15"), day(t, "2026-12-01"))}, day(t, "2026-12-24"))
	got := st.Notes["a"]
	if st.Version != 1 || got.FirstSeen != "2026-01-15" || got.Hash == "" || got.Updated != "" || len(got.Tended) != 0 {
		t.Errorf("state = %+v, want version 1, first_seen 2026-01-15, a hash, no edit", st)
	}
}

func TestUpdateStateNewNoteWithoutDateUsesModTime(t *testing.T) {
	st := updateState(State{}, []*Article{stateNote("a", "Body.", time.Time{}, day(t, "2026-12-01"))}, day(t, "2026-12-24"))
	if got := st.Notes["a"].FirstSeen; got != "2026-12-01" {
		t.Errorf("first_seen = %q, want the mtime date 2026-12-01", got)
	}
}

func TestUpdateStateBigChangeIsAnEdit(t *testing.T) {
	old := updateState(State{}, []*Article{stateNote("a", "Short.", time.Time{}, day(t, "2026-12-01"))}, day(t, "2026-12-01"))
	st := updateState(old, []*Article{stateNote("a", "Short."+strings.Repeat("x", tendThreshold), time.Time{}, day(t, "2026-12-01"))}, day(t, "2026-12-26"))
	got := st.Notes["a"]
	if got.Updated != "2026-12-26" || !reflect.DeepEqual(got.Tended, []string{"2026-12-26"}) {
		t.Errorf("got %+v, want updated 2026-12-26 and tended [2026-12-26]", got)
	}
	if got.FirstSeen != "2026-12-01" || got.Hash == old.Notes["a"].Hash {
		t.Errorf("got %+v, want first_seen kept and a new hash", got)
	}
}

// Typo fixes do not create stream events, but they still update the hash.
func TestUpdateStateSmallChangeOnlyUpdatesHash(t *testing.T) {
	old := updateState(State{}, []*Article{stateNote("a", "A body with a tpyo.", time.Time{}, day(t, "2026-12-01"))}, day(t, "2026-12-01"))
	st := updateState(old, []*Article{stateNote("a", "A body with a typo.", time.Time{}, day(t, "2026-12-01"))}, day(t, "2026-12-26"))
	got := st.Notes["a"]
	if got.Hash == old.Notes["a"].Hash {
		t.Error("hash not updated")
	}
	if got.Updated != "" || len(got.Tended) != 0 {
		t.Errorf("got %+v, a small change must not count as an edit", got)
	}
}

// The length baseline only moves with an edit, so many small additions add
// up to one edit eventually.
func TestUpdateStateSmallChangesAddUp(t *testing.T) {
	body := "Start."
	st := updateState(State{}, []*Article{stateNote("a", body, time.Time{}, day(t, "2026-12-01"))}, day(t, "2026-12-01"))
	for _, d := range []string{"2026-12-02", "2026-12-03"} {
		body += strings.Repeat("y", 25)
		st = updateState(st, []*Article{stateNote("a", body, time.Time{}, day(t, "2026-12-01"))}, day(t, d))
	}
	if got := st.Notes["a"].Tended; !reflect.DeepEqual(got, []string{"2026-12-03"}) {
		t.Errorf("tended = %v, want [2026-12-03] (25 + 25 chars >= %d)", got, tendThreshold)
	}
}

func TestUpdateStateTwoEditsOnOneDayAreOneEntry(t *testing.T) {
	big := strings.Repeat("z", tendThreshold)
	st := updateState(State{}, []*Article{stateNote("a", "v1", time.Time{}, day(t, "2026-12-01"))}, day(t, "2026-12-01"))
	st = updateState(st, []*Article{stateNote("a", "v2"+big, time.Time{}, day(t, "2026-12-01"))}, day(t, "2026-12-26"))
	st = updateState(st, []*Article{stateNote("a", "v3"+big+big, time.Time{}, day(t, "2026-12-01"))}, day(t, "2026-12-26"))
	if got := st.Notes["a"].Tended; !reflect.DeepEqual(got, []string{"2026-12-26"}) {
		t.Errorf("tended = %v, want one entry for 2026-12-26", got)
	}
}

func TestUpdateStateKeepsDeletedNoteAndItsDate(t *testing.T) {
	st := updateState(State{}, []*Article{stateNote("a", "A.", time.Time{}, day(t, "2026-11-01"))}, day(t, "2026-11-01"))
	st = updateState(st, nil, day(t, "2026-12-01")) // a.md deleted
	if _, ok := st.Notes["a"]; !ok {
		t.Fatal("deleted note dropped from the state")
	}
	st = updateState(st, []*Article{stateNote("a", "A.", time.Time{}, day(t, "2026-12-20"))}, day(t, "2026-12-20"))
	if got := st.Notes["a"].FirstSeen; got != "2026-11-01" {
		t.Errorf("first_seen = %q after coming back, want the old 2026-11-01", got)
	}
}

func TestUpdateStateDoesNotModifyOldState(t *testing.T) {
	old := updateState(State{}, []*Article{stateNote("a", "A.", time.Time{}, day(t, "2026-11-01"))}, day(t, "2026-11-01"))
	before := old.Notes["a"]
	updateState(old, []*Article{stateNote("a", "A."+strings.Repeat("q", 50), time.Time{}, day(t, "2026-11-01"))}, day(t, "2026-12-01"))
	if !reflect.DeepEqual(old.Notes["a"], before) {
		t.Errorf("old state changed: %+v -> %+v", before, old.Notes["a"])
	}
}

func TestLoadStateMissingFileIsEmpty(t *testing.T) {
	st, err := loadState(filepath.Join(t.TempDir(), "nope", "state.json"))
	if err != nil || len(st.Notes) != 0 {
		t.Errorf("got %+v, %v; want an empty state and no error", st, err)
	}
}

// A broken state file must stop the export instead of silently re-dating
// every note.
func TestLoadStateCorruptFileIsAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadState(path); err == nil {
		t.Error("corrupt state file loaded without error")
	}
}

func TestSaveStateRoundTripsAndLeavesNoTempFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".garden")
	path := filepath.Join(dir, "state.json")
	st := updateState(State{}, []*Article{stateNote("a", "A.", day(t, "2026-01-15"), time.Time{})}, day(t, "2026-12-24"))
	if err := saveState(path, st); err != nil {
		t.Fatal(err)
	}
	got, err := loadState(path)
	if err != nil || !reflect.DeepEqual(got, st) {
		t.Errorf("round trip: got %+v, %v; want %+v", got, err, st)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("files in %s: %v, want only state.json", dir, entries)
	}
}

// Rewriting an unchanged file would make Syncthing sync it on every deploy.
func TestSaveStateLeavesUnchangedFileAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	st := updateState(State{}, []*Article{stateNote("a", "A.", day(t, "2026-01-15"), time.Time{})}, day(t, "2026-12-24"))
	if err := saveState(path, st); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	if err := saveState(path, st); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(path); !fi.ModTime().Equal(old) {
		t.Errorf("unchanged state was rewritten (mtime %v, want %v)", fi.ModTime(), old)
	}
}

// Store: dates come from the state when the frontmatter has none.
func TestStoreTakesDatesFromState(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "a.md", "A body.\n")
	initRenderer()
	s := NewStore(dir, "https://example.org")
	s.base = State{Version: 1, Notes: map[string]NoteState{
		"a": {FirstSeen: "2026-03-01", Hash: "old", Chars: 8, Updated: "2026-04-01", Tended: []string{"2026-04-01"}},
	}}
	if err := s.Reload(); err != nil {
		t.Fatal(err)
	}
	a := s.Note("a")
	if a == nil || a.DateStr() != "2026-03-01" || a.UpdatedStr() != "2026-04-01" {
		t.Fatalf("got %+v, want Date 2026-03-01 (first_seen), Updated 2026-04-01", a)
	}
	if len(a.Tended) != 1 || a.Tended[0].Format("2006-01-02") != "2026-04-01" {
		t.Errorf("Tended = %v, want [2026-04-01]", a.Tended)
	}
}

func TestStoreFrontmatterDatesBeatTheState(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "a.md", "---\ndate: 2026-02-02\nupdated: 2026-05-05\n---\nA body.\n")
	initRenderer()
	s := NewStore(dir, "https://example.org")
	s.base = State{Version: 1, Notes: map[string]NoteState{
		"a": {FirstSeen: "2026-03-01", Hash: "old", Updated: "2026-04-01"},
	}}
	if err := s.Reload(); err != nil {
		t.Fatal(err)
	}
	if a := s.Note("a"); a == nil || a.DateStr() != "2026-02-02" || a.UpdatedStr() != "2026-05-05" {
		t.Errorf("got %+v, want the frontmatter dates", a)
	}
}

// -state FILE: the export persists the state; without the flag nothing is
// written.
func TestBinaryAcceptsStateFlag(t *testing.T) {
	garden := t.TempDir()
	writeNote(t, garden, "a.md", "A.\n")
	path := filepath.Join(garden, ".garden", "state.json")
	cmd := exec.Command(clariorBinary(t), "-export", t.TempDir(), "-state", path)
	cmd.Env = append(os.Environ(), "CONTENT_DIR="+garden, "BASE_URL=https://example.org")
	out, err := cmd.Output()
	if err != nil || !strings.Contains(string(out), "published=1\n") {
		t.Fatalf("clarior -export -state: %v, stdout %q", err, out)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("state file not written: %v", err)
	}
}

func TestExportWritesStateFileOnlyWhenAsked(t *testing.T) {
	initRenderer()
	parseTemplates()
	garden := t.TempDir()
	writeNote(t, garden, "a.md", "---\ndate: 2026-01-15\n---\nA.\n")
	path := filepath.Join(garden, ".garden", "state.json")

	if _, err := exportSite(t.TempDir(), garden, "https://example.org", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("state written without -state (stat err = %v)", err)
	}

	out := t.TempDir()
	if _, err := exportSite(out, garden, "https://example.org", path); err != nil {
		t.Fatal(err)
	}
	st, err := loadState(path)
	if err != nil || st.Notes["a"].FirstSeen != "2026-01-15" {
		t.Errorf("state = %+v, %v; want a with first_seen 2026-01-15", st, err)
	}
	if _, err := os.Stat(filepath.Join(out, "media", ".garden")); !os.IsNotExist(err) {
		t.Errorf("state folder exported under /media/ (stat err = %v)", err)
	}
}
