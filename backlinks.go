package main

import (
	"sort"
	"strings"

	"github.com/yuin/goldmark/ast"
)

// excerptLen is the rough maximum length of a backlink excerpt.
const excerptLen = 200

// Backlink is a note that links to the current one, with the paragraph
// that contains the link.
type Backlink struct{ Slug, Title, Excerpt string }

// outLink is a wikilink from a note to another note.
type outLink struct {
	note    *Article
	excerpt string
}

// excerptAt returns the plain text of the block (paragraph, list item,
// heading, ...) around n, shortened.
func excerptAt(n ast.Node, src []byte) string {
	for n.Parent() != nil && n.Type() != ast.TypeBlock {
		n = n.Parent()
	}
	return shorten(strings.Join(strings.Fields(nodeText(n, src)), " "), excerptLen)
}

// shorten cuts s to at most max characters at a word boundary and marks
// the cut with "…".
func shorten(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	cut := string(r[:max])
	if i := strings.LastIndex(cut, " "); i > 0 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,;:.-") + "…"
}

// invertLinks sets Backlinks on every note: one entry per linking note
// (first paragraph wins), no self-links, sorted by title.
func invertLinks(notes []*Article) {
	for _, a := range notes {
		a.Backlinks = nil
	}
	for _, src := range notes {
		seen := map[*Article]bool{}
		for _, l := range src.links {
			if l.note == src || seen[l.note] {
				continue
			}
			seen[l.note] = true
			l.note.Backlinks = append(l.note.Backlinks, Backlink{Slug: src.Slug, Title: src.Title, Excerpt: l.excerpt})
		}
	}
	for _, a := range notes {
		sort.SliceStable(a.Backlinks, func(i, j int) bool {
			return strings.ToLower(a.Backlinks[i].Title) < strings.ToLower(a.Backlinks[j].Title)
		})
	}
}
