package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"social/backend/pkg/db"
	"social/backend/pkg/models"
)

func GetUserIDBySessionToken(token string) (int, error) {
	// Strip "Bearer " prefix if present
	token = strings.TrimPrefix(token, "Bearer ")

	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ?", token).Scan(&userID)
	if err != nil {
		return 0, err
	}
	return userID, nil
}

func FollowHandler(w http.ResponseWriter, r *http.Request) {
	// Enable CORS
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.Header().Set("Access-Control-Allow-Credentials", "true")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// 1. Authentication
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	userID, err := GetUserIDBySessionToken(token)
	if err != nil {
		http.Error(w, `{"error": "Invalid session"}`, http.StatusUnauthorized)
		return
	}

	// 2. Parse request
	var req struct{ Nickname string }
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid request"}`, http.StatusBadRequest)
		return
	}

	// 3. Get target user
	var targetID int
	var isPrivate bool
	err = db.DB.QueryRow("SELECT id, is_private FROM users WHERE nickname = ?", req.Nickname).Scan(&targetID, &isPrivate)
	if err != nil {
		http.Error(w, `{"error": "User not found"}`, http.StatusNotFound)
		return
	}

	// 4. Check if already following or request exists
	var existingID int
	var existingStatus string
	err = db.DB.QueryRow(
		"SELECT id, status FROM followers WHERE follower_id = ? AND followed_id = ?",
		userID, targetID,
	).Scan(&existingID, &existingStatus)

	if err == nil {
		// Relationship already exists
		if existingStatus == "declined" {
			// Allow new request after decline - update the existing record
			status := "accepted"
			if isPrivate {
				status = "pending"
			}

			// Update the existing declined record to new status
			_, err = db.DB.Exec(
				"UPDATE followers SET status = ?, created_at = CURRENT_TIMESTAMP WHERE id = ?",
				status, existingID,
			)
			if err != nil {
				http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
				return
			}

			// Continue with notification logic below (after the existing relationship check)
		} else {
			// For pending or accepted status, return existing status
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"status":  existingStatus,
				"message": fmt.Sprintf("Request already %s", existingStatus),
				"count":   getFollowerCount(targetID),
			})
			return
		}
	} else {
		// No existing relationship, determine status based on target's privacy
		status := "accepted"
		if isPrivate {
			status = "pending"
		}

		// Create new follow relationship
		_, err = db.DB.Exec(
			"INSERT INTO followers (follower_id, followed_id, status) VALUES (?, ?, ?)",
			userID, targetID, status,
		)
		if err != nil {
			http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
			return
		}
	}

	// Determine the final status for response (either from update or new insert)
	finalStatus := "accepted"
	if isPrivate {
		finalStatus = "pending"
	}

	// Send notification to the target user
	// Get sender's nickname for the notification message
	var senderNickname string
	err = db.DB.QueryRow("SELECT nickname FROM users WHERE id = ?", userID).Scan(&senderNickname)
	if err != nil {
		log.Printf("Error getting sender nickname for follow notification: %v", err)
		// Continue even if nickname not found, notification can still be sent without it
		senderNickname = "Someone" // Fallback
	}

	// Get target's nickname for sender confirmation notification
	var targetNickname string
	err = db.DB.QueryRow("SELECT nickname FROM users WHERE id = ?", targetID).Scan(&targetNickname)
	if err != nil {
		log.Printf("Error getting target nickname for follow confirmation: %v", err)
		targetNickname = "Someone" // Fallback
	}

	// Send appropriate notification based on status
	var notificationType, notificationMessage string
	var senderNotificationType, senderNotificationMessage string

	if finalStatus == "pending" {
		// Private profile - send follow request notification to target
		notificationType = "follow_request"
		notificationMessage = fmt.Sprintf("%s wants to follow you", senderNickname)

		// Send confirmation to sender that request was sent
		senderNotificationType = "follow_request_sent"
		senderNotificationMessage = fmt.Sprintf("Follow request sent to %s", targetNickname)
	} else {
		// Public profile - send new follower notification to target
		notificationType = "new_follower"
		notificationMessage = fmt.Sprintf("%s started following you", senderNickname)

		// Send confirmation to sender that they are now following
		senderNotificationType = "follow_success"
		senderNotificationMessage = fmt.Sprintf("You are now following %s", targetNickname)
	}

	// Send notification to target user
	log.Printf("🔔 About to send notification: type=%s, to=%d, from=%d, message=%s", notificationType, targetID, userID, notificationMessage)
	err = CreateAndBroadcastNotification(targetID, userID, 0, notificationType, notificationMessage, nil)
	if err != nil {
		log.Printf("❌ Error broadcasting %s notification to user %d: %v", notificationType, targetID, err)
	} else {
		log.Printf("✅ Successfully sent %s notification to user %d from user %d", notificationType, targetID, userID)
	}

	// Send confirmation notification to sender
	log.Printf("🔔 About to send confirmation notification: type=%s, to=%d, from=%d, message=%s", senderNotificationType, userID, targetID, senderNotificationMessage)
	err = CreateAndBroadcastNotification(userID, targetID, 0, senderNotificationType, senderNotificationMessage, nil)
	if err != nil {
		log.Printf("❌ Error broadcasting %s confirmation to user %d: %v", senderNotificationType, userID, err)
	} else {
		log.Printf("✅ Successfully sent %s confirmation to user %d from user %d", senderNotificationType, userID, targetID)
	}

	// 7. Return success response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  finalStatus,
		"message": fmt.Sprintf("%s successful", finalStatus),
		"count":   getFollowerCount(targetID),
	})
}

