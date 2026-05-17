package model

type ClinicImage struct {
	Src string
	Alt string
}

func GetClinicImages() []ClinicImage {
	return []ClinicImage{
		{Src: "/public/images-clinic/IMG_3688.jpg", Alt: "Interior moderno de Clínica Dental Torrealba"},
		{Src: "/public/images-clinic/IMG_3596.jpg", Alt: "Sala de atención dental en Clínica Torrealba"},
		{Src: "/public/images-clinic/IMG_3558.jpg", Alt: "Sillón dental de última generación en Clínica Torrealba"},
		{Src: "/public/images-clinic/IMG_3643.jpg", Alt: "Área de tratamiento odontológico en Clínica Torrealba"},
		{Src: "/public/images-clinic/IMG_3791.jpg", Alt: "Equipo de especialistas de Clínica Dental Torrealba"},
		{Src: "/public/images-clinic/IMG_3519.jpg", Alt: "Entrada principal de Clínica Dental Torrealba"},
		{Src: "/public/images-clinic/IMG_3709.jpg", Alt: "Recepción de Clínica Dental Torrealba"},
		{Src: "/public/images-clinic/IMG_3775.jpg", Alt: "Instrumentos dentales de alta precisión en Clínica Torrealba"},
		{Src: "/public/images-clinic/IMG_3761.jpg", Alt: "Dentistas en consulta en Clínica Dental Torrealba"},
		{Src: "/public/images-clinic/IMG_3751OK.jpg", Alt: "Fachada exterior de Clínica Dental Torrealba en Santiago"},
		{Src: "/public/images-clinic/IMG_3867.jpg", Alt: "Detalle de equipamiento dental en Clínica Torrealba"},
	}
}
