package model

type TeamMember struct {
	Src         string
	Alt         string
	Description []string
	Title       string
}

func GetTeamData() []TeamMember {
	return []TeamMember{
		{
			Src:         "/public/team/IMG_3278.jpgret.jpg",
			Alt:         "Foto Dr. Alfredo Torrealba",
			Description: []string{"Director Clínico", "Odontología General", "Ortodoncia"},
			Title:       "Dr. Alfredo Torrealba",
		},
		{
			Src:         "/public/team/IMG_3341.jpgret.jpg",
			Alt:         "Foto Dra. Romina Slight",
			Description: []string{"Estética Facial"},
			Title:       "Dra. Romina Slight",
		},
		{
			Src:         "/public/team/IMG_1563ret.jpg",
			Alt:         "Foto Dra. Camila Lam",
			Description: []string{"Endodoncia", "Estética facial"},
			Title:       "Dra. Camila Lam",
		},
		{
			Src:         "/public/team/IMG_3452.jpgret.jpg",
			Alt:         "Foto Dra. Paola Bedoya",
			Description: []string{"Ortodoncia"},
			Title:       "Dra. Paola Bedoya",
		},
		{
			Src:         "/public/team/IMG_1594ret.jpg",
			Alt:         "Foto Dra. Macarena Muñoz",
			Description: []string{"Rehabilitación oral"},
			Title:       "Dra. Macarena Muñoz",
		},
	}
}
