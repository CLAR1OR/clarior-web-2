package main

import (
	"net/http"
	"time"

	"github.com/gorilla/feeds"
)

// buildFeed renders the RSS document for all notes.
func buildFeed(baseURL string, notes []*Article) string {
	updated := time.Time{}
	if len(notes) > 0 {
		updated = notes[0].Date
	}

	feed := &feeds.Feed{
		Title:       "clarior",
		Link:        &feeds.Link{Href: baseURL},
		Description: "writings by ruben",
		Author:      &feeds.Author{Name: "ruben"},
		Created:     updated,
	}

	for _, a := range notes {
		feed.Items = append(feed.Items, &feeds.Item{
			Title:       a.Title,
			Link:        &feeds.Link{Href: baseURL + "/thoughts/" + a.Slug},
			Id:          baseURL + "/thoughts/" + a.Slug,
			Description: a.Blurb,
			Created:     a.Date,
		})
	}

	rss, err := feed.ToRss()
	if err != nil {
		return ""
	}
	return rss
}

func feedHandler(s *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
		_, _ = w.Write([]byte(s.Feed()))
	}
}
