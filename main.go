package main

import (
	"embed"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

//go:embed templates
var tmplFS embed.FS

//go:embed all:static
var staticFS embed.FS

// templates holds one compiled template set per page kind.
var templates map[string]*template.Template

func main() {
	exportDir := flag.String("export", "", "render the site as static files into DIR and exit (for GitHub Pages)")
	statePath := flag.String("state", "", "state FILE with first-seen and edit dates; the export updates it, the server only reads it")
	flag.Parse()

	contentDir := env("CONTENT_DIR", "./content")
	addr := env("ADDR", ":8080")
	baseURL := strings.TrimRight(env("BASE_URL", "http://localhost:8080"), "/")

	initRenderer()
	parseTemplates()

	if *exportDir != "" {
		n, err := exportSite(*exportDir, contentDir, baseURL, *statePath)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("published=%d\n", n) // read by scripts/publish.sh
		return
	}

	store := NewStore(contentDir, baseURL)
	if *statePath != "" {
		st, err := loadState(*statePath)
		if err != nil {
			log.Fatal(err)
		}
		store.base = st
	}
	if err := store.Reload(); err != nil {
		log.Printf("initial content load: %v", err)
	}
	go watch(contentDir, store)

	mux := http.NewServeMux()

	// Every generated page, feed and stub (the same list the export writes).
	mux.Handle("GET /", siteHandler(store, baseURL))

	// Embedded CSS/JS/fonts/katex.
	staticSub, _ := fs.Sub(staticFS, "static")
	mux.Handle("GET /static/", cacheStatic(http.StripPrefix("/static/", http.FileServer(http.FS(staticSub)))))

	// Author-supplied media (images) living next to the .md files.
	mux.Handle("GET /media/", http.StripPrefix("/media/", mediaServer(contentDir)))

	log.Printf("clarior listening on %s (content=%s, base=%s)", addr, contentDir, baseURL)
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}

// siteHandler serves the generated site from the store: "/x/" is the page
// x/index.html, "/x" redirects there, files like /feed.xml are served by
// name, anything else is the 404 page.
func siteHandler(s *Store, baseURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		files := siteFiles(s, baseURL)
		find := func(rel string) *siteFile {
			for i := range files {
				if files[i].path == rel {
					return &files[i]
				}
			}
			return nil
		}
		rel := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		f := find(rel)
		if f == nil {
			index := strings.TrimPrefix(rel+"/index.html", "/")
			if f = find(index); f != nil && !strings.HasSuffix(r.URL.Path, "/") {
				http.Redirect(w, r, r.URL.Path+"/", http.StatusMovedPermanently)
				return
			}
		}
		code := http.StatusOK
		if f == nil {
			f, code = find("404.html"), http.StatusNotFound
		}
		data, err := f.render()
		if err != nil {
			log.Print(err)
			http.Error(w, "render failed", http.StatusInternalServerError)
			return
		}
		ctype := mime.TypeByExtension(path.Ext(f.path))
		if strings.HasSuffix(f.path, "feed.xml") || f.path == "thoughts.xml" {
			ctype = "application/rss+xml; charset=utf-8"
		}
		w.Header().Set("Content-Type", ctype)
		w.WriteHeader(code)
		_, _ = w.Write(data)
	}
}

// mediaServer serves files from the content directory but hides the raw
// markdown sources and everything skipPath excludes, so only published
// images and other assets are reachable under /media/.
func mediaServer(dir string) http.Handler {
	fileServer := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rel := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if strings.HasSuffix(strings.ToLower(rel), ".md") || skipPath(rel) {
			http.NotFound(w, r)
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}

func cacheStatic(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		h.ServeHTTP(w, r)
	})
}

func parseTemplates() {
	pages := []string{"home", "writing", "list", "article", "page", "notfound", "topics", "search"}
	templates = make(map[string]*template.Template, len(pages))
	for _, p := range pages {
		t := template.Must(template.ParseFS(tmplFS, "templates/base.html", "templates/partials.html", "templates/"+p+".html"))
		templates[p] = t
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// translit maps common non-ASCII letters to ASCII before slug filtering, so
// "Über Größe" becomes "ueber-groesse" instead of "ber-gre".
var translit = strings.NewReplacer(
	"ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss", "æ", "ae", "œ", "oe",
	"à", "a", "á", "a", "â", "a", "ã", "a", "å", "a",
	"ç", "c",
	"è", "e", "é", "e", "ê", "e", "ë", "e",
	"ì", "i", "í", "i", "î", "i", "ï", "i",
	"ñ", "n",
	"ò", "o", "ó", "o", "ô", "o", "õ", "o", "ø", "o",
	"ù", "u", "ú", "u", "û", "u",
	"ý", "y", "ÿ", "y",
)

// sanitizeSlug derives a URL-safe slug from a filename.
func sanitizeSlug(name string) string {
	return slugify(strings.TrimSuffix(filepath.Base(name), filepath.Ext(name)))
}

// slugify turns any text into a URL-safe slug.
func slugify(s string) string {
	s = translit.Replace(strings.ToLower(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '_' || r == '-':
			b.WriteRune('-')
		}
	}
	slug := strings.Trim(b.String(), "-")
	for strings.Contains(slug, "--") {
		slug = strings.ReplaceAll(slug, "--", "-")
	}
	if slug == "" {
		slug = "untitled"
	}
	return slug
}
