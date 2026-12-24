package main

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// Article is one published note or essay.
type Article struct {
	Slug       string
	Title      string
	Date       time.Time // frontmatter date, else first seen
	Updated    time.Time // frontmatter updated, else last edit, else Date
	Tags       []string
	Blurb      string
	Type       string // "note" | "essay"
	Status     string // "seedling" | "budding" | "evergreen"
	Lang       string // "en" | "de"
	ReadingMin int
	Backlinks  []Backlink
	Tended     []time.Time // days with a substantial edit, oldest first
	HTML       template.HTML
	Text       string // HTML as plain text, for the search index
	Math       bool   // HTML has math: the page loads KaTeX
	Body       string // markdown body as rendered (comments and title H1 removed)

	rel       string    // path relative to the content dir
	links     []outLink // wikilinks to other notes
	fmDate    time.Time // zero when the frontmatter has no date
	fmUpdated time.Time // zero when the frontmatter has no updated
	modTime   time.Time
}

func (a *Article) DateStr() string    { return a.Date.Format("2006-01-02") }
func (a *Article) UpdatedStr() string { return a.Updated.Format("2006-01-02") }

// Page is a rendered standalone page (about, projects, home).
type Page struct {
	Name string
	HTML template.HTML
	Math bool
}

type frontmatter struct {
	Title   string     `yaml:"title"`
	Date    string     `yaml:"date"`
	Updated string     `yaml:"updated"`
	Tags    stringList `yaml:"tags"`
	Tag     string     `yaml:"tag"`
	Blurb   string     `yaml:"blurb"`
	Slug    string     `yaml:"slug"`
	Draft   bool       `yaml:"draft"`
	Type    string     `yaml:"type"`
	Status  string     `yaml:"status"`
	Lang    string     `yaml:"lang"`

	// AstroPaper-style aliases, so existing posts work unchanged.
	PubDatetime string `yaml:"pubDatetime"`
	PubDate     string `yaml:"pubDate"`
	Description string `yaml:"description"`
}

// stringList accepts both `tags: a, b` / `tags: a` (plain string) and
// proper YAML lists, so a single tag never breaks the whole frontmatter.
type stringList []string

func (l *stringList) UnmarshalYAML(value *yaml.Node) error {
	var s string
	if err := value.Decode(&s); err == nil {
		for _, part := range strings.Split(s, ",") {
			if p := strings.TrimSpace(part); p != "" {
				*l = append(*l, p)
			}
		}
		return nil
	}
	var list []string
	if err := value.Decode(&list); err != nil {
		return err
	}
	*l = list
	return nil
}

