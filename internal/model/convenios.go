package model

type Convenio struct {
	Src   string
	Alt   string
	Title string
	URL   string
	// DarkClass holds Tailwind classes applied to the logo <img> so
	// dark-on-transparent artwork stays visible in dark mode.
	DarkClass string
}

func GetConveniosData() []Convenio {
	return []Convenio{
		{
			Src:       "/public/convenios/logo-bancoDeChile.webp",
			Alt:       "Logo Banco de Chile",
			Title:     "Banco de Chile",
			URL:       "https://portales.bancochile.cl/personas/beneficios/bienestar/salud/detalles/clinica-odontologica-torrealba",
			DarkClass: "dark:brightness-0 dark:invert",
		},
		{
			Src:       "/public/convenios/logo-isapreFundaciónBancoEstado.webp",
			Alt:       "Logo Isapre Fundación Banco Estado",
			Title:     "Isapre Fundación Banco Estado",
			URL:       "https://www.isaprefundacion.cl/",
			DarkClass: "dark:brightness-[1.6]",
		},
		{
			Src:   "/public/convenios/logo-dentalAssist.webp",
			Alt:   "Logo Dental Assist",
			Title: "Dental Assist",
			URL:   "https://www.dentalassist.cl/",
		},
		{
			Src:   "/public/convenios/logo-dentalAssist.webp",
			Alt:   "Logo Global Dent",
			Title: "Global Dent",
			URL:   "",
		},
		{
			Src:   "/public/convenios/logo-cepaPumahue.webp",
			Alt:   "Logo CEPA Pumahue",
			Title: "CEPA Pumahue",
			URL:   "http://cepapumahue.cl/1967/w3-channel.html",
		},
		{
			Src:       "/public/convenios/logo-municipalidadDeHuechuraba.webp",
			Alt:       "Logo Municipalidad de Huechuraba",
			Title:     "Municipalidad de Huechuraba",
			URL:       "https://www.huechuraba.cl/",
			DarkClass: "dark:brightness-[1.6]",
		},
	}
}
