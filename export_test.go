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
	if err := exportSite(out, contentDir, baseURL); err != nil {
		t.Fatalf("exportSite: %v", err)
	}
	return out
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
