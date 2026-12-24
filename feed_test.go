package main

import (
	"strings"
	"testing"
	"time"
)

func TestFeedLinksFlatURLsAndKeepsOldGUIDs(t *testing.T) {
	feed := loadStore(t, fixtureDir).Feed()
	for _, want := range []string{
		"<title>ruben</title>",
		"<link>https://example.org/full/</link>",
		// The 12 old posts were published as /thoughts/<slug>: same GUID,
		// so feed readers do not show them twice.
		"<guid>https://example.org/thoughts/full</guid>",
	} {
		if !strings.Contains(feed, want) {
			t.Errorf("feed lacks %s:\n%s", want, feed)
		}
	}
}

func TestFeedGUIDOfNewNotesIsTheirURL(t *testing.T) {
	d := time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)
	feed := buildFeed("https://example.org", []*Article{{Slug: "new", Title: "New", Date: d, Updated: d}})
	if !strings.Contains(feed, "<guid>https://example.org/new/</guid>") {
		t.Errorf("feed:\n%s", feed)
	}
}

// RSS has no per-item update field; the channel's lastBuildDate is the
// newest edit.
func TestFeedLastBuildDateIsTheNewestEdit(t *testing.T) {
	day := func(s string) time.Time { d, _ := time.Parse("2006-01-02", s); return d }
	feed := buildFeed("https://example.org", []*Article{
		{Slug: "a", Title: "A", Date: day("2026-05-01"), Updated: day("2026-05-01")},
		{Slug: "b", Title: "B", Date: day("2026-01-01"), Updated: day("2026-06-01")},
	})
	if !strings.Contains(feed, "<lastBuildDate>Mon, 01 Jun 2026 00:00:00 +0000</lastBuildDate>") {
		t.Errorf("feed lacks lastBuildDate 2026-06-01:\n%s", feed)
	}
}
