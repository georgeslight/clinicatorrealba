package model

type AestheticCase struct {
	ImageSrc string
	ImageAlt string
}

func GetAestheticsData() []AestheticCase {
	return []AestheticCase{
		{ImageSrc: "/public/medicina-estetica/estetica1.webp", ImageAlt: "Caso estética 1"},
		{ImageSrc: "/public/medicina-estetica/estetica2.webp", ImageAlt: "Caso estética 2"},
		{ImageSrc: "/public/medicina-estetica/estetica3.webp", ImageAlt: "Caso estética 3"},
		{ImageSrc: "/public/medicina-estetica/estetica4.webp", ImageAlt: "Caso estética 4"},
		{ImageSrc: "/public/medicina-estetica/estetica5.webp", ImageAlt: "Caso estética 5"},
		{ImageSrc: "/public/medicina-estetica/estetica6.webp", ImageAlt: "Caso estética 6"},
	}
}
