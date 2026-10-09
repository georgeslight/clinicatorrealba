package portal

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"codeberg.org/ligeros/clinicatorrealba/internal/dentalink"
	"codeberg.org/ligeros/clinicatorrealba/internal/model"
	"codeberg.org/ligeros/clinicatorrealba/internal/store"
	"codeberg.org/ligeros/clinicatorrealba/views/layouts"
	"codeberg.org/ligeros/clinicatorrealba/views/pages/cuenta"

	"github.com/a-h/templ"
)

// Patients can cancel or reschedule only up to this long before the cita.
const minNotice = 24 * time.Hour

// How far ahead online booking is allowed.
const maxAdvance = 90 * 24 * time.Hour

type Handler struct {
	store      *store.Store
	dl         dentalink.API
	mailer     Mailer
	baseURL    string
	secure     bool // https deployment: enables Secure cookies + __Host- prefix
	emailLimit *rateLimiter
	ipLimit    *rateLimiter
}

func NewHandler(st *store.Store, dl dentalink.API, mailer Mailer, baseURL string) *Handler {
	return &Handler{
		store:      st,
		dl:         dl,
		mailer:     mailer,
		baseURL:    baseURL,
		secure:     strings.HasPrefix(baseURL, "https://"),
		emailLimit: newRateLimiter(3, 15*time.Minute),
		ipLimit:    newRateLimiter(10, 15*time.Minute),
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /cuenta/login", func(w http.ResponseWriter, r *http.Request) {
		h.renderLogin(w, r, "")
	})
	mux.HandleFunc("POST /cuenta/login", h.handleLoginSubmit)
	mux.HandleFunc("GET /cuenta/verificar", h.handleVerify)
	mux.HandleFunc("POST /cuenta/logout", h.requireAuth(h.handleLogout))

	mux.HandleFunc("GET /cuenta", h.requireAuth(h.handleDashboard))
	mux.HandleFunc("GET /cuenta/calendario", h.requireAuth(h.handleCalendario))
	mux.HandleFunc("GET /cuenta/perfil", h.requireAuth(h.handlePerfilForm))
	mux.HandleFunc("POST /cuenta/perfil", h.requireAuth(h.handlePerfilSubmit))
	mux.HandleFunc("GET /cuenta/reservar", h.requireAuth(h.handleReservar))
	mux.HandleFunc("GET /cuenta/reservar/horas", h.requireAuth(h.handleHoras))
	mux.HandleFunc("POST /cuenta/reservar/confirmar", h.requireAuth(h.handleConfirmar))
	mux.HandleFunc("POST /cuenta/reservar/crear", h.requireAuth(h.handleCrear))
	mux.HandleFunc("GET /cuenta/citas/cancelar", h.requireAuth(h.handleCancelarForm))
	mux.HandleFunc("POST /cuenta/citas/cancelar", h.requireAuth(h.handleCancelar))
}

// --- estados: ids are clinic-specific, resolve by name at runtime ---

func (h *Handler) estadoIDs() (reserva, cancelada int, err error) {
	estados, err := h.dl.Estados()
	if err != nil {
		return 0, 0, err
	}
	for _, e := range estados {
		n := strings.ToLower(e.Nombre)
		if cancelada == 0 && (strings.Contains(n, "anul") || strings.Contains(n, "cancel")) {
			cancelada = e.ID
		}
		if reserva == 0 && strings.Contains(n, "no confirmada") {
			reserva = e.ID
		}
	}
	if reserva == 0 {
		for _, e := range estados {
			if e.ID != cancelada && e.Habilitado == 1 {
				reserva = e.ID
				break
			}
		}
	}
	if reserva == 0 || cancelada == 0 {
		return 0, 0, fmt.Errorf("portal: could not resolve estados (reserva=%d cancelada=%d)", reserva, cancelada)
	}
	return reserva, cancelada, nil
}

// --- rendering ---

