package main

// P5.1: topics. /topics/ lists every tag with its counter (most notes
// first), /topics/<tag>/ lists the notes of one tag, every tag on a note
// links there.

import (
	"strings"
	"testing"
)

// topicsGarden has three tags: knowledge (2 notes), pedagogy (1), and
// "Über Größe" (1, slug from sanitizeSlug).
func topicsGarden(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeNote(t, dir, "knots.md", "---\ntitle: Knots\ntype: essay\ntags: [knowledge]\ndate: 2026-01-01\n---\nK.\n")
	writeNote(t, dir, "calibrated.md", "---\ntitle: Calibrated\ntags: [knowledge, pedagogy]\ndate: 2026-01-02\n---\nC.\n")
	writeNote(t, dir, "size.md", "---\ntitle: Size\ntags: [Über Größe]\ndate: 2026-01-03\n---\nS.\n")
	writeNote(t, dir, "untagged.md", "---\ntitle: Untagged\ndate: 2026-01-04\n---\nU.\n")
	return dir
}

func TestTopicsPageListsTagsWithCountsMostFirst(t *testing.T) {
	page := readOut(t, exportFixture(t, topicsGarden(t), "https://example.org"), "topics/index.html")
	for _, want := range []string{
		`<body class="page-list">`,
		`<h1 class="page-title">topics <span class="count">3</span></h1>`,
		`<ul class="topic-list">`,
		`<li class="topic-item"><a class="tag" href="../topics/knowledge/">knowledge</a> <span class="count">2</span></li>`,
		`<li class="topic-item"><a class="tag" href="../topics/pedagogy/">pedagogy</a> <span class="count">1</span></li>`,
		`<li class="topic-item"><a class="tag" href="../topics/ueber-groesse/">Über Größe</a> <span class="count">1</span></li>`,
		`aria-current="page">topics</a>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("/topics/ lacks %s:\n%s", want, page)
		}
	}
	// Most notes first; equal counts by name (case-insensitive).
	k, p, u := strings.Index(page, ">knowledge<"), strings.Index(page, ">pedagogy<"), strings.Index(page, ">Über Größe<")
	if !(k < p && p < u) {
		t.Errorf("want knowledge (2), pedagogy (1), Über Größe (1) in this order:\n%s", page)
	}
}

// /topics/<tag>/ is a note list of exactly that tag, with a way back to
// /topics/ in the heading.
func TestTopicPageListsItsNotes(t *testing.T) {
	out := exportFixture(t, topicsGarden(t), "https://example.org")
	page := readOut(t, out, "topics/knowledge/index.html")
	for _, want := range []string{
		`<title>knowledge · ruben</title>`,
		`<body class="page-list">`,
		`<h1 class="page-title"><span><a href="../../topics/">topics</a> / knowledge</span> <span class="count">2</span></h1>`,
		`<ul class="note-list">`,
		`href="../../knots/"`,
		`href="../../calibrated/"`,
		`aria-current="page">topics</a>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("/topics/knowledge/ lacks %s:\n%s", want, page)
		}
	}
	for _, bad := range []string{"Size", "Untagged"} {
		if strings.Contains(page, ">"+bad+"<") {
			t.Errorf("/topics/knowledge/ lists %s, which is not tagged knowledge:\n%s", bad, page)
		}
	}
	assertExists(t, out, "topics/pedagogy/index.html", "topics/ueber-groesse/index.html")
}

// Every tag on a note links to its topic: in the article's meta line and
// in the lists.
func TestTagsLinkToTheirTopic(t *testing.T) {
	out := exportFixture(t, topicsGarden(t), "https://example.org")
	article := readOut(t, out, "calibrated/index.html")
	want := `<span class="item-tags"><a class="tag" href="../topics/knowledge/">knowledge</a><a class="tag" href="../topics/pedagogy/">pedagogy</a></span>`
	if !strings.Contains(article, want) {
		t.Errorf("article lacks %s:\n%s", want, article)
	}
	if meta := article[strings.Index(article, `<p class="note-meta">`):strings.Index(article, `</p>`)]; !strings.Contains(meta, `class="item-tags"`) {
		t.Errorf("the tags belong into the meta line:\n%s", meta)
	}
	if page := readOut(t, out, "untagged/index.html"); strings.Contains(page, "item-tags") {
		t.Errorf("a note without tags has no tag span:\n%s", page)
	}
	if list := readOut(t, out, "writing/index.html"); !strings.Contains(list, `<a class="tag" href="../topics/ueber-groesse/">Über Größe</a>`) {
		t.Errorf("list lacks the linked tag:\n%s", list)
	}
}

