package model

type Convenio struct {
	Src    string
	Alt    string
	Width  int
	Height int
	Title  string
	URL    string
	// DarkClass holds Tailwind classes applied to the logo <img> so
	// dark-on-transparent artwork stays visible in dark mode.
	DarkClass string
}

// Convenio logos are exported at 288x73.
const (
	convenioLogoWidth  = 288
	convenioLogoHeight = 73
)

func GetConveniosData() []Convenio {
	return []Convenio{
		{
			Src:       "/public/convenios/logo-bancoDeChile.webp",
			Alt:       "Logo Banco de Chile",
			Width:     convenioLogoWidth,
			Height:    convenioLogoHeight,
			Title:     "Banco de Chile",
			URL:       "https://portales.bancochile.cl/personas/beneficios/bienestar/salud/detalles/clinica-odontologica-torrealba",
			DarkClass: "dark:brightness-0 dark:invert",
		},
		{
			Src:       "/public/convenios/logo-isapreFundaciónBancoEstado.webp",
			Alt:       "Logo Isapre Fundación Banco Estado",
			Width:     convenioLogoWidth,
			Height:    convenioLogoHeight,
			Title:     "Isapre Fundación Banco Estado",
			URL:       "https://www.isaprefundacion.cl/",
			DarkClass: "dark:brightness-[1.6]",
		},
		{
			Src:    "/public/convenios/logo-dentalAssist.webp",
			Alt:    "Logo Dental Assist",
			Width:  convenioLogoWidth,
			Height: convenioLogoHeight,
			Title:  "Dental Assist",
			URL:    "https://www.dentalassist.cl/",
		},
		{
			Src:    "/public/convenios/logo-dentalAssist.webp",
			Alt:    "Logo Global Dent",
			Width:  convenioLogoWidth,
			Height: convenioLogoHeight,
			Title:  "Global Dent",
			URL:    "",
		},
		{
			Src:       "/public/convenios/logo-fundamenta.webp",
			Alt:       "Logo Fundamenta Inmobiliaria",
			Width:     convenioLogoWidth,
			Height:    convenioLogoHeight,
			Title:     "Fundamenta",
			URL:       "https://www.fundamenta.cl/",
			DarkClass: "dark:brightness-[1.6]",
		},
		{
			Src:    "/public/convenios/logo-cepaPumahue.webp",
			Alt:    "Logo CEPA Pumahue",
			Width:  convenioLogoWidth,
			Height: convenioLogoHeight,
			Title:  "CEPA Pumahue",
			URL:    "http://cepapumahue.cl/1967/w3-channel.html",
		},
		{
			Src:       "/public/convenios/logo-municipalidadDeHuechuraba.webp",
			Alt:       "Logo Municipalidad de Huechuraba",
			Width:     convenioLogoWidth,
			Height:    convenioLogoHeight,
			Title:     "Municipalidad de Huechuraba",
			URL:       "https://www.huechuraba.cl/",
			DarkClass: "dark:brightness-[1.6]",
		},
	}
}
