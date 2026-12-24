package main

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

// The README is the writing reference: every frontmatter field the parser
// reads, every allowed value and every reserved slug must be in it, so the
// docs cannot silently fall behind the code.
func TestReadmeDocumentsFrontmatterAndReservedSlugs(t *testing.T) {
	raw, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	readme := string(raw)
	documented := func(what, name string) {
		t.Helper()
		if !strings.Contains(readme, "`"+name+"`") {
			t.Errorf("README does not mention the %s `%s`", what, name)
		}
	}

	ft := reflect.TypeOf(frontmatter{})
	for i := 0; i < ft.NumField(); i++ {
		if tag := ft.Field(i).Tag.Get("yaml"); tag != "" {
			documented("frontmatter field", tag)
		}
	}
	for _, values := range [][]string{noteTypes, noteStatuses, noteLangs} {
		for _, v := range values {
			documented("frontmatter value", v)
		}
	}
	for slug := range reservedSlugs {
		documented("reserved slug", slug)
	}
}

// The README describes the pages as they are: /writing/ with its two
// anchors, the old list URLs as redirects, the status as a plant symbol.
func TestReadmeDescribesWritingPageAndStatusSymbol(t *testing.T) {
	raw, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	readme := string(raw)
	for _, want := range []string{"| `/writing/` |", "`/writing/#notes`", "`/writing/#essays`", "plant symbol"} {
		if !strings.Contains(readme, want) {
			t.Errorf("README lacks %q", want)
		}
	}
	for _, old := range []string{"green dot", "| `/notes/`, `/essays/` | all of one type", "above the stream"} {
		if strings.Contains(readme, old) {
			t.Errorf("README still says %q", old)
		}
	}
}
