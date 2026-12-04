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

// Article is a rendered thoughts/stories entry.
type Article struct {
	Slug    string
	Title   string
	Date    time.Time
	Tags    []string
	Blurb   string
	Section string // "thoughts" | "stories"
	HTML    template.HTML
	Body    string // raw markdown body, used for feed summaries
}

func (a *Article) DateStr() string { return a.Date.Format("2006-01-02") }

// Page is a rendered standalone page (about, projects).
type Page struct {
	Name string
	HTML template.HTML
}

type frontmatter struct {
	Title string      `yaml:"title"`
	Date  string      `yaml:"date"`
	Tags  stringList  `yaml:"tags"`
	Tag   string      `yaml:"tag"`
	Blurb string      `yaml:"blurb"`
	Slug  string      `yaml:"slug"`
	Draft bool        `yaml:"draft"`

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

// Store holds the parsed content and serves reads concurrently with reloads.
type Store struct {
	dir     string
	baseURL string

	mu       sync.RWMutex
	thoughts []*Article
	stories  []*Article
	bySlug   map[string]*Article // key: section + "/" + slug
	pages    map[string]*Page
	feeds    map[string]string // key: "" | "thoughts" | "stories"
}

func NewStore(dir, baseURL string) *Store {
	return &Store{
		dir:     dir,
		baseURL: baseURL,
		bySlug:  map[string]*Article{},
		pages:   map[string]*Page{},
		feeds:   map[string]string{},
	}
}

func (s *Store) List(section string) []*Article {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if section == "stories" {
		return s.stories
	}
	return s.thoughts
}

func (s *Store) Article(section, slug string) *Article {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.bySlug[section+"/"+slug]
}

func (s *Store) Page(name string) *Page {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.pages[name]
}

func (s *Store) Feed(section string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.feeds[section]
}

// Reload re-reads the whole content directory and atomically swaps it in.
func (s *Store) Reload() error {
	thoughts := []*Article{}
	stories := []*Article{}
	bySlug := map[string]*Article{}
	pages := map[string]*Page{}

	info, err := os.Stat(s.dir)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("content dir %q unavailable: %w", s.dir, err)
	}

	now := time.Now()

	err = filepath.WalkDir(s.dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable entries
		}
		if d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return nil
		}

		raw, err := os.ReadFile(path)
		if err != nil {
			log.Printf("read %s: %v", path, err)
			return nil
		}
		fm, body := splitFrontmatter(raw)

		htmlBody, err := renderMarkdown(body)
		if err != nil {
			log.Printf("render %s: %v", path, err)
			return nil
		}

		rel, _ := filepath.Rel(s.dir, path)
		base := strings.ToLower(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))

		// Top-level about.md / projects.md are standalone pages.
		if dir := filepath.Dir(rel); dir == "." && (base == "about" || base == "projects") {
			pages[base] = &Page{Name: base, HTML: htmlBody}
			return nil
		}

		section := sectionOf(fm, rel)
		if section == "" {
			log.Printf("skip %s: no thoughts/stories tag and not about/projects", rel)
			return nil
		}

		if fm.Draft {
			return nil
		}

		date := parseDate(fm.dateField(), path)
		if date.After(now) { // scheduled / future-dated => treat as draft
			return nil
		}

		slug := fm.Slug
		if slug == "" {
			slug = sanitizeSlug(path)
		}

		title := fm.Title
		if title == "" {
			title = firstHeading(body)
		}
		if title == "" {
			title = slug
		}

		a := &Article{
			Slug:    slug,
			Title:   title,
			Date:    date,
			Tags:    fm.Tags,
			Blurb:   fm.blurbField(),
			Section: section,
			HTML:    htmlBody,
			Body:    string(body),
		}

		key := section + "/" + slug
		if _, clash := bySlug[key]; clash {
			log.Printf("slug clash for %s: %q already used, skipping %s", section, slug, rel)
			return nil
		}
		bySlug[key] = a
		if section == "stories" {
			stories = append(stories, a)
		} else {
			thoughts = append(thoughts, a)
		}
		return nil
	})
	if err != nil {
		return err
	}

	sortByDateDesc(thoughts)
	sortByDateDesc(stories)

	feeds := map[string]string{
		"thoughts": buildFeed(s.baseURL, "thoughts", thoughts),
		"stories":  buildFeed(s.baseURL, "stories", stories),
		"":         buildFeed(s.baseURL, "", merge(thoughts, stories)),
	}

	s.mu.Lock()
	s.thoughts, s.stories = thoughts, stories
	s.bySlug, s.pages, s.feeds = bySlug, pages, feeds
	s.mu.Unlock()

	log.Printf("loaded %d thoughts, %d stories, %d pages", len(thoughts), len(stories), len(pages))
	return nil
}

