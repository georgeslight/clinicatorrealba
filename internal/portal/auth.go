package portal

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"codeberg.org/ligeros/clinicatorrealba/internal/store"
)

const (
	loginTokenTTL = 15 * time.Minute
	sessionTTL    = 30 * 24 * time.Hour
)

// cookieName: __Host- prefix requires the Secure attribute, which plain-http
// local dev can't satisfy — fall back to a plain name there.
func (h *Handler) cookieName() string {
	if h.secure {
		return "__Host-session"
	}
	return "session"
}

type ctxKey int

const userKey ctxKey = 0

func randomToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// --- rate limiting: fixed window per key, protects the mail sender ---

type rateLimiter struct {
	mu    sync.Mutex
	hits  map[string][]time.Time
	max   int
	inWin time.Duration
}

func newRateLimiter(max int, window time.Duration) *rateLimiter {
	return &rateLimiter{hits: map[string][]time.Time{}, max: max, inWin: window}
}

func (r *rateLimiter) allow(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	kept := r.hits[key][:0]
	for _, t := range r.hits[key] {
		if now.Sub(t) < r.inWin {
			kept = append(kept, t)
		}
	}
	if len(kept) >= r.max {
		r.hits[key] = kept
		return false
	}
	r.hits[key] = append(kept, now)
	return true
}

func clientIP(r *http.Request) string {
	if fwd := r.Header.Get("Fly-Client-IP"); fwd != "" {
		return fwd
	}
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		return strings.TrimSpace(strings.Split(fwd, ",")[0])
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}

// --- handlers ---

// handleLoginSubmit: POST /cuenta/login — always answers "check your email"
// to avoid account enumeration.
func (h *Handler) handleLoginSubmit(w http.ResponseWriter, r *http.Request) {
	email := strings.TrimSpace(strings.ToLower(r.FormValue("email")))
	if !validateEmail(email) {
		h.renderLogin(w, r, "Ingresa un correo válido.")
		return
	}
	if !h.emailLimit.allow(email) || !h.ipLimit.allow(clientIP(r)) {
		// Still show the neutral page; the mail just isn't sent again.
		h.renderCheckEmail(w, r)
		return
	}
	token := randomToken()
	if err := h.store.CreateLoginToken(token, email, loginTokenTTL); err != nil {
		log.Printf("portal: create login token: %v", err)
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	link := h.baseURL + "/cuenta/verificar?token=" + token
	if err := h.mailer.SendLoginLink(email, link); err != nil {
		log.Printf("portal: send mail to %s: %v", email, err)
	}
	h.renderCheckEmail(w, r)
}

// handleVerify: GET /cuenta/verificar?token= — consumes the magic link,
// creates the user on first login, and starts a session.
func (h *Handler) handleVerify(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Redirect(w, r, "/cuenta/login", http.StatusSeeOther)
		return
	}
	email, err := h.store.ConsumeLoginToken(token)
	if err != nil {
		h.renderLogin(w, r, "El enlace expiró o ya fue usado. Solicita uno nuevo.")
		return
	}
	user, err := h.store.UpsertUserByEmail(email)
	if err != nil {
		log.Printf("portal: upsert user: %v", err)
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	sid := randomToken()
	if err := h.store.CreateSession(sid, user.ID, randomToken(), sessionTTL); err != nil {
		log.Printf("portal: create session: %v", err)
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     h.cookieName(),
		Value:    sid,
		Path:     "/",
		MaxAge:   int(sessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   h.secure,
		SameSite: http.SameSiteLaxMode,
	})
	// Try to link the Dentalink patient record by verified email.
	if !user.IDPaciente.Valid {
		h.tryLinkPaciente(user)
	}
	http.Redirect(w, r, "/cuenta", http.StatusSeeOther)
}

func (h *Handler) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(h.cookieName()); err == nil {
		h.store.DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name: h.cookieName(), Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: h.secure, SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// tryLinkPaciente links the account to an existing Dentalink patient with the
// same (verified) email. Multiple matches: prefer enabled, newest id.
func (h *Handler) tryLinkPaciente(user *store.User) {
	pacs, err := h.dl.FindPacientesByEmail(user.Email)
	if err != nil {
		log.Printf("portal: find paciente %s: %v", user.Email, err)
		return
	}
	best := -1
	for _, p := range pacs {
		if p.Habilitado == 1 && p.ID > best {
			best = p.ID
		}
	}
	if best == -1 {
		return
	}
	if len(pacs) > 1 {
		log.Printf("portal: %d pacientes match email %s, linked id %d — review manually", len(pacs), user.Email, best)
	}
	if err := h.store.LinkPaciente(user.ID, best); err != nil {
		log.Printf("portal: link paciente: %v", err)
		return
	}
	user.IDPaciente.Valid = true
	user.IDPaciente.Int64 = int64(best)
}

// --- middleware ---

type authedUser struct {
	User *store.User
	CSRF string
}

func userFrom(ctx context.Context) *authedUser {
	u, _ := ctx.Value(userKey).(*authedUser)
	return u
}

// requireAuth loads the session or redirects to login.
func (h *Handler) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(h.cookieName())
		if err != nil {
			http.Redirect(w, r, "/cuenta/login", http.StatusSeeOther)
			return
		}
		sess, err := h.store.SessionByID(c.Value)
		if err != nil {
			http.Redirect(w, r, "/cuenta/login", http.StatusSeeOther)
			return
		}
		user, err := h.store.UserByID(sess.UserID)
		if err != nil {
			http.Redirect(w, r, "/cuenta/login", http.StatusSeeOther)
			return
		}
		if r.Method == http.MethodPost && r.FormValue("csrf") != sess.CSRF {
			http.Error(w, "solicitud inválida", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		ctx := context.WithValue(r.Context(), userKey, &authedUser{User: user, CSRF: sess.CSRF})
		next(w, r.WithContext(ctx))
	}
}
