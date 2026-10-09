package dentalink

// API is the subset of Dentalink used by the portal. Implemented by Client
// (real HTTP) and Mock (fixtures for local dev without a token).
type API interface {
	FindPacientesByEmail(email string) ([]Paciente, error)
	CreatePaciente(p NewPaciente) (*Paciente, error)
	CitasByPaciente(idPaciente int, desde, hasta string) ([]Cita, error)
	GetCita(id int) (*Cita, error)
	Agendas(idSucursal int, fecha string, duracion int, idDentista int) ([]Slot, error)
	CreateCita(c NewCita) (*Cita, error)
	ChangeDate(idCita int, fecha, hora string) error
	UpdateCitaEstado(idCita, idEstado int) error
	Dentistas() ([]Dentista, error)
	Estados() ([]Estado, error)
	Sucursales() ([]Sucursal, error)
}

type Paciente struct {
	ID         int    `json:"id"`
	Rut        string `json:"rut"`
	Nombre     string `json:"nombre"`
	Apellidos  string `json:"apellidos"`
	Email      string `json:"email"`
	Celular    string `json:"celular"`
	Habilitado int    `json:"habilitado"`
}

type NewPaciente struct {
	Nombre    string `json:"nombre"`
	Apellidos string `json:"apellidos"`
	Rut       string `json:"rut"`
	Email     string `json:"email"`
	Celular   string `json:"celular,omitempty"`
}

type Cita struct {
	ID             int    `json:"id"`
	IDPaciente     int    `json:"id_paciente"`
	IDDentista     int    `json:"id_dentista"`
	NombreDentista string `json:"nombre_dentista"`
	IDSucursal     int    `json:"id_sucursal"`
	IDEstado       int    `json:"id_estado"`
	Estado         string `json:"estado_cita"`
	Fecha          string `json:"fecha"`       // YYYY-MM-DD
	HoraInicio     string `json:"hora_inicio"` // HH:MM
	Duracion       int    `json:"duracion"`
	Comentario     string `json:"comentarios"`
}

type NewCita struct {
	IDPaciente int    `json:"id_paciente"`
	IDDentista int    `json:"id_dentista"`
	IDSucursal int    `json:"id_sucursal"`
	IDEstado   int    `json:"id_estado"`
	Fecha      string `json:"fecha"`
	HoraInicio string `json:"hora_inicio"`
	Duracion   int    `json:"duracion"`
	Comentario string `json:"comentarios,omitempty"`
}

type Slot struct {
	Fecha          string `json:"fecha"` // normalized to YYYY-MM-DD by the client
	HoraInicio     string `json:"hora_inicio"`
	HoraFin        string `json:"hora_fin"`
	Duracion       int    `json:"duracion"`
	IDDentista     int    `json:"id_dentista"`
	NombreDentista string `json:"nombre_dentista"`
}

type Dentista struct {
	ID           int    `json:"id"`
	Nombre       string `json:"nombre"`
	Apellidos    string `json:"apellidos"`
	Especialidad string `json:"especialidad"`
	AgendaOnline int    `json:"agenda_online"`
	Intervalo    int    `json:"intervalo"`
	Habilitado   int    `json:"habilitado"`
}

type Estado struct {
	ID         int    `json:"id"`
	Nombre     string `json:"nombre"`
	Habilitado int    `json:"habilitado"`
}

type Sucursal struct {
	ID         int    `json:"id"`
	Nombre     string `json:"nombre"`
	Direccion  string `json:"direccion"`
	Habilitado int    `json:"habilitado"`
}

func (d Dentista) NombreCompleto() string {
	return d.Nombre + " " + d.Apellidos
}
