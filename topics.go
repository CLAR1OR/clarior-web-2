package main

// Topics: the tags of the notes, each with its own list page.

import (
	"sort"
	"strings"
)

// Topic is one tag and the notes that carry it.
type Topic struct {
	Name  string // spelling of the first note that uses it
	Slug  string
	Notes []*Article // last updated first
}

func (t Topic) Href() string { return topicHref(t.Slug) }

func topicHref(slug string) string { return "/topics/" + slug + "/" }

// tagSlug is the URL segment of a tag (same rules as note slugs, but the
// whole tag counts: no file extension is cut off).
func tagSlug(tag string) string { return slugify(tag) }

// topics returns the note's tags as topics without notes: one per slug,
// empty tags left out, in frontmatter order.
func (a *Article) topics() []Topic {
	var out []Topic
	seen := map[string]bool{}
	for _, tag := range a.Tags {
		tag = strings.TrimSpace(tag)
		if slug := tagSlug(tag); tag != "" && !seen[slug] {
			seen[slug] = true
			out = append(out, Topic{Name: tag, Slug: slug})
		}
	}
	return out
}

// TopicLinks are the note's tags as links to their topic pages.
func (a *Article) TopicLinks() []NavLink {
	var links []NavLink
	for _, t := range a.topics() {
		links = append(links, NavLink{t.Name, t.Href()})
	}
	return links
}

// buildTopics groups notes by tag slug (tags differing only in case or
// accents are one topic), most notes first, then by name.
func buildTopics(notes []*Article) []Topic {
	bySlug := map[string]*Topic{}
	var order []string
	for _, a := range notes {
		for _, nt := range a.topics() {
			t, ok := bySlug[nt.Slug]
			if !ok {
				t = &nt
				bySlug[nt.Slug] = t
				order = append(order, nt.Slug)
			}
			t.Notes = append(t.Notes, a)
		}
	}
	topics := make([]Topic, 0, len(order))
	for _, slug := range order {
		t := bySlug[slug]
		t.Notes = sortByUpdated(t.Notes)
		topics = append(topics, *t)
	}
	sort.SliceStable(topics, func(i, j int) bool {
		if len(topics[i].Notes) != len(topics[j].Notes) {
			return len(topics[i].Notes) > len(topics[j].Notes)
		}
		return strings.ToLower(topics[i].Name) < strings.ToLower(topics[j].Name)
	})
	return topics
}
