package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMediaServerHidesSkippedPaths(t *testing.T) {
	h := http.StripPrefix("/media/", mediaServer(fixtureDir))
	cases := []struct {
		path string
		want int
	}{
		{"/media/images/pixel.png", http.StatusOK},
		{"/media/.garden/state.json", http.StatusNotFound},
		{"/media/_wip/attachment.txt", http.StatusNotFound},
		{"/media/bare.md", http.StatusNotFound},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, c.path, nil))
		if rec.Code != c.want {
			t.Errorf("GET %s = %d, want %d", c.path, rec.Code, c.want)
		}
	}
}