// Tags that only differ in case are one topic; a note counts once per
// topic; empty tags are ignored.
func TestTagsDifferingInCaseAreOneTopic(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "a.md", "---\ntitle: A\ntags: [Knowledge, knowledge, \"\"]\ndate: 2026-01-02\n---\nA.\n")
	writeNote(t, dir, "b.md", "---\ntitle: B\ntags: [knowledge]\ndate: 2026-01-01\n---\nB.\n")
	out := exportFixture(t, dir, "https://example.org")
	page := readOut(t, out, "topics/index.html")
	if want := `<span class="count">1</span></h1>`; !strings.Contains(page, want) {
		t.Errorf("want exactly one topic:\n%s", page)
	}
	if want := `<a class="tag" href="../topics/knowledge/">Knowledge</a> <span class="count">2</span>`; !strings.Contains(page, want) {
		t.Errorf("want one topic with 2 notes named like the newest note spells it:\n%s", page)
	}
	if a := readOut(t, out, "a/index.html"); strings.Count(a, `href="../topics/knowledge/"`) != 1 {
		t.Errorf("note a links its topic more than once:\n%s", a)
	}
	assertMissing(t, out, "topics/untitled/index.html")
}

// The old tag pages /thoughts/<tag>/ keep working. knowledge and pedagogy
// are topics now; essay and short were the type tags (P1.4), so they go
// straight to their section of /writing/ (not through the /essays/ and
// /notes/ stubs). A tag that no note carries anymore goes to /topics/.
func TestOldTagPagesRedirect(t *testing.T) {
	for _, c := range []struct {
		dir, rel, refresh string
	}{
		{topicsGarden(t), "thoughts/knowledge/index.html", `url=../../topics/knowledge/"`},
		{topicsGarden(t), "thoughts/pedagogy/index.html", `url=../../topics/pedagogy/"`},
		{topicsGarden(t), "thoughts/essay/index.html", `url=../../writing/#essays"`},
		{topicsGarden(t), "thoughts/short/index.html", `url=../../writing/#notes"`},
		{fixtureDir, "thoughts/knowledge/index.html", `url=../../topics/"`},
	} {
		page := readOut(t, exportFixture(t, c.dir, "https://example.org"), c.rel)
		if !strings.Contains(page, `<meta http-equiv="refresh" content="0; `+c.refresh) {
			t.Errorf("%s (%s): no refresh to %s:\n%s", c.rel, c.dir, c.refresh, page)
		}
	}
}

// An old note URL /thoughts/<slug>/ wins over an old tag page of the same
// name.
func TestOldNoteURLWinsOverOldTagPage(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "knowledge.md", "---\ntitle: Knowledge\ndate: 2026-01-01\n---\nK.\n")
	page := readOut(t, exportFixture(t, dir, "https://example.org"), "thoughts/knowledge/index.html")
	if !strings.Contains(page, `url=../../knowledge/"`) {
		t.Errorf("want the stub of the note:\n%s", page)
	}
}

// Navigation order: writing topics about; topics only when there are tags.
func TestNavigationHasTopicsAfterWriting(t *testing.T) {
	dir := topicsGarden(t)
	writeNote(t, dir, "about.md", "About.\n")
	home := navOf(t, readOut(t, exportFixture(t, dir, "https://example.org"), "index.html"))
	order := []string{`href="./writing/"`, `href="./topics/"`, `href="./about/"`}
	last := -1
	for _, want := range order {
		i := strings.Index(home, want)
		if i < 0 || i < last {
			t.Fatalf("nav order must be %v:\n%s", order, home)
		}
		last = i
	}

	plain := t.TempDir()
	writeNote(t, plain, "n.md", "No tags.\n")
	if home := readOut(t, exportFixture(t, plain, "https://example.org"), "index.html"); strings.Contains(home, `href="./topics/"`) {
		t.Errorf("no tags, no topics in the nav:\n%s", home)
	}
}

func TestSitemapListsTopics(t *testing.T) {
	sitemap := readOut(t, exportFixture(t, topicsGarden(t), "https://example.org"), "sitemap.xml")
	for _, loc := range []string{
		"<loc>https://example.org/topics/</loc>",
		"<loc>https://example.org/topics/knowledge/</loc>",
		"<loc>https://example.org/topics/ueber-groesse/</loc>",
	} {
		if !strings.Contains(sitemap, loc) {
			t.Errorf("sitemap.xml lacks %s:\n%s", loc, sitemap)
		}
	}
}
