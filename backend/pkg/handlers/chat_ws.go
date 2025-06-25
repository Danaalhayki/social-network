package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"social/backend/pkg/db"
	"social/backend/pkg/models"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var (
	users       = make(map[string]*websocket.Conn)
	chatHistory = make(map[string][]models.Message)
	mu          sync.Mutex
)

func handleMessages(conn *websocket.Conn, userID string) {
	defer func() {
		mu.Lock()
		useridint, err := strconv.Atoi(userID)
		if err == nil {
			_ = db.ChangeOnlineStatus(useridint, false)
		}
		delete(users, userID)
		log.Printf("User %s disconnected. Active connections: %v", userID, users)
		mu.Unlock()
		conn.Close()
	}()

	mu.Lock()
	useridint, err := strconv.Atoi(userID)
	if err == nil {
		_ = db.ChangeOnlineStatus(useridint, true)
	}
	users[userID] = conn
	log.Printf("User %s connected. Active connections: %v", userID, users)
	mu.Unlock()

	for {
		var msg models.Message
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Printf("Error reading message from user %s: %v", userID, err)
			break
		}

		senderUsername, _ := db.GetUserUsernameByID(msg.SenderID)
		msg.SenderUsername = senderUsername
		msg.Timestamp = time.Now()

		if msg.Type == "typing" {
			if receiverConn, ok := users[strconv.Itoa(msg.ReceiverID)]; ok {
				receiverConn.WriteJSON(map[string]interface{}{
					"type":       "typing",
					"senderId":   msg.SenderID,
					"senderName": msg.SenderUsername,
				})
			}
			continue
		}

		if msg.Type == "fetchHistory" {
			history, err := db.GetMessages(msg.SenderID, msg.ReceiverID, msg.Offset, msg.Limit)
			if err == nil {
				for i := range history {
					history[i].SenderUsername, _ = db.GetUserUsernameByID(history[i].SenderID)
				}
				response := map[string]interface{}{
					"type":    "fetchHistory",
					"history": history,
				}
				_ = conn.WriteJSON(response)
			}
			continue
		}

		if msg.Text != "" || msg.Image != "" || msg.Gif != "" {
			// Use the new function that supports media
			_ = db.InsertMessageWithMedia(msg.Text, msg.Image, msg.Gif, msg.SenderID, msg.ReceiverID, msg.Timestamp)
		}

		recipientConn, ok := users[strconv.Itoa(msg.ReceiverID)]
		if ok {
			_ = recipientConn.WriteJSON(msg)
		} else {
			// User is not connected to chat - send notification with media support
			if msg.Image != "" || msg.Gif != "" {
				go sendChatNotificationWithMedia(msg.ReceiverID, msg.SenderID, msg.Text, msg.Image, msg.Gif)
			} else {
				go sendChatNotification(msg.ReceiverID, msg.SenderID, msg.Text)
			}
		}

		_ = conn.WriteJSON(msg)
	}
}

func WebsocketHandler(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("session_token")
	if token == "" {
		http.Error(w, "Missing session token", http.StatusUnauthorized)
		return
	}

	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM Sessions WHERE token = ? AND expires_at > CURRENT_TIMESTAMP", token).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}

	mu.Lock()
	users[strconv.Itoa(userID)] = conn
	mu.Unlock()

	// Send initial user list immediately
	connectedUsers, _ := db.GetConnectedUsers(userID)
	interactedUsers, _ := db.GetUsersWithInteractions(userID)

	var inUserList []map[string]any
	for _, user := range interactedUsers {
		intUser, _ := strconv.Atoi(getOpposite(userID, user))
		username, _ := db.GetUserUsernameByID(intUser)
		status, _ := db.GetUserStatus(intUser)
		inUserList = append(inUserList, map[string]any{
			"username": username,
			"userID":   intUser,
			"status":   status,
		})
	}

	var userList []map[string]any
	for _, user := range connectedUsers {
		status, _ := db.GetUserStatus(user.ID)
		userList = append(userList, map[string]any{
			"username": user.Username,
			"userID":   user.ID,
			"status":   status,
		})
	}

	_ = conn.WriteJSON(map[string]interface{}{
		"type":         "userList",
		"users":        userList,
		"usersIN":      inUserList,
		"currentusrID": strconv.Itoa(userID),
		"timestamp":    time.Now().UnixNano(),
	})

	go BroadcastUsers()
	go handleMessages(conn, strconv.Itoa(userID))
}

