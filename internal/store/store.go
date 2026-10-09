package store

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("store: not found")

type User struct {
	ID         int64
	Email      string
	IDPaciente sql.NullInt64
	CreatedAt  time.Time
}

type Store struct {
	db *sql.DB
}

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	email       TEXT NOT NULL UNIQUE COLLATE NOCASE,
	id_paciente INTEGER,
	created_at  TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE TABLE IF NOT EXISTS login_tokens (
	token_hash TEXT PRIMARY KEY,
	email      TEXT NOT NULL COLLATE NOCASE,
	expires_at TEXT NOT NULL,
	used_at    TEXT
);
CREATE TABLE IF NOT EXISTS sessions (
	id_hash    TEXT PRIMARY KEY,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	csrf       TEXT NOT NULL,
	expires_at TEXT NOT NULL,
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX IF NOT EXISTS idx_sessions_user ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_tokens_expiry ON login_tokens(expires_at);
`

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)")
	if err != nil {
		return nil, err
	}
	// SQLite allows a single writer; avoid SQLITE_BUSY under concurrent handlers.
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func hash(v string) string {
	h := sha256.Sum256([]byte(v))
	return hex.EncodeToString(h[:])
}

const timeFmt = "2006-01-02 15:04:05"

// --- login tokens ---

func (s *Store) CreateLoginToken(token, email string, ttl time.Duration) error {
	_, err := s.db.Exec(
		`INSERT INTO login_tokens (token_hash, email, expires_at) VALUES (?, ?, ?)`,
		hash(token), email, time.Now().UTC().Add(ttl).Format(timeFmt),
	)
	return err
}

// ConsumeLoginToken validates and single-uses a token, returning the email it was issued for.
func (s *Store) ConsumeLoginToken(token string) (string, error) {
	now := time.Now().UTC().Format(timeFmt)
	var email string
	err := s.db.QueryRow(
		`UPDATE login_tokens SET used_at = ?
		 WHERE token_hash = ? AND used_at IS NULL AND expires_at > ?
		 RETURNING email`,
		now, hash(token), now,
	).Scan(&email)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return email, err
}

// --- users ---

func (s *Store) UpsertUserByEmail(email string) (*User, error) {
	_, err := s.db.Exec(`INSERT INTO users (email) VALUES (?) ON CONFLICT(email) DO NOTHING`, email)
	if err != nil {
		return nil, err
	}
	return s.userBy(`email = ?`, email)
}

func (s *Store) UserByID(id int64) (*User, error) {
	return s.userBy(`id = ?`, id)
}

func (s *Store) userBy(where string, arg any) (*User, error) {
	u := &User{}
	var created string
	err := s.db.QueryRow(
		`SELECT id, email, id_paciente, created_at FROM users WHERE `+where, arg,
	).Scan(&u.ID, &u.Email, &u.IDPaciente, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	u.CreatedAt, _ = time.Parse(timeFmt, created)
	return u, nil
}

func (s *Store) LinkPaciente(userID int64, idPaciente int) error {
	_, err := s.db.Exec(`UPDATE users SET id_paciente = ? WHERE id = ?`, idPaciente, userID)
	return err
}

// --- sessions ---

func (s *Store) CreateSession(sessionID string, userID int64, csrf string, ttl time.Duration) error {
	_, err := s.db.Exec(
		`INSERT INTO sessions (id_hash, user_id, csrf, expires_at) VALUES (?, ?, ?, ?)`,
		hash(sessionID), userID, csrf, time.Now().UTC().Add(ttl).Format(timeFmt),
	)
	return err
}

type Session struct {
	UserID int64
	CSRF   string
}

func (s *Store) SessionByID(sessionID string) (*Session, error) {
	sess := &Session{}
	err := s.db.QueryRow(
		`SELECT user_id, csrf FROM sessions WHERE id_hash = ? AND expires_at > ?`,
		hash(sessionID), time.Now().UTC().Format(timeFmt),
	).Scan(&sess.UserID, &sess.CSRF)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return sess, nil
}

func (s *Store) DeleteSession(sessionID string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE id_hash = ?`, hash(sessionID))
	return err
}

// PruneExpired removes stale tokens and sessions; call periodically.
func (s *Store) PruneExpired() {
	now := time.Now().UTC().Format(timeFmt)
	s.db.Exec(`DELETE FROM login_tokens WHERE expires_at <= ?`, now)
	s.db.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, now)
}
