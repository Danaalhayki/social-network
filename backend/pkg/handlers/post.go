package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"social/backend/pkg/db"
	models "social/backend/pkg/models"
	"strconv"
	"strings"
	"time"
)

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == "OPTIONS" {
		return
	}

	// Validate session
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	userID, err := ValidateSession(token)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	// Parse form data
	err = r.ParseMultipartForm(32 << 20) // 32 MB max
	if err != nil {
		http.Error(w, "Unable to parse form data", http.StatusBadRequest)
		return
	}

	// Validate required fields
	content := r.FormValue("content")
	privacy := r.FormValue("privacy")
	if content == "" {
		http.Error(w, "Post content is required", http.StatusBadRequest)
		return
	}
	if !contains([]string{"public", "followers_only", "private"}, privacy) {
		http.Error(w, "Invalid privacy setting", http.StatusBadRequest)
		return
	}

	// Get user nickname for filename
	var nickname string
	err = db.DB.QueryRow("SELECT nickname FROM users WHERE id = ?", userID).Scan(&nickname)
	if err != nil {
		http.Error(w, "Failed to get user info", http.StatusInternalServerError)
		return
	}

	// Start transaction
	tx, err := db.DB.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// First create the post to get the postID
	result, err := tx.Exec(`
        INSERT INTO posts (user_id, content, privacy, created_at)
        VALUES (?, ?, ?, ?)`,
		userID, content, privacy, time.Now())
	if err != nil {
		tx.Rollback()
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	postID, err := result.LastInsertId()
	if err != nil {
		tx.Rollback()
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Handle file uploads
	var imagePath, gifPath string
	if file, header, err := r.FormFile("image"); err == nil {
		defer file.Close()
		imagePath, err = saveUploadedFile(file, header, int(postID), nickname)
		if err != nil {
			tx.Rollback()
			log.Println("Error saving image:", err)
			http.Error(w, "Error saving image", http.StatusInternalServerError)
			return
		}

		// Update post with image path
		_, err = tx.Exec("UPDATE posts SET image = ? WHERE id = ?", imagePath, postID)
		if err != nil {
			tx.Rollback()
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
	}

	if file, header, err := r.FormFile("gif"); err == nil {
		defer file.Close()
		gifPath, err = saveUploadedFile(file, header, int(postID), nickname)
		if err != nil {
			tx.Rollback()
			log.Println("Error saving GIF:", err)
			http.Error(w, "Error saving GIF", http.StatusInternalServerError)
			return
		}

		// Update post with gif path
		_, err = tx.Exec("UPDATE posts SET gif = ? WHERE id = ?", gifPath, postID)
		if err != nil {
			tx.Rollback()
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
	}

	// Handle private post visibility
	if privacy == "private" {
		followersJSON := r.FormValue("followers")
		var followerIDs []int

		if followersJSON != "" {
			if err := json.Unmarshal([]byte(followersJSON), &followerIDs); err != nil {
				tx.Rollback()
				http.Error(w, "Invalid followers data", http.StatusBadRequest)
				return
			}

			// Insert visibility records for each selected follower
			for _, fid := range followerIDs {
				_, err := tx.Exec(`
                    INSERT INTO post_visibility (post_id, user_id)
                    VALUES (?, ?)`, postID, fid)
				if err != nil {
					tx.Rollback()
					log.Printf("Error setting post visibility: %v", err)
					http.Error(w, "Database error", http.StatusInternalServerError)
					return
				}
			}
		}
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Return success
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"postId":  postID,
		"message": "Post created successfully",
	})
}

func saveUploadedFile(file multipart.File, header *multipart.FileHeader, postID int, userNickname string) (string, error) {
	// Define the upload directory relative to your project
	uploadDir := filepath.Join("backend", "pkg", "db", "Img", "PostMedia")

	// Create absolute path
	absUploadDir, err := filepath.Abs(uploadDir)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute path: %v", err)
	}

	// Create directory if it doesn't exist with proper permissions
	if err := os.MkdirAll(absUploadDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create upload directory: %v", err)
	}

	// Get file extension
	ext := filepath.Ext(header.Filename)

	// Generate filename: postid_user.nickname_originalname
	originalName := strings.TrimSuffix(filepath.Base(header.Filename), ext)
	safeNickname := strings.ReplaceAll(userNickname, " ", "_")
	newFilename := fmt.Sprintf("%d_%s_%s%s", postID, safeNickname, originalName, ext)
	filePath := filepath.Join(absUploadDir, newFilename)

	// Debug: Print the paths we're using
	log.Printf("Attempting to save file to: %s", filePath)

	// Create the file
	out, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %v", err)
	}
	defer out.Close()

	// Copy the file content
	if _, err = io.Copy(out, file); err != nil {
		return "", fmt.Errorf("failed to save file: %v", err)
	}

	// Verify the file was actually created
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return "", fmt.Errorf("file was not created: %v", err)
	}

	log.Printf("Successfully saved file to: %s", filePath)

	// Return relative path for database storage
	return filepath.Join("/backend/pkg/db/Img/PostMedia", newFilename), nil
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func ValidateSession(token string) (int, error) {
	if token == "" {
		return 0, fmt.Errorf("no token provided")
	}

	var userID int
	var expiresAt time.Time

	// Add debug logging
	log.Printf("Validating token: %s", token)

	err := db.DB.QueryRow(`
        SELECT user_id, expires_at FROM sessions 
        WHERE token = ? AND datetime(expires_at) > datetime('now')`,
		token).Scan(&userID, &expiresAt)

	if err != nil {
		if err == sql.ErrNoRows {
			// Check if token exists at all
			var exists bool
			db.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM sessions WHERE token = ?)", token).Scan(&exists)
			log.Printf("Token exists in DB: %v", exists)

			return 0, fmt.Errorf("invalid or expired session token")
		}
		log.Printf("Database error during validation: %v", err)
		return 0, fmt.Errorf("database error: %v", err)
	}

	log.Printf("Valid session for user ID: %d", userID)
	return userID, nil
}

func PostFollowersListHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == "OPTIONS" {
		return
	}

	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	userID, err := ValidateSession(token)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	status := r.URL.Query().Get("status")
	if status == "" {
		status = "accepted"
	}

	rows, err := db.DB.Query(`
        SELECT u.id, u.first_name, u.last_name, u.nickname
        FROM followers f
        JOIN users u ON f.follower_id = u.id
        WHERE f.followed_id = ? AND f.status = ?`, userID, status)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Follower struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Nickname string `json:"nickname"`
	}
	var followers []Follower

	for rows.Next() {
		var id int
		var firstName, lastName, nickname string
		if err := rows.Scan(&id, &firstName, &lastName, &nickname); err != nil {
			continue
		}
		followers = append(followers, Follower{
			ID:       id,
			Name:     fmt.Sprintf("%s %s", firstName, lastName),
			Nickname: nickname,
		})
	}

	// Ensure we always return an array, even if empty
	if followers == nil {
		followers = []Follower{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(followers)
}

func cleanupSessions() {
	for {
		_, err := db.DB.Exec("DELETE FROM sessions WHERE expires_at < CURRENT_TIMESTAMP")
		if err != nil {
			log.Printf("Session cleanup error: %v", err)
		}
		time.Sleep(1 * time.Hour) // Run hourly
	}
}

// debug.go
func DebugSessionHandler(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")

	var session struct {
		UserID    int
		ExpiresAt string
		Exists    bool
	}

	err := db.DB.QueryRow(`
        SELECT user_id, expires_at 
        FROM sessions WHERE token = ?`, token).Scan(&session.UserID, &session.ExpiresAt)

	session.Exists = err == nil

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(session)
}

func DebugTablesHandler(w http.ResponseWriter, r *http.Request) {
	type TableInfo struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}
	var tables []TableInfo

	rows, err := db.DB.Query(`
        SELECT name FROM sqlite_master 
        WHERE type='table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			continue
		}
		var count int
		db.DB.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s", name)).Scan(&count)
		tables = append(tables, TableInfo{Name: name, Count: count})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tables)
}

func PostProfileHandler(w http.ResponseWriter, r *http.Request) {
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

	token := strings.TrimPrefix(authHeader, "Bearer ")

	// Verify session token
	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Fetch user profile
	var user models.User
	err = db.DB.QueryRow(` 
        SELECT id, email, firstname as first_name, lastname as last_name, 
               username as nickname, is_online
        FROM users WHERE id = ?`, userID).Scan(
		&user.ID, &user.Email, &user.Firstname, &user.Lastname,
		&user.Username, &user.IsOnline)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Set avatar path
	avatar := "/backend/pkg/db/Img/Avatars/default_avatar.jpg"

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":         user.ID,
		"email":      user.Email,
		"first_name": user.Firstname, // Match frontend expectation
		"last_name":  user.Lastname,  // Match frontend expectation
		"nickname":   user.Username,
		"avatar":     avatar,
		"is_online":  user.IsOnline,
	})
}

func GetPostsHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == "OPTIONS" {
		return
	}

	// Add request logging
	log.Printf("GetPostsHandler - Method: %s, Headers: %v", r.Method, r.Header)

	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	log.Printf("Token received: %s", token)

	currentUserID, err := ValidateSession(token)
	if err != nil {
		log.Printf("Session validation failed: %v", err)
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	log.Printf("Current user ID: %d", currentUserID)

	// Query to get all visible posts
	query := `
        SELECT 
            p.id, 
            p.user_id, 
            u.nickname,
            u.first_name,
            u.last_name,
            COALESCE(u.avatar, '/backend/pkg/db/Img/Avatars/default_avatar.jpg') as avatar,
            p.content, 
            p.image, 
            p.gif, 
            p.created_at,
            p.privacy
        FROM posts p
        JOIN users u ON p.user_id = u.id
        WHERE p.privacy = 'public'
           OR (p.privacy = 'followers_only' AND EXISTS (
               SELECT 1 FROM followers 
               WHERE followed_id = p.user_id 
               AND follower_id = ? 
               AND status = 'accepted'
           ))
           OR (p.privacy = 'private' AND EXISTS (
               SELECT 1 FROM post_visibility
               WHERE post_id = p.id
               AND user_id = ?
           ))
           OR (p.user_id = ?)
        ORDER BY p.created_at DESC`

	rows, err := db.DB.Query(query, currentUserID, currentUserID, currentUserID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []map[string]interface{}
	for rows.Next() {
		var (
			id        int
			userID    int
			nickname  string
			firstName string
			lastName  string
			avatar    string
			content   string
			image     sql.NullString
			gif       sql.NullString
			createdAt time.Time
			privacy   string
		)

		err := rows.Scan(&id, &userID, &nickname, &firstName, &lastName,
			&avatar, &content, &image, &gif, &createdAt, &privacy)
		if err != nil {
			log.Printf("Row scan error: %v", err)
			continue
		}

		post := map[string]interface{}{
			"id":         id,
			"user_id":    userID,
			"nickname":   nickname,
			"first_name": firstName,
			"last_name":  lastName,
			"avatar":     avatar,
			"content":    content,
			"created_at": createdAt.Format(time.RFC3339),
			"privacy":    privacy,
		}

		if image.Valid {
			post["image"] = image.String
		}
		if gif.Valid {
			post["gif"] = gif.String
		}

		posts = append(posts, post)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Rows error: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	log.Printf("Returning %d posts", len(posts))
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(posts); err != nil {
		log.Printf("JSON encode error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// GetPostHandler handles requests for a single post
func GetPostHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == "OPTIONS" {
		return
	}

	// Validate session
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	currentUserID, err := ValidateSession(token)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	// Extract post ID from URL
	postID := strings.TrimPrefix(r.URL.Path, "/api/posts/")
	if postID == "" {
		http.Error(w, "Post ID is required", http.StatusBadRequest)
		return
	}

	// Query the database
	query := `
        SELECT 
            p.id, 
            p.user_id, 
            u.nickname,
            u.first_name,
            u.last_name,
            COALESCE(u.avatar, '/backend/pkg/db/Img/Avatars/default_avatar.jpg') as avatar,
            p.content, 
            p.image, 
            p.gif, 
            p.created_at,
            p.privacy
        FROM posts p
        JOIN users u ON p.user_id = u.id
        WHERE p.id = ? AND (
            p.privacy = 'public'
            OR (p.privacy = 'followers_only' AND EXISTS (
                SELECT 1 FROM followers 
                WHERE followed_id = p.user_id 
                AND follower_id = ? 
                AND status = 'accepted'
            ))
            OR (p.privacy = 'private' AND EXISTS (
                SELECT 1 FROM post_visibility
                WHERE post_id = p.id
                AND user_id = ?
            ))
            OR (p.user_id = ?)
        )`

	var post struct {
		ID        int
		UserID    int
		Nickname  string
		FirstName string
		LastName  string
		Avatar    string
		Content   string
		Image     sql.NullString
		Gif       sql.NullString
		CreatedAt time.Time
		Privacy   string
	}

	err = db.DB.QueryRow(query, postID, currentUserID, currentUserID, currentUserID).Scan(
		&post.ID, &post.UserID, &post.Nickname, &post.FirstName, &post.LastName,
		&post.Avatar, &post.Content, &post.Image, &post.Gif, &post.CreatedAt, &post.Privacy,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Post not found or not authorized", http.StatusNotFound)
		} else {
			log.Printf("Database error: %v", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
		}
		return
	}

	// Prepare response
	response := map[string]interface{}{
		"id":         post.ID,
		"user_id":    post.UserID,
		"nickname":   post.Nickname,
		"first_name": post.FirstName,
		"last_name":  post.LastName,
		"avatar":     post.Avatar,
		"content":    post.Content,
		"created_at": post.CreatedAt.Format(time.RFC3339),
		"privacy":    post.Privacy,
	}

	if post.Image.Valid {
		response["image"] = post.Image.String
	}
	if post.Gif.Valid {
		response["gif"] = post.Gif.String
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
// GetPostsCount returns the number of posts for a given user with detailed error handling
func GetPostsCount(userID int) (int, error) {
	// Debug: Print the incoming userID
	log.Printf("GetPostsCount called for userID: %d", userID)

	var count int

	// First verify the database connection
	if db.DB == nil {
		log.Println("Database connection is nil")
		return 0, fmt.Errorf("database connection not initialized")
	}

	// Check if the posts table exists
	var tableExists int
	err := db.DB.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='posts'").Scan(&tableExists)
	if err != nil {
		log.Printf("Error checking for posts table: %v", err)
		return 0, fmt.Errorf("error checking database schema")
	}

	if tableExists == 0 {
		log.Println("Posts table doesn't exist")
		return 0, fmt.Errorf("posts table not found")
	}

	// Get the count with explicit error handling
	err = db.DB.QueryRow(
		"SELECT COUNT(*) FROM posts WHERE user_id = ?",
		userID,
	).Scan(&count)

	if err != nil {
		log.Printf("Error counting posts for user %d: %v", userID, err)
		return 0, fmt.Errorf("database error")
	}

	log.Printf("Found %d posts for user %d", count, userID)
	return count, nil
}

func GetOtherPostsCount(userID int) (int, error) {
	// Debug: Print the incoming userID
	log.Printf("GetPostsCount called for userID: %d", userID)

	var count int

	// First verify the database connection
	if db.DB == nil {
		log.Println("Database connection is nil")
		return 0, fmt.Errorf("database connection not initialized")
	}

	// Check if the posts table exists
	var tableExists int
	err := db.DB.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='posts'").Scan(&tableExists)
	if err != nil {
		log.Printf("Error checking for posts table: %v", err)
		return 0, fmt.Errorf("error checking database schema")
	}

	if tableExists == 0 {
		log.Println("Posts table doesn't exist")
		return 0, fmt.Errorf("posts table not found")
	}

	// Get the count with explicit error handling
	err = db.DB.QueryRow(
		"SELECT COUNT(*) FROM posts WHERE user_id = ?",
		userID,
	).Scan(&count)

	if err != nil {
		log.Printf("Error counting posts for user %d: %v", userID, err)
		return 0, fmt.Errorf("database error")
	}

	log.Printf("Found %d posts for user %d", count, userID)
	return count, nil
}

// GetPostCountHandler handles the HTTP request for post counts
func GetPostCountHandler(w http.ResponseWriter, r *http.Request) {
	// Enable CORS
	models.EnableCors(&w)

	// Handle OPTIONS preflight
	if r.Method == "OPTIONS" {
		return
	}

	// Log the incoming request
	log.Printf("PostCount request from %s", r.RemoteAddr)

	// Validate session
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if token == "" {
		log.Println("Missing authorization token")
		http.Error(w, "Authorization required", http.StatusUnauthorized)
		return
	}

	userID, err := ValidateSession(token)
	if err != nil {
		log.Printf("Invalid session token: %v", err)
		http.Error(w, "Invalid session", http.StatusUnauthorized)
		return
	}

	log.Printf("Valid session for userID: %d", userID)

	// Get the post count
	count, err := GetPostsCount(userID)
	if err != nil {
		log.Printf("Error getting post count: %v", err)
		http.Error(w, "Failed to get post count", http.StatusInternalServerError)
		return
	}

	// Prepare response
	response := map[string]interface{}{
		"success": true,
		"count":   count,
		"user_id": userID,
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}

	log.Printf("Successfully returned post count (%d) for user %d", count, userID)
}

// GetUserPostsHandler gets posts for a specific user
func GetUserPostsHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == "OPTIONS" {
		return
	}

	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	currentUserID, err := ValidateSession(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	fmt.Println(currentUserID)

	// Get user_id from query params
	targetUserID := r.URL.Query().Get("user_id")
	if targetUserID == "" {
		log.Println("Error: user_id parameter is empty")
		http.Error(w, "user_id parameter is required", http.StatusBadRequest)
		return
	}

	log.Printf("Fetching posts for user_id: %s", targetUserID)

	query := `
        SELECT 
            p.id,
            p.user_id,
            p.content,
            p.image,
            p.gif,
            p.created_at,
            p.privacy,
            u.nickname,
            u.first_name,
            u.last_name,
            u.avatar
        FROM posts p
        JOIN users u ON p.user_id = u.id
        WHERE p.user_id = ?
        ORDER BY p.created_at DESC`

	rows, err := db.DB.Query(query, targetUserID)
	if err != nil {
		log.Printf("Database error: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []map[string]interface{}
	for rows.Next() {
		var (
			postID    int
			userID    int
			content   string
			image     sql.NullString
			gif       sql.NullString
			createdAt time.Time
			privacy   string
			nickname  sql.NullString
			firstName string
			lastName  string
			avatar    sql.NullString
		)

		err := rows.Scan(
			&postID, &userID, &content, &image, &gif,
			&createdAt, &privacy, &nickname, &firstName, &lastName, &avatar,
		)
		if err != nil {
			log.Printf("Row scan error: %v", err)
			continue
		}

		post := map[string]interface{}{
			"id":         postID,
			"user_id":    userID,
			"content":    content,
			"created_at": createdAt.Format(time.RFC3339),
			"privacy":    privacy,
			"first_name": firstName,
			"last_name":  lastName,
		}

		if nickname.Valid {
			post["nickname"] = nickname.String
		}
		if avatar.Valid {
			post["avatar"] = avatar.String
		}
		if image.Valid {
			post["image"] = image.String
		}
		if gif.Valid {
			post["gif"] = gif.String
		}

		posts = append(posts, post)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

func GetOtherUserPostsHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == "OPTIONS" {
		return
	}

	// Get current user ID from session
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	currentUserID, err := ValidateSession(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get target user ID
	targetUserID := r.URL.Query().Get("user_id")
	if targetUserID == "" {
		http.Error(w, "User ID required", http.StatusBadRequest)
		return
	}

	// Convert targetUserID to int for comparison
	targetUserIDInt, err := strconv.Atoi(targetUserID)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Check if current user is the target user (should see all their own posts)
	isOwner := currentUserID == targetUserIDInt

	// First check if the profile is private and if we're allowed to see it
	var isPrivate bool
	err = db.DB.QueryRow("SELECT is_private FROM users WHERE id = ?", targetUserID).Scan(&isPrivate)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Check if we're an approved follower (if profile is private)
	var isFollower bool
	if isPrivate && !isOwner {
		err = db.DB.QueryRow(`
            SELECT EXISTS(
                SELECT 1 FROM followers 
                WHERE followed_id = ? AND follower_id = ? AND status = 'accepted'
            )`, targetUserID, currentUserID).Scan(&isFollower)
		if err != nil {
			log.Printf("Error checking follower status: %v", err)
			isFollower = false
		}
	}

	// If profile is private and we're not owner/follower, return empty array
	if isPrivate && !isOwner && !isFollower {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]interface{}{})
		return
	}

	// Query to get posts with proper privacy filtering
	query := `
        SELECT 
            p.id, 
            p.user_id, 
            p.content, 
            p.image, 
            p.gif, 
            p.created_at,
            p.privacy,
            u.nickname,
            u.first_name,
            u.last_name,
            COALESCE(u.avatar, '/backend/pkg/db/Img/Avatars/default_avatar.jpg') as avatar
        FROM posts p
        JOIN users u ON p.user_id = u.id
        WHERE p.user_id = ?
        AND (
            /* Public posts are always visible */
            p.privacy = 'public'
            
            /* Show followers_only posts if current user follows target user */
            OR (p.privacy = 'followers_only' AND EXISTS (
                SELECT 1 FROM followers 
                WHERE followed_id = p.user_id 
                AND follower_id = ? 
                AND status = 'accepted'
            ))
            
            /* Show private posts if current user is explicitly allowed */
            OR (p.privacy = 'private' AND EXISTS (
                SELECT 1 FROM post_visibility
                WHERE post_id = p.id
                AND user_id = ?
            ))
            
            /* Always show all posts to the owner */
            OR (? = 1) /* isOwner placeholder */
        )
        ORDER BY p.created_at DESC`

	// Execute query with parameters
	rows, err := db.DB.Query(query,
		targetUserID,  // p.user_id = ?
		currentUserID, // follower_id = ? (for followers_only)
		currentUserID, // user_id = ? (for private posts)
		isOwner,       // isOwner condition
	)

	if err != nil {
		log.Printf("Database error: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []map[string]interface{}
	for rows.Next() {
		var (
			postID    int
			userID    int
			content   string
			image     sql.NullString
			gif       sql.NullString
			createdAt time.Time
			privacy   string
			nickname  sql.NullString
			firstName string
			lastName  string
			avatar    string
		)

		err := rows.Scan(
			&postID, &userID, &content, &image, &gif,
			&createdAt, &privacy, &nickname, &firstName, &lastName, &avatar,
		)
		if err != nil {
			log.Printf("Row scan error: %v", err)
			continue
		}

		post := map[string]interface{}{
			"id":         postID,
			"user_id":    userID,
			"content":    content,
			"created_at": createdAt.Format(time.RFC3339),
			"privacy":    privacy,
			"first_name": firstName,
			"last_name":  lastName,
			"avatar":     avatar,
		}

		if nickname.Valid {
			post["nickname"] = nickname.String
		}
		if image.Valid {
			post["image"] = image.String
		}
		if gif.Valid {
			post["gif"] = gif.String
		}

		posts = append(posts, post)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

// GetPostCountHandler gets the post count for a specific user
func GetOtherPostCountHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == "OPTIONS" {
		return
	}

	// Validate session
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	_, err := ValidateSession(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get user_id from query params
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id parameter is required", http.StatusBadRequest)
		return
	}

	// Convert to integer
	userIDInt, err := strconv.Atoi(userID)
	if err != nil {
		http.Error(w, "Invalid user_id", http.StatusBadRequest)
		return
	}

	// Get count from database
	count, err := GetPostsCount(userIDInt)
	if err != nil {
		log.Printf("Error getting post count: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"count": count})
}

// LikePostHandler handles post likes
func LikePostHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == "OPTIONS" {
		return
	}

	// Validate session
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	userID, err := ValidateSession(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse request body
	var request struct {
		PostID int `json:"post_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Check if like already exists
	var exists bool
	err = db.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM likes WHERE post_id = ? AND user_id = ?)",
		request.PostID, userID).Scan(&exists)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if exists {
		// Unlike the post
		_, err = db.DB.Exec("DELETE FROM likes WHERE post_id = ? AND user_id = ?",
			request.PostID, userID)
		if err != nil {
			http.Error(w, "Failed to unlike post", http.StatusInternalServerError)
			return
		}
	} else {
		// Like the post
		_, err = db.DB.Exec("INSERT INTO likes (post_id, user_id) VALUES (?, ?)",
			request.PostID, userID)
		if err != nil {
			http.Error(w, "Failed to like post", http.StatusInternalServerError)
			return
		}
	}

	// Get updated like count
	var likeCount int
	err = db.DB.QueryRow("SELECT COUNT(*) FROM likes WHERE post_id = ?", request.PostID).Scan(&likeCount)
	if err != nil {
		http.Error(w, "Failed to get like count", http.StatusInternalServerError)
		return
	}

	// Check if current user liked the post
	var isLiked bool
	err = db.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM likes WHERE post_id = ? AND user_id = ?)",
		request.PostID, userID).Scan(&isLiked)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":   true,
		"likeCount": likeCount,
		"isLiked":   isLiked,
	})
}