// func FollowHandler(w http.ResponseWriter, r *http.Request) {
// 	// 1. Authentication
// 	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
// 	userID, err := GetUserIDBySessionToken(token)
// 	if err != nil {
// 		http.Error(w, `{"error": "Invalid session"}`, http.StatusUnauthorized)
// 		return
// 	}

// 	// 2. Parse request
// 	var req struct{ Nickname string }
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		http.Error(w, `{"error": "Invalid request"}`, http.StatusBadRequest)
// 		return
// 	}

// 	// 3. Get target user
// 	var targetID int
// 	err = db.DB.QueryRow("SELECT id FROM users WHERE nickname = ?", req.Nickname).Scan(&targetID)
// 	if err != nil {
// 		http.Error(w, `{"error": "User not found"}`, http.StatusNotFound)
// 		return
// 	}

// 	// 4. Check if already following
// 	var existingID int
// 	err = db.DB.QueryRow(
// 		"SELECT id FROM followers WHERE follower_id = ? AND followed_id = ?",
// 		userID, targetID,
// 	).Scan(&existingID)

// 	if err == nil {
// 		// Already following - return current state
// 		w.Header().Set("Content-Type", "application/json")
// 		json.NewEncoder(w).Encode(map[string]interface{}{
// 			"status":  "accepted",
// 			"message": "Already following",
// 			"count":   getFollowerCount(targetID),
// 		})
// 		return
// 	}

// 	// 5. Create new follow relationship
// 	_, err = db.DB.Exec(
// 		"INSERT INTO followers (follower_id, followed_id, status) VALUES (?, ?, 'accepted')",
// 		userID, targetID,
// 	)
// 	if err != nil {
// 		http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
// 		return
// 	}

// 	// 6. Return success response
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(map[string]interface{}{
// 		"status":  "accepted",
// 		"message": "Follow successful",
// 		"count":   getFollowerCount(targetID),
// 	})
// }

func UnfollowHandler(w http.ResponseWriter, r *http.Request) {
	// Enable CORS
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.Header().Set("Access-Control-Allow-Credentials", "true")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Same authentication as FollowHandler
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	userID, err := GetUserIDBySessionToken(token)
	if err != nil {
		log.Printf("Authentication failed in UnfollowHandler: %v", err)
		http.Error(w, `{"error": "Invalid session"}`, http.StatusUnauthorized)
		return
	}

	// Parse request
	var req struct{ Nickname string }
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Failed to parse request body in UnfollowHandler: %v", err)
		http.Error(w, `{"error": "Invalid request"}`, http.StatusBadRequest)
		return
	}

	log.Printf("UnfollowHandler: User %d attempting to unfollow %s", userID, req.Nickname)

	// Get target user
	var targetID int
	err = db.DB.QueryRow("SELECT id FROM users WHERE nickname = ?", req.Nickname).Scan(&targetID)
	if err != nil {
		log.Printf("Target user not found in UnfollowHandler: %v", err)
		http.Error(w, `{"error": "User not found"}`, http.StatusNotFound)
		return
	}

	// Check current relationship status before deletion
	var currentStatus string
	err = db.DB.QueryRow(
		"SELECT status FROM followers WHERE follower_id = ? AND followed_id = ?",
		userID, targetID,
	).Scan(&currentStatus)

	if err != nil {
		log.Printf("No existing relationship found: %v", err)
		http.Error(w, `{"error": "Not following this user"}`, http.StatusBadRequest)
		return
	}

	log.Printf("Current relationship status: %s", currentStatus)

	// Delete the relationship
	result, err := db.DB.Exec(
		"DELETE FROM followers WHERE follower_id = ? AND followed_id = ?",
		userID, targetID,
	)
	if err != nil {
		log.Printf("Database error during deletion: %v", err)
		http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		return
	}

	// Check if any rows were actually deleted
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		log.Printf("No rows affected during deletion")
		http.Error(w, `{"error": "Not following this user"}`, http.StatusBadRequest)
		return
	}

	log.Printf("Successfully deleted relationship. Rows affected: %d", rowsAffected)

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	response := map[string]interface{}{
		"status":  "none",
		"message": "Unfollow successful",
		"count":   getFollowerCount(targetID),
	}

	log.Printf("Sending response: %+v", response)
	json.NewEncoder(w).Encode(response)
}

