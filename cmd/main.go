package main

import (
	"compress/gzip"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/a-h/templ"

	"codeberg.org/ligeros/clinicatorrealba/internal/model"
	"codeberg.org/ligeros/clinicatorrealba/internal/videos"
	"codeberg.org/ligeros/clinicatorrealba/views/layouts"
	"codeberg.org/ligeros/clinicatorrealba/views/pages"
	"codeberg.org/ligeros/clinicatorrealba/views/pages/servicios"
)

func main() {
	mux := http.NewServeMux()

	// Static assets with cache headers
	staticFs := http.FileServer(http.Dir("./static"))
	// styles.css is fingerprinted by content, so it can be cached forever.
	mux.Handle("/static/", cacheControl(http.StripPrefix("/static/", staticFs), "public, max-age=31536000, immutable"))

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
	// Locations live in the home page now; keep the old URL working.
	mux.HandleFunc("/ubicacion", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/#sedes", http.StatusMovedPermanently)
	})

	// Servicios routes
	mux.HandleFunc("/servicios/cirugia-oral", serviceHandler(servicios.CirugiaOralPage(), model.CirugiaOralMeta()))
	mux.HandleFunc("/servicios/ortodoncia", serviceHandler(servicios.OrtodonciaPage(), model.OrtodociaMeta()))
	mux.HandleFunc("/servicios/ortodoncia/a-linea", alineaHandler)
	mux.HandleFunc("/servicios/medicina-estetica", serviceHandler(servicios.MedicinaEsteticaPage(), model.MedicinaEsteticaMeta()))
	mux.HandleFunc("/servicios/endodoncia", serviceHandler(servicios.EndodonciaPage(), model.EndodonciaMeta()))
	mux.HandleFunc("/servicios/rehabilitacion-oral", serviceHandler(servicios.RehabilitacionOralPage(), model.RehabilitacionOralMeta()))
	mux.HandleFunc("/servicios/implantalogia-periodoncia", serviceHandler(servicios.ImplantologiaPeridonciaPage(), model.ImplantologiaPeridociaMeta()))

	handler := securityHeaders(canonicalRedirect(gzipMiddleware(mux)))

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

func alineaHandler(w http.ResponseWriter, r *http.Request) {
	items, err := videos.Recent(r.Context(), model.Alinea.ChannelID)
	if err != nil {
		fmt.Fprintln(os.Stderr, "videos feed:", err)
	}
	page := layouts.ServiceLayout(servicios.AlineaPage(videos.CourseOrder(items)))
	layouts.BaseLayout(page, model.AlineaMeta()).Render(r.Context(), w)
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

// CSP is enforcing, not report-only. Content lives in Go structs and templ escapes
// every interpolated value, so the live risk is a future injection reaching a sink;
// the policy removes the sinks.
//
//	unsafe-eval       Alpine resolves x-data/x-on expressions through new Function.
//	unsafe-inline     (style only) the stylesheet is inlined in <head> at boot and
//	                  the sliders set style= attributes for their geometry.
//	lh3/ytimg         review avatars from the Featurable widget, YouTube thumbnails.
//	frame-src         the Google Maps embed on the home page, YouTube on A-Línea.
const contentSecurityPolicy = "default-src 'self'; base-uri 'self'; object-src 'none'; frame-ancestors 'self'; form-action 'self'; " +
	"script-src 'self' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' https://lh3.googleusercontent.com https://*.ytimg.com; " +
	"font-src 'self'; media-src 'self'; connect-src 'self'; manifest-src 'self'; " +
	"frame-src https://www.google.com https://www.youtube-nocookie.com"

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", contentSecurityPolicy)
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		next.ServeHTTP(w, r)
	})
}

// One origin for the whole site. www, the fly.dev hostname and plain HTTP all
// 301 to it, so every page has exactly one address. r.Host is attacker
// controlled, so the target is a constant; the request host is only compared.
const canonicalHost = "clinicatorrealba.cl"

const canonicalOrigin = "https://" + canonicalHost

// /health must not redirect: Fly's checker speaks plain HTTP and would roll back.
// Direct loopback requests are local dev; the edge always adds X-Forwarded-Proto.
func canonicalRedirect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// No X-Forwarded-Proto means the request bypassed the edge proxy.
		if r.URL.Path == "/health" || (r.Header.Get("X-Forwarded-Proto") == "" && isLocalDev(r.Host)) {
			next.ServeHTTP(w, r)
			return
		}
		if r.Header.Get("X-Forwarded-Proto") == "http" || !isCanonicalHost(r.Host) {
			http.Redirect(w, r, canonicalOrigin+r.URL.RequestURI(), http.StatusMovedPermanently)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func hostWithoutPort(requestHost string) string {
	if h, _, err := net.SplitHostPort(requestHost); err == nil {
		return h
	}
	return requestHost
}

func isCanonicalHost(requestHost string) bool {
	return hostWithoutPort(requestHost) == canonicalHost
}

func isLocalDev(requestHost string) bool {
	switch hostWithoutPort(requestHost) {
	case "localhost", "127.0.0.1", "::1", "[::1]":
		return true
	}
	return false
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
		w.Header().Add("Vary", "Accept-Encoding")
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		if i := strings.LastIndex(r.URL.Path, "."); i >= 0 {
			switch r.URL.Path[i:] {
			// Images, fonts and video go out as-is: gzip would break byte-range seeking.
			case ".webp", ".png", ".jpg", ".jpeg", ".gif", ".ico", ".woff", ".woff2", ".mp4", ".webm":
				next.ServeHTTP(w, r)
				return
			}
		}
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Del("Content-Length")
		gz, _ := gzip.NewWriterLevel(w, gzip.DefaultCompression)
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
	// Without a timeout an unresponsive upstream blocks every caller: the cache
	// mutex is held across the fetch, so the whole endpoint backs up behind it.
	reviewsClient = &http.Client{Timeout: 5 * time.Second}
)

// Bounds what an upstream can make this process hold in memory.
const maxReviewsBody = 1 << 20

func reviewsHandler(w http.ResponseWriter, r *http.Request) {
	reviewsCacheMu.Lock()
	defer reviewsCacheMu.Unlock()

	if time.Since(reviewsCacheAt) < time.Hour && reviewsCache != nil {
		w.Header().Set("Content-Type", "application/json")
		w.Write(reviewsCache)
		return
	}

	resp, err := reviewsClient.Get("https://featurable.com/api/v2/widgets/" + reviewsWidgetID)
	if err != nil || resp.StatusCode != http.StatusOK {
		http.Error(w, "upstream error", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxReviewsBody))
	if err != nil {
		http.Error(w, "read error", http.StatusBadGateway)
		return
	}

	reviewsCache = body
	reviewsCacheAt = time.Now()

	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
}
