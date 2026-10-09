package model

// Servicio bookable online: label shown to the patient and the slot duration
// requested from Dentalink. Adjust durations with the clinic.
type Servicio struct {
	Slug     string
	Nombre   string
	Duracion int // minutes
}

func Servicios() []Servicio {
	return []Servicio{
		{Slug: "consulta", Nombre: "Consulta / Evaluación", Duracion: 30},
		{Slug: "limpieza", Nombre: "Limpieza dental", Duracion: 45},
		{Slug: "control-ortodoncia", Nombre: "Control de ortodoncia", Duracion: 30},
		{Slug: "urgencia", Nombre: "Urgencia dental", Duracion: 30},
	}
}

func ServicioBySlug(slug string) (Servicio, bool) {
	for _, s := range Servicios() {
		if s.Slug == slug {
			return s, true
		}
	}
	return Servicio{}, false
}

type SucursalOption struct {
	ID        int
	Nombre    string
	Direccion string
}

type DentistaOption struct {
	ID           int
	Nombre       string
	Especialidad string
}

type CitaView struct {
	ID         int
	Fecha      string // YYYY-MM-DD
	FechaHuman string // e.g. "lunes 03 de agosto"
	Hora       string
	Duracion   int
	Dentista   string
	Estado     string
	CanModify  bool
}

type CalendarDay struct {
	Day     int
	InMonth bool
	Today   bool
	Citas   []CitaView
}

// CalendarData is the month grid alone — also rendered standalone by the
// /cuenta/calendario fragment endpoint for no-reload month navigation.
type CalendarData struct {
	MonthLabel string
	PrevMonth  string // ?mes= value
	NextMonth  string
	Weeks      [][]CalendarDay
}

type DashboardData struct {
	Email        string
	CSRF         string
	NeedsProfile bool
	Flash        string
	Calendar     CalendarData
	Upcoming     []CitaView
}

type PerfilData struct {
	Email string
	CSRF  string
	Error string
}

type ReservarData struct {
	CSRF       string
	Servicios  []Servicio
	Sucursales []SucursalOption
	Dentistas  []DentistaOption
	MinFecha   string
	MaxFecha   string
	// Reprogramar: non-zero when picking a new slot for an existing cita.
	IDCita int
	Error  string
}

type SlotView struct {
	Hora     string
	HoraFin  string
	Dentista string
	// Hidden form fields for the confirm step.
	IDDentista int
}

type SlotsData struct {
	CSRF       string
	Servicio   Servicio
	Sucursal   SucursalOption
	Fecha      string
	FechaHuman string
	PrevDia    string
	NextDia    string
	IDDentista int
	IDCita     int
	Slots      []SlotView
	Error      string
}

type ConfirmarData struct {
	CSRF       string
	Servicio   Servicio
	Sucursal   SucursalOption
	Fecha      string
	FechaHuman string
	Hora       string
	Dentista   string
	IDDentista int
	IDCita     int // reprogramar when non-zero
}

type CancelarData struct {
	CSRF string
	Cita CitaView
}

type LoginData struct {
	Error string
}