func getFollowerCount(userID int) int {
	var count int
	db.DB.QueryRow(
		"SELECT COUNT(*) FROM followers WHERE followed_id = ? AND status = 'accepted'",
		userID,
	).Scan(&count)
	return count
}

func FollowStatusHandler(w http.ResponseWriter, r *http.Request) {
	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.Header().Set("Access-Control-Allow-Credentials", "true")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Get and validate token
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		http.Error(w, `{"error": "Missing token"}`, http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	// Validate token
	userID, err := GetUserIDBySessionToken(token)
	if err != nil {
		http.Error(w, `{"error": "Invalid token"}`, http.StatusUnauthorized)
		return
	}

	// Get nickname from query params
	nickname := r.URL.Query().Get("nickname")
	if nickname == "" {
		http.Error(w, `{"error": "Nickname required"}`, http.StatusBadRequest)
		return
	}

	// Get target user ID
	var targetID int
	err = db.DB.QueryRow("SELECT id FROM users WHERE nickname = ?", nickname).Scan(&targetID)
	if err != nil {
		http.Error(w, `{"error": "User not found"}`, http.StatusNotFound)
		return
	}

	// Check follow status
	var status string
	err = db.DB.QueryRow(
		"SELECT status FROM followers WHERE follower_id = ? AND followed_id = ?",
		userID, targetID,
	).Scan(&status)

	if err != nil {
		if err == sql.ErrNoRows {
			json.NewEncoder(w).Encode(map[string]string{"status": "none"})
			return
		}
		http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		return
	}

	// Return the status
	json.NewEncoder(w).Encode(map[string]string{"status": status})
}

func authenticateRequest(r *http.Request) (int, error) {
	token := r.Header.Get("Authorization")
	if token == "" {
		return 0, errors.New("missing token")
	}

	// Strip "Bearer " prefix
	token = strings.TrimPrefix(token, "Bearer ")
	fmt.Println("Raw token:", token)

	// Validate the token (decode and check expiry)
	userID, err := validateToken(token)
	if err != nil {
		return 0, err
	}

	return userID, nil
}

func GetFollowersCountHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	// Get the user ID from query params
	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		// Try to get by nickname if user_id is not provided
		nickname := r.URL.Query().Get("nickname")
		if nickname == "" {
			http.Error(w, "Missing user_id or nickname parameter", http.StatusBadRequest)
			return
		}

		// Get user ID from nickname
		err := db.DB.QueryRow("SELECT id FROM users WHERE nickname = ?", nickname).Scan(&userIDStr)
		if err != nil {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Get follower count (only accepted)
	var followerCount int
	err = db.DB.QueryRow(
		"SELECT COUNT(*) FROM followers WHERE followed_id = ? AND status = 'accepted'",
		userID,
	).Scan(&followerCount)

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Get following count
	var followingCount int
	err = db.DB.QueryRow(
		"SELECT COUNT(*) FROM followers WHERE follower_id = ? AND status = 'accepted'",
		userID,
	).Scan(&followingCount)

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Return counts
	json.NewEncoder(w).Encode(map[string]int{
		"followers": followerCount,
		"following": followingCount,
	})
}

// Get current user's profile
func GetMyProfileHandler(w http.ResponseWriter, r *http.Request) {
	// Get token from header
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")

	// Get user ID from token
	userID, err := GetUserIDBySessionToken(token)
	if err != nil {
		http.Error(w, `{"error": "Invalid session"}`, http.StatusUnauthorized)
		return
	}

	// Query database for user profile
	var profile struct {
		ID          int    `json:"id"`
		Nickname    string `json:"nickname"`
		Email       string `json:"email"`
		FirstName   string `json:"first_name"`
		LastName    string `json:"last_name"`
		DateOfBirth string `json:"date_of_birth"`
		About       string `json:"about"`
		Avatar      string `json:"avatar"`
		IsPrivate   bool   `json:"is_private"`
	}

	err = db.DB.QueryRow(`
        SELECT id, nickname, email, first_name, last_name, 
               date_of_birth, about, avatar, is_private
        FROM users WHERE id = ?
    `, userID).Scan(
		&profile.ID, &profile.Nickname, &profile.Email,
		&profile.FirstName, &profile.LastName, &profile.DateOfBirth,
		&profile.About, &profile.Avatar, &profile.IsPrivate,
	)

	if err != nil {
		http.Error(w, `{"error": "Profile not found"}`, http.StatusNotFound)
		return
	}

	// Return profile as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(profile)
}

// Get current user's follow counts
func GetMyFollowCountHandler(w http.ResponseWriter, r *http.Request) {
	// Get token from header
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")

	// Get user ID from token
	userID, err := GetUserIDBySessionToken(token)
	if err != nil {
		http.Error(w, `{"error": "Invalid session"}`, http.StatusUnauthorized)
		return
	}

	// Get follower count
	var followers int
	err = db.DB.QueryRow(`
        SELECT COUNT(*) FROM followers 
        WHERE followed_id = ? AND status = 'accepted'
    `, userID).Scan(&followers)
	if err != nil {
		http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		return
	}

	// Get following count
	var following int
	err = db.DB.QueryRow(`
        SELECT COUNT(*) FROM followers 
        WHERE follower_id = ? AND status = 'accepted'
    `, userID).Scan(&following)
	if err != nil {
		http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		return
	}

	// Return counts as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{
		"followers": followers,
		"following": following,
	})
}

func GetFollowRequestsHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	userID, err := GetUserIDBySessionToken(token)
	if err != nil {
		http.Error(w, `{"error": "Invalid session"}`, http.StatusUnauthorized)
		return
	}

	// Query pending follow requests
	rows, err := db.DB.Query(`
        SELECT f.id, u.id, u.nickname, u.avatar, f.created_at
        FROM followers f
        JOIN users u ON f.follower_id = u.id
        WHERE f.followed_id = ? AND f.status = 'pending'
        ORDER BY f.created_at DESC
    `, userID)
	if err != nil {
		http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var requests []map[string]interface{}
	for rows.Next() {
		var id, followerID int
		var nickname, avatar string
		var createdAt time.Time
		err := rows.Scan(&id, &followerID, &nickname, &avatar, &createdAt)
		if err != nil {
			continue
		}

		requests = append(requests, map[string]interface{}{
			"request_id": id,
			"user_id":    followerID,
			"nickname":   nickname,
			"avatar":     avatar,
			"created_at": createdAt.Format(time.RFC3339),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"requests": requests,
	})
}

func ProcessFollowRequestHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	userID, err := GetUserIDBySessionToken(token)
	if err != nil {
		http.Error(w, `{"error": "Invalid session"}`, http.StatusUnauthorized)
		return
	}

	// Parse request
	var req struct {
		RequestID int    `json:"request_id"`
		Action    string `json:"action"` // "accept" or "decline"
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid request"}`, http.StatusBadRequest)
		return
	}

	// Validate action
	if req.Action != "accept" && req.Action != "decline" {
		http.Error(w, `{"error": "Invalid action"}`, http.StatusBadRequest)
		return
	}

	// Get the follower ID before updating (for notification)
	var followerID int
	err = db.DB.QueryRow(`
		SELECT follower_id FROM followers
		WHERE id = ? AND followed_id = ? AND status = 'pending'
	`, req.RequestID, userID).Scan(&followerID)
	if err != nil {
		http.Error(w, `{"error": "Request not found"}`, http.StatusNotFound)
		return
	}

	// Update the request
	var status string
	if req.Action == "accept" {
		status = "accepted"
	} else {
		status = "declined"
	}

	result, err := db.DB.Exec(`
        UPDATE followers
        SET status = ?
        WHERE id = ? AND followed_id = ? AND status = 'pending'
    `, status, req.RequestID, userID)
	if err != nil {
		http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, `{"error": "Request not found or already processed"}`, http.StatusNotFound)
		return
	}

	// Mark the original follow_request notification as seen
	_, err = db.DB.Exec(`
		UPDATE notifications
		SET seen = 1
		WHERE receiver_id = ? AND sender_id = ? AND type = 'follow_request'
	`, userID, followerID)
	if err != nil {
		log.Printf("❌ Error marking follow_request notification as seen: %v", err)
		// Don't return error here as it's not critical for the main operation
	} else {
		log.Printf("✅ Successfully marked follow_request notification as seen for user %d from user %d", userID, followerID)
	}

	// Send notification to the follower about the response
	var responderNickname string
	err = db.DB.QueryRow("SELECT nickname FROM users WHERE id = ?", userID).Scan(&responderNickname)
	if err != nil {
		log.Printf("Error getting responder nickname for follow response notification: %v", err)
		responderNickname = "Someone" // Fallback
	}

	var notificationType, notificationMessage string
	if req.Action == "accept" {
		notificationType = "follow_accepted"
		notificationMessage = fmt.Sprintf("%s accepted your follow request", responderNickname)
	} else {
		notificationType = "follow_declined"
		notificationMessage = fmt.Sprintf("%s declined your follow request", responderNickname)
	}

	log.Printf("🔔 About to send follow response notification: type=%s, to=%d, from=%d, message=%s", notificationType, followerID, userID, notificationMessage)
	err = CreateAndBroadcastNotification(followerID, userID, 0, notificationType, notificationMessage, nil)
	if err != nil {
		log.Printf("❌ Error broadcasting %s notification to user %d: %v", notificationType, followerID, err)
	} else {
		log.Printf("✅ Successfully sent %s notification to user %d from user %d", notificationType, followerID, userID)
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  status,
		"message": fmt.Sprintf("Request %sed", req.Action),
	})
}