func sectionOf(fm frontmatter, rel string) string {
	tags := append([]string{}, fm.Tags...)
	if fm.Tag != "" {
		tags = append(tags, fm.Tag)
	}
	for _, t := range tags {
		switch strings.ToLower(strings.TrimSpace(t)) {
		case "thoughts", "thought":
			return "thoughts"
		case "stories", "story":
			return "stories"
		}
	}
	// Fall back to the top-level folder name.
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) > 1 {
		switch strings.ToLower(parts[0]) {
		case "thoughts":
			return "thoughts"
		case "stories":
			return "stories"
		}
	}
	return ""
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

func parseDate(s, path string) time.Time {
	s = strings.TrimSpace(s)
	for _, layout := range []string{
		"2006-01-02",
		"2006-01-02 15:04",
		"2006-01-02 15:04:05",
		time.RFC3339,
		time.RFC3339Nano,
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	// Fall back to the file's modification time.
	if fi, err := os.Stat(path); err == nil {
		return fi.ModTime()
	}
	return time.Time{}
}

func firstHeading(body []byte) string {
	for _, line := range strings.Split(string(body), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") {
			return strings.TrimSpace(strings.TrimLeft(line, "# "))
		}
	}
	return ""
}

func sortByDateDesc(a []*Article) {
	sort.SliceStable(a, func(i, j int) bool {
		if a[i].Date.Equal(a[j].Date) {
			return a[i].Title < a[j].Title
		}
		return a[i].Date.After(a[j].Date)
	})
}

// sectionAliases returns the tag spellings that mean "this is the section tag"
// and should therefore not appear as a filterable secondary tag.
func sectionAliases(section string) []string {
	switch section {
	case "thoughts":
		return []string{"thoughts", "thought"}
	case "stories":
		return []string{"stories", "story"}
	}
	return []string{section}
}

func (a *Article) hasTag(tag string) bool {
	tag = strings.ToLower(strings.TrimSpace(tag))
	for _, t := range a.Tags {
		if strings.ToLower(strings.TrimSpace(t)) == tag {
			return true
		}
	}
	return false
}

// filterByTag returns the articles that carry the given tag (empty tag = all).
func filterByTag(articles []*Article, tag string) []*Article {
	tag = strings.ToLower(strings.TrimSpace(tag))
	if tag == "" {
		return articles
	}
	out := make([]*Article, 0, len(articles))
	for _, a := range articles {
		if a.hasTag(tag) {
			out = append(out, a)
		}
	}
	return out
}

// secondaryTags collects every tag used in a section other than the section
// tag itself, sorted, for the filter bar.
func secondaryTags(articles []*Article, section string) []string {
	skip := map[string]bool{}
	for _, a := range sectionAliases(section) {
		skip[a] = true
	}
	seen := map[string]bool{}
	var out []string
	for _, art := range articles {
		for _, t := range art.Tags {
			tl := strings.ToLower(strings.TrimSpace(t))
			if tl == "" || skip[tl] || seen[tl] {
				continue
			}
			seen[tl] = true
			out = append(out, tl)
		}
	}
	sort.Strings(out)
	return out
}

func merge(a, b []*Article) []*Article {
	out := append([]*Article{}, a...)
	out = append(out, b...)
	sortByDateDesc(out)
	return out
}
