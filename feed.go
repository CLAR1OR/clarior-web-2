package main

import (
	"time"

	"github.com/gorilla/feeds"
)

// buildFeed renders the RSS document for all notes (newest first).
// Notes from before the flat URLs keep their old /thoughts/<slug> GUID, so
// feed readers do not list them a second time.
func buildFeed(baseURL string, notes []*Article) string {
	var created, updated time.Time
	if len(notes) > 0 {
		created = notes[0].Date
	}
	for _, a := range notes {
		if a.Updated.After(updated) {
			updated = a.Updated
		}
	}

	feed := &feeds.Feed{
		Title:       "ruben",
		Link:        &feeds.Link{Href: baseURL + "/"},
		Description: "writings by ruben",
		Author:      &feeds.Author{Name: "ruben"},
		Created:     created,
		Updated:     updated,
	}

	for _, a := range notes {
		link := baseURL + "/" + a.Slug + "/"
		guid := link
		if hasLegacyURL(a) {
			guid = baseURL + "/thoughts/" + a.Slug
		}
		feed.Items = append(feed.Items, &feeds.Item{
			Title:       a.Title,
			Link:        &feeds.Link{Href: link},
			Id:          guid,
			Description: a.Blurb,
			Created:     a.Date,
			Updated:     a.Updated,
		})
	}

	rss, err := feed.ToRss()
	if err != nil {
		return ""
	}
	return rss
}
