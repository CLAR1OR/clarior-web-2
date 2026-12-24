package main

import (
	"sort"
	"time"
)

// streamLimit is how many events the start page shows.
const streamLimit = 30

// Event is one line of the stream: a note appeared (+) or was edited (~).
type Event struct {
	Kind string // "new" | "edited"
	Sign string // "+" | "~"
	Date time.Time
	Note *Article
}

func (e Event) DateStr() string { return e.Date.Format(dayLayout) }

// buildStream returns every event, newest first. An edit on the day the
// note appeared is not a separate event.
func buildStream(notes []*Article) []Event {
	var events []Event
	for _, a := range notes {
		events = append(events, Event{Kind: "new", Sign: "+", Date: a.Date, Note: a})
		for _, d := range a.Tended {
			if d.Format(dayLayout) != a.DateStr() {
				events = append(events, Event{Kind: "edited", Sign: "~", Date: d, Note: a})
			}
		}
	}
	sort.SliceStable(events, func(i, j int) bool {
		if !events[i].Date.Equal(events[j].Date) {
			return events[i].Date.After(events[j].Date)
		}
		return events[i].Note.Title < events[j].Note.Title
	})
	return events
}
