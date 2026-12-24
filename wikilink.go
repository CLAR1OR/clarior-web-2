package main

// Obsidian wikilinks: [[Target]], [[Target|Label]], [[Target#Section]],
// ![[image.png]], ![[image.png|300]]. Parsing comes from
// go.abhg.dev/goldmark/wikilink (an inline parser, so code spans and code
// blocks are never touched). Its renderer does not fit (no marker for
// unknown targets, no image size), so resolution happens in an AST pass
// (resolveWikilinks) that stores the result as node attributes, and
// wikiRenderer writes the HTML from them.

import (
	"bytes"
	"log"
	"net/url"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
	"go.abhg.dev/goldmark/wikilink"
)

// Node attributes set by resolveWikilinks.
var (
	wlKind   = []byte("wl-kind") // "link" | "img" | "missing"
	wlHref   = []byte("wl-href")
	wlAlt    = []byte("wl-alt")
	wlWidth  = []byte("wl-width")
	wlHeight = []byte("wl-height")
)

// linkIndex resolves wikilink targets to published notes, pages and media.
type linkIndex struct {
	notes map[string]*Article // lowercase filename, slug, title -> note
	pages map[string]string   // lowercase page name -> URL
	media map[string][]string // lowercase base name -> rel paths (slash form)
}

func newLinkIndex() *linkIndex {
	return &linkIndex{notes: map[string]*Article{}, pages: map[string]string{}, media: map[string][]string{}}
}

// addNotes indexes notes by filename, then slug, then title (all
// lowercase). An earlier key is never overwritten, so a filename match
// beats another note's title.
func (x *linkIndex) addNotes(notes []*Article) {
	keys := []func(*Article) string{
		func(a *Article) string {
			return strings.TrimSuffix(path.Base(filepath.ToSlash(a.rel)), path.Ext(a.rel))
		},
		func(a *Article) string { return a.Slug },
		func(a *Article) string { return a.Title },
	}
	for _, key := range keys {
		for _, a := range notes {
			k := strings.ToLower(strings.TrimSpace(key(a)))
			if _, taken := x.notes[k]; k != "" && !taken {
				x.notes[k] = a
			}
		}
	}
}

func (x *linkIndex) addMedia(rel string) {
	rel = filepath.ToSlash(rel)
	k := strings.ToLower(path.Base(rel))
	x.media[k] = append(x.media[k], rel)
}

// note finds a note for a target like "Note", "folder/Note" or "Note.md".
func (x *linkIndex) note(target string) *Article {
	t := strings.ToLower(strings.TrimSpace(target))
	t = strings.TrimSuffix(t, ".md")
	if a := x.notes[t]; a != nil {
		return a
	}
	if i := strings.LastIndex(t, "/"); i >= 0 {
		return x.notes[t[i+1:]]
	}
	return nil
}

// mediaFile finds a media file by path or file name. Several files with
// the same name: the shortest path wins, with a warning.
func (x *linkIndex) mediaFile(target string) (string, bool) {
	t := strings.ToLower(strings.TrimSpace(target))
	cands := x.media[path.Base(t)]
	for _, c := range cands {
		if strings.ToLower(c) == t {
			return c, true
		}
	}
	if len(cands) == 0 {
		return "", false
	}
	best := append([]string{}, cands...)
	sort.Slice(best, func(i, j int) bool {
		if len(best[i]) != len(best[j]) {
			return len(best[i]) < len(best[j])
		}
		return best[i] < best[j]
	})
	if len(best) > 1 {
		log.Printf("warning: ![[%s]] is ambiguous (%s), using %s", target, strings.Join(best, ", "), best[0])
	}
	return best[0], true
}

