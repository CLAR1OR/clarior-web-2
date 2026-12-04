package main

import (
	"net/http"
	"time"

	"github.com/gorilla/feeds"
)

// buildFeed renders an RSS document for a section ("" = combined).
func buildFeed(baseURL, section string, articles []*Article) string {
	title := "clarior"
	link := baseURL
	switch section {
	case "thoughts":
		title = "clarior — thoughts"
		link = baseURL + "/thoughts"
	case "stories":
		title = "clarior — stories"
		link = baseURL + "/stories"
	}

	updated := time.Time{}
	if len(articles) > 0 {
		updated = articles[0].Date
	}

	feed := &feeds.Feed{
		Title:       title,
		Link:        &feeds.Link{Href: link},
		Description: "writings by ruben",
		Author:      &feeds.Author{Name: "ruben"},
		Created:     updated,
	}

	for _, a := range articles {
		feed.Items = append(feed.Items, &feeds.Item{
			Title:       a.Title,
			Link:        &feeds.Link{Href: baseURL + "/" + a.Section + "/" + a.Slug},
			Id:          baseURL + "/" + a.Section + "/" + a.Slug,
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

func feedHandler(s *Store, section string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
		_, _ = w.Write([]byte(s.Feed(section)))
	}
}
