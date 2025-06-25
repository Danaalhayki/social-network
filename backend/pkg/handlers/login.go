package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"social/backend/pkg/db"
	"social/backend/pkg/models"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}

	var credentials struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	var storedPassword string
	var userID int
	err := db.DB.QueryRow("SELECT id, password FROM users WHERE nickname = ?", credentials.Username).Scan(&userID, &storedPassword)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Invalid username or password", http.StatusUnauthorized)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if !models.CheckPasswordHash(credentials.Password, storedPassword) {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	// Use the CreateSession function to ensure only one session per user
	sessionToken, err := models.CreateSession(w, r, db.DB, userID)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":       "Login successful",
		"userId":        userID,
		"session_token": sessionToken,
	})
}
