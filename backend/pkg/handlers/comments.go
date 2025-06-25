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

func saveCommentFile(file multipart.File, header *multipart.FileHeader, commentID int, userNickname string, fileType string) (string, error) {
	uploadDir := filepath.Join("backend", "pkg", "db", "Img", "CommentMedia")
	absUploadDir, err := filepath.Abs(uploadDir)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute path: %v", err)
	}
	if err := os.MkdirAll(absUploadDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create upload directory: %v", err)
	}
	ext := filepath.Ext(header.Filename)
	originalName := strings.TrimSuffix(filepath.Base(header.Filename), ext)
	safeNickname := strings.ReplaceAll(userNickname, " ", "_")
	newFilename := fmt.Sprintf("%d_%s_%s_%s%s", commentID, safeNickname, fileType, originalName, ext)
	filePath := filepath.Join(absUploadDir, newFilename)
	out, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %v", err)
	}
	defer out.Close()
	if _, err = io.Copy(out, file); err != nil {
		return "", fmt.Errorf("failed to save file: %v", err)
	}
	return filepath.Join("/backend/pkg/db/Img/CommentMedia", newFilename), nil
}

// AddCommentHandler handles adding a new comment to a post
func AddCommentHandler(w http.ResponseWriter, r *http.Request) {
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

	var postID int
	var content string
	var imgPath, gifPath string
	var nickname string
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		err = r.ParseMultipartForm(32 << 20)
		if err != nil {
			http.Error(w, "Unable to parse form data", http.StatusBadRequest)
			return
		}
		postID, err = strconv.Atoi(r.FormValue("post_id"))
		if err != nil {
			http.Error(w, "Invalid post_id format", http.StatusBadRequest)
			return
		}
		content = r.FormValue("content")
		// Get user nickname for file naming
		db.DB.QueryRow("SELECT nickname FROM users WHERE id = ?", userID).Scan(&nickname)
	} else {
		var request struct {
			PostID  interface{} `json:"post_id"`
			Content string      `json:"content"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		switch v := request.PostID.(type) {
		case float64:
			postID = int(v)
		case string:
			postID, err = strconv.Atoi(v)
			if err != nil {
				http.Error(w, "Invalid post_id format", http.StatusBadRequest)
				return
			}
		case int:
			postID = v
		default:
			http.Error(w, "Invalid post_id type", http.StatusBadRequest)
			return
		}
		content = request.Content
		db.DB.QueryRow("SELECT nickname FROM users WHERE id = ?", userID).Scan(&nickname)
	}
	if content == "" {
		http.Error(w, "Comment content is required", http.StatusBadRequest)
		return
	}

	// Check if post exists and user has access to it
	var postExists bool
	err = db.DB.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM posts p
			WHERE p.id = ?
			AND (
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
				OR p.user_id = ?
			)
		)`, postID, userID, userID, userID).Scan(&postExists)

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if !postExists {
		http.Error(w, "Post not found or access denied", http.StatusNotFound)
		return
	}

	// Insert comment (first, to get commentID)
	result, err := db.DB.Exec(`
		INSERT INTO comments (post_id, user_id, content, created_at) VALUES (?, ?, ?, ?)`, postID, userID, content, time.Now())
	if err != nil {
		http.Error(w, "Failed to add comment", http.StatusInternalServerError)
		return
	}

	commentID, err := result.LastInsertId()
	if err != nil {
		http.Error(w, "Failed to get comment ID", http.StatusInternalServerError)
		return
	}

	// Handle file uploads if multipart
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if file, header, err := r.FormFile("img"); err == nil {
			defer file.Close()
			imgPath, err = saveCommentFile(file, header, int(commentID), nickname, "img")
			if err == nil {
				db.DB.Exec("UPDATE comments SET img = ? WHERE id = ?", imgPath, commentID)
			}
		}
		if file, header, err := r.FormFile("gif"); err == nil {
			defer file.Close()
			gifPath, err = saveCommentFile(file, header, int(commentID), nickname, "gif")
			if err == nil {
				db.DB.Exec("UPDATE comments SET gif = ? WHERE id = ?", gifPath, commentID)
			}
		}
	}

	// Send notification to post owner (if not commenting on own post)
	var postOwnerID int
	err = db.DB.QueryRow("SELECT user_id FROM posts WHERE id = ?", postID).Scan(&postOwnerID)
	if err != nil {
		log.Printf("Error getting post owner for comment notification: %v", err)
	} else if postOwnerID != userID {
		// Get commenter's nickname for notification
		var commenterNickname string
		err = db.DB.QueryRow("SELECT nickname FROM users WHERE id = ?", userID).Scan(&commenterNickname)
		if err != nil {
			log.Printf("Error getting commenter nickname for comment notification: %v", err)
			commenterNickname = "Someone" // Fallback
		}

		notificationMessage := fmt.Sprintf("%s commented on your post", commenterNickname)
		err = CreateAndBroadcastNotification(postOwnerID, userID, 0, "comment", notificationMessage, nil)
		if err != nil {
			log.Printf("Error broadcasting comment notification to user %d: %v", postOwnerID, err)
		} else {
			log.Printf("✅ Successfully sent comment notification to user %d from user %d", postOwnerID, userID)
		}
	}

	// Return success response with comment details
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":         commentID,
		"post_id":    postID,
		"user_id":    userID,
		"nickname":   nickname,
		"content":    content,
		"img":        imgPath,
		"gif":        gifPath,
		"created_at": time.Now().Format(time.RFC3339),
	})
}

