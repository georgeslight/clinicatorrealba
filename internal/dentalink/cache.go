package dentalink

import (
	"sync"
	"time"
)

// Cached wraps an API and caches the slow-changing catalogs (dentistas,
// estados, sucursales) for ttl, mirroring the reviews cache in cmd/main.go.
type Cached struct {
	API
	ttl time.Duration

	mu          sync.Mutex
	dentistas   []Dentista
	dentistasAt time.Time
	estados     []Estado
	estadosAt   time.Time
	sucursales  []Sucursal
	sucursAt    time.Time
}

func NewCached(api API, ttl time.Duration) *Cached {
	return &Cached{API: api, ttl: ttl}
}

func (c *Cached) Dentistas() ([]Dentista, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Since(c.dentistasAt) < c.ttl && c.dentistas != nil {
		return c.dentistas, nil
	}
	d, err := c.API.Dentistas()
	if err != nil {
		return nil, err
	}
	c.dentistas, c.dentistasAt = d, time.Now()
	return d, nil
}

func (c *Cached) Estados() ([]Estado, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Since(c.estadosAt) < c.ttl && c.estados != nil {
		return c.estados, nil
	}
	e, err := c.API.Estados()
	if err != nil {
		return nil, err
	}
	c.estados, c.estadosAt = e, time.Now()
	return e, nil
}

func (c *Cached) Sucursales() ([]Sucursal, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Since(c.sucursAt) < c.ttl && c.sucursales != nil {
		return c.sucursales, nil
	}
	s, err := c.API.Sucursales()
	if err != nil {
		return nil, err
	}
	c.sucursales, c.sucursAt = s, time.Now()
	return s, nil
}
