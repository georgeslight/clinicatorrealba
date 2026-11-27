package model

import (
	"fmt"
	"strings"
)

const baseURL = "https://clinicatorrealba.cl"

// Image is a hero asset shared by the page and its preload.
type Image struct {
	Src    string
	SrcSet string
	Sizes  string
}

type PageMeta struct {
	Title       string
	Description string
	Canonical   string
	// PreloadImage is the LCP candidate, preloaded with the same srcset the page renders.
	PreloadImage *Image
	// PreloadFonts are the fonts used above the fold.
	PreloadFonts []string
	// BodyClass sets the page typeface. Service pages use HelveticaNeue.
	BodyClass string
}

const heroSizes = "(min-width: 1280px) 640px, (min-width: 768px) 50vw, 100vw"

// hero builds an image with 480w/768w variants from scripts/resize-heroes.sh.
func hero(src string) *Image {
	base := strings.TrimSuffix(src, ".webp")
	return &Image{
		Src:    src,
		SrcSet: fmt.Sprintf("%s-480.webp 480w, %s-768.webp 768w, %s 1280w", base, base, src),
		Sizes:  heroSizes,
	}
}

var (
	HomeHeroLogo = &Image{Src: "/public/assets/torrealba-negro.webp"}

	HeroCirugiaOral        = hero("/public/cirugia/cirugia-oral.webp")
	HeroEndodoncia         = hero("/public/endodoncia/IMG_2071.webp")
	HeroImplantologia      = hero("/public/implantologia-peridoncia/IMG_1873.webp")
	HeroMedicinaEstetica   = hero("/public/medicina-estetica/IMG_2003.webp")
	HeroOrtodoncia         = hero("/public/ortodoncia/ortodoncia.webp")
	HeroRehabilitacionOral = hero("/public/rehabilitacion-oral/IMG_1963-r.webp")

	// Above-the-fold fonts by page type.
	serviceFonts = []string{"/public/fonts/Didot.woff2", "/public/fonts/HelveticaNeue.woff2"}
	baseFonts    = []string{"/public/fonts/Montserrat-latin.woff2", "/public/fonts/Didot.woff2"}
)

func HomeMeta() PageMeta {
	return PageMeta{
		Title:        "Clínica Dental Torrealba | Cirugía Oral, Ortodoncia, Implantología | Santiago",
		Description:  "Clínica odontológica en Santiago con especialistas en cirugía oral, ortodoncia, implantología y periodoncia, endodoncia, rehabilitación oral y medicina estética.",
		Canonical:    baseURL,
		PreloadImage: HomeHeroLogo,
		PreloadFonts: baseFonts,
	}
}

func UbicacionMeta() PageMeta {
	return PageMeta{
		Title:        "Ubicación | Clínica Dental Torrealba | Las Condes y Huechuraba",
		Description:  "Visítanos en Las Condes (Av. La Dehesa 1201) y Huechuraba (Av. Pedro Fontova 6651). Clínica Dental Torrealba, Santiago.",
		Canonical:    baseURL + "/ubicacion",
		PreloadFonts: baseFonts,
	}
}

func CirugiaOralMeta() PageMeta {
	return PageMeta{
		Title:        "Cirugía Oral | Clínica Dental Torrealba | Santiago",
		Description:  "Servicios de cirugía oral en Santiago: extracciones, cirugía de terceros molares y más. Clínica Dental Torrealba.",
		Canonical:    baseURL + "/servicios/cirugia-oral",
		PreloadImage: HeroCirugiaOral,
		PreloadFonts: serviceFonts,
		BodyClass:    "font-helvetica",
	}
}

func OrtodociaMeta() PageMeta {
	return PageMeta{
		Title:        "Ortodoncia | Clínica Dental Torrealba | Santiago",
		Description:  "Tratamientos de ortodoncia en Santiago: brackets metálicos, cerámicos, ortodoncia invisible. Clínica Dental Torrealba.",
		Canonical:    baseURL + "/servicios/ortodoncia",
		PreloadImage: HeroOrtodoncia,
		PreloadFonts: serviceFonts,
		BodyClass:    "font-helvetica",
	}
}

func MedicinaEsteticaMeta() PageMeta {
	return PageMeta{
		Title:        "Medicina Estética | Clínica Dental Torrealba | Santiago",
		Description:  "Medicina estética facial en Santiago: bótox, ácido hialurónico, rellenos. Clínica Dental Torrealba.",
		Canonical:    baseURL + "/servicios/medicina-estetica",
		PreloadImage: HeroMedicinaEstetica,
		PreloadFonts: serviceFonts,
		BodyClass:    "font-helvetica",
	}
}

func EndodonciaMeta() PageMeta {
	return PageMeta{
		Title:        "Endodoncia | Clínica Dental Torrealba | Santiago",
		Description:  "Tratamientos de endodoncia (tratamiento de conductos) en Santiago. Clínica Dental Torrealba.",
		Canonical:    baseURL + "/servicios/endodoncia",
		PreloadImage: HeroEndodoncia,
		PreloadFonts: serviceFonts,
		BodyClass:    "font-helvetica",
	}
}

func RehabilitacionOralMeta() PageMeta {
	return PageMeta{
		Title:        "Rehabilitación Oral | Clínica Dental Torrealba | Santiago",
		Description:  "Rehabilitación oral integral en Santiago: coronas, puentes, prótesis. Clínica Dental Torrealba.",
		Canonical:    baseURL + "/servicios/rehabilitacion-oral",
		PreloadImage: HeroRehabilitacionOral,
		PreloadFonts: serviceFonts,
		BodyClass:    "font-helvetica",
	}
}

func ImplantologiaPeridociaMeta() PageMeta {
	return PageMeta{
		Title:        "Implantología y Periodoncia | Clínica Dental Torrealba | Santiago",
		Description:  "Implantes dentales y tratamiento periodontal en Santiago. Clínica Dental Torrealba.",
		Canonical:    baseURL + "/servicios/implantalogia-periodoncia",
		PreloadImage: HeroImplantologia,
		PreloadFonts: serviceFonts,
		BodyClass:    "font-helvetica",
	}
}
