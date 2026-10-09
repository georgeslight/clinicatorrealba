package portal

import (
	"context"
	"fmt"
	"net"
	"net/smtp"
	"os"
	"regexp"
	"strings"
	"time"
)

// Single place in the app that sends email, modeled on totoeventos' mail.go:
// plain SMTP with STARTTLS on port 587. Mailer knows HOW to send (server,
// credentials); callers say WHAT to send.

type Mailer interface {
	SendLoginLink(to, link string) error
}

// SMTPMailer is the "post office client" for the portal.
type SMTPMailer struct {
	host string // mail server address
	port string // always "587" (STARTTLS)
	user string // login username, usually your full email address
	pass string // password or app-specific password
	from string // the From: address that appears in sent mail
}

// NewSMTPMailer reads SMTP settings from environment variables.
//
//	SMTP_HOST     — mail server, e.g. "smtp.gmail.com"    (required)
//	SMTP_PORT     — port, default "587"                    (optional)
//	SMTP_USER     — your email login                       (required)
//	SMTP_PASS     — your password or app password          (required)
//	CONTACT_FROM  — From: address, defaults to SMTP_USER   (optional)
//
// Call once at startup. On error the server still starts; the portal just
// falls back to the stdout mailer (dev) so login links land in the log.
func NewSMTPMailer() (*SMTPMailer, error) {
	m := &SMTPMailer{
		host: os.Getenv("SMTP_HOST"),
		port: envOr("SMTP_PORT", "587"), // 587 = STARTTLS: connect plain, upgrade to TLS mid-conversation
		user: os.Getenv("SMTP_USER"),
		pass: os.Getenv("SMTP_PASS"),
	}
	m.from = envOr("CONTACT_FROM", m.user)
	if m.host == "" || m.user == "" || m.pass == "" {
		return nil, fmt.Errorf("set SMTP_HOST, SMTP_USER, SMTP_PASS")
	}
	return m, nil
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func (m *SMTPMailer) SendLoginLink(to, link string) error {
	body := "Hola,\r\n\r\n" +
		"Usa este enlace para acceder a tu cuenta de Clínica Dental Torrealba:\r\n\r\n" +
		link + "\r\n\r\n" +
		"El enlace es válido por 15 minutos y solo puede usarse una vez.\r\n" +
		"Si no solicitaste este correo, puedes ignorarlo.\r\n"
	msg := m.buildMessage(to, "Tu enlace de acceso — Clínica Dental Torrealba", body)
	auth := smtp.PlainAuth("", m.user, m.pass, m.host)
	addr := net.JoinHostPort(m.host, m.port)
	if err := smtp.SendMail(addr, auth, m.from, []string{to}, msg); err != nil {
		return fmt.Errorf("smtp send: %w", err)
	}
	return nil
}

// buildMessage assembles the raw email: headers ("Name: Value\r\n"), a blank
// line, then the body. \r\n is required by the SMTP spec — plain \n is wrong.
func (m *SMTPMailer) buildMessage(to, subject, body string) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\n", m.from)
	fmt.Fprintf(&b, "To: %s\r\n", noCRLF(to))
	fmt.Fprintf(&b, "Subject: %s\r\n", noCRLF(subject))
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
	b.WriteString("\r\n")
	b.WriteString(body)
	b.WriteString("\r\n")
	return []byte(b.String())
}

// noCRLF strips \r and \n from visitor-controlled values before they land in
// a header. "Ana\r\nBcc: spam@list.com" as a value would otherwise become a
// real Bcc header and turn the login form into a spam relay.
func noCRLF(s string) string {
	return strings.NewReplacer("\r", "", "\n", "").Replace(s)
}

// emailRegex is the WHATWG HTML5 email pattern (what browsers use for
// input type="email"), with the final * changed to + so the domain must
// contain at least one dot.
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)+$`)

// validateEmail checks shape first (regex), then that the domain can
// actually receive mail (DNS lookup, ~10-300ms).
func validateEmail(address string) bool {
	if !emailRegex.MatchString(address) {
		return false
	}
	domain := address[strings.LastIndex(address, "@")+1:]
	return domainAcceptsMail(domain)
}

// domainAcceptsMail reports whether domain is set up to receive email.
func domainAcceptsMail(domain string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var r net.Resolver
	if mx, err := r.LookupMX(ctx, domain); err == nil && len(mx) > 0 {
		return true
	}
	ips, err := r.LookupIP(ctx, "ip", domain)
	return err == nil && len(ips) > 0
}

// StdoutMailer prints the link instead of emailing — local dev only.
type StdoutMailer struct{}

func (StdoutMailer) SendLoginLink(to, link string) error {
	fmt.Printf("\n=== LOGIN LINK for %s ===\n%s\n=========================\n\n", to, link)
	return nil
}
