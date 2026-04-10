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

	// Routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ubicacion", ubicacionHandler)

	// Servicios routes
	http.HandleFunc("/servicios/cirujia-oral", serviceHandler(servicios.CirugiaOralPage()))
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
		wrapped := servicios.ServiceLayout(page)
		html := layouts.BaseLayout(wrapped)
		html.Render(r.Context(), w)
	}
}
