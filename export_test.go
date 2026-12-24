package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixtureDir = "testdata/garden"

// exportFixture renders testdata/garden into a fresh temp dir and returns it.
func exportFixture(t *testing.T, contentDir, baseURL string) string {
	t.Helper()
	initRenderer()
	parseTemplates()
	out := t.TempDir()
	if _, err := exportSite(out, contentDir, baseURL, ""); err != nil {
		t.Fatalf("exportSite: %v", err)
	}
	return out
}

// The publisher reads the count to refuse half-synced or empty folders.
func TestExportReturnsPublishedNoteCount(t *testing.T) {
	initRenderer()
	parseTemplates()
	n, err := exportSite(t.TempDir(), fixtureDir, "https://example.org", "")
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 { // full, bare; not hidden (draft), _wip/secret, the conflict copy, about (page)
		t.Errorf("published = %d, want 2", n)
	}
}

func assertExists(t *testing.T, out string, rels ...string) {
	t.Helper()
	for _, rel := range rels {
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(rel))); err != nil {
			t.Errorf("expected %s in export: %v", rel, err)
		}
	}
}

func TestExportWritesCoreFiles(t *testing.T) {
	out := exportFixture(t, fixtureDir, "https://example.org")
	assertExists(t, out,
		"index.html",
		".nojekyll",
		"feed.xml",
		"media/images/pixel.png",
		"full/index.html",
		"about/index.html",
	)
}

// readOut returns an exported file as a string.
func readOut(t *testing.T, out, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(data)
}

// P2.2: notes live at /<slug>/, the type lists at /notes/ and /essays/.
func TestExportWritesFlatNoteURLsAndTypeLists(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "a-note.md", "---\ntitle: A Note\ndate: 2026-01-01\n---\nN.\n")
	writeNote(t, dir, "sub/an-essay.md", "---\ntitle: An Essay\ntype: essay\ndate: 2026-01-02\n---\nE.\n")
	out := exportFixture(t, dir, "https://example.org")
	if page := readOut(t, out, "a-note/index.html"); !strings.Contains(page, "<title>A Note") {
		t.Errorf("a-note page has the wrong title:\n%s", page)
	}
	assertExists(t, out, "an-essay/index.html")

	notes := readOut(t, out, "notes/index.html")
	if !strings.Contains(notes, `href="../a-note/"`) || strings.Contains(notes, "An Essay") {
		t.Errorf("/notes/ must list exactly the notes:\n%s", notes)
	}
	essays := readOut(t, out, "essays/index.html")
	if !strings.Contains(essays, `href="../an-essay/"`) || strings.Contains(essays, "A Note") {
		t.Errorf("/essays/ must list exactly the essays:\n%s", essays)
	}
}

func TestTypeListsAreSortedByUpdatedNewestFirst(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "old-but-edited.md", "---\ntitle: Old Edited\ndate: 2025-01-01\nupdated: 2026-06-01\n---\nA.\n")
	writeNote(t, dir, "newer.md", "---\ntitle: Newer\ndate: 2026-01-01\n---\nB.\n")
	notes := readOut(t, exportFixture(t, dir, "https://example.org"), "notes/index.html")
	if i, j := strings.Index(notes, "Old Edited"), strings.Index(notes, "Newer"); i < 0 || j < 0 || i > j {
		t.Errorf("want Old Edited (updated 2026-06) before Newer (2026-01):\n%s", notes)
	}
}

// Old /thoughts/<slug>/ URLs keep working through redirect stubs.
func TestExportWritesRedirectStubsForOldURLs(t *testing.T) {
	out := exportFixture(t, fixtureDir, "https://example.org")
	cases := []struct{ rel, refresh, canonical string }{
		{"thoughts/full/index.html", `url=../../full/"`, `href="https://example.org/full/"`},
		{"thoughts/index.html", `url=../notes/"`, `href="https://example.org/notes/"`},
		{"stories/index.html", `url=../"`, `href="https://example.org/"`},
	}
	for _, c := range cases {
		page := readOut(t, out, c.rel)
		if !strings.Contains(page, `<meta http-equiv="refresh" content="0; `+c.refresh) {
			t.Errorf("%s: no refresh to %s:\n%s", c.rel, c.refresh, page)
		}
		if !strings.Contains(page, `<link rel="canonical" `+c.canonical) {
			t.Errorf("%s: no canonical %s:\n%s", c.rel, c.canonical, page)
		}
	}
}

func TestOnlyNotesFromBefore2027HaveAnOldURL(t *testing.T) {
	day := func(s string) *Article {
		d, _ := parseDateStr(s)
		return &Article{Date: d}
	}
	if !hasLegacyURL(day("2026-12-31")) {
		t.Error("2026-12-31 must get a /thoughts/ stub")
	}
	if hasLegacyURL(day("2027-01-01")) {
		t.Error("2027-01-01 must not get a /thoughts/ stub")
	}
}

