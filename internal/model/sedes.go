package model

type Sede struct {
	Name          string
	Address       string
	DirectionsURL string
}

// One entry per clinic. The cards and the directions links read from this list,
// so a sede is described exactly once.
func GetSedes() []Sede {
	return []Sede{
		{
			Name:          "La Dehesa",
			Address:       "Av. La Dehesa 1201, oficina 227, Torre Oriente, Lo Barnechea",
			DirectionsURL: "https://www.google.com/maps/dir//-33.360447,-70.515612/",
		},
		{
			Name:          "Huechuraba",
			Address:       "Av. Pedro Fontova 6651, local 33, segundo piso, Huechuraba",
			DirectionsURL: "https://www.google.com/maps/dir//Clinica+Torrealba+-+Av.+Pedro+Fontova+6651,+8600578+Huechuraba",
		},
	}
}

// Keyless Google embed: it resolves to the clinic's Google listing, with the
// place card and "Ver en Google Maps". A plain embed pins one place, so swap
// this for a My Maps embed (maps/d/u/0/embed?mid=…) to show both sedes.
const SedesMapEmbedURL = "https://www.google.com/maps?q=Cl%C3%ADnica+Torrealba+Ortodoncia+y+Est%C3%A9tica+Facial&hl=es&z=13&output=embed"

const (
	ClinicHours         = "Lunes a viernes, 9:00 a 19:30"
	ClinicWhatsAppLabel = "+56 9 4098 7902"
	ClinicWhatsAppURL   = "https://api.whatsapp.com/send/?phone=56940987902&text&type=phone_number&app_absent=0"
)
