package model

type Partner struct {
	Src       string
	Alt       string
	Title     string
	URL       string
	DarkClass string
}

func GetPartnersData() []Partner {
	return []Partner{
		{
			Src:   "/public/partners/cuti-lift.webp",
			Alt:   "Foto Cutis Lift",
			Title: "Cutis Lift",
			URL:   "https://www.onyx17.com/",
		},
		{
			Src:       "/public/partners/galderma-logo.webp",
			Alt:       "Foto Galderma",
			Title:     "Galderma",
			URL:       "https://www.galderma.com/",
			DarkClass: "dark:brightness-0 dark:invert",
		},
		{
			Src:   "/public/partners/colgate-logo.webp",
			Alt:   "Foto Colgate",
			Title: "Colgate",
			URL:   "https://www.colgate.com/es-cl",
		},
		{
			Src:       "/public/partners/polaoffice-logo.webp",
			Alt:       "Foto Pola Office",
			Title:     "Pola Office",
			URL:       "https://www.sdi.com.au/es-sp/product/polaoffice-plus/",
			DarkClass: "dark:brightness-[1.6]",
		},
		{
			Src:       "/public/partners/kerr-logo.webp",
			Alt:       "Foto Kerr",
			Title:     "Kerr",
			URL:       "https://www.kerrdental.com/es-cl/",
			DarkClass: "dark:brightness-0 dark:invert",
		},
	}
}
