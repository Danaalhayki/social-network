package models

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
)

type Session struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Token     string    `json:"token"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// CreateSession creates a new session and sets the cookie
func CreateSession(w http.ResponseWriter, r *http.Request, db *sql.DB, userID int) (string, error) {
	// Delete all existing sessions for this user
	stmt, err := db.Prepare("DELETE FROM Sessions WHERE user_id = ?")
	if err != nil {
		return "", fmt.Errorf("error preparing delete statement: %v", err)
	}
	defer stmt.Close()
	_, err = stmt.Exec(userID)
	if err != nil {
		return "", fmt.Errorf("error executing delete statement: %v", err)
	}

	expiresAt := time.Now().Add(2 * time.Hour)
	sessionToken := uuid.New().String()

	stmt, err = db.Prepare("INSERT INTO Sessions (user_id, token, created_at, expires_at) VALUES (?, ?, ?, ?)")
	if err != nil {
		return "", fmt.Errorf("error preparing insert statement: %v", err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(userID, sessionToken, time.Now(), expiresAt)
	if err != nil {
		return "", fmt.Errorf("error executing insert statement: %v", err)
	}

	cookie := http.Cookie{
		Name:     "session_token",
		Value:    sessionToken,
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   false,
		Path:     "/",
	}
	http.SetCookie(w, &cookie)

	return sessionToken, nil
}

// GetSession retrieves the session from the cookie
func GetSession(r *http.Request, db *sql.DB) (*Session, error) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		if err == http.ErrNoCookie {
			return nil, fmt.Errorf("no session token found")
		}
		return nil, err
	}

	sessionToken := cookie.Value
	var s Session

	err = db.QueryRow("SELECT id, user_id, token, created_at, expires_at FROM Sessions WHERE token = ?", sessionToken).Scan(
		&s.ID, &s.UserID, &s.Token, &s.CreatedAt, &s.ExpiresAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("session not found")
		}
		return nil, fmt.Errorf("error querying session: %v", err)
	}

	if s.ExpiresAt.Before(time.Now()) {
		return nil, fmt.Errorf("session expired")
	}

	return &s, nil
}

// DeleteSession removes session and clears the cookie
func DeleteSession(w http.ResponseWriter, r *http.Request, db *sql.DB) error {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		if err == http.ErrNoCookie {
			return fmt.Errorf("no session token found")
		}
		return err
	}

	sessionToken := cookie.Value
	stmt, err := db.Prepare("DELETE FROM Sessions WHERE token = ?")
	if err != nil {
		return err
	}
	defer stmt.Close()
	_, err = stmt.Exec(sessionToken)
	if err != nil {
		return err
	}

	cookie = &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Path:     "/",
	}
	http.SetCookie(w, cookie)

	return nil
}

// DeleteSessionByToken manually deletes session by token
func DeleteSessionByToken(token string, db *sql.DB) error {
	_, err := db.Exec("DELETE FROM Sessions WHERE token = ?", token)
	return err
}

// ValidateSession checks if session is valid
func ValidateSession(w http.ResponseWriter, r *http.Request, db *sql.DB) (*Session, error) {
	session, err := GetSession(r, db)
	if err != nil {
		if err.Error() == "session expired" {
			DeleteSession(w, r, db)
		}
		http.Redirect(w, r, "/signin", http.StatusSeeOther)
		return nil, err
	}
	return session, nil
}

// DeleteExpiredSessions removes all expired sessions
func DeleteExpiredSessions(db *sql.DB) error {
	_, err := db.Exec("DELETE FROM Sessions WHERE expires_at < ?", time.Now())
	return err
}

// VerifySession returns userID from bearer token
func VerifySession(r *http.Request, db *sql.DB) (int, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return 0, errors.New("missing session token")
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	var userID int

	err := db.QueryRow("SELECT user_id FROM Sessions WHERE token = ? AND expires_at > CURRENT_TIMESTAMP", token).Scan(&userID)
	if err != nil {
		return 0, err
	}
	return userID, nil
}

// VerifySessionAndRedirect returns userID or redirects to login
func VerifySessionAndRedirect(w http.ResponseWriter, r *http.Request, db *sql.DB) (int, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return 0, errors.New("missing session token")
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	var userID int

	err := db.QueryRow("SELECT user_id FROM Sessions WHERE token = ? AND expires_at > CURRENT_TIMESTAMP", token).Scan(&userID)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return 0, errors.New("invalid or expired session")
	}
	return userID, nil
}

// SessionActive for WebSocket-based chat sessions
func SessionActive(r *http.Request, db *sql.DB) (int, error) {
	cookie, err := r.Cookie("session_token")
	fmt.Println(cookie)
	if err != nil {
		return 0, err
	}

	var userID int
	err = db.QueryRow("SELECT user_id FROM Sessions WHERE token = ? AND expires_at > CURRENT_TIMESTAMP", cookie.Value).Scan(&userID)
	if err != nil {
		return 0, err
	}
	return userID, nil
}
