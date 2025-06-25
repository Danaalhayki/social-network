// group_chat_ws.go
package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"social/backend/pkg/db"
	"social/backend/pkg/models"

	"github.com/gorilla/websocket"
)

// Group chat connection management
var (
	groupUsers = make(map[string]map[int]*websocket.Conn) // Map of groupID -> userID -> connection
	groupMu    sync.Mutex
)

// GroupWebsocketHandler handles websocket connections for group chats
func GroupWebsocketHandler(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("session_token")
	groupID := r.URL.Query().Get("group_id")

	if token == "" {
		http.Error(w, "Missing session token", http.StatusUnauthorized)
		return
	}

	if groupID == "" {
		http.Error(w, "Missing group ID", http.StatusBadRequest)
		return
	}

	// Authenticate user
	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM Sessions WHERE token = ? AND expires_at > CURRENT_TIMESTAMP", token).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Verify user is a member of the group
	groupIDInt, err := strconv.Atoi(groupID)
	if err != nil {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}

	var isMember bool
	err = db.DB.QueryRow("SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ? AND status = 'accepted'",
		groupIDInt, userID).Scan(&isMember)
	if err != nil {
		http.Error(w, "You are not a member of this group", http.StatusForbidden)
		return
	}

	// Upgrade connection to WebSocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}

	// Add user to group connections
	groupMu.Lock()
	if groupUsers[groupID] == nil {
		groupUsers[groupID] = make(map[int]*websocket.Conn)
	}
	groupUsers[groupID][userID] = conn

	// Update the user's online status
	_ = db.ChangeOnlineStatus(userID, true)

	log.Printf("User %d joined group chat %s. Active members: %d", userID, groupID, len(groupUsers[groupID]))
	groupMu.Unlock()

	// Send notification to all group members that user joined
	go broadcastGroupPresence(groupIDInt)

	// Handle messages for this connection
	handleGroupMessages(conn, groupID, userID)
}

// handleGroupMessages handles incoming messages for a group chat
func handleGroupMessages(conn *websocket.Conn, groupID string, userID int) {
	groupIDInt, _ := strconv.Atoi(groupID)

	// When user disconnects, remove them from the group chat
	defer func() {
		groupMu.Lock()
		delete(groupUsers[groupID], userID)
		if len(groupUsers[groupID]) == 0 {
			delete(groupUsers, groupID)
		}

		// Update online status if user is disconnected from all chats
		stillConnected := false
		for _, conn := range users {
			if conn != nil && strconv.Itoa(userID) == conn.RemoteAddr().String() {
				stillConnected = true
				break
			}
		}

		if !stillConnected {
			_ = db.ChangeOnlineStatus(userID, false)
		}

		log.Printf("User %d left group chat %s. Remaining members: %d", userID, groupID, len(groupUsers[groupID]))
		groupMu.Unlock()
		conn.Close()

		// Let other members know this user left
		go broadcastGroupPresence(groupIDInt)
	}()

	// Message handling loop
	for {
		var msg models.GroupMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Printf("Error reading message from user %d in group %s: %v", userID, groupID, err)
			break
		}

		// Get sender info
		senderUsername, _ := db.GetUserUsernameByID(userID)
		senderNickname, _ := db.GetUserNicknameByID(userID)

		// Set message metadata
		msg.SenderID = userID
		msg.SenderUsername = senderUsername
		msg.SenderNickname = senderNickname
		msg.GroupID = groupIDInt
		msg.Timestamp = time.Now()

		// Handle message types
		if msg.Type == "fetchHistory" {
			// Fetch group chat history
			history, err := db.GetGroupMessages(groupIDInt, msg.Offset, msg.Limit)
			if err == nil {
				// Enrich messages with sender info
				for i := range history {
					history[i].SenderUsername, _ = db.GetUserUsernameByID(history[i].SenderID)
					history[i].SenderNickname, _ = db.GetUserNicknameByID(history[i].SenderID)
				}

				response := map[string]interface{}{
					"type":    "fetchHistory",
					"history": history,
				}
				_ = conn.WriteJSON(response)
			} else {
				log.Printf("Error fetching group history: %v", err)
			}
			continue
		}

		// For regular messages, save to database and broadcast
		if msg.Content != "" {
			err = db.InsertGroupMessage(msg.Content, userID, groupIDInt, msg.Timestamp)
			if err != nil {
				log.Printf("Error saving group message: %v", err)
				continue
			}

			// Broadcast to all connected group members
			broadcastGroupMessage(msg)
		}
	}
}

