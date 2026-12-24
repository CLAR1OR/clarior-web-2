package main

import (
	"embed"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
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

// Meta is embedded into every page's view-model so the base layout can render
// the <title> and the active-menu marker.
type Meta struct {
	Title  string
	Active string // "thoughts" | "stories" | "projects" | "about" | ""
}

func main() {
	exportDir := flag.String("export", "", "render the site as static files into DIR and exit (for GitHub Pages)")
	flag.Parse()

	contentDir := env("CONTENT_DIR", "./content")
	addr := env("ADDR", ":8080")
	baseURL := strings.TrimRight(env("BASE_URL", "http://localhost:8080"), "/")

	initRenderer()
	parseTemplates()

	if *exportDir != "" {
		n, err := exportSite(*exportDir, contentDir, baseURL)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("published=%d\n", n) // read by scripts/publish.sh
		return
	}

	store := NewStore(contentDir, baseURL)
	if err := store.Reload(); err != nil {
		log.Printf("initial content load: %v", err)
	}
	go watch(contentDir, store)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		render(w, "landing", struct{ Meta }{Meta{Title: "", Active: ""}})
	})

	mux.HandleFunc("GET /thoughts", listHandler(store, "thoughts"))
	mux.HandleFunc("GET /stories", listHandler(store, "stories"))
	mux.HandleFunc("GET /thoughts/{slug}", articleHandler(store, "thoughts"))
	mux.HandleFunc("GET /stories/{slug}", articleHandler(store, "stories"))
	mux.HandleFunc("GET /projects", pageHandler(store, "projects"))
	mux.HandleFunc("GET /about", pageHandler(store, "about"))

	mux.HandleFunc("GET /feed.xml", feedHandler(store, ""))
	mux.HandleFunc("GET /thoughts.xml", feedHandler(store, "thoughts"))
	mux.HandleFunc("GET /stories.xml", feedHandler(store, "stories"))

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

func listHandler(s *Store, section string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		all := s.List(section)
		tag := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("tag")))
		render(w, "list", struct {
			Meta
			Section   string
			Articles  []*Article
			Tags      []string
			ActiveTag string
		}{
			Meta{Title: section, Active: section},
			section,
			filterByTag(all, tag),
			secondaryTags(all, section),
			tag,
		})
	}
}

func articleHandler(s *Store, section string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a := s.Article(section, r.PathValue("slug"))
		if a == nil {
			notFound(w)
			return
		}
		render(w, "article", struct {
			Meta
			Article *Article
		}{Meta{Title: a.Title, Active: section}, a})
	}
}

func pageHandler(s *Store, name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := s.Page(name)
		if p == nil {
			notFound(w)
			return
		}
		render(w, "page", struct {
			Meta
			HTML template.HTML
		}{Meta{Title: name, Active: name}, p.HTML})
	}
}

func notFound(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNotFound)
	render(w, "notfound", struct{ Meta }{Meta{Title: "404"}})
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
	pages := []string{"landing", "list", "article", "page", "notfound"}
	templates = make(map[string]*template.Template, len(pages))
	for _, p := range pages {
		t := template.Must(template.ParseFS(tmplFS, "templates/base.html", "templates/"+p+".html"))
		templates[p] = t
	}
}

func render(w http.ResponseWriter, name string, data any) {
	t, ok := templates[name]
	if !ok {
		http.Error(w, "template not found: "+name, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "base", data); err != nil {
		log.Printf("render %s: %v", name, err)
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
	base := strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	base = translit.Replace(strings.ToLower(base))
	var b strings.Builder
	for _, r := range base {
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
