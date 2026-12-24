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
	if _, err := exportSite(out, contentDir, baseURL); err != nil {
		t.Fatalf("exportSite: %v", err)
	}
	return out
}

// The publisher reads the count to refuse half-synced or empty folders.
func TestExportReturnsPublishedNoteCount(t *testing.T) {
	initRenderer()
	parseTemplates()
	n, err := exportSite(t.TempDir(), fixtureDir, "https://example.org")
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
		"thoughts/full/index.html",
		"about/index.html",
	)
}

func TestExportPublishesNoteWithoutFrontmatter(t *testing.T) {
	out := exportFixture(t, fixtureDir, "https://example.org")
	page, err := os.ReadFile(filepath.Join(out, "thoughts", "bare", "index.html"))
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
		"static/js/name.js",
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
