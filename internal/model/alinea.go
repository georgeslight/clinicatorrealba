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

func AlineaMeta() PageMeta {
	return PageMeta{
		Title:        "A-linea Academy | Ortodoncia con alineadores | Clínica Torrealba",
		Description:  "Videos de formación en ortodoncia con alineadores transparentes A-línea: escaneo, planificación, seguimiento y contención. Clínica Dental Torrealba, Santiago.",
		Canonical:    baseURL + "/servicios/ortodoncia/a-linea",
		PreloadFonts: serviceFonts,
		BodyClass:    "font-helvetica",
	}
}