func FollowersListHandler(w http.ResponseWriter, r *http.Request) {
	// Get nickname from query params
	nickname := r.URL.Query().Get("nickname")
	if nickname == "" {
		http.Error(w, `{"error": "Nickname required"}`, http.StatusBadRequest)
		return
	}

	// Get target user ID
	var targetID int
	err := db.DB.QueryRow("SELECT id FROM users WHERE nickname = ?", nickname).Scan(&targetID)
	if err != nil {
		http.Error(w, `{"error": "User not found"}`, http.StatusNotFound)
		return
	}

	// Query followers (only accepted)
	rows, err := db.DB.Query(`
        SELECT u.id, u.nickname, u.first_name, u.last_name, u.avatar
        FROM followers f
        JOIN users u ON f.follower_id = u.id
        WHERE f.followed_id = ? AND f.status = 'accepted'
        ORDER BY f.created_at DESC
    `, targetID)
	if err != nil {
		http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var followers []map[string]interface{}
	for rows.Next() {
		var id int
		var nickname, firstName, lastName, avatar string
		err := rows.Scan(&id, &nickname, &firstName, &lastName, &avatar)
		if err != nil {
			continue
		}

		followers = append(followers, map[string]interface{}{
			"id":         id,
			"nickname":   nickname,
			"first_name": firstName,
			"last_name":  lastName,
			"avatar":     avatar,
		})
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"profile_nickname": nickname,
		"followers":        followers,
	})
}

// FollowingListHandler shows who a user is following
func FollowingListHandler(w http.ResponseWriter, r *http.Request) {
	// Get nickname from query params
	nickname := r.URL.Query().Get("nickname")
	if nickname == "" {
		http.Error(w, `{"error": "Nickname required"}`, http.StatusBadRequest)
		return
	}

	// Get target user ID
	var targetID int
	err := db.DB.QueryRow("SELECT id FROM users WHERE nickname = ?", nickname).Scan(&targetID)
	if err != nil {
		http.Error(w, `{"error": "User not found"}`, http.StatusNotFound)
		return
	}

	// Query following (only accepted)
	rows, err := db.DB.Query(`
        SELECT u.id, u.nickname, u.first_name, u.last_name, u.avatar
        FROM followers f
        JOIN users u ON f.followed_id = u.id
        WHERE f.follower_id = ? AND f.status = 'accepted'
        ORDER BY f.created_at DESC
    `, targetID)
	if err != nil {
		http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var following []map[string]interface{}
	for rows.Next() {
		var id int
		var nickname, firstName, lastName, avatar string
		err := rows.Scan(&id, &nickname, &firstName, &lastName, &avatar)
		if err != nil {
			continue
		}

		following = append(following, map[string]interface{}{
			"id":         id,
			"nickname":   nickname,
			"first_name": firstName,
			"last_name":  lastName,
			"avatar":     avatar,
		})
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"profile_nickname": nickname,
		"following":        following,
	})
}