func (h *Handler) render(w http.ResponseWriter, r *http.Request, page templ.Component, title string) {
	html := layouts.BaseLayout(page, model.PageMeta{
		Title:       title + " | Clínica Dental Torrealba",
		Description: "Portal de pacientes de Clínica Dental Torrealba.",
		Canonical:   h.baseURL + r.URL.Path,
	})
	html.Render(r.Context(), w)
}

func (h *Handler) renderLogin(w http.ResponseWriter, r *http.Request, errMsg string) {
	h.render(w, r, cuenta.LoginPage(model.LoginData{Error: errMsg}), "Mi cuenta")
}

func (h *Handler) renderCheckEmail(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, cuenta.CheckEmailPage(), "Revisa tu correo")
}

// --- dashboard / calendar ---

var meses = [...]string{"enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}
var dias = [...]string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}

func fechaHuman(f string) string {
	t, err := time.Parse("2006-01-02", f)
	if err != nil {
		return f
	}
	return fmt.Sprintf("%s %02d de %s", dias[t.Weekday()], t.Day(), meses[t.Month()-1])
}

// monthParam parses ?mes=YYYY-MM, defaulting to the current month.
func monthParam(r *http.Request, now time.Time) time.Time {
	if m := r.URL.Query().Get("mes"); m != "" {
		if t, err := time.Parse("2006-01", m); err == nil {
			return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.Local)
		}
	}
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
}

func (h *Handler) handleDashboard(w http.ResponseWriter, r *http.Request) {
	au := userFrom(r.Context())
	now := time.Now()
	monthStart := monthParam(r, now)
	monthEnd := monthStart.AddDate(0, 1, -1)

	data := model.DashboardData{
		Email:        au.User.Email,
		CSRF:         au.CSRF,
		NeedsProfile: !au.User.IDPaciente.Valid,
		Flash:        flashMessage(r.URL.Query().Get("ok")),
	}

	var citas []dentalink.Cita
	if au.User.IDPaciente.Valid {
		desde := monthStart
		if now.Before(desde) {
			desde = now
		}
		hasta := monthEnd
		if h6 := now.AddDate(0, 6, 0); h6.After(hasta) {
			hasta = h6
		}
		var err error
		citas, err = h.dl.CitasByPaciente(int(au.User.IDPaciente.Int64),
			desde.Format("2006-01-02"), hasta.Format("2006-01-02"))
		if err != nil {
			log.Printf("portal: citas paciente %d: %v", au.User.IDPaciente.Int64, err)
		}
	}

	_, cancelada, estErr := h.estadoIDs()
	if estErr != nil {
		log.Printf("portal: %v", estErr)
	}

	byDay := map[string][]model.CitaView{}
	for _, c := range citas {
		cv := citaView(c, cancelada, now)
		byDay[c.Fecha] = append(byDay[c.Fecha], cv)
		if c.Fecha >= now.Format("2006-01-02") && (estErr != nil || c.IDEstado != cancelada) {
			data.Upcoming = append(data.Upcoming, cv)
		}
	}

	data.Calendar = calendarData(monthStart, now, byDay)
	h.render(w, r, cuenta.DashboardPage(data), "Mi cuenta")
}

