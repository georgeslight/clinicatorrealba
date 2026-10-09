package dentalink

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const baseURL = "https://api.dentalink.healthatom.com/api/v1"

type Client struct {
	token string
	http  *http.Client
}

func NewClient(token string) *Client {
	return &Client{
		token: token,
		http:  &http.Client{Timeout: 15 * time.Second},
	}
}

// APIError carries the raw Dentalink response; the docs don't specify an
// error schema, so we keep the body for logging/diagnosis.
type APIError struct {
	Status int
	Body   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("dentalink: status %d: %s", e.Status, e.Body)
}

func (c *Client) do(method, path string, query url.Values, body any, out any) error {
	u := baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, u, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Token "+c.token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &APIError{Status: resp.StatusCode, Body: string(raw)}
	}
	if out != nil {
		return json.Unmarshal(raw, out)
	}
	return nil
}

// getPaged follows links.next cursors, appending each page's data into items.
func getPaged[T any](c *Client, path string, query url.Values) ([]T, error) {
	type page struct {
		Data  []T `json:"data"`
		Links struct {
			Next string `json:"next"`
		} `json:"links"`
	}
	var items []T
	u := path
	q := query
	for range 20 { // hard cap; portal queries should never exceed this
		var p page
		if err := c.do(http.MethodGet, u, q, nil, &p); err != nil {
			return nil, err
		}
		items = append(items, p.Data...)
		if p.Links.Next == "" {
			return items, nil
		}
		next, err := url.Parse(p.Links.Next)
		if err != nil {
			return nil, err
		}
		u = next.Path[len("/api/v1"):]
		q = next.Query()
	}
	return items, nil
}

// qFilter builds the q={"col":{"op":"val"}} filter parameter.
func qFilter(filters map[string]map[string]string) url.Values {
	b, _ := json.Marshal(filters)
	v := url.Values{}
	v.Set("q", string(b))
	return v
}

func (c *Client) FindPacientesByEmail(email string) ([]Paciente, error) {
	return getPaged[Paciente](c, "/pacientes", qFilter(map[string]map[string]string{
		"email": {"eq": email},
	}))
}

func (c *Client) CreatePaciente(p NewPaciente) (*Paciente, error) {
	var resp struct {
		Data Paciente `json:"data"`
	}
	if err := c.do(http.MethodPost, "/pacientes", nil, p, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (c *Client) CitasByPaciente(idPaciente int, desde, hasta string) ([]Cita, error) {
	q := qFilter(map[string]map[string]string{
		"fecha": {"gte": desde, "lte": hasta},
	})
	q.Set("sort", "fecha:asc")
	return getPaged[Cita](c, "/pacientes/"+strconv.Itoa(idPaciente)+"/citas", q)
}

func (c *Client) GetCita(id int) (*Cita, error) {
	var resp struct {
		Data Cita `json:"data"`
	}
	if err := c.do(http.MethodGet, "/citas/"+strconv.Itoa(id), nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (c *Client) Agendas(idSucursal int, fecha string, duracion int, idDentista int) ([]Slot, error) {
	q := url.Values{}
	q.Set("id_sucursal", strconv.Itoa(idSucursal))
	q.Set("fecha", fecha)
	q.Set("duracion", strconv.Itoa(duracion))
	if idDentista > 0 {
		q.Set("id_dentista", strconv.Itoa(idDentista))
	}
	slots, err := getPaged[Slot](c, "/agendas", q)
	if err != nil {
		return nil, err
	}
	for i := range slots {
		slots[i].Fecha = normalizeFecha(slots[i].Fecha)
	}
	return slots, nil
}

// normalizeFecha converts the DD/MM/YYYY used by /agendas to YYYY-MM-DD.
func normalizeFecha(f string) string {
	if t, err := time.Parse("02/01/2006", f); err == nil {
		return t.Format("2006-01-02")
	}
	return f
}

func (c *Client) CreateCita(nc NewCita) (*Cita, error) {
	var resp struct {
		Data Cita `json:"data"`
	}
	if err := c.do(http.MethodPost, "/citas", nil, nc, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (c *Client) ChangeDate(idCita int, fecha, hora string) error {
	body := map[string]any{
		"id_cita":     idCita,
		"nueva_fecha": fecha,
		"nueva_hora":  hora,
	}
	return c.do(http.MethodPost, "/citas/changeDate", nil, body, nil)
}

func (c *Client) UpdateCitaEstado(idCita, idEstado int) error {
	return c.do(http.MethodPut, "/citas/"+strconv.Itoa(idCita), nil, map[string]int{"id_estado": idEstado}, nil)
}

func (c *Client) Dentistas() ([]Dentista, error) {
	return getPaged[Dentista](c, "/dentistas", qFilter(map[string]map[string]string{
		"habilitado": {"eq": "1"},
	}))
}

func (c *Client) Estados() ([]Estado, error) {
	return getPaged[Estado](c, "/citas/estados", nil)
}

func (c *Client) Sucursales() ([]Sucursal, error) {
	return getPaged[Sucursal](c, "/sucursales", nil)
}
