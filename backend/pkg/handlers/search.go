package handlers

import (
	"encoding/json"
	"net/http"
	"social/backend/pkg/db"
	"social/backend/pkg/models"
	"strings"
)

// SearchUsersHandler handles user search requests
func SearchUsersHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}

	// Only allow GET requests
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get and validate session token
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	userID, err := ValidateSession(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get search query from URL parameter
	query := r.URL.Query().Get("q")
	if query == "" {
		// Return empty results for empty query
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]db.UserSearchResult{})
		return
	}

	// Trim whitespace and check minimum length
	query = strings.TrimSpace(query)
	if len(query) < 1 {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]db.UserSearchResult{})
		return
	}

	// Limit query length to prevent abuse
	if len(query) > 100 {
		http.Error(w, "Search query too long", http.StatusBadRequest)
		return
	}

	// Perform the search
	users, err := db.SearchUsers(query, userID)
	if err != nil {
		// Log the error for debugging but don't expose details to client
		// log.Printf("Search error: %v", err)
		http.Error(w, "Search temporarily unavailable", http.StatusInternalServerError)
		return
	}

	// Ensure we never return nil
	if users == nil {
		users = []db.UserSearchResult{}
	}

	// Return the results
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