// handleCalendario returns only the calendar section markup, fetched by the
// dashboard's month-nav script to swap months without a full page reload.
func (h *Handler) handleCalendario(w http.ResponseWriter, r *http.Request) {
	au := userFrom(r.Context())
	now := time.Now()
	monthStart := monthParam(r, now)
	monthEnd := monthStart.AddDate(0, 1, -1)

	byDay := map[string][]model.CitaView{}
	if au.User.IDPaciente.Valid {
		citas, err := h.dl.CitasByPaciente(int(au.User.IDPaciente.Int64),
			monthStart.Format("2006-01-02"), monthEnd.Format("2006-01-02"))
		if err != nil {
			log.Printf("portal: citas paciente %d: %v", au.User.IDPaciente.Int64, err)
		}
		for _, c := range citas {
			byDay[c.Fecha] = append(byDay[c.Fecha], citaView(c, 0, now))
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	cuenta.CalendarSection(calendarData(monthStart, now, byDay)).Render(r.Context(), w)
}

func calendarData(monthStart, now time.Time, byDay map[string][]model.CitaView) model.CalendarData {
	return model.CalendarData{
		MonthLabel: fmt.Sprintf("%s %d", meses[monthStart.Month()-1], monthStart.Year()),
		PrevMonth:  monthStart.AddDate(0, -1, 0).Format("2006-01"),
		NextMonth:  monthStart.AddDate(0, 1, 0).Format("2006-01"),
		Weeks:      buildCalendar(monthStart, now, byDay),
	}
}

func flashMessage(code string) string {
	switch code {
	case "reservada":
		return "Tu cita fue reservada. Te esperamos."
	case "reprogramada":
		return "Tu cita fue reprogramada."
	case "cancelada":
		return "Tu cita fue cancelada."
	case "perfil":
		return "Tus datos fueron guardados."
	}
	return ""
}

func citaView(c dentalink.Cita, canceladaID int, now time.Time) model.CitaView {
	start, _ := time.ParseInLocation("2006-01-02 15:04", c.Fecha+" "+c.HoraInicio, time.Local)
	return model.CitaView{
		ID:         c.ID,
		Fecha:      c.Fecha,
		FechaHuman: fechaHuman(c.Fecha),
		Hora:       c.HoraInicio,
		Duracion:   c.Duracion,
		Dentista:   c.NombreDentista,
		Estado:     c.Estado,
		CanModify:  canceladaID != 0 && c.IDEstado != canceladaID && start.Sub(now) > minNotice,
	}
}

// buildCalendar returns a Monday-first month grid.
func buildCalendar(monthStart, now time.Time, byDay map[string][]model.CitaView) [][]model.CalendarDay {
	offset := (int(monthStart.Weekday()) + 6) % 7 // days shown from the previous month
	cur := monthStart.AddDate(0, 0, -offset)
	today := now.Format("2006-01-02")
	var weeks [][]model.CalendarDay
	for {
		var week []model.CalendarDay
		for range 7 {
			key := cur.Format("2006-01-02")
			week = append(week, model.CalendarDay{
				Day:     cur.Day(),
				InMonth: cur.Month() == monthStart.Month(),
				Today:   key == today,
				Citas:   byDay[key],
			})
			cur = cur.AddDate(0, 0, 1)
		}
		weeks = append(weeks, week)
		if cur.Month() != monthStart.Month() || len(weeks) > 6 {
			break
		}
	}
	return weeks
}

// --- perfil (create Dentalink patient for accounts with no match) ---

func (h *Handler) handlePerfilForm(w http.ResponseWriter, r *http.Request) {
	au := userFrom(r.Context())
	if au.User.IDPaciente.Valid {
		http.Redirect(w, r, "/cuenta", http.StatusSeeOther)
		return
	}
	h.render(w, r, cuenta.PerfilPage(model.PerfilData{Email: au.User.Email, CSRF: au.CSRF}), "Completa tus datos")
}

func (h *Handler) handlePerfilSubmit(w http.ResponseWriter, r *http.Request) {
	au := userFrom(r.Context())
	if au.User.IDPaciente.Valid {
		http.Redirect(w, r, "/cuenta", http.StatusSeeOther)
		return
	}
	np := dentalink.NewPaciente{
		Nombre:    strings.TrimSpace(r.FormValue("nombre")),
		Apellidos: strings.TrimSpace(r.FormValue("apellidos")),
		Rut:       strings.TrimSpace(r.FormValue("rut")),
		Celular:   strings.TrimSpace(r.FormValue("celular")),
		Email:     au.User.Email,
	}
	if np.Nombre == "" || np.Apellidos == "" || np.Rut == "" {
		h.render(w, r, cuenta.PerfilPage(model.PerfilData{
			Email: au.User.Email, CSRF: au.CSRF, Error: "Nombre, apellidos y RUT son obligatorios.",
		}), "Completa tus datos")
		return
	}
	pac, err := h.dl.CreatePaciente(np)
	if err != nil {
		log.Printf("portal: create paciente: %v", err)
		h.render(w, r, cuenta.PerfilPage(model.PerfilData{
			Email: au.User.Email, CSRF: au.CSRF, Error: "No pudimos guardar tus datos. Verifica el RUT e intenta de nuevo.",
		}), "Completa tus datos")
		return
	}
	if err := h.store.LinkPaciente(au.User.ID, pac.ID); err != nil {
		log.Printf("portal: link paciente: %v", err)
	}
	http.Redirect(w, r, "/cuenta?ok=perfil", http.StatusSeeOther)
}

// --- booking flow ---

func (h *Handler) catalogOptions() ([]model.SucursalOption, []model.DentistaOption, error) {
	sucs, err := h.dl.Sucursales()
	if err != nil {
		return nil, nil, err
	}
	dents, err := h.dl.Dentistas()
	if err != nil {
		return nil, nil, err
	}
	var so []model.SucursalOption
	for _, s := range sucs {
		if s.Habilitado == 1 {
			so = append(so, model.SucursalOption{ID: s.ID, Nombre: s.Nombre, Direccion: s.Direccion})
		}
	}
	var do []model.DentistaOption
	for _, d := range dents {
		if d.Habilitado == 1 && d.AgendaOnline == 1 {
			do = append(do, model.DentistaOption{ID: d.ID, Nombre: d.NombreCompleto(), Especialidad: d.Especialidad})
		}
	}
	return so, do, nil
}

// handleReservar: step 1 — pick sucursal, servicio, dentista (optional), day.
// With ?cita= the same form starts a reschedule.
func (h *Handler) handleReservar(w http.ResponseWriter, r *http.Request) {
	au := userFrom(r.Context())
	if !au.User.IDPaciente.Valid {
		http.Redirect(w, r, "/cuenta/perfil", http.StatusSeeOther)
		return
	}
	idCita, err := h.ownedCitaParam(r, au)
	if err != nil {
		http.Redirect(w, r, "/cuenta", http.StatusSeeOther)
		return
	}
	so, do, err := h.catalogOptions()
	if err != nil {
		log.Printf("portal: catalog: %v", err)
		http.Error(w, "error consultando la agenda", http.StatusBadGateway)
		return
	}
	now := time.Now()
	h.render(w, r, cuenta.ReservarPage(model.ReservarData{
		CSRF:       au.CSRF,
		Servicios:  model.Servicios(),
		Sucursales: so,
		Dentistas:  do,
		MinFecha:   now.Format("2006-01-02"),
		MaxFecha:   now.Add(maxAdvance).Format("2006-01-02"),
		IDCita:     idCita,
	}), "Reservar hora")
}

// ownedCitaParam validates the optional ?cita=/form cita id belongs to the user.
func (h *Handler) ownedCitaParam(r *http.Request, au *authedUser) (int, error) {
	raw := r.FormValue("cita")
	if raw == "" {
		raw = r.URL.Query().Get("cita")
	}
	if raw == "" || raw == "0" {
		return 0, nil
	}
	id, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}
	c, err := h.dl.GetCita(id)
	if err != nil {
		return 0, err
	}
	if !au.User.IDPaciente.Valid || c.IDPaciente != int(au.User.IDPaciente.Int64) {
		return 0, fmt.Errorf("cita %d does not belong to user %d", id, au.User.ID)
	}
	return id, nil
}

type bookingParams struct {
	servicio model.Servicio
	sucursal model.SucursalOption
	dentista int
	fecha    string
	idCita   int
}

func (h *Handler) bookingParams(r *http.Request, au *authedUser) (*bookingParams, error) {
	sv, ok := model.ServicioBySlug(r.FormValue("servicio"))
	if !ok {
		return nil, fmt.Errorf("servicio inválido")
	}
	idSucursal, err := strconv.Atoi(r.FormValue("sucursal"))
	if err != nil {
		return nil, err
	}
	so, _, err := h.catalogOptions()
	if err != nil {
		return nil, err
	}
	var suc *model.SucursalOption
	for _, s := range so {
		if s.ID == idSucursal {
			suc = &s
			break
		}
	}
	if suc == nil {
		return nil, fmt.Errorf("sucursal inválida")
	}
	dentista, _ := strconv.Atoi(r.FormValue("dentista"))
	fecha := r.FormValue("fecha")
	t, err := time.ParseInLocation("2006-01-02", fecha, time.Local)
	if err != nil {
		return nil, fmt.Errorf("fecha inválida")
	}
	today := time.Now().Truncate(24 * time.Hour)
	if t.Before(today) || t.After(time.Now().Add(maxAdvance)) {
		return nil, fmt.Errorf("fecha fuera de rango")
	}
	idCita, err := h.ownedCitaParam(r, au)
	if err != nil {
		return nil, err
	}
	return &bookingParams{servicio: sv, sucursal: *suc, dentista: dentista, fecha: fecha, idCita: idCita}, nil
}

// handleHoras: step 2 — free slots for the chosen day via GET /agendas.
func (h *Handler) handleHoras(w http.ResponseWriter, r *http.Request) {
	au := userFrom(r.Context())
	bp, err := h.bookingParams(r, au)
	if err != nil {
		http.Redirect(w, r, "/cuenta/reservar", http.StatusSeeOther)
		return
	}
	h.renderHoras(w, r, au, bp, "")
}

func (h *Handler) renderHoras(w http.ResponseWriter, r *http.Request, au *authedUser, bp *bookingParams, errMsg string) {
	slots, err := h.dl.Agendas(bp.sucursal.ID, bp.fecha, bp.servicio.Duracion, bp.dentista)
	if err != nil {
		log.Printf("portal: agendas: %v", err)
		http.Error(w, "error consultando la agenda", http.StatusBadGateway)
		return
	}
	day, _ := time.Parse("2006-01-02", bp.fecha)
	data := model.SlotsData{
		CSRF:       au.CSRF,
		Servicio:   bp.servicio,
		Sucursal:   bp.sucursal,
		Fecha:      bp.fecha,
		FechaHuman: fechaHuman(bp.fecha),
		PrevDia:    day.AddDate(0, 0, -1).Format("2006-01-02"),
		NextDia:    day.AddDate(0, 0, 1).Format("2006-01-02"),
		IDDentista: bp.dentista,
		IDCita:     bp.idCita,
		Error:      errMsg,
	}
	cutoff := time.Now().Add(30 * time.Minute)
	for _, s := range slots {
		start, err := time.ParseInLocation("2006-01-02 15:04", s.Fecha+" "+s.HoraInicio, time.Local)
		if err != nil || start.Before(cutoff) {
			continue
		}
		data.Slots = append(data.Slots, model.SlotView{
			Hora: s.HoraInicio, HoraFin: s.HoraFin,
			Dentista: s.NombreDentista, IDDentista: s.IDDentista,
		})
	}
	h.render(w, r, cuenta.SlotsPage(data), "Horas disponibles")
}

// handleConfirmar: step 3 — summary before creating/moving the cita.
func (h *Handler) handleConfirmar(w http.ResponseWriter, r *http.Request) {
	au := userFrom(r.Context())
	bp, err := h.bookingParams(r, au)
	if err != nil {
		http.Redirect(w, r, "/cuenta/reservar", http.StatusSeeOther)
		return
	}
	hora := r.FormValue("hora")
	idDentista, _ := strconv.Atoi(r.FormValue("id_dentista"))
	nombreDentista := r.FormValue("nombre_dentista")
	if hora == "" || idDentista == 0 {
		http.Redirect(w, r, "/cuenta/reservar", http.StatusSeeOther)
		return
	}
	h.render(w, r, cuenta.ConfirmarPage(model.ConfirmarData{
		CSRF:       au.CSRF,
		Servicio:   bp.servicio,
		Sucursal:   bp.sucursal,
		Fecha:      bp.fecha,
		FechaHuman: fechaHuman(bp.fecha),
		Hora:       hora,
		Dentista:   nombreDentista,
		IDDentista: idDentista,
		IDCita:     bp.idCita,
	}), "Confirmar reserva")
}

// handleCrear: create the cita (or move it, when reprogramming).
func (h *Handler) handleCrear(w http.ResponseWriter, r *http.Request) {
	au := userFrom(r.Context())
	bp, err := h.bookingParams(r, au)
	if err != nil {
		http.Redirect(w, r, "/cuenta/reservar", http.StatusSeeOther)
		return
	}
	hora := r.FormValue("hora")
	idDentista, _ := strconv.Atoi(r.FormValue("id_dentista"))
	if hora == "" || idDentista == 0 {
		http.Redirect(w, r, "/cuenta/reservar", http.StatusSeeOther)
		return
	}

	if bp.idCita != 0 {
		if err := h.dl.ChangeDate(bp.idCita, bp.fecha, hora); err != nil {
			log.Printf("portal: changeDate cita %d: %v", bp.idCita, err)
			h.renderHoras(w, r, au, bp, "Esa hora ya no está disponible. Elige otra.")
			return
		}
		http.Redirect(w, r, "/cuenta?ok=reprogramada", http.StatusSeeOther)
		return
	}

	reserva, _, err := h.estadoIDs()
	if err != nil {
		log.Printf("portal: %v", err)
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	_, err = h.dl.CreateCita(dentalink.NewCita{
		IDPaciente: int(au.User.IDPaciente.Int64),
		IDDentista: idDentista,
		IDSucursal: bp.sucursal.ID,
		IDEstado:   reserva,
		Fecha:      bp.fecha,
		HoraInicio: hora,
		Duracion:   bp.servicio.Duracion,
		Comentario: "Reserva online: " + bp.servicio.Nombre,
	})
	if err != nil {
		log.Printf("portal: create cita: %v", err)
		h.renderHoras(w, r, au, bp, "Esa hora ya no está disponible. Elige otra.")
		return
	}
	http.Redirect(w, r, "/cuenta?ok=reservada", http.StatusSeeOther)
}

// --- cancel ---

func (h *Handler) handleCancelarForm(w http.ResponseWriter, r *http.Request) {
	au := userFrom(r.Context())
	idCita, err := h.ownedCitaParam(r, au)
	if err != nil || idCita == 0 {
		http.Redirect(w, r, "/cuenta", http.StatusSeeOther)
		return
	}
	c, err := h.dl.GetCita(idCita)
	if err != nil {
		http.Redirect(w, r, "/cuenta", http.StatusSeeOther)
		return
	}
	_, cancelada, err := h.estadoIDs()
	if err != nil {
		log.Printf("portal: %v", err)
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	cv := citaView(*c, cancelada, time.Now())
	if !cv.CanModify {
		http.Redirect(w, r, "/cuenta", http.StatusSeeOther)
		return
	}
	h.render(w, r, cuenta.CancelarPage(model.CancelarData{CSRF: au.CSRF, Cita: cv}), "Cancelar cita")
}

func (h *Handler) handleCancelar(w http.ResponseWriter, r *http.Request) {
	au := userFrom(r.Context())
	idCita, err := h.ownedCitaParam(r, au)
	if err != nil || idCita == 0 {
		http.Redirect(w, r, "/cuenta", http.StatusSeeOther)
		return
	}
	c, err := h.dl.GetCita(idCita)
	if err != nil {
		http.Redirect(w, r, "/cuenta", http.StatusSeeOther)
		return
	}
	_, cancelada, err := h.estadoIDs()
	if err != nil {
		log.Printf("portal: %v", err)
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	if !citaView(*c, cancelada, time.Now()).CanModify {
		http.Redirect(w, r, "/cuenta", http.StatusSeeOther)
		return
	}
	if err := h.dl.UpdateCitaEstado(idCita, cancelada); err != nil {
		log.Printf("portal: cancel cita %d: %v", idCita, err)
		http.Error(w, "no pudimos cancelar la cita", http.StatusBadGateway)
		return
	}
	http.Redirect(w, r, "/cuenta?ok=cancelada", http.StatusSeeOther)
}
