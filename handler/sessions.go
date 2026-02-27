package handler

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/http"
	"time"
)

const CookieName = "sid"

type User struct {
	ID       int64
	Username string
	Email    string
	FullName string
	Role     string
}

func newSessionID() (string, error) {
	b := make([]byte, 32) // 64 hex chars
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func CreateSession(w http.ResponseWriter, db *sql.DB, userID int64) error {
	sid, err := newSessionID()
	if err != nil {
		return err
	}

	expires := time.Now().Add(7 * 24 * time.Hour)

	_, err = db.Exec(
		`INSERT INTO sessions (session_id, user_id, expires_at) VALUES (?, ?, ?)`,
		sid, userID, expires,
	)
	if err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    sid,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		// Secure: true, // включишь, когда будет HTTPS
		MaxAge: 7 * 24 * 3600,
	})

	return nil
}

func GetUserFromRequest(r *http.Request, db *sql.DB) (*User, error) {
	c, err := r.Cookie(CookieName)
	if err != nil || c.Value == "" {
		return nil, nil
	}

	var u User
	err = db.QueryRow(`
		SELECT u.id, u.username, u.email, u.full_name, u.role
		FROM sessions s
		JOIN new_table u ON u.id = s.user_id
		WHERE s.session_id = ?
		  AND (s.expires_at IS NULL OR s.expires_at > NOW())
		LIMIT 1
	`, c.Value).Scan(&u.ID, &u.Username, &u.Email, &u.FullName, &u.Role)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &u, nil
}

func Logout(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	c, err := r.Cookie(CookieName)
	if err == nil && c.Value != "" {
		_, _ = db.Exec(`DELETE FROM sessions WHERE session_id = ?`, c.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}