// A note must never silently lose its URL: a reserved or doubled slug
// aborts the export with a message naming the files.
func TestReservedSlugAbortsExport(t *testing.T) {
	for _, c := range []struct{ rel, content string }{
		{"notes.md", "A note called notes.\n"},
		{"sub/media.md", "Clashes with /media/.\n"},
		{"x.md", "---\nslug: feed\n---\nSlug from frontmatter.\n"},
		{"sub/home.md", "Only the top-level home.md is the intro.\n"},
	} {
		dir := t.TempDir()
		writeNote(t, dir, c.rel, c.content)
		initRenderer()
		parseTemplates()
		_, err := exportSite(t.TempDir(), dir, "https://example.org", "")
		if err == nil || !strings.Contains(err.Error(), "reserved") || !strings.Contains(err.Error(), c.rel) {
			t.Errorf("%s: err = %v, want a 'reserved' error naming the file", c.rel, err)
		}
	}
}

func TestDuplicateSlugAbortsExport(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "a.md", "One.\n")
	writeNote(t, dir, "sub/A.md", "Two.\n")
	initRenderer()
	parseTemplates()
	_, err := exportSite(t.TempDir(), dir, "https://example.org", "")
	if err == nil || !strings.Contains(err.Error(), "a.md") || !strings.Contains(err.Error(), filepath.Join("sub", "A.md")) {
		t.Errorf("err = %v, want a duplicate-slug error naming both files", err)
	}
}

func TestExportWritesSitemapAndRobots(t *testing.T) {
	out := exportFixture(t, fixtureDir, "https://example.org")
	sitemap := readOut(t, out, "sitemap.xml")
	for _, loc := range []string{
		"<loc>https://example.org/</loc>",
		"<loc>https://example.org/notes/</loc>",
		"<loc>https://example.org/essays/</loc>",
		"<loc>https://example.org/full/</loc>",
		"<loc>https://example.org/about/</loc>",
	} {
		if !strings.Contains(sitemap, loc) {
			t.Errorf("sitemap.xml lacks %s:\n%s", loc, sitemap)
		}
	}
	if !strings.Contains(sitemap, "<lastmod>2026-01-15</lastmod>") {
		t.Errorf("sitemap.xml lacks the lastmod of full (2026-01-15):\n%s", sitemap)
	}
	if strings.Contains(sitemap, "example.org/thoughts/") || strings.Contains(sitemap, "hidden") {
		t.Errorf("sitemap.xml lists stubs or drafts:\n%s", sitemap)
	}
	robots := readOut(t, out, "robots.txt")
	if !strings.Contains(robots, "Sitemap: https://example.org/sitemap.xml") {
		t.Errorf("robots.txt lacks the sitemap:\n%s", robots)
	}
}

// /thoughts.xml stays for old subscribers, /stories.xml is gone.
func TestExportWritesFeedCopyForOldSubscribers(t *testing.T) {
	out := exportFixture(t, fixtureDir, "https://example.org")
	if readOut(t, out, "thoughts.xml") != readOut(t, out, "feed.xml") {
		t.Error("thoughts.xml must be a copy of feed.xml")
	}
	if _, err := os.Stat(filepath.Join(out, "stories.xml")); !os.IsNotExist(err) {
		t.Errorf("stories.xml must be gone, stat err = %v", err)
	}
}

// The navigation links only pages that exist.
func TestNavigationListsOnlyExistingPages(t *testing.T) {
	home := readOut(t, exportFixture(t, fixtureDir, "https://example.org"), "index.html")
	for _, want := range []string{`href="./notes/"`, `href="./about/"`} {
		if !strings.Contains(home, want) {
			t.Errorf("nav lacks %s:\n%s", want, home)
		}
	}
	for _, bad := range []string{`href="./projects/"`, `href="./stories/"`, `href="./thoughts/"`, `href="./essays/"`} {
		if strings.Contains(home, bad) {
			t.Errorf("nav links %s, which has no content:\n%s", bad, home)
		}
	}

	dir := t.TempDir()
	writeNote(t, dir, "e.md", "---\ntype: essay\n---\nE.\n")
	writeNote(t, dir, "projects.md", "Projects page.\n")
	home = readOut(t, exportFixture(t, dir, "https://example.org"), "index.html")
	for _, want := range []string{`href="./essays/"`, `href="./projects/"`} {
		if !strings.Contains(home, want) {
			t.Errorf("nav lacks %s:\n%s", want, home)
		}
	}
	for _, bad := range []string{`href="./about/"`, `href="./notes/"`} {
		if strings.Contains(home, bad) {
			t.Errorf("nav links %s, which does not exist here:\n%s", bad, home)
		}
	}
}