func mediaURL(rel string) string {
	parts := strings.Split(rel, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return "/media/" + strings.Join(parts, "/")
}

var imageExts = map[string]bool{
	".apng": true, ".avif": true, ".gif": true, ".jpg": true, ".jpeg": true,
	".png": true, ".svg": true, ".webp": true,
}

// resolveWikilinks resolves every wikilink in doc against x (nil: nothing
// resolves) and returns the links to notes, in order of appearance.
func resolveWikilinks(doc ast.Node, src []byte, x *linkIndex) []outLink {
	var linked []outLink
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		wl, ok := n.(*wikilink.Node)
		if !ok || !entering {
			return ast.WalkContinue, nil
		}
		target, label := string(wl.Target), nodeText(wl, src)
		wl.SetAttribute(wlKind, "missing")
		if x == nil {
			return ast.WalkSkipChildren, nil
		}
		if wl.Embed && imageExts[strings.ToLower(path.Ext(target))] {
			if rel, ok := x.mediaFile(target); ok {
				wl.SetAttribute(wlKind, "img")
				wl.SetAttribute(wlHref, mediaURL(rel))
				setImageLabel(wl, label, target)
			}
			return ast.WalkSkipChildren, nil
		}
		href := ""
		switch {
		case target == "": // [[#Section]] on the same page
			href = "#"
		default:
			if a := x.note(target); a != nil {
				href = "/" + a.Slug + "/"
				linked = append(linked, outLink{note: a, excerpt: excerptAt(wl, src)})
			} else if u, ok := x.pages[strings.ToLower(strings.TrimSpace(target))]; ok {
				href = u
			} else if rel, ok := x.mediaFile(target); ok && path.Ext(target) != "" {
				href = mediaURL(rel)
			}
		}
		if href == "" {
			return ast.WalkSkipChildren, nil
		}
		if f := strings.TrimSpace(string(wl.Fragment)); f != "" {
			href = strings.TrimSuffix(href, "#") + "#" + headingID(f)
		}
		wl.SetAttribute(wlKind, "link")
		wl.SetAttribute(wlHref, href)
		return ast.WalkSkipChildren, nil
	})
	return linked
}

// setImageLabel reads ![[img|300]] / ![[img|300x200]] as a size, anything
// else as the alt text. Without a label the alt text is the file name.
func setImageLabel(wl *wikilink.Node, label, target string) {
	alt := strings.TrimSuffix(path.Base(target), path.Ext(target))
	if label != target {
		w, h, isSize := strings.Cut(label, "x")
		if _, err := strconv.Atoi(w); err == nil && (!isSize || isNumber(h)) {
			wl.SetAttribute(wlWidth, w)
			if isSize {
				wl.SetAttribute(wlHeight, h)
			}
		} else {
			alt = label
		}
	}
	wl.SetAttribute(wlAlt, alt)
}

func isNumber(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}

// nodeText is the plain text below n.
func nodeText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch c := c.(type) {
		case *ast.Text:
			b.Write(c.Segment.Value(src))
			if c.SoftLineBreak() || c.HardLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.String:
			b.Write(c.Value)
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

// headingID mirrors goldmark's automatic heading ids (parser.WithAutoHeadingID)
// without the -1, -2 suffixes for repeated headings: ASCII letters and
// digits lowercased, space, "-" and "_" become "-", everything else is
// dropped.
func headingID(s string) string {
	s = strings.TrimSpace(s)
	var b []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= utf8.RuneSelf: // part of a multi-byte character
		case util.IsAlphaNumeric(c):
			if 'A' <= c && c <= 'Z' {
				c += 'a' - 'A'
			}
			b = append(b, c)
		case util.IsSpace(c) || c == '-' || c == '_':
			b = append(b, '-')
		}
	}
	if len(b) == 0 {
		return "heading"
	}
	return string(b)
}

// wikiRenderer writes the HTML for resolved wikilink nodes.
type wikiRenderer struct{}

func (wikiRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(wikilink.Kind, renderWikilink)
}

func renderWikilink(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	attr := func(name []byte) string {
		if v, ok := n.Attribute(name); ok {
			if s, ok := v.(string); ok {
				return s
			}
		}
		return ""
	}
	esc := func(s string) []byte { return util.EscapeHTML([]byte(s)) }
	switch attr(wlKind) {
	case "img":
		if entering {
			var b bytes.Buffer
			b.WriteString(`<img src="`)
			b.Write(esc(attr(wlHref)))
			b.WriteString(`" alt="`)
			b.Write(esc(attr(wlAlt)))
			b.WriteString(`"`)
			for _, a := range []struct{ name, val string }{{"width", attr(wlWidth)}, {"height", attr(wlHeight)}} {
				if a.val != "" {
					b.WriteString(" " + a.name + `="` + a.val + `"`)
				}
			}
			b.WriteString(">")
			_, _ = w.Write(b.Bytes())
		}
		return ast.WalkSkipChildren, nil
	case "link":
		if entering {
			_, _ = w.WriteString(`<a href="`)
			_, _ = w.Write(esc(attr(wlHref)))
			_, _ = w.WriteString(`">`)
		} else {
			_, _ = w.WriteString("</a>")
		}
	default: // missing, or rendered without an index
		if entering {
			_, _ = w.WriteString(`<span class="wl-missing">`)
		} else {
			_, _ = w.WriteString("</span>")
		}
	}
	return ast.WalkContinue, nil
}
