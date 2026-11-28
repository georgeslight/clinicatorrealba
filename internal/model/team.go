package model

type TeamMember struct {
	Src         string
	Alt         string
	Width       int
	Height      int
	Description []string
	Title       string
}

// Team portraits are exported at 1200x1800.
const (
	teamPhotoWidth  = 1200
	teamPhotoHeight = 1800
)

func GetTeamData() []TeamMember {
	return []TeamMember{
		{
			Src:         "/public/team/IMG_3278.webp",
			Alt:         "Foto Dr. Alfredo Torrealba",
			Width:       teamPhotoWidth,
			Height:      teamPhotoHeight,
			Description: []string{"Director Clínico", "Ortodoncista", "Cofundador de A-línea"},
			Title:       "Dr. Alfredo Torrealba",
		},
		{
			Src:         "/public/team/IMG_3341.webp",
			Alt:         "Foto Dra. Romina Slight",
			Width:       teamPhotoWidth,
			Height:      teamPhotoHeight,
			Description: []string{"Estética Facial"},
			Title:       "Dra. Romina Slight",
		},
		{
			Src:         "/public/team/IMG_1563.webp",
			Alt:         "Foto Dra. Camila Lam",
			Width:       teamPhotoWidth,
			Height:      teamPhotoHeight,
			Description: []string{"Endodoncia", "Estética facial"},
			Title:       "Dra. Camila Lam",
		},
		{
			Src:         "/public/team/IMG_3452.webp",
			Alt:         "Foto Dra. Paola Bedoya",
			Width:       teamPhotoWidth,
			Height:      teamPhotoHeight,
			Description: []string{"Ortodoncia"},
			Title:       "Dra. Paola Bedoya",
		},
		{
			Src:         "/public/team/IMG_3501.webp",
			Alt:         "Foto Dr. Mario Hernández",
			Width:       teamPhotoWidth,
			Height:      teamPhotoHeight,
			Description: []string{"Rehabilitación oral"},
			Title:       "Dr. Mario Hernández",
		},
		{
			Src:         "/public/team/alvaro-zuniga.webp",
			Alt:         "Foto Dr. Álvaro Zúñiga",
			Width:       teamPhotoWidth,
			Height:      teamPhotoHeight,
			Description: []string{"Periodoncia e implantes"},
			Title:       "Dr. Álvaro Zúñiga",
		},
		// Out of the carousel for now. The portrait stays on disk and in git.
		// {
		// 	Src:         "/public/team/IMG_1594.webp",
		// 	Alt:         "Foto Dra. Macarena Muñoz",
		// 	Width:       teamPhotoWidth,
		// 	Height:      teamPhotoHeight,
		// 	Description: []string{"Rehabilitación oral"},
		// 	Title:       "Dra. Macarena Muñoz",
		// },
	}
}