// broadcastGroupMessage sends a message to all members of a group
func broadcastGroupMessage(msg models.GroupMessage) {
	groupID := strconv.Itoa(msg.GroupID)

	groupMu.Lock()
	defer groupMu.Unlock()

	// Send to all connected members
	for memberID, conn := range groupUsers[groupID] {
		err := conn.WriteJSON(msg)
		if err != nil {
			log.Printf("Error sending message to user %d: %v", memberID, err)
		}
	}
}

// broadcastGroupPresence sends the current member list to all connected members
func broadcastGroupPresence(groupID int) {
	groupIDStr := strconv.Itoa(groupID)

	// Get group info
	var groupName string
	err := db.DB.QueryRow("SELECT name FROM groups WHERE id = ?", groupID).Scan(&groupName)
	if err != nil {
		log.Printf("Error getting group info: %v", err)
		return
	}

	// Get all members of the group
	rows, err := db.DB.Query(`
		SELECT u.id, u.username, COALESCE(u.nickname, '') as nickname, COALESCE(u.avatar, '') as avatar
		FROM group_members gm
		JOIN users u ON gm.user_id = u.id
		WHERE gm.group_id = ? AND gm.status = 'accepted'
	`, groupID)

	if err != nil {
		log.Printf("Error getting group members: %v", err)
		return
	}
	defer rows.Close()

	var members []map[string]interface{}
	for rows.Next() {
		var id int
		var username, nickname, avatar string
		err := rows.Scan(&id, &username, &nickname, &avatar)
		if err != nil {
			continue
		}

		// Check if member is online in this group chat
		groupMu.Lock()
		isOnline := groupUsers[groupIDStr] != nil && groupUsers[groupIDStr][id] != nil
		groupMu.Unlock()

		members = append(members, map[string]interface{}{
			"userID":   id,
			"username": username,
			"nickname": nickname,
			"avatar":   avatar,
			"online":   isOnline,
		})
	}

	// Create presence update message
	presenceMsg := map[string]interface{}{
		"type":      "groupPresence",
		"groupID":   groupID,
		"groupName": groupName,
		"members":   members,
		"timestamp": time.Now().UnixNano(),
	}

	// Send to all connected members
	groupMu.Lock()
	for _, conn := range groupUsers[groupIDStr] {
		err := conn.WriteJSON(presenceMsg)
		if err != nil {
			log.Printf("Error sending presence update: %v", err)
		}
	}
	groupMu.Unlock()
}

// GetUserGroupsHandler returns all groups a user is a member of
func GetUserGroupsHandler2(w http.ResponseWriter, r *http.Request) {
	// Get token from header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "Missing auth header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	// Validate token
	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get groups where user is a member with 'accepted' status
	rows, err := db.DB.Query(`
		SELECT g.id, g.name, g.description, g.creator_id, g.created_at,
		       (SELECT COUNT(*) FROM group_members WHERE group_id = g.id AND status = 'accepted') as member_count
		FROM groups g
		JOIN group_members gm ON g.id = gm.group_id
		WHERE gm.user_id = ? AND gm.status = 'accepted'
		ORDER BY g.created_at DESC
	`, userID)

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var groups []map[string]interface{}
	for rows.Next() {
		var id, creatorID, memberCount int
		var name, description string
		var createdAt time.Time

		err := rows.Scan(&id, &name, &description, &creatorID, &createdAt, &memberCount)
		if err != nil {
			continue
		}

		// Get last message info
		var lastMessage string
		var lastMessageTime time.Time
		var senderName string

		err = db.DB.QueryRow(`
			SELECT gm.content, gm.created_at, COALESCE(u.nickname, u.username) 
			FROM group_messages gm
			JOIN users u ON gm.sender_id = u.id
			WHERE gm.group_id = ?
			ORDER BY gm.created_at DESC
			LIMIT 1
		`, id).Scan(&lastMessage, &lastMessageTime, &senderName)

		// Default values if no messages
		if err != nil {
			lastMessage = ""
			lastMessageTime = createdAt
			senderName = ""
		}

		groups = append(groups, map[string]interface{}{
			"id":            id,
			"name":          name,
			"description":   description,
			"creator_id":    creatorID,
			"created_at":    createdAt,
			"member_count":  memberCount,
			"last_message":  lastMessage,
			"last_sender":   senderName,
			"last_activity": lastMessageTime,
		})
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"groups": groups,
	})
}
