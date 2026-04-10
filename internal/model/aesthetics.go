package model

type AestheticCase struct {
	ImageSrc string
	ImageAlt string
}

func GetAestheticsData() []AestheticCase {
	return []AestheticCase{
		{ImageSrc: "/public/medicina-estetica/estetica1.png", ImageAlt: "Caso estética 1"},
		{ImageSrc: "/public/medicina-estetica/estetica2.png", ImageAlt: "Caso estética 2"},
		{ImageSrc: "/public/medicina-estetica/estetica3.png", ImageAlt: "Caso estética 3"},
		{ImageSrc: "/public/medicina-estetica/estetica4.png", ImageAlt: "Caso estética 4"},
		{ImageSrc: "/public/medicina-estetica/estetica5.png", ImageAlt: "Caso estética 5"},
		{ImageSrc: "/public/medicina-estetica/estetica6.png", ImageAlt: "Caso estética 6"},
	}
}
