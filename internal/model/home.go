package model

type HomeData struct {
	ClinicImages  []ClinicImage
	Team          []TeamMember
	Specialities  []Speciality
	Partners      []Partner
	Convenios     []Convenio
}

func GetHomeData() HomeData {
	return HomeData{
		ClinicImages:  GetClinicImages(),
		Team:          GetTeamData(),
		Specialities:  GetSpecialitiesData(),
		Partners:      GetPartnersData(),
		Convenios:     GetConveniosData(),
	}
}
