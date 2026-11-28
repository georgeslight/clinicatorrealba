package model

type Sede struct {
	Name          string
	Address       string
	Lat           float64
	Lng           float64
	DirectionsURL string
}

// One entry per clinic. The cards, the directions links and the map markers all
// read from this list, so a sede is described exactly once.
func GetSedes() []Sede {
	return []Sede{
		{
			Name:          "La Dehesa",
			Address:       "Av. La Dehesa 1201, oficina 227, Torre Oriente, Lo Barnechea",
			Lat:           -33.360447,
			Lng:           -70.515612,
			DirectionsURL: "https://www.google.com/maps/dir//-33.360447,-70.515612/",
		},
		{
			Name:          "Huechuraba",
			Address:       "Av. Pedro Fontova 6651, local 33, segundo piso, Huechuraba",
			Lat:           -33.361595,
			Lng:           -70.670206,
			DirectionsURL: "https://www.google.com/maps/dir//Clinica+Torrealba+-+Av.+Pedro+Fontova+6651,+8600578+Huechuraba",
		},
	}
}

const (
	ClinicHours         = "Lunes a viernes, 9:00 a 19:30"
	ClinicWhatsAppLabel = "+56 9 4098 7902"
	ClinicWhatsAppURL   = "https://api.whatsapp.com/send/?phone=56940987902&text&type=phone_number&app_absent=0"
)
