package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// r.Host is attacker-controlled. Before this was closed, any Host with
// X-Forwarded-Proto: http produced a redirect to that host.
func TestCanonicalHostMatchesOnlyTheApex(t *testing.T) {
	cases := map[string]bool{
		"clinicatorrealba.cl":      true,
		"clinicatorrealba.cl:443":  true,
		"www.clinicatorrealba.cl":  false,
		"clinicatorrealba.fly.dev": false,
		"evil.example":             false,
		"evil.example:8080":        false,
		"":                         false,
		"[::1]:8080":               false,
	}
	for host, want := range cases {
		if got := isCanonicalHost(host); got != want {
			t.Errorf("isCanonicalHost(%q) = %t, want %t", host, got, want)
		}
	}
}

func TestCanonicalRedirectSendsEveryOtherOriginToTheApex(t *testing.T) {
	cases := []struct {
		name, url, proto string
	}{
		{"http on the apex", "http://clinicatorrealba.cl/servicios/ortodoncia", "http"},
		{"spoofed host", "http://evil.example/servicios/ortodoncia", "http"},
		{"www", "https://www.clinicatorrealba.cl/servicios/ortodoncia", "https"},
		{"fly.dev", "https://clinicatorrealba.fly.dev/servicios/ortodoncia", "https"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := serveThroughCanonicalRedirect(t, c.url, c.proto)
			if rec.Code != http.StatusMovedPermanently {
				t.Fatalf("status = %d, want 301", rec.Code)
			}
			if got := rec.Header().Get("Location"); got != "https://clinicatorrealba.cl/servicios/ortodoncia" {
				t.Errorf("Location = %q, want https://clinicatorrealba.cl/servicios/ortodoncia", got)
			}
		})
	}
}

func TestCanonicalRedirectLeavesTheApexAlone(t *testing.T) {
	rec := serveThroughCanonicalRedirect(t, "https://clinicatorrealba.cl/servicios/ortodoncia", "https")
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

// Redirecting loopback would send local dev to production.
func TestLocalDevIsNeverRedirected(t *testing.T) {
	for _, url := range []string{
		"http://localhost:3000/",
		"http://127.0.0.1:3000/servicios/ortodoncia",
		"http://[::1]:3000/",
	} {
		if rec := serveThroughCanonicalRedirect(t, url, ""); rec.Code != http.StatusOK {
			t.Errorf("%s: status = %d, want 200", url, rec.Code)
		}
	}
}

// The edge always sets X-Forwarded-Proto, so loopback still redirects there.
func TestLoopbackThroughTheProxyStillRedirects(t *testing.T) {
	rec := serveThroughCanonicalRedirect(t, "https://localhost:3000/", "https")
	if rec.Code != http.StatusMovedPermanently {
		t.Errorf("status = %d, want 301", rec.Code)
	}
}

// Fly's checker speaks plain HTTP on the internal host, so /health cannot 301.
func TestHealthCheckIsNeverRedirected(t *testing.T) {
	rec := serveThroughCanonicalRedirect(t, "http://clinicatorrealba.fly.dev/health", "http")
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

func serveThroughCanonicalRedirect(t *testing.T, url, proto string) *httptest.ResponseRecorder {
	t.Helper()
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	req := httptest.NewRequest(http.MethodGet, url, nil)
	if proto != "" {
		req.Header.Set("X-Forwarded-Proto", proto)
	}
	rec := httptest.NewRecorder()
	canonicalRedirect(next).ServeHTTP(rec, req)
	return rec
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