// dateField returns the first non-empty date spelling.
func (f frontmatter) dateField() string {
	for _, s := range []string{f.Date, f.PubDatetime, f.PubDate} {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

// blurbField returns the first non-empty summary spelling.
func (f frontmatter) blurbField() string {
	if strings.TrimSpace(f.Blurb) != "" {
		return f.Blurb
	}
	return f.Description
}

// tagList returns tags plus the single-tag spelling.
func (f frontmatter) tagList() []string {
	tags := append([]string{}, f.Tags...)
	if strings.TrimSpace(f.Tag) != "" {
		tags = append(tags, strings.TrimSpace(f.Tag))
	}
	return tags
}

// Allowed frontmatter values. The first one is the default.
var (
	noteTypes    = []string{"note", "essay"}
	noteStatuses = []string{"seedling", "budding", "evergreen"}
	noteLangs    = []string{"en", "de"}
)

// pick normalises a frontmatter value to one of allowed (aliases first).
// Empty means the default; anything else unknown is logged and also
// falls back to the default: a typo must never drop a note.
func pick(rel, field, value string, allowed []string, aliases map[string]string) string {
	v := strings.ToLower(strings.TrimSpace(value))
	if a, ok := aliases[v]; ok {
		v = a
	}
	if v == "" {
		return allowed[0]
	}
	for _, ok := range allowed {
		if v == ok {
			return v
		}
	}
	log.Printf("warning: %s: unknown %s %q, using %q", rel, field, value, allowed[0])
	return allowed[0]
}

// readingMinutes estimates the reading time at 220 words per minute.
func readingMinutes(body string) int {
	if n := len(strings.Fields(body)) / 220; n > 1 {
		return n
	}
	return 1
}

// Store holds the parsed content and serves reads concurrently with reloads.
type Store struct {
	dir     string
	baseURL string
	base    State // loaded state file (empty without -state)

	mu     sync.RWMutex
	notes  []*Article // newest first
	bySlug map[string]*Article
	pages  map[string]*Page
	feed   string
	state  State // base updated with the current notes
}

func NewStore(dir, baseURL string) *Store {
	return &Store{
		dir:     dir,
		baseURL: baseURL,
		bySlug:  map[string]*Article{},
		pages:   map[string]*Page{},
	}
}

// Notes returns every published note, newest first.
func (s *Store) Notes() []*Article {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.notes
}

func (s *Store) Note(slug string) *Article {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.bySlug[slug]
}

func (s *Store) Page(name string) *Page {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.pages[name]
}

func (s *Store) Feed() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.feed
}

// State returns the state to persist after the last Reload.
func (s *Store) State() State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

// Reload re-reads the whole content directory and atomically swaps it in.
// Two passes: first every file is read and indexed (so wikilinks can point
// to any note), then everything is rendered.
func (s *Store) Reload() error {
	notes := []*Article{}
	bySlug := map[string]*Article{}
	pages := map[string]*Page{}
	pageSrc := map[string][]byte{}
	idx := newLinkIndex()

	info, err := os.Stat(s.dir)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("content dir %q unavailable: %w", s.dir, err)
	}

	now := time.Now()

	err = filepath.WalkDir(s.dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable entries
		}
		rel, _ := filepath.Rel(s.dir, path)
		if skipPath(rel) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			idx.addMedia(rel)
			return nil
		}

		raw, err := os.ReadFile(path)
		if err != nil {
			log.Printf("read %s: %v", path, err)
			return nil
		}
		fm, body := splitFrontmatter(raw)
		body = stripComments(body)

		base := strings.ToLower(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))

		// Top-level about.md / projects.md are standalone pages, home.md is
		// the intro of the start page.
		if dir := filepath.Dir(rel); dir == "." && (base == "about" || base == "projects" || base == "home") {
			pageSrc[base] = body
			return nil
		}

		if fm.Draft {
			return nil
		}

		fmDate, _ := parseDateStr(fm.dateField())
		if fmDate.After(now) { // scheduled / future-dated => treat as draft
			return nil
		}
		fmUpdated, _ := parseDateStr(fm.Updated)
		var modTime time.Time
		if fi, err := d.Info(); err == nil {
			modTime = fi.ModTime()
		}

		slug := fm.Slug
		if slug == "" {
			slug = sanitizeSlug(path)
		}
		if reservedSlugs[slug] {
			return fmt.Errorf("%s: slug %q is reserved for a page of the site; rename the file or set slug: in the frontmatter", rel, slug)
		}
		if other, clash := bySlug[slug]; clash {
			return fmt.Errorf("duplicate slug %q: %s and %s; rename one or set slug: in the frontmatter", slug, other.rel, rel)
		}

		title := fm.Title
		if title == "" {
			title = firstHeading(body)
		}
		if title == "" {
			title = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		}
		body = stripTitleH1(body, title)

		a := &Article{
			Slug:       slug,
			Title:      title,
			Tags:       fm.tagList(),
			Blurb:      fm.blurbField(),
			Type:       pick(rel, "type", fm.Type, noteTypes, nil),
			Status:     pick(rel, "status", fm.Status, noteStatuses, map[string]string{"complete": "evergreen"}),
			Lang:       pick(rel, "lang", fm.Lang, noteLangs, nil),
			ReadingMin: readingMinutes(string(body)),
			Body:       string(body),
			rel:        rel,
			fmDate:     fmDate,
			fmUpdated:  fmUpdated,
			modTime:    modTime,
		}

		bySlug[slug] = a
		notes = append(notes, a)
		return nil
	})
	if err != nil {
		return err
	}

	// Pass 2: render with every note, page and media file known.
	idx.addNotes(notes)
	for _, name := range []string{"about", "projects"} {
		if _, ok := pageSrc[name]; ok {
			idx.pages[name] = "/" + name + "/"
		}
	}
	for name, src := range pageSrc {
		h, _, err := renderNote(src, idx)
		if err != nil {
			log.Printf("render %s.md: %v", name, err)
			continue
		}
		pages[name] = &Page{Name: name, HTML: template.HTML(addSidenotes(string(h))), Math: hasMath(h)}
	}
	for _, a := range notes {
		h, linked, err := renderNote([]byte(a.Body), idx)
		if err != nil {
			log.Printf("render %s: %v", a.rel, err)
		}
		a.HTML, a.links, a.Math = template.HTML(addSidenotes(string(h))), linked, hasMath(h)
		a.Text = plainText(string(h)) // before the sidenotes: footnotes once
	}
	invertLinks(notes)

	// Dates: frontmatter first, then the state (first seen, last edit).
	state := updateState(s.base, notes, now.In(siteZone))
	for _, a := range notes {
		ns := state.Notes[a.Slug]
		a.Date = a.fmDate
		if a.Date.IsZero() {
			a.Date, _ = time.Parse(dayLayout, ns.FirstSeen)
		}
		a.Updated = a.fmUpdated
		if a.Updated.IsZero() && ns.Updated != "" {
			a.Updated, _ = time.Parse(dayLayout, ns.Updated)
		}
		if a.Updated.IsZero() {
			a.Updated = a.Date
		}
		for _, d := range ns.Tended {
			if t, err := time.Parse(dayLayout, d); err == nil {
				a.Tended = append(a.Tended, t)
			}
		}
	}

	sortByDateDesc(notes)
	feed := buildFeed(s.baseURL, notes)

	s.mu.Lock()
	s.notes, s.bySlug, s.pages, s.feed, s.state = notes, bySlug, pages, feed, state
	s.mu.Unlock()

	log.Printf("loaded %d notes, %d pages", len(notes), len(pages))
	return nil
}

