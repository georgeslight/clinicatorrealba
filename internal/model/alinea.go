package model

var Alinea = struct {
	Name       string
	ChannelID  string
	ChannelURL string
}{
	Name:       "A-línea",
	ChannelID:  "UCUM8yVvm9Tody2ty2xH8Vjg",
	ChannelURL: "https://www.youtube.com/@a-linea-chile",
}

// The orthodontist who plans the cases, shown next to the A-línea intro.
var AlineaLead = struct {
	Name   string
	Role   string
	Src    string
	Alt    string
	Width  int
	Height int
}{
	Name:   "Dr. Alfredo Torrealba",
	Role:   "Director clínico · Ortodoncista",
	Src:    "/public/team/IMG_3278.webp",
	Alt:    "Dr. Alfredo Torrealba, director clínico de Clínica Torrealba",
	Width:  1200,
	Height: 1800,
}

type AlineaStep struct {
	Title  string
	Detail string
	Alt    string
	Image  *Image
}

// Step stills are frames of the A-línea clip, exported at 1280x720 and shown in a
// 4-up grid, so the 480w/768w variants cover every slot.
const (
	AlineaStepWidth  = 1280
	AlineaStepHeight = 720

	stepSizes = "(min-width: 1024px) 25vw, (min-width: 640px) 50vw, 100vw"
)

// The patient-facing manufacturing story: what happens to a case between the
// scan and the box of aligners.
func GetAlineaSteps() []AlineaStep {
	return []AlineaStep{
		{
			Title:  "Escaneo digital, sin moldes",
			Detail: "Registramos tu boca con un escáner intraoral. Sin pastas ni moldes incómodos, en una sola sesión.",
			Image:  responsive("/public/a-linea/alinea-escaneo.webp", stepSizes),
			Alt:    "Escáner intraoral registrando la boca de una paciente",
		},
		{
			Title:  "Planificación por ortodoncistas",
			Detail: "El movimiento se diseña pieza por pieza en la plataforma A-línea, antes de fabricar nada.",
			Image:  responsive("/public/a-linea/alinea-planificacion.webp", stepSizes),
			Alt:    "Planificación digital del movimiento dental en la plataforma A-línea",
		},
		{
			Title:  "Fabricados en Chile",
			Detail: "A-línea produce tus alineadores en el país con impresión 3D y termoformado, caso por caso.",
			Image:  responsive("/public/a-linea/alinea-fabricacion.webp", stepSizes),
			Alt:    "Impresión 3D de los modelos que se termoforman en el laboratorio A-línea",
		},
		{
			Title:  "Directo a tu clínica",
			Detail: "Retiras tus cajas en La Dehesa o Huechuraba y los controles se hacen con nosotros.",
			Image:  responsive("/public/a-linea/alinea-envio.webp", stepSizes),
			Alt:    "Caja de alineadores A-línea lista para entregar en la clínica",
		},
	}
}

// Brand mark shown above the process title. The background was keyed out of the
// supplied PNG, so it sits on either theme; in dark mode it renders white.
var AlineaLogo = struct {
	Src    string
	Alt    string
	Width  int
	Height int
}{
	Src:    "/public/a-linea/alinea-logo.png",
	Alt:    "A-línea",
	Width:  1184,
	Height: 579,
}

// Square clip of the case that comes with every A-línea treatment. The poster
// is a frame of the clip, so a blocked autoplay still shows the open case.
var AlineaEstuche = struct {
	Src    string
	Poster string
	Alt    string
}{
	Src:    "/public/a-linea/alinea-estuche.mp4",
	Poster: "/public/a-linea/alinea-estuche-poster.webp",
	Alt:    "Estuche A-línea guardando los alineadores",
}

var AlineaHighlights = []string{
	"Escaneo digital, sin moldes",
	"Planificación en 3D",
	"Fabricados en Chile",
}

func AlineaMeta() PageMeta {
	return PageMeta{
		Title:        "A-linea Academy | Ortodoncia con alineadores | Clínica Torrealba",
		Description:  "Videos de formación en ortodoncia con alineadores transparentes A-línea: escaneo, planificación, seguimiento y contención. Clínica Dental Torrealba, Santiago.",
		Canonical:    baseURL + "/servicios/ortodoncia/a-linea",
		PreloadFonts: serviceFonts,
		BodyClass:    "font-helvetica",
	}
}