// GetPostLikesHandler gets like information for a post
func GetPostLikesHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == "OPTIONS" {
		return
	}

	// Validate session (optional - remove if you want non-logged in users to see likes)
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	userID, err := ValidateSession(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	postID := r.URL.Query().Get("post_id")
	if postID == "" {
		http.Error(w, "Post ID is required", http.StatusBadRequest)
		return
	}

	// Get like count
	var likeCount int
	err = db.DB.QueryRow("SELECT COUNT(*) FROM likes WHERE post_id = ?", postID).Scan(&likeCount)
	if err != nil {
		http.Error(w, "Failed to get like count", http.StatusInternalServerError)
		return
	}

	// Check if current user liked the post
	var isLiked bool
	err = db.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM likes WHERE post_id = ? AND user_id = ?)",
		postID, userID).Scan(&isLiked)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"likeCount": likeCount,
		"isLiked":   isLiked,
	})
}

func GetLikedPostsHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == "OPTIONS" {
		return
	}

	// Get current user ID from session
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	currentUserID, err := ValidateSession(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	log.Printf("Fetching liked posts for user %d", currentUserID)

	// Modified query to better handle visibility
	query := `
        SELECT 
            p.id, p.user_id, p.content, p.image, p.gif, 
            p.created_at, p.privacy,
            u.nickname, u.first_name, u.last_name, 
            COALESCE(u.avatar, '/backend/pkg/db/Img/Avatars/default_avatar.jpg') as avatar
        FROM likes l
        JOIN posts p ON l.post_id = p.id
        JOIN users u ON p.user_id = u.id
        LEFT JOIN post_visibility pv ON p.id = pv.post_id AND pv.user_id = ?
        LEFT JOIN followers f ON p.user_id = f.followed_id AND f.follower_id = ? AND f.status = 'accepted'
        WHERE l.user_id = ?
        AND (
            p.privacy = 'public'
            OR (p.privacy = 'followers_only' AND f.follower_id IS NOT NULL)
            OR (p.privacy = 'private' AND pv.user_id IS NOT NULL)
            OR p.user_id = ?
        )
        ORDER BY p.created_at DESC`

	log.Printf("Executing query: %s", query)

	rows, err := db.DB.Query(query, currentUserID, currentUserID, currentUserID, currentUserID)
	if err != nil {
		log.Printf("Database error: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []map[string]interface{}
	for rows.Next() {
		var (
			id        int
			userID    int
			content   string
			image     sql.NullString
			gif       sql.NullString
			createdAt time.Time
			privacy   string
			nickname  sql.NullString
			firstName string
			lastName  string
			avatar    string
		)

		err := rows.Scan(&id, &userID, &content, &image, &gif,
			&createdAt, &privacy, &nickname, &firstName, &lastName, &avatar)
		if err != nil {
			log.Printf("Row scan error: %v", err)
			continue
		}

		post := map[string]interface{}{
			"id":         id,
			"user_id":    userID,
			"content":    content,
			"created_at": createdAt.Format(time.RFC3339),
			"privacy":    privacy,
			"first_name": firstName,
			"last_name":  lastName,
			"avatar":     avatar,
		}

		if nickname.Valid {
			post["nickname"] = nickname.String
		}
		if image.Valid {
			post["image"] = image.String
		}
		if gif.Valid {
			post["gif"] = gif.String
		}

		posts = append(posts, post)
		log.Printf("Found liked post: ID=%d, Content='%s', Privacy=%s", id, content, privacy)
	}

	log.Printf("Total liked posts found: %d", len(posts))

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(posts); err != nil {
		log.Printf("Error encoding response: %v", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

func GetLikedPostsDebugHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == "OPTIONS" {
		return
	}

	// Fixed user ID for debugging
	userID := 61

	// Query to get all liked posts including private ones the user is allowed to see
	query := `
        SELECT 
            p.id,
            p.user_id,
            p.content,
            p.image,
            p.gif,
            p.created_at,
            p.privacy,
            u.nickname,
            u.first_name,
            u.last_name,
            COALESCE(u.avatar, '/backend/pkg/db/Img/Avatars/default_avatar.jpg') as avatar
        FROM posts p
        JOIN users u ON p.user_id = u.id
        JOIN likes l ON p.id = l.post_id
        WHERE l.user_id = ?
        AND (
            p.privacy = 'public'
            OR p.privacy = 'followers_only'
            OR (p.privacy = 'private' AND EXISTS (
                SELECT 1 FROM post_visibility 
                WHERE post_id = p.id AND user_id = ?
            ))
            OR p.user_id = ?
        )
        ORDER BY p.created_at DESC`

	rows, err := db.DB.Query(query, userID, userID, userID)
	if err != nil {
		log.Printf("Database error: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []map[string]interface{}
	for rows.Next() {
		var (
			postID    int
			userID    int
			content   string
			image     sql.NullString
			gif       sql.NullString
			createdAt time.Time
			privacy   string
			nickname  sql.NullString
			firstName string
			lastName  string
			avatar    string
		)

		err := rows.Scan(
			&postID, &userID, &content, &image, &gif,
			&createdAt, &privacy, &nickname, &firstName, &lastName, &avatar,
		)
		if err != nil {
			log.Printf("Row scan error: %v", err)
			continue
		}

		post := map[string]interface{}{
			"id":         postID,
			"user_id":    userID,
			"content":    content,
			"created_at": createdAt.Format(time.RFC3339),
			"privacy":    privacy,
			"first_name": firstName,
			"last_name":  lastName,
			"avatar":     avatar,
		}

		if nickname.Valid {
			post["nickname"] = nickname.String
		}
		if image.Valid {
			post["image"] = image.String
		}
		if gif.Valid {
			post["gif"] = gif.String
		}

		posts = append(posts, post)
	}

	// Add debug logging
	log.Printf("DEBUG: Found %d liked posts for user %d", len(posts), userID)
	for i, post := range posts {
		log.Printf("Post %d: %+v", i+1, post)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

func GetUserLikedPostsHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == "OPTIONS" {
		return
	}

	// Validate session
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	currentUserID, err := ValidateSession(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get target user ID (whose likes we're viewing)
	targetUserID := r.URL.Query().Get("target_user_id")
	if targetUserID == "" {
		http.Error(w, "target_user_id parameter is required", http.StatusBadRequest)
		return
	}

	// Convert targetUserID to int
	targetUID, err := strconv.Atoi(targetUserID)
	if err != nil {
		http.Error(w, "Invalid target_user_id", http.StatusBadRequest)
		return
	}

	// Check if target profile is private and if we're allowed to see it
	var isTargetPrivate bool
	err = db.DB.QueryRow("SELECT is_private FROM users WHERE id = ?", targetUID).Scan(&isTargetPrivate)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Check if we're an approved follower (if profile is private)
	var isFollower bool
	if isTargetPrivate {
		err = db.DB.QueryRow(`
            SELECT EXISTS(
                SELECT 1 FROM followers 
                WHERE followed_id = ? AND follower_id = ? AND status = 'accepted'
            )`, targetUID, currentUserID).Scan(&isFollower)
		if err != nil {
			log.Printf("Error checking follower status: %v", err)
			isFollower = false
		}
	}

	// If profile is private and we're not owner/follower, return empty array
	if isTargetPrivate && currentUserID != targetUID && !isFollower {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]interface{}{})
		return
	}

	// Query to get posts with proper privacy filtering
	query := `
        SELECT 
            p.id, 
            p.user_id, 
            p.content, 
            p.image, 
            p.gif, 
            p.created_at,
            p.privacy,
            u.nickname,
            u.first_name,
            u.last_name,
            COALESCE(u.avatar, '/backend/pkg/db/Img/Avatars/default_avatar.jpg') as avatar,
            u.is_private as user_is_private
        FROM likes l
        JOIN posts p ON l.post_id = p.id
        JOIN users u ON p.user_id = u.id
        WHERE l.user_id = ?
        AND (
            /* Public posts are always visible */
            p.privacy = 'public'
            
            /* Show followers_only posts if current user follows the poster */
            OR (p.privacy = 'followers_only' AND EXISTS (
                SELECT 1 FROM followers 
                WHERE followed_id = p.user_id 
                AND follower_id = ? 
                AND status = 'accepted'
            ))
            
            /* Show private posts if current user is explicitly allowed */
            OR (p.privacy = 'private' AND EXISTS (
                SELECT 1 FROM post_visibility
                WHERE post_id = p.id
                AND user_id = ?
            ))
            
            /* Always show all posts to the owner */
            OR (p.user_id = ?)
            
            /* Also check if the poster's account is private and we follow them */
            OR (u.is_private = 1 AND EXISTS (
                SELECT 1 FROM followers 
                WHERE followed_id = p.user_id 
                AND follower_id = ? 
                AND status = 'accepted'
            ))
        )
        ORDER BY p.created_at DESC`

	rows, err := db.DB.Query(query,
		targetUID,     // l.user_id = ?
		currentUserID, // follower_id = ? (for followers_only)
		currentUserID, // user_id = ? (for private posts)
		currentUserID, // p.user_id = ? (owner sees all)
		currentUserID, // follower_id = ? (for private accounts)
	)

	if err != nil {
		log.Printf("Database error: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []map[string]interface{}
	for rows.Next() {
		var (
			id            int
			userID        int
			content       string
			image         sql.NullString
			gif           sql.NullString
			createdAt     time.Time
			privacy       string
			nickname      sql.NullString
			firstName     string
			lastName      string
			avatar        string
			userIsPrivate bool
		)

		err := rows.Scan(
			&id, &userID, &content, &image, &gif,
			&createdAt, &privacy, &nickname, &firstName, &lastName, &avatar, &userIsPrivate,
		)
		if err != nil {
			log.Printf("Row scan error: %v", err)
			continue
		}

		post := map[string]interface{}{
			"id":              id,
			"user_id":         userID,
			"content":         content,
			"created_at":      createdAt.Format(time.RFC3339),
			"privacy":         privacy,
			"first_name":      firstName,
			"last_name":       lastName,
			"avatar":          avatar,
			"user_is_private": userIsPrivate,
		}

		if nickname.Valid {
			post["nickname"] = nickname.String
		}
		if image.Valid {
			post["image"] = image.String
		}
		if gif.Valid {
			post["gif"] = gif.String
		}

		posts = append(posts, post)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}
