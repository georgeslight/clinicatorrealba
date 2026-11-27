package model

type ClinicImage struct {
	Src    string
	Alt    string
	Width  int
	Height int
}

// Clinic photos are exported at 1200x800; the one exception is noted inline.
func clinicImage(src, alt string) ClinicImage {
	return ClinicImage{Src: src, Alt: alt, Width: 1200, Height: 800}
}

func GetClinicImages() []ClinicImage {
	return []ClinicImage{
		clinicImage("/public/images-clinic/IMG_3688.webp", "Interior moderno de Clínica Dental Torrealba"),
		clinicImage("/public/images-clinic/IMG_3596.webp", "Sala de atención dental en Clínica Torrealba"),
		{Src: "/public/images-clinic/IMG_3558.webp", Alt: "Sillón dental de última generación en Clínica Torrealba", Width: 1200, Height: 855},
		clinicImage("/public/images-clinic/IMG_3643.webp", "Área de tratamiento odontológico en Clínica Torrealba"),
		clinicImage("/public/images-clinic/IMG_3791.webp", "Equipo de especialistas de Clínica Dental Torrealba"),
		clinicImage("/public/images-clinic/IMG_3519.webp", "Entrada principal de Clínica Dental Torrealba"),
		clinicImage("/public/images-clinic/IMG_3709.webp", "Recepción de Clínica Dental Torrealba"),
		clinicImage("/public/images-clinic/IMG_3775.webp", "Instrumentos dentales de alta precisión en Clínica Torrealba"),
		clinicImage("/public/images-clinic/IMG_3761.webp", "Dentistas en consulta en Clínica Dental Torrealba"),
		clinicImage("/public/images-clinic/IMG_3751OK.webp", "Fachada exterior de Clínica Dental Torrealba en Santiago"),
		clinicImage("/public/images-clinic/IMG_3867.webp", "Detalle de equipamiento dental en Clínica Torrealba"),
	}
}
