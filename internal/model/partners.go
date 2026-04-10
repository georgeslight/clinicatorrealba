package model

type Partner struct {
	Src   string
	Alt   string
	Title string
	URL   string
}

func GetPartnersData() []Partner {
	return []Partner{
		{
			Src:   "/public/partners/cuti-lift.png",
			Alt:   "Foto Cutis Lift",
			Title: "Cutis Lift",
			URL:   "https://www.onyx17.com/",
		},
		{
			Src:   "/public/partners/galderma-logo.png",
			Alt:   "Foto Galderma",
			Title: "Galderma",
			URL:   "https://www.galderma.com/",
		},
		{
			Src:   "/public/partners/colgate-logo.png",
			Alt:   "Foto Colgate",
			Title: "Colgate",
			URL:   "https://www.colgate.com/es-cl",
		},
		{
			Src:   "/public/partners/polaoffice-logo.png",
			Alt:   "Foto Pola Office",
			Title: "Pola Office",
			URL:   "https://www.sdi.com.au/es-sp/product/polaoffice-plus/",
		},
		{
			Src:   "/public/partners/kerr-logo.png",
			Alt:   "Foto Kerr",
			Title: "Kerr",
			URL:   "https://www.kerrdental.com/es-cl/",
		},
	}
}
