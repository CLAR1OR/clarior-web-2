package main

// Sidenotes: footnotes repeated in the margin next to their reference.

import (
	"regexp"
	"strings"
)

var (
	footnoteItemRE = regexp.MustCompile(`(?s)<li id="fn:([^"]+)">(.*?)</li>`)
	backrefRE      = regexp.MustCompile(`(?s)(?:&#160;)?<a href="#fnref[^"]*" class="footnote-backref"[^>]*>.*?</a>`)
	paragraphGapRE = regexp.MustCompile(`</p>\s*<p>`)
	// Block elements cannot sit in the inline sidenote span.
	blockTagRE = regexp.MustCompile(`<(?:p|ul|ol|li|dl|pre|blockquote|div|table|h[1-6]|hr|figure|section|details)[\s>/]`)
)

const footnotesStart = `<div class="footnotes" role="doc-endnotes">`

// addSidenotes returns rendered HTML with every footnote repeated as a
// <span class="sidenote" role="note"> right after its first reference.
// Paragraphs of a footnote are joined with <br>. If any footnote has other
// block content, the HTML comes back unchanged: without sidenotes the
// footnote list stays visible on every screen.
func addSidenotes(html string) string {
	cut := strings.Index(html, footnotesStart)
	if cut < 0 {
		return html
	}
	body, list := html[:cut], html[cut:]
	for _, m := range footnoteItemRE.FindAllStringSubmatch(list, -1) {
		id, content := m[1], m[2]
		content = strings.TrimSpace(backrefRE.ReplaceAllString(content, ""))
		content = strings.TrimSuffix(strings.TrimPrefix(content, "<p>"), "</p>")
		content = paragraphGapRE.ReplaceAllString(content, "<br>")
		if blockTagRE.MatchString(content) {
			return html
		}
		ref := `<sup id="fnref:` + id + `">`
		i := strings.Index(body, ref)
		if i < 0 {
			continue
		}
		end := i + strings.Index(body[i:], "</sup>") + len("</sup>")
		body = body[:end] + `<span class="sidenote" role="note">` + content + `</span>` + body[end:]
	}
	return body + list
}
