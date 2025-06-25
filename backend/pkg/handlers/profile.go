package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"path/filepath"
	"social/backend/pkg/db"
	"social/backend/pkg/models"
	"strings"
	"time"
)

// profile.go
func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}

	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	userID, err := ValidateSession(token)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	var user struct {
		ID        int    `json:"id"`
		Email     string `json:"email"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Nickname  string `json:"nickname"`
		Avatar    string `json:"avatar"`
	}

	err = db.DB.QueryRow(`
        SELECT id, email, first_name, last_name, nickname, avatar
        FROM users WHERE id = ?`, userID).Scan(
		&user.ID, &user.Email, &user.FirstName, &user.LastName, &user.Nickname, &user.Avatar)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	if user.Avatar == "" {
		user.Avatar = "/backend/pkg/db/Img/Avatars/default_avatar.jpg"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func OtherProfileHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}

	// Get token from Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}

	// Remove "Bearer " prefix
	token := strings.TrimPrefix(authHeader, "Bearer ")

	// Verify session token
	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Get nickname from query parameter
	nickname := r.URL.Query().Get("nickname")
	if nickname == "" {
		http.Error(w, "Nickname is required", http.StatusBadRequest)
		return
	}

	// Fetch the current user's profile to check if it's private or public
	var currentUser User
	err = db.DB.QueryRow(`
        SELECT email, first_name, last_name, date_of_birth, 
               nickname, about, avatar, is_private
        FROM users WHERE id = ?`, userID).Scan(
		&currentUser.Email, &currentUser.FirstName, &currentUser.LastName,
		&currentUser.DateOfBirth, &currentUser.Nickname, &currentUser.About, &currentUser.Avatar, &currentUser.IsPrivate)
	if err != nil {
		http.Error(w, "Current user not found", http.StatusNotFound)
		return
	}

	// Fetch the other user's profile by nickname
	var user User
	err = db.DB.QueryRow(`
        SELECT id, email, first_name, last_name, date_of_birth, 
               nickname, about, avatar, is_private
        FROM users WHERE nickname = ?`, nickname).Scan(
		&user.ID, &user.Email, &user.FirstName, &user.LastName,
		&user.DateOfBirth, &user.Nickname, &user.About, &user.Avatar, &user.IsPrivate)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// If the user profile is private, return limited information unless it's the logged-in user
	if user.IsPrivate && currentUser.Nickname != user.Nickname {
		// user.Email = ""
		// user.FirstName = ""
		// user.LastName = ""
		// user.DateOfBirth = ""
		// user.About = ""
	}

	// Set avatar path
	if user.Avatar == "" {
		user.Avatar = "/backend/pkg/db/Img/default_avatar.jpg"
	} else {
		user.Avatar = "/backend/pkg/db/Img/Avatars/" + filepath.Base(user.Avatar)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func UpdatePrivacyHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)

	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		log.Println("❌ Invalid HTTP method")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Println("⚡ Privacy update handler triggered")

	// Validate session
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	userID, err := ValidateSession(token)
	if err != nil {
		log.Println("❌ Invalid session:", err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	log.Println("✅ Session validated. User ID:", userID)

	// ✅ Correct way to parse multipart/form-data
	err = r.ParseMultipartForm(10 << 20) // 10 MB max memory
	if err != nil {
		log.Println("❌ Failed to parse multipart form:", err)
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	isPrivateStr := r.FormValue("isPrivate")
	log.Println("📥 Received isPrivate =", isPrivateStr)

	// Validate the input
	if isPrivateStr != "Public" && isPrivateStr != "Private" {
		log.Println("❌ Invalid isPrivate value received:", isPrivateStr)
		http.Error(w, "Invalid isPrivate value", http.StatusBadRequest)
		return
	}

	privateBool := (isPrivateStr == "Private")
	log.Println("🔁 Converted to boolean:", privateBool)

	// Update the database
	result, err := db.DB.Exec("UPDATE users SET is_private = ? WHERE id = ?", privateBool, userID)
	if err != nil {
		log.Println("❌ DB update failed:", err)
		http.Error(w, "Failed to update privacy", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	log.Println("✅ DB updated. Rows affected:", rowsAffected)

	// Optional: confirm update
	var currentVal bool
	err = db.DB.QueryRow("SELECT is_private FROM users WHERE id = ?", userID).Scan(&currentVal)
	if err != nil {
		log.Println("❌ Failed to confirm saved privacy:", err)
	} else {
		log.Println("📌 Confirmed saved is_private =", currentVal)
	}

	// Respond to client
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func GetNewestUsersHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}

	// Get token from Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}

	// Remove "Bearer " prefix
	token := strings.TrimPrefix(authHeader, "Bearer ")

	// Verify session token
	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Query for the 4 most recent users excluding the current logged-in user
	rows, err := db.DB.Query(`
		SELECT id, nickname, email, avatar, created_at 
		FROM users
		WHERE id != ?  -- Exclude the current user
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		http.Error(w, "Error fetching newest users", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []struct {
		ID        int    `json:"id"`
		Nickname  string `json:"nickname"`
		Email     string `json:"email"`
		Avatar    string `json:"avatar"`
		CreatedAt string `json:"created_at"`
	}

	// Parse the rows into the users slice
	for rows.Next() {
		var user struct {
			ID        int    `json:"id"`
			Nickname  string `json:"nickname"`
			Email     string `json:"email"`
			Avatar    string `json:"avatar"`
			CreatedAt string `json:"created_at"`
		}
		if err := rows.Scan(&user.ID, &user.Nickname, &user.Email, &user.Avatar, &user.CreatedAt); err != nil {
			http.Error(w, "Error scanning user data", http.StatusInternalServerError)
			return
		}
		// Append user to the list
		users = append(users, user)
	}

	// Return the users as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

type User struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Password    string `json:"password"`
	DateOfBirth string `json:"date_of_birth"`
	Avatar      string `json:"avatar"`
	Nickname    string `json:"nickname"`
	About       string `json:"about"`
	IsPrivate   bool   `json:"is_private"`
}

func GetLoggedInUserID(r *http.Request) (int, error) {
	// Example: extract user ID from context set by your JWT middleware
	userIDValue := r.Context().Value("userID")
	if userIDValue == nil {
		return 0, errors.New("user not authenticated")
	}

	userID, ok := userIDValue.(int)
	if !ok {
		return 0, errors.New("invalid user ID")
	}

	return userID, nil
}

type FollowRequest struct {
	FollowedID int `json:"followed_id"`
}

// func FollowUser(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")

// 	// Get the logged-in user ID (e.g. from JWT middleware/session)
// 	loggedInUserID, err := GetLoggedInUserID(r)
// 	if err != nil {
// 		http.Error(w, "Unauthorized", http.StatusUnauthorized)
// 		return
// 	}

// 	// Decode the JSON body to get followed_id
// 	var req FollowRequest
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		http.Error(w, "Invalid request body", http.StatusBadRequest)
// 		return
// 	}

// 	followedUserID := req.FollowedID

// 	// Prevent following yourself
// 	if loggedInUserID == followedUserID {
// 		http.Error(w, "You cannot follow yourself", http.StatusBadRequest)
// 		return
// 	}

// 	// Check if already following
// 	var count int
// 	err = db.QueryRow("SELECT COUNT(*) FROM followers WHERE follower_id = ? AND followed_id = ?", loggedInUserID, followedUserID).Scan(&count)
// 	if err != nil {
// 		http.Error(w, "Error checking follow status", http.StatusInternalServerError)
// 		return
// 	}

// 	if count > 0 {
// 		// Already following, so unfollow
// 		_, err = db.Exec("DELETE FROM followers WHERE follower_id = ? AND followed_id = ?", loggedInUserID, followedUserID)
// 		if err != nil {
// 			http.Error(w, "Error unfollowing user", http.StatusInternalServerError)
// 			return
// 		}
// 		jsonResponse(w, "Unfollowed successfully", http.StatusOK)
// 	} else {
// 		// Not following yet, insert new record with status 'accepted'
// 		_, err = db.Exec("INSERT INTO followers (follower_id, followed_id, status) VALUES (?, ?, 'accepted')", loggedInUserID, followedUserID)
// 		if err != nil {
// 			http.Error(w, "Error following user", http.StatusInternalServerError)
// 			return
// 		}
// 		jsonResponse(w, "Followed successfully", http.StatusOK)
// 	}
// }
