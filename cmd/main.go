package main

import (
	"compress/gzip"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/a-h/templ"

	"codeberg.org/ligeros/clinicatorrealba/internal/config"
	"codeberg.org/ligeros/clinicatorrealba/internal/dentalink"
	"codeberg.org/ligeros/clinicatorrealba/internal/model"
	"codeberg.org/ligeros/clinicatorrealba/internal/portal"
	"codeberg.org/ligeros/clinicatorrealba/internal/store"
	"codeberg.org/ligeros/clinicatorrealba/views/layouts"
	"codeberg.org/ligeros/clinicatorrealba/views/pages"
	"codeberg.org/ligeros/clinicatorrealba/views/pages/servicios"
)

func main() {
	mux := http.NewServeMux()

	// Static assets with cache headers
	staticFs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", cacheControl(http.StripPrefix("/static/", staticFs), "public, max-age=3600"))

	publicFs := http.FileServer(http.Dir("./public"))
	mux.Handle("/public/", cacheControl(http.StripPrefix("/public/", publicFs), "public, max-age=604800, immutable"))

	// Well-known root files
	mux.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		http.ServeFile(w, r, "./static/sitemap.xml")
	})
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		http.ServeFile(w, r, "./static/robots.txt")
	})
	mux.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/manifest+json")
		http.ServeFile(w, r, "./static/manifest.json")
	})
	mux.HandleFunc("/google5fd4cc9c68ef5167.html", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./public/google5fd4cc9c68ef5167.html")
	})

	// Reviews proxy
	mux.HandleFunc("/api/reviews", reviewsHandler)

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "ok")
	})

	// Routes
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/ubicacion", ubicacionHandler)

	// Patient portal (/cuenta/*): accounts + booking backed by Dentalink
	cfg := config.FromEnv()
	if err := os.MkdirAll(filepath.Dir(cfg.DatabasePath), 0o755); err != nil {
		log.Fatalf("create data dir: %v", err)
	}
	st, err := store.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	var dl dentalink.API
	switch {
	case cfg.DentalinkMock:
		log.Println("portal: DENTALINK_MOCK=1, using fixture data")
		dl = dentalink.NewMock()
	case cfg.DentalinkToken != "":
		dl = dentalink.NewCached(dentalink.NewClient(cfg.DentalinkToken), time.Hour)
	}
	if dl != nil {
		var mailer portal.Mailer
		if smtpMailer, err := portal.NewSMTPMailer(); err == nil {
			mailer = smtpMailer
		} else {
			log.Printf("portal: %v — login links will print to stdout", err)
			mailer = portal.StdoutMailer{}
		}
		portal.NewHandler(st, dl, mailer, cfg.BaseURL).Register(mux)
		go func() {
			for range time.Tick(time.Hour) {
				st.PruneExpired()
			}
		}()
	} else {
		log.Println("portal: disabled (set DENTALINK_TOKEN or DENTALINK_MOCK=1)")
	}

	// Servicios routes
	mux.HandleFunc("/servicios/cirugia-oral", serviceHandler(servicios.CirugiaOralPage(), model.CirugiaOralMeta()))
	mux.HandleFunc("/servicios/ortodoncia", serviceHandler(servicios.OrtodonciaPage(), model.OrtodociaMeta()))
	mux.HandleFunc("/servicios/medicina-estetica", serviceHandler(servicios.MedicinaEsteticaPage(), model.MedicinaEsteticaMeta()))
	mux.HandleFunc("/servicios/endodoncia", serviceHandler(servicios.EndodonciaPage(), model.EndodonciaMeta()))
	mux.HandleFunc("/servicios/rehabilitacion-oral", serviceHandler(servicios.RehabilitacionOralPage(), model.RehabilitacionOralMeta()))
	mux.HandleFunc("/servicios/implantalogia-periodoncia", serviceHandler(servicios.ImplantologiaPeridonciaPage(), model.ImplantologiaPeridociaMeta()))

	handler := securityHeaders(httpsRedirect(gzipMiddleware(mux)))

	fmt.Println("Listening on :3000")
	if err := http.ListenAndServe(":3000", handler); err != nil {
		fmt.Fprintln(os.Stderr, "server error:", err)
		os.Exit(1)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		notFoundHandler(w, r)
		return
	}
	homePage := pages.HomePage(model.GetHomeData())
	html := layouts.BaseLayout(homePage, model.HomeMeta())
	html.Render(r.Context(), w)
}

func ubicacionHandler(w http.ResponseWriter, r *http.Request) {
	locationPage := pages.LocationPage()
	html := layouts.BaseLayout(locationPage, model.UbicacionMeta())
	html.Render(r.Context(), w)
}

func serviceHandler(page templ.Component, meta model.PageMeta) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		wrapped := layouts.ServiceLayout(page)
		html := layouts.BaseLayout(wrapped, meta)
		html.Render(r.Context(), w)
	}
}

func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	notFoundPage := pages.NotFoundPage()
	html := layouts.BaseLayout(notFoundPage, model.PageMeta{
		Title:       "Página no encontrada | Clínica Dental Torrealba",
		Description: "La página que buscas no existe.",
		Canonical:   "https://clinicatorrealba.cl",
	})
	html.Render(r.Context(), w)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		next.ServeHTTP(w, r)
	})
}

func httpsRedirect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Forwarded-Proto") == "http" {
			target := "https://" + r.Host + r.URL.RequestURI()
			http.Redirect(w, r, target, http.StatusMovedPermanently)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type gzipResponseWriter struct {
	gz *gzip.Writer
	http.ResponseWriter
	sniffed bool
}

func (w *gzipResponseWriter) Write(b []byte) (int, error) {
	if !w.sniffed {
		if w.Header().Get("Content-Type") == "" {
			w.Header().Set("Content-Type", http.DetectContentType(b))
		}
		w.sniffed = true
	}
	return w.gz.Write(b)
}

func gzipMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		if i := strings.LastIndex(r.URL.Path, "."); i >= 0 {
			switch r.URL.Path[i:] {
			case ".webp", ".png", ".jpg", ".jpeg", ".gif", ".ico", ".woff", ".woff2":
				next.ServeHTTP(w, r)
				return
			}
		}
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Del("Content-Length")
		gz, _ := gzip.NewWriterLevel(w, gzip.BestSpeed)
		defer gz.Close()
		next.ServeHTTP(&gzipResponseWriter{gz: gz, ResponseWriter: w}, r)
	})
}

func cacheControl(next http.Handler, value string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", value)
		next.ServeHTTP(w, r)
	})
}

var (
	reviewsCache    []byte
	reviewsCacheAt  time.Time
	reviewsCacheMu  sync.Mutex
	reviewsWidgetID = "480efc38-f868-4d4a-820c-00327542da87"
)

func reviewsHandler(w http.ResponseWriter, r *http.Request) {
	reviewsCacheMu.Lock()
	defer reviewsCacheMu.Unlock()

	if time.Since(reviewsCacheAt) < time.Hour && reviewsCache != nil {
		w.Header().Set("Content-Type", "application/json")
		w.Write(reviewsCache)
		return
	}

	resp, err := http.Get("https://featurable.com/api/v2/widgets/" + reviewsWidgetID)
	if err != nil || resp.StatusCode != http.StatusOK {
		http.Error(w, "upstream error", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "read error", http.StatusBadGateway)
		return
	}

	reviewsCache = body
	reviewsCacheAt = time.Now()

	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
}
