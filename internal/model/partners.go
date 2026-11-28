package model

type Partner struct {
	Src       string
	Alt       string
	Width     int
	Height    int
	Title     string
	URL       string
	DarkClass string
	ImgClass  string
}

// Partner logos are exported at 288x73. Pola Office is 500x109 and the A-línea
// mark is 1184x579 (max-h-11 keeps its visual weight in the row).
const (
	partnerLogoWidth  = 288
	partnerLogoHeight = 73
)

func GetPartnersData() []Partner {
	return []Partner{
		{
			Src:    "/public/a-linea/alinea-logo.png",
			Alt:    "Logo A-línea",
			Width:  1184,
			Height: 579,
			Title:  "A-línea",
			URL:    "https://a-linea.cl/",
			// Keeps its own blue in both themes; dark:brightness-0 inverted it to white.
			ImgClass: "max-h-11",
		},
		{
			Src:       "/public/partners/logo-abbott.webp",
			Alt:       "Logo Abbott",
			Width:     partnerLogoWidth,
			Height:    partnerLogoHeight,
			Title:     "Abbott",
			URL:       "https://www.abbott.com/",
			DarkClass: "dark:invert dark:hue-rotate-180",
		},
		{
			Src:    "/public/partners/cuti-lift.webp",
			Alt:    "Foto Cutis Lift",
			Width:  partnerLogoWidth,
			Height: partnerLogoHeight,
			Title:  "Cutis Lift",
			URL:    "https://www.onyx17.com/",
		},
		{
			Src:       "/public/partners/galderma-logo.webp",
			Alt:       "Foto Galderma",
			Width:     partnerLogoWidth,
			Height:    partnerLogoHeight,
			Title:     "Galderma",
			URL:       "https://www.galderma.com/",
			DarkClass: "dark:brightness-0 dark:invert",
		},
		{
			Src:    "/public/partners/colgate-logo.webp",
			Alt:    "Foto Colgate",
			Width:  partnerLogoWidth,
			Height: partnerLogoHeight,
			Title:  "Colgate",
			URL:    "https://www.colgate.com/es-cl",
		},
		{
			Src:       "/public/partners/polaoffice-logo.webp",
			Alt:       "Foto Pola Office",
			Width:     500,
			Height:    109,
			Title:     "Pola Office",
			URL:       "https://www.sdi.com.au/es-sp/product/polaoffice-plus/",
			DarkClass: "dark:brightness-[1.6]",
		},
		{
			Src:       "/public/partners/kerr-logo.webp",
			Alt:       "Foto Kerr",
			Width:     partnerLogoWidth,
			Height:    partnerLogoHeight,
			Title:     "Kerr",
			URL:       "https://www.kerrdental.com/es-cl/",
			DarkClass: "dark:brightness-0 dark:invert",
		},
	}
}
