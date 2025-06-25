package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"sync"
	"time"

	"social/backend/pkg/db"

	"github.com/gorilla/websocket"
)

var (
	notificationUsers = make(map[int]*websocket.Conn) // userID -> connection
	notificationMu    sync.Mutex
)

// NotificationWebsocketHandler handles WebSocket connections for real-time notifications
func NotificationWebsocketHandler(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("session_token")
	if token == "" {
		log.Printf("❌ Missing session token in WebSocket connection attempt")
		http.Error(w, "Missing session token", http.StatusUnauthorized)
		return
	}

	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		log.Printf("❌ Invalid or expired session token in WebSocket connection: %v", err)
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	log.Printf("🔌 User %d attempting to connect to notification WebSocket", userID)

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("❌ WebSocket upgrade error for user %d: %v", userID, err)
		return
	}

	// Set up ping-pong to keep connection alive and detect stale connections
	pingInterval := 30 * time.Second
	pongWait := 60 * time.Second

	conn.SetReadLimit(512) // Max message size
	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	// Register this connection for the user
	notificationMu.Lock()
	// Close existing connection if any
	if existingConn, ok := notificationUsers[userID]; ok {
		log.Printf("🔄 Closing existing connection for user %d", userID)
		existingConn.Close()
	}
	notificationUsers[userID] = conn
	log.Printf("✅ User %d connected to notification WebSocket. Total connections: %d", userID, len(notificationUsers))
	notificationMu.Unlock()

	// Start ping sender goroutine
	go func() {
		ticker := time.NewTicker(pingInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				notificationMu.Lock()
				if c, ok := notificationUsers[userID]; ok {
					c.SetWriteDeadline(time.Now().Add(pingInterval))
					if err := c.WriteMessage(websocket.PingMessage, nil); err != nil {
						log.Printf("❌ Error sending ping to user %d: %v", userID, err)
						notificationMu.Unlock()
						return // Exit goroutine if ping fails
					}
				}
				notificationMu.Unlock()
			}
		}
	}()

	// Keep connection alive by reading messages in a separate goroutine
	// This handles pong messages and client-initiated close messages
	go func() {
		defer func() {
			// Clean up when connection closes
			notificationMu.Lock()
			delete(notificationUsers, userID)
			log.Printf("🔌 User %d disconnected from notification WebSocket. Remaining connections: %d", userID, len(notificationUsers))
			notificationMu.Unlock()
			conn.Close()
		}()

		for {
			// Read messages (mainly for pong responses and close messages)
			_, _, err := conn.ReadMessage()
			if err != nil {
				// Log the error for debugging purposes
				log.Printf("🔌 WebSocket read error for user %d: %v", userID, err)
				break // Exit loop on read error (connection closed)
			}
		}
	}()

	// Keep the main goroutine alive to maintain the connection
	// We'll use a channel to wait for the connection to close
	done := make(chan struct{})

	// Wait for the connection to close
	go func() {
		for {
			if _, ok := notificationUsers[userID]; !ok {
				close(done)
				return
			}
			time.Sleep(1 * time.Second)
		}
	}()

	<-done
}

// BroadcastNotification sends a notification to a specific user if they're connected
func BroadcastNotification(receiverID int, notification map[string]interface{}) {
	notificationMu.Lock()
	defer notificationMu.Unlock()

	if conn, exists := notificationUsers[receiverID]; exists {
		err := conn.WriteJSON(map[string]interface{}{
			"type": "notification",
			"data": notification,
		})
		if err != nil {
			log.Printf("❌ Error sending notification to user %d: %v", receiverID, err)
			delete(notificationUsers, receiverID)
		} else {
			log.Printf("✅ Successfully sent notification to user %d: %s", receiverID, notification["type"])
		}
	} else {
		log.Printf("⚠️ User %d not connected to receive notification: %s", receiverID, notification["type"])
	}
}

// CreateAndBroadcastNotification creates a notification in the database and broadcasts it
// It includes deduplication logic to prevent duplicate notifications
func CreateAndBroadcastNotification(receiverID, senderID, groupID int, notifType, message string, tx *sql.Tx) error {
	var dbExec db.Execer = db.DB
	var dbQuery db.QueryRower = db.DB
	var currentTx *sql.Tx

	// If a transaction is provided, use it. Otherwise, start a new one.
	if tx != nil {
		dbExec = tx
		dbQuery = tx
	} else {
		var err error
		currentTx, err = db.DB.Begin()
		if err != nil {
			log.Printf("Error beginning transaction for notification: %v", err)
			return err
		}
		dbExec = currentTx
		dbQuery = currentTx
		defer func() {
			if p := recover(); p != nil {
				_ = currentTx.Rollback()
				panic(p) // re-throw panic after rollback
			} else if err != nil { // Check if err is still non-nil after the function completes
				_ = currentTx.Rollback()
			} else {
				_ = currentTx.Commit()
			}
		}()
	}

	// Check for existing notification to prevent duplicates
	var existingID int
	checkQuery := `
		SELECT id FROM notifications
		WHERE receiver_id = ? AND sender_id = ? AND type = ? AND group_id = ?
		AND seen = 0
	`
	err := dbQuery.QueryRow(checkQuery, receiverID, senderID, notifType, groupID).Scan(&existingID)

	if err == nil {
		// Duplicate notification exists, skip creation
		log.Printf("⚠️ Duplicate notification prevented: type=%s, sender=%d, receiver=%d, group=%d",
			notifType, senderID, receiverID, groupID)
		return nil
	} else if err != sql.ErrNoRows {
		// Real error occurred
		log.Printf("Error checking for duplicate notification: %v", err)
		return err
	}

	// Insert into database within the transaction
	result, err := dbExec.Exec(`
		INSERT INTO notifications (receiver_id, sender_id, group_id, type, message, seen)
		VALUES (?, ?, ?, ?, ?, ?)
	`, receiverID, senderID, groupID, notifType, message, false)
	if err != nil {
		log.Printf("Error creating notification within transaction: %v", err)
		return err
	}

	// Get the notification ID
	notificationID, err := result.LastInsertId()
	if err != nil {
		log.Printf("Error getting last insert ID for notification: %v", err)
		return err
	}

	// Get sender details for broadcasting within the transaction
	var senderNickname, senderAvatar string
	err = dbQuery.QueryRow("SELECT nickname, avatar FROM users WHERE id = ?", senderID).Scan(&senderNickname, &senderAvatar)
	if err != nil && err != sql.ErrNoRows { // Handle no rows gracefully, but log other errors
		log.Printf("Error getting sender details for notification: %v", err)
		return err
	}

	// Get group name if applicable within the transaction
	var groupName string
	if groupID > 0 {
		err = dbQuery.QueryRow("SELECT name FROM groups WHERE id = ?", groupID).Scan(&groupName)
		if err != nil && err != sql.ErrNoRows {
			log.Printf("Error getting group name for notification: %v", err)
			return err
		}
	}

	// Broadcast real-time notification (this is outside the DB transaction as it's a separate concern)
	notification := map[string]interface{}{
		"id":            notificationID,
		"sender_id":     senderID,
		"group_id":      groupID,
		"type":          notifType,
		"message":       message,
		"seen":          false,
		"created_at":    time.Now(), // Use current time for broadcast, DB has its own timestamp
		"user_nickname": senderNickname,
		"user_avatar":   senderAvatar,
		"group_name":    groupName,
	}

	BroadcastNotification(receiverID, notification)
	return nil
}