// func GetFollowersHandler(w http.ResponseWriter, r *http.Request) {
// 	models.EnableCors(&w)

// 	testData := []map[string]interface{}{
// 		{
// 			"id":         1,
// 			"first_name": "Test",
// 			"last_name":  "User 1",
// 			"nickname":   "testuser1",
// 		},
// 		{
// 			"id":         2,
// 			"first_name": "Test",
// 			"last_name":  "User 2",
// 			"nickname":   "testuser2",
// 		},
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(testData)
// }

// Add this to your post.go or create a new followers.go file
func GetFollowersHandler(w http.ResponseWriter, r *http.Request) {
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

	// Get status filter from query params
	status := r.URL.Query().Get("status")
	if status == "" {
		status = "accepted" // Default to accepted followers
	}

	// Query to get followers
	query := `
        SELECT
            u.id,
            u.first_name,
            u.last_name,
            u.nickname,
            u.avatar
        FROM followers f
        JOIN users u ON f.follower_id = u.id
        WHERE f.followed_id = ? AND f.status = ?
        ORDER BY u.first_name, u.last_name`

	rows, err := db.DB.Query(query, currentUserID, status)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var followers []map[string]interface{}
	for rows.Next() {
		var (
			id        int
			firstName string
			lastName  string
			nickname  string
			avatar    string
		)

		err := rows.Scan(&id, &firstName, &lastName, &nickname, &avatar)
		if err != nil {
			log.Printf("Row scan error: %v", err)
			continue
		}

		follower := map[string]interface{}{
			"id":         id,
			"first_name": firstName,
			"last_name":  lastName,
			"nickname":   nickname,
			"avatar":     avatar,
		}

		followers = append(followers, follower)
	}

	if err = rows.Err(); err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(followers)
}

// GetUserFollowCountHandler gets follow counts for any user by ID or nickname
func GetUserFollowCountHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	// Debug logging
	log.Printf("Received request with query params: %v", r.URL.Query())
	// Get user ID or nickname from query params
	userIDStr := r.URL.Query().Get("user_id")
	nickname := r.URL.Query().Get("nickname")

	log.Printf("Nickname: %s, UserID: %s", nickname, userIDStr)

	var userID int
	var err error

	fmt.Println(userID)

	// If user_id is provided, use it directly
	if userIDStr != "" {
		userID, err = strconv.Atoi(userIDStr)
		if err != nil {
			http.Error(w, `{"error": "Invalid user ID"}`, http.StatusBadRequest)
			return
		}
	} else if nickname != "" {
		// If nickname is provided, get the user ID from the nickname
		err = db.DB.QueryRow("SELECT id FROM users WHERE nickname = ?", nickname).Scan(&userID)
		if err != nil {
			http.Error(w, `{"error": "User not found"}`, http.StatusNotFound)
			return
		}
	} else {
		http.Error(w, `{"error": "Either user_id or nickname is required"}`, http.StatusBadRequest)
		return
	}

	// Get follower count
	var followers int
	err = db.DB.QueryRow(`
		SELECT COUNT(*) FROM followers 
		WHERE followed_id = ? AND status = 'accepted'
	`, userID).Scan(&followers)
	if err != nil {
		http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		return
	}

	// Get following count
	var following int
	err = db.DB.QueryRow(`
		SELECT COUNT(*) FROM followers 
		WHERE follower_id = ? AND status = 'accepted'
	`, userID).Scan(&following)
	if err != nil {
		http.Error(w, `{"error": "Database error"}`, http.StatusInternalServerError)
		return
	}

	log.Printf("User ID: %d", userID)
	log.Printf("Followers Count: %d", followers)
	log.Printf("Following Count: %d", following)

	log.Printf("followers: %d, following: %d", followers, following)

	// Return counts as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{
		"followers": followers,
		"following": following,
	})
}