// GetCommentsHandler handles getting comments for a post
func GetCommentsHandler(w http.ResponseWriter, r *http.Request) {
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

	// Get post ID from query parameters
	postID := r.URL.Query().Get("post_id")
	if postID == "" {
		http.Error(w, "Post ID is required", http.StatusBadRequest)
		return
	}

	postIDInt, err := strconv.Atoi(postID)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	// Check if post exists and user has access to it
	var postExists bool
	err = db.DB.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM posts p
			WHERE p.id = ?
			AND (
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
				OR p.user_id = ?
			)
		)`, postIDInt, userID, userID, userID).Scan(&postExists)

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if !postExists {
		http.Error(w, "Post not found or access denied", http.StatusNotFound)
		return
	}

	// Get comments
	rows, err := db.DB.Query(`
		SELECT c.id, c.user_id, u.nickname, u.avatar, c.content, c.img, c.gif, c.created_at
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.post_id = ?
		ORDER BY c.created_at ASC`, postIDInt)
	if err != nil {
		http.Error(w, "Failed to get comments", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var comments []map[string]interface{}
	for rows.Next() {
		var (
			id        int
			userID    int
			nickname  string
			avatar    string
			content   string
			img       sql.NullString
			gif       sql.NullString
			createdAt time.Time
		)

		err := rows.Scan(&id, &userID, &nickname, &avatar, &content, &img, &gif, &createdAt)
		if err != nil {
			continue
		}

		comment := map[string]interface{}{
			"id":         id,
			"user_id":    userID,
			"nickname":   nickname,
			"avatar":     avatar,
			"content":    content,
			"created_at": createdAt.Format(time.RFC3339),
		}
		if img.Valid {
			comment["img"] = img.String
		}
		if gif.Valid {
			comment["gif"] = gif.String
		}
		comments = append(comments, comment)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comments)
}

// DeleteCommentHandler handles deleting a comment
func DeleteCommentHandler(w http.ResponseWriter, r *http.Request) {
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

	// Get comment ID from URL
	commentID := strings.TrimPrefix(r.URL.Path, "/api/comments/")
	if commentID == "" {
		http.Error(w, "Comment ID is required", http.StatusBadRequest)
		return
	}

	commentIDInt, err := strconv.Atoi(commentID)
	if err != nil {
		http.Error(w, "Invalid comment ID", http.StatusBadRequest)
		return
	}

	// Check if comment exists and user is the owner
	var isOwner bool
	err = db.DB.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM comments
			WHERE id = ? AND user_id = ?
		)`, commentIDInt, userID).Scan(&isOwner)

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if !isOwner {
		http.Error(w, "Not authorized to delete this comment", http.StatusForbidden)
		return
	}

	// Delete comment
	_, err = db.DB.Exec("DELETE FROM comments WHERE id = ?", commentIDInt)
	if err != nil {
		http.Error(w, "Failed to delete comment", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Comment deleted successfully",
	})
}

// GetUserCommentsHandler handles getting all comments by a specific user
func GetUserCommentsHandler(w http.ResponseWriter, r *http.Request) {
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

	// Get target user ID (whose comments we're viewing)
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

	// Query to get comments with proper privacy filtering
	query := `
        SELECT 
            c.id,
            c.post_id,
            c.content,
            c.created_at,
            p.privacy,
            c_user.nickname as commenter_nickname,
            c_user.first_name as commenter_first_name,
            c_user.last_name as commenter_last_name,
            COALESCE(c_user.avatar, '/backend/pkg/db/Img/Avatars/default_avatar.jpg') as commenter_avatar,
            p_user.nickname as post_owner_nickname,
            p_user.first_name as post_owner_first_name,
            p_user.last_name as post_owner_last_name
        FROM comments c
        JOIN posts p ON c.post_id = p.id
        JOIN users c_user ON c.user_id = c_user.id
        JOIN users p_user ON p.user_id = p_user.id
        WHERE c.user_id = ?
        AND (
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
            OR p.user_id = ?
        )
        ORDER BY c.created_at DESC`

	rows, err := db.DB.Query(query,
		targetUID,     // c.user_id = ?
		currentUserID, // follower_id = ? (for followers_only)
		currentUserID, // user_id = ? (for private posts)
		currentUserID, // p.user_id = ? (owner sees all)
	)
	if err != nil {
		log.Printf("Database error: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var comments []map[string]interface{}
	for rows.Next() {
		var (
			id                 int
			postID             int
			content            string
			createdAt          time.Time
			privacy            string
			commenterNickname  sql.NullString
			commenterFirstName string
			commenterLastName  string
			commenterAvatar    string
			postOwnerNickname  sql.NullString
			postOwnerFirstName string
			postOwnerLastName  string
		)

		err := rows.Scan(&id, &postID, &content, &createdAt, &privacy,
			&commenterNickname, &commenterFirstName, &commenterLastName, &commenterAvatar,
			&postOwnerNickname, &postOwnerFirstName, &postOwnerLastName)
		if err != nil {
			log.Printf("Row scan error: %v", err)
			continue
		}

		comment := map[string]interface{}{
			"id":         id,
			"post_id":    postID,
			"content":    content,
			"created_at": createdAt.Format(time.RFC3339),
			"privacy":    privacy,
			"commenter": map[string]interface{}{
				"first_name": commenterFirstName,
				"last_name":  commenterLastName,
				"avatar":     commenterAvatar,
			},
			"post_owner": map[string]interface{}{
				"first_name": postOwnerFirstName,
				"last_name":  postOwnerLastName,
			},
		}

		if commenterNickname.Valid {
			comment["commenter"].(map[string]interface{})["nickname"] = commenterNickname.String
		}
		if postOwnerNickname.Valid {
			comment["post_owner"].(map[string]interface{})["nickname"] = postOwnerNickname.String
		}

		comments = append(comments, comment)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comments)
}