// skipPath reports whether a path relative to the content dir must never be
// published: any segment starting with "_" or "." (drafts folder, .obsidian,
// .garden state) and Syncthing conflict copies.
func skipPath(rel string) bool {
	if rel == "." {
		return false
	}
	for _, seg := range strings.Split(filepath.ToSlash(rel), "/") {
		if strings.HasPrefix(seg, "_") || strings.HasPrefix(seg, ".") {
			return true
		}
	}
	return strings.Contains(filepath.Base(rel), ".sync-conflict-")
}

func splitFrontmatter(raw []byte) (frontmatter, []byte) {
	var fm frontmatter
	// Must start with a --- line.
	if !bytes.HasPrefix(raw, []byte("---\n")) && !bytes.HasPrefix(raw, []byte("---\r\n")) {
		return fm, raw
	}
	rest := raw[bytes.IndexByte(raw, '\n')+1:]
	// Find the closing --- on its own line.
	end := bytes.Index(rest, []byte("\n---"))
	if end < 0 {
		return fm, raw
	}
	head := rest[:end]
	body := rest[end+1:]
	// Drop the closing fence line.
	if nl := bytes.IndexByte(body, '\n'); nl >= 0 {
		body = body[nl+1:]
	} else {
		body = nil
	}
	if err := yaml.Unmarshal(head, &fm); err != nil {
		log.Printf("frontmatter parse: %v", err)
		return frontmatter{}, raw
	}
	return fm, body
}

// parseDateStr parses the date spellings used in frontmatter.
func parseDateStr(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{
		"2006-01-02",
		"2006-01-02 15:04",
		"2006-01-02 15:04:05",
		time.RFC3339,
		time.RFC3339Nano,
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// stripTitleH1 drops the first non-empty line of body when it is an H1 equal
// to title (case-insensitive, trimmed), so the page does not show the title
// twice.
func stripTitleH1(body []byte, title string) []byte {
	rest := body
	for len(rest) > 0 {
		line, next, _ := bytes.Cut(rest, []byte("\n"))
		if len(bytes.TrimSpace(line)) == 0 {
			rest = next
			continue
		}
		if h, ok := h1Text(string(line)); ok && strings.EqualFold(h, strings.TrimSpace(title)) {
			return next
		}
		break
	}
	return body
}

// firstHeading returns the text of the first ATX H1 ("# Title") outside
// fenced code blocks, or "".
func firstHeading(body []byte) string {
	fence := ""
	for _, line := range strings.Split(string(body), "\n") {
		if fence, _ = trackFence(fence, line); fence != "" {
			continue
		}
		if h, ok := h1Text(line); ok {
			return h
		}
	}
	return ""
}

// h1Text reports whether line is an ATX H1 and returns its trimmed text.
func h1Text(line string) (string, bool) {
	line = strings.TrimSpace(line)
	if line != "#" && !strings.HasPrefix(line, "# ") {
		return "", false
	}
	return strings.TrimSpace(strings.TrimRight(strings.TrimSpace(line[1:]), "#")), true
}

// trackFence updates the open fence marker ("" = outside a fenced code
// block) for one line. isFence is true when the line itself opens or closes
// a fence.
func trackFence(open, line string) (fence string, isFence bool) {
	t := strings.TrimLeft(line, " ")
	for _, m := range []string{"```", "~~~"} {
		if !strings.HasPrefix(t, m) {
			continue
		}
		switch {
		case open == "":
			return m, true
		case open == m:
			return "", true
		}
	}
	return open, false
}

func sortByDateDesc(a []*Article) {
	sort.SliceStable(a, func(i, j int) bool {
		if a[i].Date.Equal(a[j].Date) {
			return a[i].Title < a[j].Title
		}
		return a[i].Date.After(a[j].Date)
	})
}
