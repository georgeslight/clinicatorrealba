package dentalink

import (
	"fmt"
	"sync"
	"time"
)

// Mock implements API with in-memory data so the portal can be developed and
// demoed before the clinic owner provides a real token (DENTALINK_MOCK=1).
type Mock struct {
	mu       sync.Mutex
	nextID   int
	citas    map[int]*Cita
	pacs     map[int]*Paciente
	nextPac  int
	dentists []Dentista
}

func NewMock() *Mock {
	return &Mock{
		nextID:  1000,
		nextPac: 500,
		citas:   map[int]*Cita{},
		pacs:    map[int]*Paciente{},
		dentists: []Dentista{
			{ID: 1, Nombre: "María", Apellidos: "Torrealba", Especialidad: "Ortodoncia", AgendaOnline: 1, Intervalo: 30, Habilitado: 1},
			{ID: 2, Nombre: "Pedro", Apellidos: "Soto", Especialidad: "Cirugía Oral", AgendaOnline: 1, Intervalo: 30, Habilitado: 1},
		},
	}
}

func (m *Mock) FindPacientesByEmail(email string) ([]Paciente, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Paciente
	for _, p := range m.pacs {
		if p.Email == email {
			out = append(out, *p)
		}
	}
	return out, nil
}

func (m *Mock) CreatePaciente(np NewPaciente) (*Paciente, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextPac++
	p := &Paciente{
		ID: m.nextPac, Rut: np.Rut, Nombre: np.Nombre,
		Apellidos: np.Apellidos, Email: np.Email, Celular: np.Celular, Habilitado: 1,
	}
	m.pacs[p.ID] = p
	return p, nil
}

func (m *Mock) CitasByPaciente(idPaciente int, desde, hasta string) ([]Cita, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Cita
	for _, c := range m.citas {
		if c.IDPaciente == idPaciente && c.Fecha >= desde && c.Fecha <= hasta {
			out = append(out, *c)
		}
	}
	return out, nil
}

func (m *Mock) GetCita(id int) (*Cita, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.citas[id]
	if !ok {
		return nil, &APIError{Status: 404, Body: "cita not found"}
	}
	cc := *c
	return &cc, nil
}

func (m *Mock) Agendas(idSucursal int, fecha string, duracion int, idDentista int) ([]Slot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	day, err := time.Parse("2006-01-02", fecha)
	if err != nil {
		return nil, &APIError{Status: 400, Body: "bad fecha"}
	}
	if day.Weekday() == time.Sunday {
		return nil, nil
	}
	var slots []Slot
	for _, d := range m.dentists {
		if idDentista > 0 && d.ID != idDentista {
			continue
		}
		for h := 9; h < 19; h++ {
			for _, min := range []int{0, 30} {
				start := fmt.Sprintf("%02d:%02d", h, min)
				if m.taken(d.ID, fecha, start) {
					continue
				}
				end := day.Add(time.Duration(h)*time.Hour + time.Duration(min+duracion)*time.Minute)
				slots = append(slots, Slot{
					Fecha: fecha, HoraInicio: start, HoraFin: end.Format("15:04"),
					Duracion: duracion, IDDentista: d.ID, NombreDentista: d.NombreCompleto(),
				})
			}
		}
	}
	return slots, nil
}

func (m *Mock) taken(idDentista int, fecha, hora string) bool {
	for _, c := range m.citas {
		if c.IDDentista == idDentista && c.Fecha == fecha && c.HoraInicio == hora && c.IDEstado != estadoCancelada {
			return true
		}
	}
	return false
}

const (
	estadoNoConfirmada = 1
	estadoConfirmada   = 2
	estadoCancelada    = 3
)

func (m *Mock) CreateCita(nc NewCita) (*Cita, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.taken(nc.IDDentista, nc.Fecha, nc.HoraInicio) {
		return nil, &APIError{Status: 409, Body: "slot taken"}
	}
	m.nextID++
	var nombreD string
	for _, d := range m.dentists {
		if d.ID == nc.IDDentista {
			nombreD = d.NombreCompleto()
		}
	}
	c := &Cita{
		ID: m.nextID, IDPaciente: nc.IDPaciente, IDDentista: nc.IDDentista,
		NombreDentista: nombreD, IDSucursal: nc.IDSucursal, IDEstado: nc.IDEstado,
		Estado: m.estadoNombre(nc.IDEstado), Fecha: nc.Fecha, HoraInicio: nc.HoraInicio,
		Duracion: nc.Duracion, Comentario: nc.Comentario,
	}
	m.citas[c.ID] = c
	return c, nil
}

func (m *Mock) ChangeDate(idCita int, fecha, hora string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.citas[idCita]
	if !ok {
		return &APIError{Status: 404, Body: "cita not found"}
	}
	if m.taken(c.IDDentista, fecha, hora) {
		return &APIError{Status: 409, Body: "slot taken"}
	}
	c.Fecha, c.HoraInicio = fecha, hora
	return nil
}

func (m *Mock) UpdateCitaEstado(idCita, idEstado int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.citas[idCita]
	if !ok {
		return &APIError{Status: 404, Body: "cita not found"}
	}
	c.IDEstado = idEstado
	c.Estado = m.estadoNombre(idEstado)
	return nil
}

func (m *Mock) estadoNombre(id int) string {
	switch id {
	case estadoNoConfirmada:
		return "No confirmada"
	case estadoConfirmada:
		return "Confirmada"
	case estadoCancelada:
		return "Cancelada"
	}
	return "Desconocido"
}

func (m *Mock) Dentistas() ([]Dentista, error) {
	return m.dentists, nil
}

func (m *Mock) Estados() ([]Estado, error) {
	return []Estado{
		{ID: estadoNoConfirmada, Nombre: "No confirmada", Habilitado: 1},
		{ID: estadoConfirmada, Nombre: "Confirmada", Habilitado: 1},
		{ID: estadoCancelada, Nombre: "Cancelada", Habilitado: 1},
	}, nil
}

func (m *Mock) Sucursales() ([]Sucursal, error) {
	return []Sucursal{
		{ID: 1, Nombre: "Huechuraba", Direccion: "Av. Pedro Fontova 6651, Local 33", Habilitado: 1},
		{ID: 2, Nombre: "Lo Barnechea", Direccion: "Av. la Dehesa 1201, Of. 227", Habilitado: 1},
	}, nil
}
