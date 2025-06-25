package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"social/backend/pkg/db"
	"social/backend/pkg/models"
	"strings"
	"time"
)

func GetNotificationsHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)

	if r.Method == http.MethodOptions {
		return
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	var receiverID int
	err := db.DB.QueryRow(`
        SELECT user_id FROM sessions 
        WHERE token = ? AND expires_at > ?
    `, token, time.Now()).Scan(&receiverID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Modified query to include avatar from users table and also include group invite notifications and follow requests
	rows, err := db.DB.Query(`
        SELECT id, sender_id, group_id, type, message, seen, created_at,
               sender_nickname, sender_avatar, group_name
        FROM (
            SELECT n.id, n.sender_id, n.group_id, n.type, n.message, n.seen, n.created_at,
                   u.nickname AS sender_nickname,
                   u.avatar AS sender_avatar,
                   g.name AS group_name
            FROM notifications n
            LEFT JOIN users u ON n.sender_id = u.id
            LEFT JOIN groups g ON n.group_id = g.id
            WHERE n.receiver_id = ?

            UNION ALL

            SELECT gin.id, gin.sender_id, gin.group_id, gin.type, gin.message,
                   CASE WHEN gin.status = 'unread' THEN 0 ELSE 1 END as seen,
                   gin.created_at,
                   u.nickname AS sender_nickname,
                   u.avatar AS sender_avatar,
                   g.name AS group_name
            FROM group_invite_notifications gin
            LEFT JOIN users u ON gin.sender_id = u.id
            LEFT JOIN groups g ON gin.group_id = g.id
            WHERE gin.receiver_id = ? AND gin.status = 'unread'


        ) AS all_notifications
        ORDER BY created_at DESC
    `, receiverID, receiverID)

	if err != nil {
		log.Println("❌ [ERROR] Failed to fetch notifications:", err)
		http.Error(w, "Failed to fetch notifications", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Notification struct {
		ID             int       `json:"id"`
		SenderID       int       `json:"sender_id"`
		GroupID        int       `json:"group_id"`
		Type           string    `json:"type"`
		Message        string    `json:"message"`
		Seen           bool      `json:"seen"`
		CreatedAt      time.Time `json:"created_at"`
		SenderNickname string    `json:"user_nickname"`
		SenderAvatar   string    `json:"user_avatar"` // Added field for avatar
		GroupName      string    `json:"group_name"`
	}

	var notifications []Notification

	for rows.Next() {
		var n Notification
		var senderNickname, senderAvatar, groupName sql.NullString // Added senderAvatar

		if err := rows.Scan(
			&n.ID, &n.SenderID, &n.GroupID, &n.Type, &n.Message, &n.Seen, &n.CreatedAt,
			&senderNickname, &senderAvatar, &groupName, // Added senderAvatar
		); err != nil {
			log.Println("❌ [ERROR] Parsing row failed:", err)
			http.Error(w, "Error reading notifications", http.StatusInternalServerError)
			return
		}

		// Handle null values safely
		if senderNickname.Valid {
			n.SenderNickname = senderNickname.String
		} else {
			n.SenderNickname = fmt.Sprintf("User %d", n.SenderID)
		}

		if senderAvatar.Valid {
			n.SenderAvatar = senderAvatar.String
		} else {
			n.SenderAvatar = "/default-avatar.png" // Default avatar path
		}

		if groupName.Valid {
			n.GroupName = groupName.String
		} else {
			n.GroupName = fmt.Sprintf("Group %d", n.GroupID)
		}

		notifications = append(notifications, n)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(notifications); err != nil {
		log.Println("❌ [ERROR] Failed to encode notifications:", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// GetGroupEventsNotificationsHandler fetches all group event notifications for a user
func GetGroupEventsNotificationsHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)

	if r.Method == http.MethodOptions {
		return
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	var receiverID int
	err := db.DB.QueryRow(`
        SELECT user_id FROM sessions 
        WHERE token = ? AND expires_at > ?
    `, token, time.Now()).Scan(&receiverID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	rows, err := db.DB.Query(`
        SELECT n.id, n.sender_id, n.group_id, n.type, n.message, n.seen, n.created_at,
               u.nickname AS sender_nickname,
               u.avatar AS sender_avatar,
               g.name AS group_name
        FROM notifications n
        LEFT JOIN users u ON n.sender_id = u.id
        LEFT JOIN groups g ON n.group_id = g.id
        WHERE n.receiver_id = ? AND n.type = 'group_event'
        ORDER BY n.created_at DESC
    `, receiverID)

	if err != nil {
		log.Println("❌ [ERROR] Failed to fetch group event notifications:", err)
		http.Error(w, "Failed to fetch group event notifications", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Notification struct {
		ID             int       `json:"id"`
		SenderID       int       `json:"sender_id"`
		GroupID        int       `json:"group_id"`
		Type           string    `json:"type"`
		Message        string    `json:"message"`
		Seen           bool      `json:"seen"`
		CreatedAt      time.Time `json:"created_at"`
		SenderNickname string    `json:"user_nickname"`
		SenderAvatar   string    `json:"user_avatar"`
		GroupName      string    `json:"group_name"`
	}

	var notifications []Notification

	for rows.Next() {
		var n Notification
		var senderNickname, senderAvatar, groupName sql.NullString

		if err := rows.Scan(
			&n.ID, &n.SenderID, &n.GroupID, &n.Type, &n.Message, &n.Seen, &n.CreatedAt,
			&senderNickname, &senderAvatar, &groupName,
		); err != nil {
			log.Println("❌ [ERROR] Parsing group event notification row failed:", err)
			http.Error(w, "Error reading group event notifications", http.StatusInternalServerError)
			return
		}

		if senderNickname.Valid {
			n.SenderNickname = senderNickname.String
		} else {
			n.SenderNickname = fmt.Sprintf("User %d", n.SenderID)
		}

		if senderAvatar.Valid {
			n.SenderAvatar = senderAvatar.String
		} else {
			n.SenderAvatar = "/default-avatar.png"
		}

		if groupName.Valid {
			n.GroupName = groupName.String
		} else {
			n.GroupName = fmt.Sprintf("Group %d", n.GroupID)
		}

		notifications = append(notifications, n)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(notifications); err != nil {
		log.Println("❌ [ERROR] Failed to encode group event notifications:", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// TestNotificationHandler sends a test notification to the current user
func TestNotificationHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)

	if r.Method == http.MethodOptions {
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	var userID int
	err := db.DB.QueryRow(`
        SELECT user_id FROM sessions 
        WHERE token = ? AND expires_at > ?
    `, token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Send a test notification
	err = CreateAndBroadcastNotification(userID, userID, 0, "test", "This is a test notification", nil)
	if err != nil {
		log.Printf("❌ Error sending test notification: %v", err)
		http.Error(w, "Failed to send test notification", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Test notification sent successfully",
	})
}

// MarkNotificationAsSeenHandler marks a specific notification as seen
func MarkNotificationAsSeenHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)

	if r.Method == http.MethodOptions {
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	var userID int
	err := db.DB.QueryRow(`
        SELECT user_id FROM sessions
        WHERE token = ? AND expires_at > ?
    `, token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Parse request body
	var input struct {
		NotificationID int `json:"notification_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Update notification as seen (only if it belongs to the current user)
	result, err := db.DB.Exec(`
        UPDATE notifications
        SET seen = 1
        WHERE id = ? AND receiver_id = ?
    `, input.NotificationID, userID)
	if err != nil {
		log.Printf("❌ Error marking notification %d as seen for user %d: %v", input.NotificationID, userID, err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Notification not found or already marked as seen", http.StatusNotFound)
		return
	}

	log.Printf("✅ Successfully marked notification %d as seen for user %d", input.NotificationID, userID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Notification marked as seen",
	})
}

// CleanupDuplicateNotificationsHandler removes duplicate notifications for the current user
func CleanupDuplicateNotificationsHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get user ID from session
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	userID, err := GetUserIDBySessionToken(token)
	if err != nil {
		http.Error(w, "Invalid session", http.StatusUnauthorized)
		return
	}

	// Start transaction
	tx, err := db.DB.Begin()
	if err != nil {
		log.Printf("❌ Error starting transaction for cleanup: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Clean up duplicate notifications in the main notifications table
	// Keep only the most recent notification for each unique combination
	_, err = tx.Exec(`
		DELETE FROM notifications
		WHERE id NOT IN (
			SELECT MAX(id)
			FROM notifications
			WHERE receiver_id = ?
			GROUP BY receiver_id, sender_id, type, group_id, seen
		) AND receiver_id = ?
	`, userID, userID)

	if err != nil {
		log.Printf("❌ Error cleaning up duplicate notifications: %v", err)
		http.Error(w, "Failed to clean up notifications", http.StatusInternalServerError)
		return
	}

	// Clean up duplicate group invite notifications
	_, err = tx.Exec(`
		DELETE FROM group_invite_notifications
		WHERE id NOT IN (
			SELECT MAX(id)
			FROM group_invite_notifications
			WHERE receiver_id = ?
			GROUP BY receiver_id, sender_id, group_id, type, status
		) AND receiver_id = ?
	`, userID, userID)

	if err != nil {
		log.Printf("❌ Error cleaning up duplicate group invite notifications: %v", err)
		http.Error(w, "Failed to clean up group invite notifications", http.StatusInternalServerError)
		return
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		log.Printf("❌ Error committing cleanup transaction: %v", err)
		http.Error(w, "Failed to complete cleanup", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ Successfully cleaned up duplicate notifications for user %d", userID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Duplicate notifications cleaned up successfully",
	})
}
