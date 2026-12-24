package main

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func streamNote(t *testing.T, slug, date string, tended ...string) *Article {
	a := &Article{Slug: slug, Title: slug, Date: day(t, date)}
	for _, d := range tended {
		a.Tended = append(a.Tended, day(t, d))
	}
	return a
}

func eventKeys(events []Event) string {
	var keys []string
	for _, e := range events {
		keys = append(keys, e.Sign+e.Note.Slug+"@"+e.Date.Format("2006-01-02"))
	}
	return strings.Join(keys, " ")
}

func TestStreamHasNewAndEditedEventsNewestFirst(t *testing.T) {
	got := eventKeys(buildStream([]*Article{
		streamNote(t, "a", "2026-01-01", "2026-03-01", "2026-05-01"),
		streamNote(t, "b", "2026-04-01"),
	}))
	want := "~a@2026-05-01 +b@2026-04-01 ~a@2026-03-01 +a@2026-01-01"
	if got != want {
		t.Errorf("stream = %s\nwant      %s", got, want)
	}
}

// An edit on the day the note appeared is part of "new", not a second line.
func TestStreamSkipsEditOnTheFirstDay(t *testing.T) {
	got := eventKeys(buildStream([]*Article{streamNote(t, "a", "2026-01-01", "2026-01-01")}))
	if got != "+a@2026-01-01" {
		t.Errorf("stream = %s, want only +a@2026-01-01", got)
	}
}

func TestStreamEventKinds(t *testing.T) {
	events := buildStream([]*Article{streamNote(t, "a", "2026-01-01", "2026-02-01")})
	if len(events) != 2 || events[0].Kind != "edited" || events[1].Kind != "new" {
		t.Errorf("events = %+v, want edited then new", events)
	}
}

func TestHomeShowsTheNewest30StreamEvents(t *testing.T) {
	dir := t.TempDir()
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 31; i++ {
		d := start.AddDate(0, 0, i).Format("2006-01-02")
		writeNote(t, dir, "n"+strconv.Itoa(i)+".md", "---\ntitle: Note "+strconv.Itoa(i)+"\ndate: "+d+"\n---\nText.\n")
	}
	home := readOut(t, exportFixture(t, dir, "https://example.org"), "index.html")
	if n := strings.Count(home, `class="stream-item"`); n != 30 {
		t.Errorf("home has %d stream items, want 30", n)
	}
	if !strings.Contains(home, "Note 30") || strings.Contains(home, ">Note 0<") {
		t.Errorf("home must show the newest 30 (Note 30 .. Note 1):\n%s", home)
	}
}

// One stream row: sign, title link, type, reading time, date.
func TestHomeStreamRowShowsSignTitleTypeReadingTimeDate(t *testing.T) {
	dir := t.TempDir()
	writeNote(t, dir, "e.md", "---\ntitle: An Essay\ntype: essay\ndate: 2026-02-03\n---\n"+strings.Repeat("word ", 500)+"\n")
	home := readOut(t, exportFixture(t, dir, "https://example.org"), "index.html")
	for _, want := range []string{
		`data-event="new"`, `title="new">+</span>`, `href="./e/"`, ">An Essay</a>",
		`class="item-type">essay<`, `class="item-read">2 min<`, `datetime="2026-02-03">2026-02-03</time>`,
	} {
		if !strings.Contains(home, want) {
			t.Errorf("stream row lacks %s:\n%s", want, home)
		}
	}
}