// An optional top-level home.md is the intro on the start page.
func TestHomeMarkdownIsTheIntro(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "home.md", "Intro text from home.md.\n")
	writeNote(t, dir, "n.md", "A note.\n")
	out := exportFixture(t, dir, "https://example.org")
	if home := readOut(t, out, "index.html"); !strings.Contains(home, "Intro text from home.md.") {
		t.Errorf("index.html lacks the intro:\n%s", home)
	}
	if _, err := os.Stat(filepath.Join(out, "home", "index.html")); !os.IsNotExist(err) {
		t.Errorf("home.md must not become a note, stat err = %v", err)
	}
}

func TestExportPublishesNoteWithoutFrontmatter(t *testing.T) {
	out := exportFixture(t, fixtureDir, "https://example.org")
	page, err := os.ReadFile(filepath.Join(out, "bare", "index.html"))
	if err != nil {
		t.Fatalf("bare.md not exported: %v", err)
	}
	if !strings.Contains(string(page), "<title>Bare Note") {
		t.Errorf("bare page has no title \"Bare Note\":\n%s", page)
	}
}

// Paths starting with "_" or "." and Syncthing conflict copies are never
// published, neither as notes nor as media.
func TestExportOmitsSkippedPaths(t *testing.T) {
	out := exportFixture(t, fixtureDir, "https://example.org")
	err := filepath.WalkDir(out, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(out, path)
		for _, bad := range []string{"secret", "_wip", ".garden", "conflict", "attachment"} {
			if strings.Contains(strings.ToLower(rel), bad) {
				t.Errorf("skipped path leaked into export: %s", rel)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	feed, err := os.ReadFile(filepath.Join(out, "feed.xml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"Secret WIP", "Bare Conflict"} {
		if strings.Contains(string(feed), title) {
			t.Errorf("%q leaked into feed.xml", title)
		}
	}
}

func TestExportOmitsDrafts(t *testing.T) {
	out := exportFixture(t, fixtureDir, "https://example.org")
	err := filepath.WalkDir(out, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.Contains(strings.ToLower(d.Name()), "hidden") {
			t.Errorf("draft leaked into export: %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	feed, err := os.ReadFile(filepath.Join(out, "feed.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(feed), "Hidden Note") {
		t.Errorf("draft leaked into feed.xml")
	}
}

// The binary must not depend on the repo checkout: static assets come from
// the embedded staticFS, so exporting from another working directory works.
func TestExportIsSelfContained(t *testing.T) {
	contentDir, err := filepath.Abs(fixtureDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	out := exportFixture(t, contentDir, "https://example.org")
	assertExists(t, out,
		"index.html",
		"static/css/style.css",
		"static/vendor/fonts/ibm-plex-sans-400.woff2",
		"static/vendor/katex/katex.min.js",
		"media/images/pixel.png",
	)
	css, err := os.ReadFile(filepath.Join(out, "static", "css", "style.css"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(css), `url("/static/`) {
		t.Errorf("style.css still has root-absolute url(\"/static/...\") refs")
	}
}

func TestExportWritesCnameForCustomDomain(t *testing.T) {
	out := exportFixture(t, fixtureDir, "https://rubenheller.com")
	got, err := os.ReadFile(filepath.Join(out, "CNAME"))
	if err != nil {
		t.Fatalf("CNAME missing: %v", err)
	}
	if string(got) != "rubenheller.com\n" {
		t.Errorf("CNAME = %q, want %q", got, "rubenheller.com\n")
	}
}

func TestExportWritesNoCnameWithoutCustomDomain(t *testing.T) {
	out := exportFixture(t, fixtureDir, "http://localhost:8080")
	if _, err := os.Stat(filepath.Join(out, "CNAME")); !os.IsNotExist(err) {
		t.Errorf("expected no CNAME for localhost, stat err = %v", err)
	}
}

func TestCnameFor(t *testing.T) {
	cases := []struct{ baseURL, want string }{
		{"https://rubenheller.com", "rubenheller.com"},
		{"https://rubenheller.com/", "rubenheller.com"},
		{"https://clar1or.github.io/clarior-web-2", ""},
		{"http://localhost:8080", ""},
		{"http://127.0.0.1:8080", ""},
		{"https://www.example.org/", "www.example.org"},
		{"https://example.org/blog", ""}, // a CNAME serves the domain root only
		{"", ""},
	}
	for _, c := range cases {
		if got := cnameFor(c.baseURL); got != c.want {
			t.Errorf("cnameFor(%q) = %q, want %q", c.baseURL, got, c.want)
		}
	}
}