func BroadcastUsers() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		<-ticker.C
		mu.Lock()
		for userID, conn := range users {
			intUserID, _ := strconv.Atoi(userID)
			connectedUsers, err := db.GetConnectedUsers(intUserID)
			if err != nil {
				log.Println("Error retrieving connected users from DB:", err)
				continue
			}

			interactedMessages, _ := db.GetUsersWithInteractions(intUserID)

			// Create a map of interacted user IDs for efficient lookup
			interactedUserIDs := make(map[int]bool)
			var inUserList []map[string]any
			for _, msg := range interactedMessages {
				intUser, _ := strconv.Atoi(getOpposite(intUserID, msg))
				if _, exists := interactedUserIDs[intUser]; !exists {
					interactedUserIDs[intUser] = true
					username, _ := db.GetUserUsernameByID(intUser)
					status, _ := db.GetUserStatus(intUser)
					inUserList = append(inUserList, map[string]any{
						"username": username,
						"userID":   intUser,
						"status":   status,
					})
				}
			}

			// Filter connected users to exclude those in the interacted list
			var userList []map[string]any
			for _, user := range connectedUsers {
				if _, isInteracted := interactedUserIDs[user.ID]; !isInteracted {
					status, _ := db.GetUserStatus(user.ID)
					userList = append(userList, map[string]any{
						"username": user.Username,
						"userID":   user.ID,
						"status":   status,
					})
				}
			}

			_ = conn.WriteJSON(map[string]interface{}{
				"type":         "userList",
				"users":        userList,
				"usersIN":      inUserList,
				"currentusrID": userID,
				"timestamp":    time.Now().UnixNano(),
			})
		}
		mu.Unlock()
	}
}

func getOpposite(userID int, msg models.Message) string {
	if msg.SenderID == userID {
		return strconv.Itoa(msg.ReceiverID)
	}
	return strconv.Itoa(msg.SenderID)
}

// sendChatNotification sends a notification when a user receives a chat message but is not online in chat
func sendChatNotification(receiverID, senderID int, messageText string) {
	// Get sender details
	var senderNickname string
	err := db.DB.QueryRow("SELECT nickname FROM users WHERE id = ?", senderID).Scan(&senderNickname)
	if err != nil {
		log.Printf("Error getting sender nickname: %v", err)
		return
	}

	// Create notification data
	notification := map[string]interface{}{
		"id":            0, // Chat notifications don't need database storage
		"sender_id":     senderID,
		"receiver_id":   receiverID,
		"type":          "chat_message",
		"message":       "New message from " + senderNickname,
		"chat_preview":  messageText,
		"image_preview": "", // No image for text-only messages
		"gif_preview":   "", // No gif for text-only messages
		"seen":          false,
		"created_at":    time.Now(),
		"user_nickname": senderNickname,
	}

	// Send real-time notification
	log.Printf("Attempting to broadcast chat notification to receiver %d: %v", receiverID, notification["message"])
	BroadcastNotification(receiverID, notification)
}

// saveChatFile saves uploaded files for chat messages
func saveChatFile(file multipart.File, header *multipart.FileHeader, messageID int, userNickname string, fileType string) (string, error) {
	uploadDir := filepath.Join("backend", "pkg", "db", "Img", "ChatMedia")
	absUploadDir, err := filepath.Abs(uploadDir)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute path: %v", err)
	}
	if err := os.MkdirAll(absUploadDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create upload directory: %v", err)
	}

	// Get file extension
	ext := filepath.Ext(header.Filename)

	// Generate filename: messageid_user.nickname_type_originalname
	originalName := strings.TrimSuffix(filepath.Base(header.Filename), ext)
	safeNickname := strings.ReplaceAll(userNickname, " ", "_")
	newFilename := fmt.Sprintf("%d_%s_%s_%s%s", messageID, safeNickname, fileType, originalName, ext)
	filePath := filepath.Join(absUploadDir, newFilename)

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

	// Return relative path for database storage
	return filepath.Join("/backend/pkg/db/Img/ChatMedia", newFilename), nil
}

