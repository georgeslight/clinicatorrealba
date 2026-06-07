package model

type ClinicImage struct {
	Src string
	Alt string
}

func GetClinicImages() []ClinicImage {
	return []ClinicImage{
		{Src: "/public/images-clinic/IMG_3688.webp", Alt: "Interior moderno de Clínica Dental Torrealba"},
		{Src: "/public/images-clinic/IMG_3596.webp", Alt: "Sala de atención dental en Clínica Torrealba"},
		{Src: "/public/images-clinic/IMG_3558.webp", Alt: "Sillón dental de última generación en Clínica Torrealba"},
		{Src: "/public/images-clinic/IMG_3643.webp", Alt: "Área de tratamiento odontológico en Clínica Torrealba"},
		{Src: "/public/images-clinic/IMG_3791.webp", Alt: "Equipo de especialistas de Clínica Dental Torrealba"},
		{Src: "/public/images-clinic/IMG_3519.webp", Alt: "Entrada principal de Clínica Dental Torrealba"},
		{Src: "/public/images-clinic/IMG_3709.webp", Alt: "Recepción de Clínica Dental Torrealba"},
		{Src: "/public/images-clinic/IMG_3775.webp", Alt: "Instrumentos dentales de alta precisión en Clínica Torrealba"},
		{Src: "/public/images-clinic/IMG_3761.webp", Alt: "Dentistas en consulta en Clínica Dental Torrealba"},
		{Src: "/public/images-clinic/IMG_3751OK.webp", Alt: "Fachada exterior de Clínica Dental Torrealba en Santiago"},
		{Src: "/public/images-clinic/IMG_3867.webp", Alt: "Detalle de equipamiento dental en Clínica Torrealba"},
	}
}
