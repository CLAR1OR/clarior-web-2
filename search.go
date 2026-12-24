package main

// Site search: the export writes search-index.json, static/js/search.js
// queries it in the browser.

import (
	"encoding/json"
	"html"
	"regexp"
	"strings"
)

var (
	scriptStyleRE = regexp.MustCompile(`(?is)<(?:script|style)\b.*?</(?:script|style)>`)
	footnoteRefRE = regexp.MustCompile(`(?s)<sup id="fnref[^"]*">.*?</sup>`)
	// Block-level tags separate words; inline tags (em, a, span) do not.
	blockBoundaryRE = regexp.MustCompile(`(?i)</?(?:p|div|li|ul|ol|dl|dt|dd|h[1-6]|pre|blockquote|br|hr|table|thead|tbody|tr|td|th|section|figure|figcaption|details|summary)\b[^>]*>`)
	anyTagRE        = regexp.MustCompile(`<[^>]*>`)
)

// plainText turns rendered note HTML into searchable text: no tags, no
// footnote numbers or backrefs, entities decoded, whitespace collapsed.
func plainText(h string) string {
	h = scriptStyleRE.ReplaceAllString(h, " ")
	h = footnoteRefRE.ReplaceAllString(h, "")
	h = backrefRE.ReplaceAllString(h, "")
	h = blockBoundaryRE.ReplaceAllString(h, " ")
	h = anyTagRE.ReplaceAllString(h, "")
	return strings.Join(strings.Fields(html.UnescapeString(h)), " ")
}

// searchEntry is one note in search-index.json (short keys keep it small).
type searchEntry struct {
	U string   `json:"u"` // URL, root-absolute
	T string   `json:"t"` // title
	K string   `json:"k"` // type
	S string   `json:"s"` // status
	G []string `json:"g"` // tags
	B string   `json:"b"` // blurb
	X string   `json:"x"` // plain text
}

// searchIndex is the JSON index of every published note.
func searchIndex(notes []*Article) []byte {
	entries := make([]searchEntry, 0, len(notes))
	for _, a := range notes {
		tags := []string{}
		for _, t := range a.topics() {
			tags = append(tags, t.Name)
		}
		entries = append(entries, searchEntry{"/" + a.Slug + "/", a.Title, a.Type, a.Status, tags, a.Blurb, a.Text})
	}
	data, err := json.Marshal(entries)
	if err != nil {
		return []byte("[]")
	}
	return data
}
