package model

type Speciality struct {
	Src         string
	Alt         string
	Description string
	Title       string
	Route       string
}

func GetSpecialitiesData() []Speciality {
	return []Speciality{
		{
			Src:         "/public/specialities/ortodoncia.webp",
			Alt:         "Ortodoncia imagen",
			Description: "Logra obtener una sonrisa perfectamente alineada, armoniosa y una mordida funcional.",
			Title:       "Ortodoncia",
			Route:       "ortodoncia",
		},
		{
			Src:         "/public/specialities/estetica.webp",
			Alt:         "Medicina estética",
			Description: "Procedimientos estéticos no invasivos que buscan prevenir y tratar el envejecimiento, además de armonizar el rostro completo.",
			Title:       "Medicina estética",
			Route:       "medicina-estetica",
		},
		{
			Src:         "/public/specialities/cirugia-oral.webp",
			Alt:         "Cirugía imagen",
			Description: "Intervenciones especializadas para abordar una variedad de problemas bucales.",
			Title:       "Cirugía oral",
			Route:       "cirugia-oral",
		},
		{
			Src:         "/public/specialities/rehabilitacion-oral.webp",
			Alt:         "Rehabilitación oral imagen",
			Description: "Tratamientos especializados para restaurar la funcionalidad y estética bucal.",
			Title:       "Rehabilitación oral",
			Route:       "rehabilitacion-oral",
		},
		{
			Src:         "/public/specialities/endodoncia.webp",
			Alt:         "Endodoncia imagen",
			Description: "Terapias para dientes dañados por caries, trauma u otras afecciones.",
			Title:       "Endodoncia",
			Route:       "endodoncia",
		},
		{
			Src:         "/public/specialities/implantologia-periodoncia.webp",
			Alt:         "Implantología y periodoncia imagen",
			Description: "Restauración bucal integral con implantes y cuidado periodontal especializado.",
			Title:       "Implantología y periodoncia",
			Route:       "implantalogia-periodoncia",
		},
	}
}
