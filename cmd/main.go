package main

import (
	"fmt"
	"net/http"

	"github.com/a-h/templ"

	"gitlab.com/ligeros/clinicatorrealba/internal/model"
	"gitlab.com/ligeros/clinicatorrealba/views/layouts"
	"gitlab.com/ligeros/clinicatorrealba/views/pages"
	"gitlab.com/ligeros/clinicatorrealba/views/pages/servicios"
)

func main() {
	// Serve static CSS/JS
	staticFs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", staticFs))

	// Serve existing public assets (images, fonts, etc.)
	publicFs := http.FileServer(http.Dir("./public"))
	http.Handle("/public/", http.StripPrefix("/public/", publicFs))

	// Well-known root files
	http.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		http.ServeFile(w, r, "./static/sitemap.xml")
	})
	http.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		http.ServeFile(w, r, "./static/robots.txt")
	})
	http.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/manifest+json")
		http.ServeFile(w, r, "./static/manifest.json")
	})
	http.HandleFunc("/google5fd4cc9c68ef5167.html", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./public/google5fd4cc9c68ef5167.html")
	})

	// Routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ubicacion", ubicacionHandler)

	// Servicios routes
	http.HandleFunc("/servicios/cirugia-oral", serviceHandler(servicios.CirugiaOralPage()))
	http.HandleFunc("/servicios/ortodoncia", serviceHandler(servicios.OrtodonciaPage()))
	http.HandleFunc("/servicios/medicina-estetica", serviceHandler(servicios.MedicinaEsteticaPage()))
	http.HandleFunc("/servicios/endodoncia", serviceHandler(servicios.EndodonciaPage()))
	http.HandleFunc("/servicios/rehabilitacion-oral", serviceHandler(servicios.RehabilitacionOralPage()))
	http.HandleFunc("/servicios/implantalogia-periodoncia", serviceHandler(servicios.ImplantologiaPeridonciaPage()))

	fmt.Println("Listening on :3000")
	http.ListenAndServe(":3000", nil)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	homePage := pages.HomePage(model.GetHomeData())
	html := layouts.BaseLayout(homePage)
	html.Render(r.Context(), w)
}

func ubicacionHandler(w http.ResponseWriter, r *http.Request) {
	locationPage := pages.LocationPage()
	html := layouts.BaseLayout(locationPage)
	html.Render(r.Context(), w)
}

func serviceHandler(page templ.Component) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		wrapped := layouts.ServiceLayout(page)
		html := layouts.BaseLayout(wrapped)
		html.Render(r.Context(), w)
	}
}
