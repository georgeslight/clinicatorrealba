package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// r.Host is attacker-controlled. Before this was closed, any Host with
// X-Forwarded-Proto: http produced a redirect to that host.
func TestRedirectHostNeverReflectsUnknownHosts(t *testing.T) {
	cases := map[string]string{
		"clinicatorrealba.cl":      "clinicatorrealba.cl",
		"clinicatorrealba.cl:443":  "clinicatorrealba.cl",
		"clinicatorrealba.fly.dev": "clinicatorrealba.fly.dev",
		"evil.example":             "clinicatorrealba.cl",
		"evil.example:8080":        "clinicatorrealba.cl",
		"":                         "clinicatorrealba.cl",
		"[::1]:8080":               "clinicatorrealba.cl",
	}
	for host, want := range cases {
		if got := redirectHost(host); got != want {
			t.Errorf("redirectHost(%q) = %q, want %q", host, got, want)
		}
	}
}

func TestHTTPSRedirectIgnoresSpoofedHost(t *testing.T) {
	var location string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	handler := httpsRedirect(next)

	req := httptest.NewRequest(http.MethodGet, "http://evil.example/servicios/ortodoncia", nil)
	req.Header.Set("X-Forwarded-Proto", "http")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusMovedPermanently {
		t.Fatalf("status = %d, want 301", rec.Code)
	}
	location = rec.Header().Get("Location")
	if !strings.HasPrefix(location, "https://clinicatorrealba.cl/") {
		t.Errorf("Location = %q, want https://clinicatorrealba.cl/...", location)
	}
}

func TestSecurityHeadersSetCSP(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	rec := httptest.NewRecorder()
	securityHeaders(next).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	csp := rec.Header().Get("Content-Security-Policy")
	if csp == "" {
		t.Fatal("no Content-Security-Policy header")
	}
	for _, want := range []string{
		"default-src 'self'",
		"script-src 'self' 'unsafe-eval'",
		"frame-src https://www.google.com",
		"frame-ancestors 'self'",
		"object-src 'none'",
	} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP missing %q: %s", want, csp)
		}
	}
	if strings.Contains(csp, "script-src 'self' 'unsafe-inline'") {
		t.Error("script-src must not allow 'unsafe-inline'")
	}
}