// ChatUploadHandler handles file uploads for chat messages
func ChatUploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse multipart form
	err := r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		http.Error(w, "Error parsing form data", http.StatusBadRequest)
		return
	}

	// Get session token and validate
	token := r.FormValue("session_token")
	if token == "" {
		http.Error(w, "Missing session token", http.StatusUnauthorized)
		return
	}

	var userID int
	err = db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?", token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Get receiver ID
	receiverIDStr := r.FormValue("receiver_id")
	receiverID, err := strconv.Atoi(receiverIDStr)
	if err != nil {
		http.Error(w, "Invalid receiver ID", http.StatusBadRequest)
		return
	}

	// Get message content (optional)
	content := r.FormValue("content")

	// Create message record first to get ID
	messageTimestamp := time.Now()
	err = db.InsertMessageWithMedia(content, "", "", userID, receiverID, messageTimestamp)
	if err != nil {
		http.Error(w, "Error saving message", http.StatusInternalServerError)
		return
	}

	// Get the message ID (we'll need to modify the InsertMessageWithMedia to return ID)
	var messageID int
	err = db.DB.QueryRow("SELECT id FROM messages WHERE sender_id = ? AND receiver_id = ? AND created_at = ? ORDER BY id DESC LIMIT 1",
		userID, receiverID, messageTimestamp).Scan(&messageID)
	if err != nil {
		http.Error(w, "Error retrieving message ID", http.StatusInternalServerError)
		return
	}

	// Get user nickname for file naming
	var userNickname string
	err = db.DB.QueryRow("SELECT nickname FROM users WHERE id = ?", userID).Scan(&userNickname)
	if err != nil {
		http.Error(w, "Error getting user info", http.StatusInternalServerError)
		return
	}

	var imagePath, gifPath string

	// Handle image upload
	if file, header, err := r.FormFile("image"); err == nil {
		defer file.Close()
		imagePath, err = saveChatFile(file, header, messageID, userNickname, "image")
		if err != nil {
			log.Printf("Error saving image: %v", err)
			http.Error(w, "Error saving image", http.StatusInternalServerError)
			return
		}
		// Update message with image path
		_, err = db.DB.Exec("UPDATE messages SET image = ? WHERE id = ?", imagePath, messageID)
		if err != nil {
			http.Error(w, "Error updating message with image", http.StatusInternalServerError)
			return
		}
	}

	// Handle GIF upload
	if file, header, err := r.FormFile("gif"); err == nil {
		defer file.Close()
		gifPath, err = saveChatFile(file, header, messageID, userNickname, "gif")
		if err != nil {
			log.Printf("Error saving GIF: %v", err)
			http.Error(w, "Error saving GIF", http.StatusInternalServerError)
			return
		}
		// Update message with gif path
		_, err = db.DB.Exec("UPDATE messages SET gif = ? WHERE id = ?", gifPath, messageID)
		if err != nil {
			http.Error(w, "Error updating message with GIF", http.StatusInternalServerError)
			return
		}
	}

	// Create response message
	senderUsername, _ := db.GetUserUsernameByID(userID)
	message := models.Message{
		SenderID:       userID,
		ReceiverID:     receiverID,
		SenderUsername: senderUsername,
		Text:           content,
		Image:          imagePath,
		Gif:            gifPath,
		Timestamp:      messageTimestamp,
		Type:           "message",
	}

	// Send to WebSocket if receiver is connected
	mu.Lock()
	if recipientConn, ok := users[strconv.Itoa(receiverID)]; ok {
		_ = recipientConn.WriteJSON(message)
	} else {
		// Send notification with image preview
		go sendChatNotificationWithMedia(receiverID, userID, content, imagePath, gifPath)
	}
	mu.Unlock()

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": message,
	})
}

// sendChatNotificationWithMedia sends a notification when a user receives a chat message with media but is not online in chat
func sendChatNotificationWithMedia(receiverID, senderID int, messageText, imagePath, gifPath string) {
	// Get sender details
	var senderNickname string
	err := db.DB.QueryRow("SELECT nickname FROM users WHERE id = ?", senderID).Scan(&senderNickname)
	if err != nil {
		log.Printf("Error getting sender nickname: %v", err)
		return
	}

	// Determine message preview text
	preview := messageText
	if preview == "" && imagePath != "" {
		preview = "📷 Photo"
	}
	if preview == "" && gifPath != "" {
		preview = "🎬 GIF"
	}
	if preview == "" {
		preview = "📎 Attachment"
	}

	// Create notification data with image preview
	notification := map[string]interface{}{
		"id":            0, // Chat notifications don't need database storage
		"sender_id":     senderID,
		"receiver_id":   receiverID,
		"type":          "chat_message",
		"message":       "New message from " + senderNickname,
		"chat_preview":  preview,
		"image_preview": imagePath, // Add image path for preview
		"gif_preview":   gifPath,   // Add gif path for preview
		"seen":          false,
		"created_at":    time.Now(),
		"user_nickname": senderNickname,
	}

	// Send real-time notification
	log.Printf("Attempting to broadcast chat notification with media to receiver %d: %v", receiverID, notification["message"])
	BroadcastNotification(receiverID, notification)
}
