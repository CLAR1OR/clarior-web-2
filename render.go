package main

import (
	"bytes"
	"html/template"
	"strings"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/styles"
	mathjax "github.com/litao91/goldmark-mathjax"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"go.abhg.dev/goldmark/wikilink"
)

var md goldmark.Markdown

// codeStyle is One Dark in the palette of variant A (static/css/style.css):
// the panel background, the green of links and "+" for strings, the
// amber of "~" for types and constants.
func codeStyle() *chroma.Style {
	s, err := styles.Get("onedark").Builder().
		Add(chroma.Background, "#d2d2d2 bg:#0d0d0d").
		Add(chroma.LiteralString, "#8fd694").
		Add(chroma.KeywordType, "#e6c07b").
		Add(chroma.KeywordConstant, "#e6c07b").
		Add(chroma.NameBuiltin, "#e6c07b").
		Add(chroma.NameClass, "#e6c07b").
		Add(chroma.Comment, "#7f848e").
		Build()
	if err != nil {
		return styles.Get("onedark")
	}
	return s
}

func initRenderer() {
	md = goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.Footnote,
			extension.Typographer,
			mathjax.MathJax,
			highlighting.NewHighlighting(
				highlighting.WithCustomStyle(codeStyle()),
				highlighting.WithFormatOptions(
					chromahtml.WithClasses(false),
				),
			),
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
			// Priority 199: before goldmark's own link parser (200).
			parser.WithInlineParsers(util.Prioritized(&wikilink.Parser{}, 199)),
		),
		goldmark.WithRendererOptions(
			html.WithUnsafe(), // author's own content; allow raw HTML
			renderer.WithNodeRenderers(util.Prioritized(wikiRenderer{}, 199)),
		),
	)
}

// renderMarkdown renders src without a link index: every wikilink is
// marked as missing.
func renderMarkdown(src []byte) (template.HTML, error) {
	h, _, err := renderNote(src, nil)
	return h, err
}

// renderNote renders src with wikilinks resolved against x and returns the
// links to other notes.
func renderNote(src []byte, x *linkIndex) (template.HTML, []outLink, error) {
	doc := md.Parser().Parse(text.NewReader(src))
	linked := resolveWikilinks(doc, src, x)
	var buf bytes.Buffer
	if err := md.Renderer().Render(&buf, src, doc); err != nil {
		return "", nil, err
	}
	return template.HTML(buf.String()), linked, nil
}

// hasMath reports whether rendered HTML contains math from the MathJax
// extension (inline \(..\) or display \[..\]), which KaTeX then renders.
func hasMath(h template.HTML) bool {
	return strings.Contains(string(h), `<span class="math inline">`) ||
		strings.Contains(string(h), `<span class="math display">`)
}
