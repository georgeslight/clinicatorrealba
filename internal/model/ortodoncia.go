package model

type Treatment struct {
	Name        string
	Description string
	ImageSrc    string
	ImageAlt    string
	Href        string
}

func GetOrtodonciaData() []Treatment {
	return []Treatment{
		{
			Name:        "Ortodoncia convencional metálica",
			Description: "Realizado con brackets de acero inoxidable.",
			ImageSrc:    "/public/ortodoncia/metalicos.webp",
			ImageAlt:    "Ortodoncia metálica",
		},
		{
			Name:        "Ortodoncia convencional cerámica",
			Description: "Realizado con brackets de cerámica que son más estéticos y menos visibles, ya que su color es similar al de los dientes.",
			ImageSrc:    "/public/ortodoncia/ceramics.webp",
			ImageAlt:    "Ortodoncia cerámica",
		},
		{
			Name:        "Alineadores",
			Description: "Es el tratamiento más moderno para lograr la alineación dental. Consiste en placas transparentes, removibles y estéticas, que ejercen las fuerzas hasta lograr la posición deseada.",
			ImageSrc:    "/public/ortodoncia/alineadores.webp",
			ImageAlt:    "Alineadores",
			Href:        "/servicios/ortodoncia/a-linea",
		},
	}
}
