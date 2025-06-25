package handlers

import (
	"net/http"
	"os"
	"path/filepath"
	"social/backend/pkg/models"
	"social/backend/pkg/db"

	"strings"
)

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}

	// Get the session token from the Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No session token found", http.StatusUnauthorized)
		return
	}

	// Remove 'Bearer ' prefix from the token
	token := strings.TrimPrefix(authHeader, "Bearer ")

	// Delete the session from the database
	err := models.DeleteSessionByToken(token, db.DB)
	if err != nil {
		http.Error(w, "Failed to log out", http.StatusInternalServerError)
		return
	}

	// Successfully logged out
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Logged out successfully"))
}

func SpaHandler(w http.ResponseWriter, r *http.Request) {
	// Get the absolute path to your dist directory
	distDir := filepath.Join("frontend", "Vue", "vue-project", "dist")
	indexFile := filepath.Join(distDir, "index.html")

	// Check if the requested path corresponds to a file in the dist directory
	if _, err := os.Stat(filepath.Join(distDir, r.URL.Path)); os.IsNotExist(err) {
		// If the file doesn't exist, serve index.html
		http.ServeFile(w, r, indexFile)
		return
	}

	// If the file exists, serve it directly
	http.FileServer(http.Dir(distDir)).ServeHTTP(w, r)
}
