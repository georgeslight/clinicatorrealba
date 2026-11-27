package model

const baseURL = "https://clinicatorrealba.cl"

type PageMeta struct {
	Title       string
	Description string
	Canonical   string
	// PreloadImage is the page's LCP candidate. The layout preloads it before
	// the body parses so it wins the first round trip instead of competing with
	// the navbar logo.
	PreloadImage string
}

// Hero images are rendered by their page and preloaded by its PageMeta, so the
// path lives in one place.
const (
	HomeHeroLogo           = "/public/assets/torrealba-negro.webp"
	HeroCirugiaOral        = "/public/cirugia/cirugia-oral.webp"
	HeroEndodoncia         = "/public/endodoncia/IMG_2071.webp"
	HeroImplantologia      = "/public/implantologia-peridoncia/IMG_1873.webp"
	HeroMedicinaEstetica   = "/public/medicina-estetica/IMG_2003.webp"
	HeroOrtodoncia         = "/public/ortodoncia/ortodoncia.webp"
	HeroRehabilitacionOral = "/public/rehabilitacion-oral/IMG_1963-r.webp"
)

func HomeMeta() PageMeta {
	return PageMeta{
		Title:        "Clínica Dental Torrealba | Cirugía Oral, Ortodoncia, Implantología | Santiago",
		Description:  "Clínica odontológica en Santiago con especialistas en cirugía oral, ortodoncia, implantología y periodoncia, endodoncia, rehabilitación oral y medicina estética.",
		Canonical:    baseURL,
		PreloadImage: HomeHeroLogo,
	}
}

func UbicacionMeta() PageMeta {
	return PageMeta{
		Title:       "Ubicación | Clínica Dental Torrealba | Las Condes y Huechuraba",
		Description: "Visítanos en Las Condes (Av. La Dehesa 1201) y Huechuraba (Av. Pedro Fontova 6651). Clínica Dental Torrealba, Santiago.",
		Canonical:   baseURL + "/ubicacion",
	}
}

func CirugiaOralMeta() PageMeta {
	return PageMeta{
		Title:        "Cirugía Oral | Clínica Dental Torrealba | Santiago",
		Description:  "Servicios de cirugía oral en Santiago: extracciones, cirugía de terceros molares y más. Clínica Dental Torrealba.",
		Canonical:    baseURL + "/servicios/cirugia-oral",
		PreloadImage: HeroCirugiaOral,
	}
}

func OrtodociaMeta() PageMeta {
	return PageMeta{
		Title:        "Ortodoncia | Clínica Dental Torrealba | Santiago",
		Description:  "Tratamientos de ortodoncia en Santiago: brackets metálicos, cerámicos, ortodoncia invisible. Clínica Dental Torrealba.",
		Canonical:    baseURL + "/servicios/ortodoncia",
		PreloadImage: HeroOrtodoncia,
	}
}

func MedicinaEsteticaMeta() PageMeta {
	return PageMeta{
		Title:        "Medicina Estética | Clínica Dental Torrealba | Santiago",
		Description:  "Medicina estética facial en Santiago: bótox, ácido hialurónico, rellenos. Clínica Dental Torrealba.",
		Canonical:    baseURL + "/servicios/medicina-estetica",
		PreloadImage: HeroMedicinaEstetica,
	}
}

func EndodonciaMeta() PageMeta {
	return PageMeta{
		Title:        "Endodoncia | Clínica Dental Torrealba | Santiago",
		Description:  "Tratamientos de endodoncia (tratamiento de conductos) en Santiago. Clínica Dental Torrealba.",
		Canonical:    baseURL + "/servicios/endodoncia",
		PreloadImage: HeroEndodoncia,
	}
}

func RehabilitacionOralMeta() PageMeta {
	return PageMeta{
		Title:        "Rehabilitación Oral | Clínica Dental Torrealba | Santiago",
		Description:  "Rehabilitación oral integral en Santiago: coronas, puentes, prótesis. Clínica Dental Torrealba.",
		Canonical:    baseURL + "/servicios/rehabilitacion-oral",
		PreloadImage: HeroRehabilitacionOral,
	}
}

func ImplantologiaPeridociaMeta() PageMeta {
	return PageMeta{
		Title:        "Implantología y Periodoncia | Clínica Dental Torrealba | Santiago",
		Description:  "Implantes dentales y tratamiento periodontal en Santiago. Clínica Dental Torrealba.",
		Canonical:    baseURL + "/servicios/implantalogia-periodoncia",
		PreloadImage: HeroImplantologia,
	}
}
