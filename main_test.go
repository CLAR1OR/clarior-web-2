package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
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

// The preview server serves the same URLs as the export.
func TestSiteHandlerServesTheExportedURLs(t *testing.T) {
	initRenderer()
	parseTemplates()
	h := siteHandler(loadStore(t, fixtureDir), "http://localhost:8080")
	cases := []struct {
		path     string
		code     int
		contains string
	}{
		{"/", http.StatusOK, `href="/writing/"`},
		{"/writing/", http.StatusOK, "Full Note"},
		{"/writing", http.StatusMovedPermanently, ""},
		{"/notes/", http.StatusOK, `<meta http-equiv="refresh" content="0; url=../writing/#notes">`},
		{"/essays/", http.StatusOK, `<meta http-equiv="refresh" content="0; url=../writing/#essays">`},
		{"/full/", http.StatusOK, "<title>Full Note"},
		{"/full", http.StatusMovedPermanently, ""},
		{"/thoughts/full/", http.StatusOK, `http-equiv="refresh"`},
		{"/feed.xml", http.StatusOK, "<rss"},
		{"/sitemap.xml", http.StatusOK, "<urlset"},
		{"/hidden/", http.StatusNotFound, "404"},
		{"/nope/", http.StatusNotFound, "404"},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, c.path, nil))
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.contains) {
			t.Errorf("GET %s = %d, want %d containing %q:\n%s", c.path, rec.Code, c.code, c.contains, rec.Body.String())
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/full", nil))
	if loc := rec.Header().Get("Location"); loc != "/full/" {
		t.Errorf("GET /full redirects to %q, want /full/", loc)
	}
}
