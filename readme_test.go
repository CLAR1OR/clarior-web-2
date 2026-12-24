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
