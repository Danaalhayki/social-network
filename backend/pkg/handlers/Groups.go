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
	"path"
	"path/filepath"
	"social/backend/pkg/db"
	"social/backend/pkg/models"
	"strconv"
	"strings"
	"time"
)

func GetNewestGroupsHandler(w http.ResponseWriter, r *http.Request) {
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

	// Query for the 3 most recent groups
	rows, err := db.DB.Query(`
		SELECT id, name, description, image, created_at 
		FROM groups
		ORDER BY created_at DESC
		LIMIT 3
	`)
	if err != nil {
		http.Error(w, "Error fetching newest users", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var groups []struct {
		ID          int    `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Image       string `json:"image"`
		CreatedAt   string `json:"created_at"`
	}

	// Parse the rows into the users slice
	for rows.Next() {
		var group struct {
			ID          int    `json:"id"`
			Name        string `json:"name"`
			Description string `json:"description"`
			Image       string `json:"image"`
			CreatedAt   string `json:"created_at"`
		}
		if err := rows.Scan(&group.ID, &group.Name, &group.Description, &group.Image, &group.CreatedAt); err != nil {
			http.Error(w, "Error scanning user data", http.StatusInternalServerError)
			return
		}
		// Append user to the list
		groups = append(groups, group)
	}

	// Return the users as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(groups)
}

func ServeGroupImage(w http.ResponseWriter, r *http.Request) {
	// Extract filename from URL
	filename := path.Base(r.URL.Path)

	// Construct full path
	imagePath := filepath.Join("./backend/pkg/db/Img/Group_img", filename)

	http.ServeFile(w, r, imagePath)
}

func CreateGroupsHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Add debug logging
	log.Printf("[DEBUG] Starting group creation process")

	// Extract Bearer token from Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	// Verify session token and get creator ID
	var creatorID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?", token, time.Now()).Scan(&creatorID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Log creator ID
	log.Printf("[DEBUG] Creator ID: %d", creatorID)

	// Parse multipart form (for file upload)
	err = r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		http.Error(w, "Error parsing form data", http.StatusBadRequest)
		return
	}

	// Get form values
	name := r.FormValue("name")
	description := r.FormValue("description")

	if name == "" {
		http.Error(w, "Group name is required", http.StatusBadRequest)
		return
	}

	// Insert group (without image first to get the ID)
	stmt := `INSERT INTO groups (name, description, creator_id) VALUES (?, ?, ?)`
	res, err := db.DB.Exec(stmt, name, description, creatorID)
	if err != nil {
		http.Error(w, "Failed to create group", http.StatusInternalServerError)
		return
	}

	// Get the inserted group ID
	groupID, err := res.LastInsertId()
	if err != nil {
		http.Error(w, "Failed to retrieve group ID", http.StatusInternalServerError)
		return
	}

	// Handle file upload
	var imagePath string
	var dbImagePath string
	file, handler, err := r.FormFile("demo[]")
	if err == nil {
		defer file.Close()

		// Define upload directory
		baseDir := "./backend/pkg/db/Img/Group_img"
		if _, err := os.Stat(baseDir); os.IsNotExist(err) {
			os.MkdirAll(baseDir, os.ModePerm)
		}

		// Get file extension
		fileExt := filepath.Ext(handler.Filename)

		// Create filename: Groupid_GroupName + extension
		safeGroupName := strings.ReplaceAll(name, " ", "_")
		safeGroupName = strings.ToLower(safeGroupName)
		fileName := fmt.Sprintf("%d_%s%s", groupID, safeGroupName, fileExt)

		// Full path for saving the file
		imagePath = filepath.Join(baseDir, fileName)

		// Path to store in database (relative to backend root)
		dbImagePath = filepath.Join("/backend/pkg/db/Img/Group_img", fileName)

		// Create new file
		dst, err := os.Create(imagePath)
		if err != nil {
			http.Error(w, "Failed to save image", http.StatusInternalServerError)
			return
		}
		defer dst.Close()

		// Copy the uploaded file to the filesystem
		if _, err := io.Copy(dst, file); err != nil {
			http.Error(w, "Failed to save image", http.StatusInternalServerError)
			return
		}

		// Update group with full image path
		_, err = db.DB.Exec("UPDATE groups SET image = ? WHERE id = ?", dbImagePath, groupID)
		if err != nil {
			http.Error(w, "Failed to update group with image", http.StatusInternalServerError)
			return
		}
	}

	// Add creator as a member with accepted status
	// memberStmt := `INSERT INTO group_members (group_id, user_id, status) VALUES (?, ?, 'accepted')`
	// _, err = db.DB.Exec(memberStmt, groupID, creatorID)
	// if err != nil {
	// 	http.Error(w, "Failed to add creator to group members", http.StatusInternalServerError)
	// 	return
	// }

	// After group creation, log the group ID
	log.Printf("[DEBUG] Group created with ID: %d", groupID)

	// Add creator as member with explicit transaction
	tx, err := db.DB.Begin()
	if err != nil {
		log.Printf("[ERROR] Failed to start transaction: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Within transaction, add creator as member
	memberStmt := `INSERT INTO group_members (group_id, user_id, status, created_at) 
		VALUES (?, ?, 'accepted', CURRENT_TIMESTAMP)`

	_, err = tx.Exec(memberStmt, groupID, creatorID)
	if err != nil {
		log.Printf("[ERROR] Failed to add creator as member: %v", err)
		tx.Rollback()
		http.Error(w, "Failed to add creator to group members", http.StatusInternalServerError)
		return
	}

	// Verify member was added
	var memberCount int
	err = tx.QueryRow(`SELECT COUNT(*) FROM group_members 
                       WHERE group_id = ? AND user_id = ? AND status = 'accepted'`,
		groupID, creatorID).Scan(&memberCount)

	if err != nil || memberCount == 0 {
		log.Printf("[ERROR] Member verification failed: %v, count: %d", err, memberCount)
		tx.Rollback()
		http.Error(w, "Failed to verify group membership", http.StatusInternalServerError)
		return
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		log.Printf("[ERROR] Failed to commit transaction: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	log.Printf("[INFO] Successfully added creator %d as member of group %d", creatorID, groupID)

	// memberStmt := `INSERT INTO group_members (group_id, user_id, status) VALUES (?, ?, 'accepted')`
	// _, err = db.DB.Exec(memberStmt, groupID, creatorID)
	// if err != nil {
	// 	http.Error(w, "Failed to add creator to group members", http.StatusInternalServerError)
	// 	return
	// }

	// Return success
	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":              "Group created successfully",
		"group_id":             groupID,
		"image":                dbImagePath,
		"creator_id":           creatorID,
		"membership_confirmed": true,
	})
}

func RequestToJoinGroupHandler(w http.ResponseWriter, r *http.Request) {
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
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?", token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	var input struct {
		GroupID int `json:"group_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	// Check if user already has an entry in group_members
	var existing string
	err = db.DB.QueryRow(`
		SELECT status FROM group_members 
		WHERE group_id = ? AND user_id = ?
	`, input.GroupID, userID).Scan(&existing)

	if err == nil {
		http.Error(w, "You have already requested or joined this group", http.StatusConflict)
		return
	}

	// Insert request (status = 'invited')
	_, err = db.DB.Exec(`
		INSERT INTO group_members (group_id, user_id, status)
		VALUES (?, ?, 'invited')
	`, input.GroupID, userID)
	if err != nil {
		http.Error(w, "Failed to request group membership", http.StatusInternalServerError)
		return
	}

	// Get group creator ID for notification
	var creatorID int
	err = db.DB.QueryRow("SELECT creator_id FROM groups WHERE id = ?", input.GroupID).Scan(&creatorID)
	if err != nil {
		http.Error(w, "Failed to get group creator", http.StatusInternalServerError)
		return
	}

	// Create and broadcast notification for the group owner
	err = CreateAndBroadcastNotification(creatorID, userID, input.GroupID, "group_request", "User requested to join your group", nil)
	if err != nil {
		http.Error(w, "Failed to create notification", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Request to join group sent",
	})
}

func HandleJoinRequestDecisionHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse input
	var input struct {
		GroupID int    `json:"group_id"`
		UserID  int    `json:"user_id"`
		Action  string `json:"action"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		log.Printf("[ERROR] Failed to decode input: %v", err)
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// Start transaction
	tx, err := db.DB.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Get group and user details
	var (
		groupName    string
		userNickname string
		userAvatar   string
	)
	err = tx.QueryRow(`
        SELECT g.name, u.nickname, u.avatar 
        FROM groups g 
        JOIN users u ON u.id = ? 
        WHERE g.id = ?`,
		input.UserID, input.GroupID,
	).Scan(&groupName, &userNickname, &userAvatar)

	if err != nil {
		log.Printf("[ERROR] Failed to fetch details: %v", err)
		http.Error(w, "Failed to fetch details", http.StatusInternalServerError)
		return
	}

	// Process the action
	if input.Action == "accept" {
		// Update group_members status to accepted
		_, err = tx.Exec(`
            UPDATE group_members 
            SET status = 'accepted' 
            WHERE group_id = ? AND user_id = ?`,
			input.GroupID, input.UserID,
		)
	} else if input.Action == "deny" {
		// Remove from group_members
		_, err = tx.Exec(`
            DELETE FROM group_members 
            WHERE group_id = ? AND user_id = ?`,
			input.GroupID, input.UserID,
		)
	} else {
		http.Error(w, "Invalid action", http.StatusBadRequest)
		return
	}

	if err != nil {
		log.Printf("[ERROR] Failed to process %s action: %v", input.Action, err)
		http.Error(w, "Failed to process request", http.StatusInternalServerError)
		return
	}

	// Delete the notification
	_, err = tx.Exec(`
        DELETE FROM notifications 
        WHERE sender_id = ? AND group_id = ? AND type = 'group_request'`,
		input.UserID, input.GroupID,
	)
	if err != nil {
		log.Printf("[WARNING] Failed to delete notification: %v", err)
		// Don't return error here as it's not critical
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		http.Error(w, "Failed to complete request", http.StatusInternalServerError)
		return
	}

	// Return success response
	response := map[string]interface{}{
		"success":       true,
		"message":       fmt.Sprintf("Successfully %s request", input.Action+"ed"),
		"group_name":    groupName,
		"user_nickname": userNickname,
		"user_avatar":   userAvatar,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func HandleGroupRequestDecisionHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse input
	var input struct {
		GroupID int    `json:"group_id"`
		UserID  int    `json:"user_id"`
		Action  string `json:"action"` // 'accept' or 'deny'
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		log.Printf("[ERROR] Failed to decode input: %v", err)
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// Verify authentication
	authHeader := r.Header.Get("Authorization")
	token := strings.TrimPrefix(authHeader, "Bearer ")
	var currentUserID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&currentUserID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Make sure the authenticated user is the one accepting/declining the invite
	if currentUserID != input.UserID {
		http.Error(w, "You can only respond to your own invites", http.StatusForbidden)
		return
	}

	// Start transaction
	tx, err := db.DB.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Get group details and verify invite exists
	var groupName string
	err = tx.QueryRow(`
			SELECT g.name 
			FROM groups g
			JOIN group_invites gi ON g.id = gi.group_id
			WHERE g.id = ? AND gi.user_id = ? AND gi.status = 'pending'
		`, input.GroupID, input.UserID).Scan(&groupName)
	if err != nil {
		log.Printf("[ERROR] Failed to fetch group or invite: %v", err)
		http.Error(w, "Invalid group or invite not found", http.StatusNotFound)
		return
	}

	// Process the action
	if input.Action == "accept" {
		// First update the invite status
		_, err = tx.Exec(`
					UPDATE group_invites 
					SET status = 'accepted' 
					WHERE group_id = ? AND user_id = ? AND status = 'pending'
				`, input.GroupID, input.UserID)
		if err != nil {
			http.Error(w, "Failed to update invite status", http.StatusInternalServerError)
			return
		}

		// Then add to group_members
		_, err = tx.Exec(`
					INSERT INTO group_members (group_id, user_id, status)
					VALUES (?, ?, 'accepted')
				`, input.GroupID, input.UserID)
		if err != nil {
			http.Error(w, "Failed to add member to group", http.StatusInternalServerError)
			return
		}
	} else if input.Action == "deny" {
		// Just update the invite status
		_, err = tx.Exec(`
					UPDATE group_invites 
					SET status = 'declined' 
					WHERE group_id = ? AND user_id = ? AND status = 'pending'
				`, input.GroupID, input.UserID)
		if err != nil {
			http.Error(w, "Failed to update invite status", http.StatusInternalServerError)
			return
		}
	} else {
		http.Error(w, "Invalid action", http.StatusBadRequest)
		return
	}

	// Mark notification as read
	_, err = tx.Exec(`
			UPDATE notifications 
			SET seen = 1 
			WHERE receiver_id = ? AND group_id = ? AND type = 'group_invite'
		`, input.UserID, input.GroupID)
	if err != nil {
		log.Printf("[WARNING] Failed to mark notification as read: %v", err)
		// Don't return error here as it's not critical
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		http.Error(w, "Failed to complete request", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success":    true,
		"message":    fmt.Sprintf("Successfully %s group invitation", input.Action+"ed"),
		"group_name": groupName,
		"action":     input.Action,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("[ERROR] Failed to encode response: %v", err)
	}
}

func AcceptInvitationHandler(w http.ResponseWriter, r *http.Request) {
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

	var approverID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?", token, time.Now()).Scan(&approverID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	var input struct {
		GroupID int `json:"group_id"`
		UserID  int `json:"user_id"` // ID of the invitee/requester
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	// Verify approver is the group creator
	var creatorID int
	err = db.DB.QueryRow("SELECT creator_id FROM groups WHERE id = ?", input.GroupID).Scan(&creatorID)
	if err != nil || creatorID != approverID {
		http.Error(w, "You are not authorized to accept this request", http.StatusForbidden)
		return
	}

	// Update status to 'accepted'
	_, err = db.DB.Exec(`
		UPDATE group_members SET status = 'accepted'
		WHERE group_id = ? AND user_id = ?
	`, input.GroupID, input.UserID)
	if err != nil {
		http.Error(w, "Failed to accept invitation", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "User accepted into group",
	})
}

func RejectInvitationHandler(w http.ResponseWriter, r *http.Request) {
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

	var approverID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?", token, time.Now()).Scan(&approverID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	var input struct {
		GroupID int `json:"group_id"`
		UserID  int `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	// Verify approver is the group creator
	var creatorID int
	err = db.DB.QueryRow("SELECT creator_id FROM groups WHERE id = ?", input.GroupID).Scan(&creatorID)
	if err != nil || creatorID != approverID {
		http.Error(w, "You are not authorized to reject this request", http.StatusForbidden)
		return
	}

	// Delete or mark declined
	_, err = db.DB.Exec(`
		UPDATE group_members SET status = 'declined'
		WHERE group_id = ? AND user_id = ?
	`, input.GroupID, input.UserID)
	if err != nil {
		http.Error(w, "Failed to reject invitation", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "User invitation declined",
	})
}

func GetAllGroupsHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}

	// Get session token
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	// Get current user ID
	var currentUserID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?", token, time.Now()).Scan(&currentUserID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Query for all groups with creator_id
	rows, err := db.DB.Query(`
		SELECT id, name, description, image, created_at, creator_id
		FROM groups
		ORDER BY created_at DESC
	`)
	if err != nil {
		http.Error(w, "Error fetching groups", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type GroupResponse struct {
		ID          int    `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Image       string `json:"image"`
		CreatedAt   string `json:"created_at"`
		CreatorID   int    `json:"creator_id"`
		Membership  string `json:"membership"` // "creator", "accepted", "invited", "none"
	}

	var groups []GroupResponse

	for rows.Next() {
		var group GroupResponse
		err := rows.Scan(&group.ID, &group.Name, &group.Description, &group.Image, &group.CreatedAt, &group.CreatorID)
		if err != nil {
			http.Error(w, "Error scanning group", http.StatusInternalServerError)
			return
		}

		// Determine membership status
		if group.CreatorID == currentUserID {
			group.Membership = "creator"
		} else {
			var status string
			err := db.DB.QueryRow(`
				SELECT status FROM group_members 
				WHERE group_id = ? AND user_id = ?
			`, group.ID, currentUserID).Scan(&status)

			if err == nil {
				group.Membership = status // invited / accepted
			} else {
				group.Membership = "none"
			}
		}

		groups = append(groups, group)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(groups)
}

func GetUserGroupsHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?", token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	rows, err := db.DB.Query(`
		SELECT g.id, g.name, g.description, g.image, g.created_at 
		FROM groups g
		JOIN group_members gm ON g.id = gm.group_id
		WHERE gm.user_id = ? AND gm.status = 'accepted'
	`, userID)
	if err != nil {
		http.Error(w, "Failed to fetch user groups", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var groups []map[string]interface{}
	for rows.Next() {
		var g = make(map[string]interface{})
		var id int
		var name, description, image, createdAt string
		err := rows.Scan(&id, &name, &description, &image, &createdAt)
		if err != nil {
			continue
		}
		g["id"] = id
		g["name"] = name
		g["description"] = description
		g["image"] = image
		g["created_at"] = createdAt
		groups = append(groups, g)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(groups)
}

func GetGroupMembersHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}

	groupID := r.URL.Query().Get("group_id")
	if groupID == "" {
		http.Error(w, "Missing group_id parameter", http.StatusBadRequest)
		return
	}

	rows, err := db.DB.Query(`
		SELECT u.id, u.username, gm.status FROM users u
		JOIN group_members gm ON u.id = gm.user_id
		WHERE gm.group_id = ?
	`, groupID)
	if err != nil {
		http.Error(w, "Failed to fetch members", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var members []map[string]interface{}
	for rows.Next() {
		var id int
		var username, status string
		err := rows.Scan(&id, &username, &status)
		if err != nil {
			continue
		}
		members = append(members, map[string]interface{}{
			"user_id":  id,
			"username": username,
			"status":   status,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(members)
}

func GetGroupDetailsHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}

	// Extract group ID from the URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}
	groupIDStr := pathParts[3]
	groupID, err := strconv.Atoi(groupIDStr)
	if err != nil {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}

	// Extract and verify session
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "Missing auth header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")
	var userID int
	err = db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?", token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Check if user is a member or creator
	var allowed bool
	err = db.DB.QueryRow(`
		SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ? AND status = 'accepted'
		UNION
		SELECT 1 FROM groups WHERE id = ? AND creator_id = ?
	`, groupID, userID, groupID, userID).Scan(&allowed)
	if err != nil {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	// Get group data
	var group struct {
		ID          int    `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Image       string `json:"image"`
		CreatorID   int    `json:"creator_id"`
	}
	err = db.DB.QueryRow(`SELECT id, name, description, image, creator_id FROM groups WHERE id = ?`, groupID).
		Scan(&group.ID, &group.Name, &group.Description, &group.Image, &group.CreatorID)
	if err != nil {
		http.Error(w, "Group not found", http.StatusNotFound)
		return
	}

	// Get members
	rows, err := db.DB.Query(`
		SELECT u.id, u.nickname, u.email, u.avatar, gm.status
		FROM group_members gm
		JOIN users u ON gm.user_id = u.id
		WHERE gm.group_id = ?
	`, groupID)
	if err != nil {
		http.Error(w, "Error fetching members", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var members []map[string]any
	for rows.Next() {
		var id int
		var nickname, email, avatar, status string
		err := rows.Scan(&id, &nickname, &email, &avatar, &status)
		if err != nil {
			continue
		}
		members = append(members, map[string]any{
			"id":       id,
			"nickname": nickname,
			"email":    email,
			"avatar":   avatar,
			"status":   status,
		})
	}

	// Send group + members
	json.NewEncoder(w).Encode(map[string]any{
		"group":   group,
		"members": members,
	})
}

func CreateGroupPostHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Verify token and get userID
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "Missing auth header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")
	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?", token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get user's nickname
	var nickname string
	err = db.DB.QueryRow("SELECT nickname FROM users WHERE id = ?", userID).Scan(&nickname)
	if err != nil {
		http.Error(w, "Failed to get user info", http.StatusInternalServerError)
		return
	}

	// Parse multipart form
	err = r.ParseMultipartForm(32 << 20) // 32 MB max
	if err != nil {
		http.Error(w, "Unable to parse form data", http.StatusBadRequest)
		return
	}

	// Get form values
	groupIDStr := r.FormValue("group_id")
	content := r.FormValue("content")

	if content == "" {
		http.Error(w, "Post content required", http.StatusBadRequest)
		return
	}

	groupID, err := strconv.Atoi(groupIDStr)
	if err != nil {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}

	// Check if user is member
	var allowed bool
	err = db.DB.QueryRow(`
        SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ? AND status = 'accepted'
    `, groupID, userID).Scan(&allowed)
	if err != nil {
		http.Error(w, "Access denied to post", http.StatusForbidden)
		return
	}

	// Start transaction
	tx, err := db.DB.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Create post
	result, err := tx.Exec(`
        INSERT INTO group_posts (group_id, user_id, content, created_at)
        VALUES (?, ?, ?, ?)
    `, groupID, userID, content, time.Now())
	if err != nil {
		http.Error(w, "Failed to create post", http.StatusInternalServerError)
		return
	}

	postID, err := result.LastInsertId()
	if err != nil {
		http.Error(w, "Failed to get post ID", http.StatusInternalServerError)
		return
	}

	// Handle file uploads
	var imagePath, gifPath string

	// Save image if uploaded
	if file, header, err := r.FormFile("image"); err == nil {
		defer file.Close()
		imagePath, err = saveGroupPostFile(file, header, int(postID), nickname, "image")
		if err != nil {
			log.Printf("Error saving image: %v", err)
			http.Error(w, "Error saving image", http.StatusInternalServerError)
			return
		}

		// Update post with image path
		_, err = tx.Exec("UPDATE group_posts SET image = ? WHERE id = ?", imagePath, postID)
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
	}

	// Save GIF if uploaded
	if file, header, err := r.FormFile("gif"); err == nil {
		defer file.Close()
		gifPath, err = saveGroupPostFile(file, header, int(postID), nickname, "gif")
		if err != nil {
			log.Printf("Error saving GIF: %v", err)
			http.Error(w, "Error saving GIF", http.StatusInternalServerError)
			return
		}

		// Update post with GIF path
		_, err = tx.Exec("UPDATE group_posts SET gif = ? WHERE id = ?", gifPath, postID)
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Post created successfully",
		"post_id": postID,
		"image":   imagePath,
		"gif":     gifPath,
	})
}

func saveGroupPostFile(file multipart.File, header *multipart.FileHeader, postID int, userNickname, fileType string) (string, error) {
	// Define the upload directory
	uploadDir := filepath.Join("backend", "pkg", "db", "Img", "GroupPost_img")

	// Create absolute path
	absUploadDir, err := filepath.Abs(uploadDir)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute path: %v", err)
	}

	// Create directory if it doesn't exist
	if err := os.MkdirAll(absUploadDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create upload directory: %v", err)
	}

	// Get file extension
	ext := filepath.Ext(header.Filename)

	// Generate filename: postid_user.nickname_type_originalname
	originalName := strings.TrimSuffix(filepath.Base(header.Filename), ext)
	safeNickname := strings.ReplaceAll(userNickname, " ", "_")
	newFilename := fmt.Sprintf("%d_%s_%s_%s%s", postID, safeNickname, fileType, originalName, ext)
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
	return filepath.Join("/backend/pkg/db/Img/GroupPost_img", newFilename), nil
}

func GetGroupPostsHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}

	groupIDStr := r.URL.Query().Get("group_id")
	if groupIDStr == "" {
		http.Error(w, "Missing group_id", http.StatusBadRequest)
		return
	}
	groupID, err := strconv.Atoi(groupIDStr)
	if err != nil {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}

	// Fetch posts with avatar
	rows, err := db.DB.Query(`
        SELECT 
            p.id, 
            u.nickname, 
            p.content, 
            p.created_at, 
            COALESCE(p.image, ''), 
            COALESCE(p.gif, ''), 
            COALESCE(u.avatar, '')
        FROM group_posts p
        JOIN users u ON p.user_id = u.id
        WHERE p.group_id = ?
        ORDER BY p.created_at DESC
    `, groupID)
	if err != nil {
		http.Error(w, "Error fetching posts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []map[string]interface{}
	for rows.Next() {
		var id int
		var nickname, content string
		var createdAt time.Time
		var image, gif, avatar string

		err := rows.Scan(&id, &nickname, &content, &createdAt, &image, &gif, &avatar)
		if err != nil {
			continue
		}

		// Fetch comments per post
		commentRows, err := db.DB.Query(`
            SELECT 
                c.id, 
                u.nickname, 
                c.content,
                c.created_at,
                COALESCE(u.avatar, ''),
                COALESCE(c.img, ''),
                COALESCE(c.gif, '')
            FROM group_comments c
            JOIN users u ON c.user_id = u.id
            WHERE c.post_id = ?
            ORDER BY c.created_at ASC
        `, id)
		if err != nil {
			continue
		}

		var comments []map[string]interface{}
		for commentRows.Next() {
			var commentID int
			var commentNickname, commentContent, commentAvatar, commentImg, commentGif string
			var createdAt time.Time
			err := commentRows.Scan(&commentID, &commentNickname, &commentContent, &createdAt, &commentAvatar, &commentImg, &commentGif)
			if err != nil {
				continue
			}

			comments = append(comments, map[string]interface{}{
				"id":         commentID,
				"nickname":   commentNickname,
				"content":    commentContent,
				"created_at": createdAt,
				"avatar":     commentAvatar,
				"img":        commentImg,
				"gif":        commentGif,
			})
		}
		commentRows.Close()
		// if image != "" {
		// 	fmt.Println(image)
		// }
		// if gif != "" {
		// 	fmt.Println(gif)
		// }

		posts = append(posts, map[string]interface{}{
			"id":         id,
			"nickname":   nickname,
			"content":    content,
			"created_at": createdAt,
			"image":      image,
			"gif":        gif,
			"avatar":     avatar,
			"comments":   comments,
		})
	}

	// Ensure we return an empty array if no posts
	if posts == nil {
		posts = []map[string]interface{}{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"posts": posts,
	})
}

func saveGroupCommentFile(file multipart.File, header *multipart.FileHeader, commentID int, userNickname string, fileType string) (string, error) {
	uploadDir := filepath.Join("backend", "pkg", "db", "Img", "GroupCommentMedia")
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
	return filepath.Join("/backend/pkg/db/Img/GroupCommentMedia", newFilename), nil
}

func AddGroupCommentHandler(w http.ResponseWriter, r *http.Request) {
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
		http.Error(w, "Missing auth header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")
	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?", token, time.Now()).Scan(&userID)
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
		db.DB.QueryRow("SELECT nickname FROM users WHERE id = ?", userID).Scan(&nickname)
	} else {
		var input struct {
			PostID  int    `json:"post_id"`
			Content string `json:"content"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Invalid body", http.StatusBadRequest)
			return
		}
		postID = input.PostID
		content = input.Content
		db.DB.QueryRow("SELECT nickname FROM users WHERE id = ?", userID).Scan(&nickname)
	}
	if content == "" {
		http.Error(w, "Comment content required", http.StatusBadRequest)
		return
	}
	result, err := db.DB.Exec(`
		INSERT INTO group_comments (post_id, user_id, content, created_at) VALUES (?, ?, ?, ?)`, postID, userID, content, time.Now())
	if err != nil {
		http.Error(w, "Failed to add comment", http.StatusInternalServerError)
		return
	}
	commentID, err := result.LastInsertId()
	if err != nil {
		http.Error(w, "Failed to get comment ID", http.StatusInternalServerError)
		return
	}
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if file, header, err := r.FormFile("img"); err == nil {
			defer file.Close()
			imgPath, err = saveGroupCommentFile(file, header, int(commentID), nickname, "img")
			if err == nil {
				db.DB.Exec("UPDATE group_comments SET img = ? WHERE id = ?", imgPath, commentID)
			}
		}
		if file, header, err := r.FormFile("gif"); err == nil {
			defer file.Close()
			gifPath, err = saveGroupCommentFile(file, header, int(commentID), nickname, "gif")
			if err == nil {
				db.DB.Exec("UPDATE group_comments SET gif = ? WHERE id = ?", gifPath, commentID)
			}
		}
	}
	w.WriteHeader(http.StatusCreated)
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

func CreateGroupEventHandler(w http.ResponseWriter, r *http.Request) {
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
		http.Error(w, "Missing auth header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var input struct {
		GroupID     int    `json:"group_id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Datetime    string `json:"datetime"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if input.GroupID <= 0 {
		http.Error(w, "Valid group ID is required", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(input.Title) == "" {
		http.Error(w, "Event title is required", http.StatusBadRequest)
		return
	}

	if len(strings.TrimSpace(input.Title)) < 3 {
		http.Error(w, "Event title must be at least 3 characters long", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(input.Description) == "" {
		http.Error(w, "Event description is required", http.StatusBadRequest)
		return
	}

	if len(strings.TrimSpace(input.Description)) < 10 {
		http.Error(w, "Event description must be at least 10 characters long", http.StatusBadRequest)
		return
	}

	if input.Datetime == "" {
		http.Error(w, "Event datetime is required", http.StatusBadRequest)
		return
	}

	// Parse and validate the datetime
	eventTime, err := time.Parse(time.RFC3339, input.Datetime)
	if err != nil {
		http.Error(w, "Invalid datetime format", http.StatusBadRequest)
		return
	}

	// Validate that the event date is not in the past
	now := time.Now()
	if eventTime.Before(now) {
		http.Error(w, "Event date cannot be in the past", http.StatusBadRequest)
		return
	}

	// Optional: Validate that the event is at least 1 hour from now
	oneHourFromNow := now.Add(time.Hour)
	if eventTime.Before(oneHourFromNow) {
		http.Error(w, "Event must be scheduled at least 1 hour from now", http.StatusBadRequest)
		return
	}

	// Optional: Validate that the event is not more than 2 years in the future
	twoYearsFromNow := now.AddDate(2, 0, 0)
	if eventTime.After(twoYearsFromNow) {
		http.Error(w, "Event date cannot be more than 2 years in the future", http.StatusBadRequest)
		return
	}

	// Verify user is a member of the group
	var isMember bool
	err = db.DB.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM group_members
			WHERE group_id = ? AND user_id = ? AND status = 'accepted'
		)
	`, input.GroupID, userID).Scan(&isMember)

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if !isMember {
		http.Error(w, "You must be a member of the group to create events", http.StatusForbidden)
		return
	}

	// Sanitize title and description to prevent SQL syntax issues from user input
	input.Title = strings.ReplaceAll(input.Title, "/", "")
	input.Description = strings.ReplaceAll(input.Description, "/", "")

	// Start a transaction
	tx, err := db.DB.Begin()
	if err != nil {
		log.Printf("Error beginning transaction: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback()
			panic(r)
		} else if err != nil {
			_ = tx.Rollback()
		} else {
			_ = tx.Commit()
		}
	}()

	// Insert into group_events within the transaction
	insertSQL := `
        INSERT INTO group_events (group_id, creator_id, title, description, event_datetime)
        VALUES (?, ?, ?, ?, ?)
    `
	log.Printf("Executing SQL: %s with GroupID: %d, UserID: %d, Title: %s, Description: %s, Datetime: %s",
		insertSQL, input.GroupID, userID, input.Title, input.Description, eventTime.Format("2006-01-02 15:04:05"))
	_, err = tx.Exec(insertSQL, input.GroupID, userID, input.Title, input.Description, eventTime.Format("2006-01-02 15:04:05")) // Ensure this format for SQLite TEXT datetime
	if err != nil {
		log.Printf("Failed to create event within transaction: %v", err)
		http.Error(w, "Failed to create event", http.StatusInternalServerError)
		return
	}

	// Get group name for notification within the transaction
	var groupName string
	err = tx.QueryRow("SELECT name FROM groups WHERE id = ?", input.GroupID).Scan(&groupName)
	if err != nil {
		log.Printf("Error getting group name within transaction: %v", err)
		// Continue even if group name not found
	}

	// Get all members of the group to send notifications within the transaction
	rows, err := tx.Query("SELECT user_id FROM group_members WHERE group_id = ? AND status = 'accepted'", input.GroupID)
	if err != nil {
		log.Printf("Error fetching group members for event notification within transaction: %v", err)
		// Continue even if members not found
	}
	defer rows.Close()

	for rows.Next() {
		var memberID int
		if err := rows.Scan(&memberID); err != nil {
			log.Printf("Error scanning member ID for event notification: %v", err)
			continue
		}

		// Avoid sending notification to the creator of the event (they already know)
		if memberID == userID {
			continue
		}

		// Create and broadcast notification to each group member
		notificationMessage := fmt.Sprintf("New event \"%s\" in %s", input.Title, groupName)
		err = CreateAndBroadcastNotification(memberID, userID, input.GroupID, "group_event", notificationMessage, tx)
		if err != nil {
			log.Printf("Error broadcasting group event notification to user %d: %v", memberID, err)
		}
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Event created successfully"})
}

func GetGroupEventsHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}

	groupIDStr := r.URL.Query().Get("group_id")
	if groupIDStr == "" {
		http.Error(w, "Missing group_id", http.StatusBadRequest)
		return
	}
	groupID, err := strconv.Atoi(groupIDStr)
	if err != nil {
		http.Error(w, "Invalid group_id", http.StatusBadRequest)
		return
	}

	// Fetch all events for the group with creator information including avatar
	rows, err := db.DB.Query(`
        SELECT 
            ge.id, 
            ge.title, 
            ge.description, 
            ge.event_datetime, 
            ge.creator_id,
            u.nickname,
            COALESCE(u.avatar, '/backend/pkg/db/Img/Avatars/default_avatar.jpg') as avatar
        FROM group_events ge
        JOIN users u ON ge.creator_id = u.id
        WHERE ge.group_id = ?
        ORDER BY ge.event_datetime ASC
    `, groupID)
	if err != nil {
		http.Error(w, "Error fetching events", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var events []map[string]interface{}

	for rows.Next() {
		var id, creatorID int
		var title, description, datetime, creator, avatar string
		if err := rows.Scan(&id, &title, &description, &datetime, &creatorID, &creator, &avatar); err != nil {
			continue
		}

		// Fetch RSVPs for this event
		goingRows, _ := db.DB.Query(`
            SELECT u.nickname
            FROM event_rsvps er
            JOIN users u ON er.user_id = u.id
            WHERE er.event_id = ? AND er.choice = 'Going'
        `, id)
		var going []string
		for goingRows.Next() {
			var nickname string
			goingRows.Scan(&nickname)
			going = append(going, nickname)
		}
		goingRows.Close()

		notGoingRows, _ := db.DB.Query(`
            SELECT u.nickname
            FROM event_rsvps er
            JOIN users u ON er.user_id = u.id
            WHERE er.event_id = ? AND er.choice = 'Not Going'
        `, id)
		var notGoing []string
		for notGoingRows.Next() {
			var nickname string
			notGoingRows.Scan(&nickname)
			notGoing = append(notGoing, nickname)
		}
		notGoingRows.Close()

		events = append(events, map[string]interface{}{
			"id":          id,
			"title":       title,
			"description": description,
			"datetime":    datetime,
			"creator":     creator,
			"creator_id":  creatorID,
			"avatar":      avatar,
			"going":       going,
			"notGoing":    notGoing,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"events": events,
	})
}

func RSVPEventHandler(w http.ResponseWriter, r *http.Request) {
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
		http.Error(w, "Missing auth header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")
	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?", token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var input struct {
		EventID int    `json:"event_id"`
		Choice  string `json:"choice"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return
	}

	_, err = db.DB.Exec(`
        INSERT OR REPLACE INTO event_rsvps (event_id, user_id, choice)
        VALUES (?, ?, ?)
    `, input.EventID, userID, input.Choice)
	if err != nil {
		http.Error(w, "Failed to RSVP", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "RSVP successful"})
}

func InviteUsersToGroupHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}

	// Verify token and get user ID
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Parse request body
	var input struct {
		GroupID int    `json:"group_id"`
		Email   string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Verify user is group creator
	var isMemberOrCreator bool
	err = db.DB.QueryRow(`
        SELECT EXISTS(
            SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ? AND status = 'accepted'
            UNION
            SELECT 1 FROM groups WHERE id = ? AND creator_id = ?
        )
    `, input.GroupID, userID, input.GroupID, userID).Scan(&isMemberOrCreator)
	if err != nil || !isMemberOrCreator {
		http.Error(w, "Not authorized to invite to this group", http.StatusForbidden)
		return
	}

	// Check if user with email exists
	var invitedUserID int
	err = db.DB.QueryRow("SELECT id FROM users WHERE email = ?", input.Email).Scan(&invitedUserID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Check if already a member or invited
	var existing string
	err = db.DB.QueryRow(`
        SELECT status FROM group_members 
        WHERE group_id = ? AND user_id = ?
    `, input.GroupID, invitedUserID).Scan(&existing)

	if err == nil {
		http.Error(w, "User already invited or member", http.StatusConflict)
		return
	}

	// Create invitation
	_, err = db.DB.Exec(`
        INSERT INTO group_members (group_id, user_id, status)
        VALUES (?, ?, 'invited')
    `, input.GroupID, invitedUserID)
	if err != nil {
		http.Error(w, "Failed to create invitation", http.StatusInternalServerError)
		return
	}

	// Create and broadcast notification for invited user
	err = CreateAndBroadcastNotification(invitedUserID, userID, input.GroupID, "group_invite", "You have been invited to join a group", nil)
	if err != nil {
		http.Error(w, "Failed to create notification", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Invitation sent successfully",
	})
}

func InviteToGroupHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Verify token and get user ID
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Parse request body
	var input struct {
		GroupID int    `json:"group_id"`
		Email   string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Verify user is group creator
	var isMemberOrCreator bool
	err = db.DB.QueryRow(`
        SELECT EXISTS(
            SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ? AND status = 'accepted'
            UNION
            SELECT 1 FROM groups WHERE id = ? AND creator_id = ?
        )
    `, input.GroupID, userID, input.GroupID, userID).Scan(&isMemberOrCreator)
	if err != nil || !isMemberOrCreator {
		http.Error(w, "Not authorized to invite to this group", http.StatusForbidden)
		return
	}

	// Check if user with email exists
	var invitedUserID int
	err = db.DB.QueryRow("SELECT id FROM users WHERE email = ?", input.Email).Scan(&invitedUserID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Check if user is already a member
	var isMember bool
	err = db.DB.QueryRow(`
        SELECT EXISTS(
            SELECT 1 FROM group_members 
            WHERE group_id = ? AND user_id = ? AND status = 'accepted'
        )
    `, input.GroupID, invitedUserID).Scan(&isMember)

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if isMember {
		http.Error(w, "User is already a member", http.StatusConflict)
		return
	}

	// Check if invite already exists
	var existingInvite bool
	err = db.DB.QueryRow(`
        SELECT EXISTS(
            SELECT 1 FROM group_invites 
            WHERE group_id = ? AND user_id = ? AND status = 'pending'
        )
    `, input.GroupID, invitedUserID).Scan(&existingInvite)

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if existingInvite {
		http.Error(w, "Invitation already sent", http.StatusConflict)
		return
	}

	// Start transaction
	tx, err := db.DB.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Check for existing invitation to prevent duplicates
	var existingInviteID int
	err = tx.QueryRow(`
		SELECT id FROM group_invites
		WHERE group_id = ? AND user_id = ? AND status = 'pending'
	`, input.GroupID, invitedUserID).Scan(&existingInviteID)

	if err == nil {
		// Duplicate invitation exists
		log.Printf("⚠️ Duplicate group invitation prevented: group=%d, user=%d", input.GroupID, invitedUserID)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"message": "User already has a pending invitation to this group",
		})
		return
	} else if err != sql.ErrNoRows {
		// Real error occurred
		log.Printf("Error checking for duplicate group invitation: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Create invitation in group_invites table
	_, err = tx.Exec(`
        INSERT INTO group_invites (group_id, user_id, status)
        VALUES (?, ?, 'pending')
    `, input.GroupID, invitedUserID)
	if err != nil {
		http.Error(w, "Failed to create invitation", http.StatusInternalServerError)
		return
	}

	// Check for existing notification to prevent duplicates
	var existingNotifID int
	err = tx.QueryRow(`
		SELECT id FROM group_invite_notifications
		WHERE receiver_id = ? AND sender_id = ? AND group_id = ? AND status = 'unread'
	`, invitedUserID, userID, input.GroupID).Scan(&existingNotifID)

	if err != nil && err != sql.ErrNoRows {
		// Real error occurred
		log.Printf("Error checking for duplicate group invite notification: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Only create notification if it doesn't exist
	if err == sql.ErrNoRows {
		// Create notification in group_invite_notifications table
		_, err = tx.Exec(`
			INSERT INTO group_invite_notifications (receiver_id, sender_id, group_id, type, message)
			VALUES (?, ?, ?, 'group_invite', 'You have been invited to join a group')
		`, invitedUserID, userID, input.GroupID)
		if err != nil {
			http.Error(w, "Failed to create notification", http.StatusInternalServerError)
			return
		}
	} else {
		log.Printf("⚠️ Duplicate group invite notification prevented: sender=%d, receiver=%d, group=%d",
			userID, invitedUserID, input.GroupID)
	}

	// Create and broadcast general notification for invited user (within the same transaction)
	err = CreateAndBroadcastNotification(invitedUserID, userID, input.GroupID, "group_invite", "You have been invited to join a group", tx)
	if err != nil {
		log.Printf("Failed to create and broadcast general notification within transaction: %v", err)
		// Don't return error here as the invitation process can continue
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		http.Error(w, "Failed to complete invitation process", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Invitation sent successfully",
	})
}

func GetPendingInvitesHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	groupIDStr := r.URL.Query().Get("group_id")
	if groupIDStr == "" {
		http.Error(w, "Missing group_id parameter", http.StatusBadRequest)
		return
	}

	groupID, err := strconv.Atoi(groupIDStr)
	if err != nil {
		http.Error(w, "Invalid group_id", http.StatusBadRequest)
		return
	}

	// Verify token and get user ID
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	var userID int
	err = db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Verify user is group creator
	var isMemberOrCreator bool
	err = db.DB.QueryRow(`
        SELECT EXISTS(
            SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ? AND status = 'accepted'
            UNION
            SELECT 1 FROM groups WHERE id = ? AND creator_id = ?
        )
    `, groupID, userID, groupID, userID).Scan(&isMemberOrCreator)

	if err != nil || !isMemberOrCreator {
		http.Error(w, "Not authorized to view invites", http.StatusForbidden)
		return
	}

	rows, err := db.DB.Query(`
		SELECT gi.id, u.email, u.nickname, gi.created_at, gi.status
		FROM group_invites gi
		JOIN users u ON gi.user_id = u.id
		WHERE gi.group_id = ? AND gi.status = 'pending'
		ORDER BY gi.created_at DESC
	`, groupID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Invite struct {
		ID        int       `json:"id"`
		Email     string    `json:"email"`
		Nickname  string    `json:"nickname"`
		CreatedAt time.Time `json:"created_at"`
		Status    string    `json:"status"`
	}

	invites := []Invite{}
	for rows.Next() {
		var invite Invite
		if err := rows.Scan(&invite.ID, &invite.Email, &invite.Nickname, &invite.CreatedAt, &invite.Status); err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		invites = append(invites, invite)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(invites)
}

func CancelGroupInviteHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodDelete && r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract invite ID from the URL
	inviteID := strings.TrimPrefix(r.URL.Path, "/api/groups/invite/")
	if inviteID == "" {
		http.Error(w, "Missing invite ID", http.StatusBadRequest)
		return
	}

	inviteIDInt, err := strconv.Atoi(inviteID)
	if err != nil {
		http.Error(w, "Invalid invite ID", http.StatusBadRequest)
		return
	}

	// Verify token and get user ID
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	var userID int
	err = db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Check if the invite exists and validate the user is the group creator
	var groupID, invitedUserID, creatorID int
	err = db.DB.QueryRow(`
        SELECT gi.group_id, gi.user_id, g.creator_id
        FROM group_invites gi
        JOIN groups g ON gi.group_id = g.id
        WHERE gi.id = ?
    `, inviteIDInt).Scan(&groupID, &invitedUserID, &creatorID)
	if err != nil {
		http.Error(w, "Invite not found", http.StatusNotFound)
		return
	}

	// Check if user is creator, accepted group member, or the invited user
	var isMemberOrCreatorOrInvited bool
	if userID == creatorID || userID == invitedUserID {
		isMemberOrCreatorOrInvited = true
	} else {
		// Check if user is accepted group member
		err = db.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ? AND status = 'accepted')`, groupID, userID).Scan(&isMemberOrCreatorOrInvited)
	}
	if !isMemberOrCreatorOrInvited {
		http.Error(w, "Unauthorized to cancel invite", http.StatusForbidden)
		return
	}

	// Delete the invite and the associated notification in a transaction
	tx, err := db.DB.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Delete the invite from group_invites
	_, err = tx.Exec("DELETE FROM group_invites WHERE id = ?", inviteIDInt)
	if err != nil {
		http.Error(w, "Failed to delete invite", http.StatusInternalServerError)
		return
	}

	// Delete the associated notification from group_invite_notifications
	_, err = tx.Exec(`
        DELETE FROM group_invite_notifications 
        WHERE group_id = ? AND receiver_id = ? AND type = 'group_invite'
    `, groupID, invitedUserID)
	if err != nil {
		http.Error(w, "Failed to delete notification", http.StatusInternalServerError)
		return
	}

	// Also mark the general notification as read
	_, err = tx.Exec(`
        UPDATE notifications 
        SET seen = 1 
        WHERE receiver_id = ? AND group_id = ? AND type = 'group_invite'
    `, invitedUserID, groupID)
	if err != nil {
		log.Printf("[WARNING] Failed to mark general notification as read: %v", err)
		// Don't return error here as it's not critical
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		http.Error(w, "Failed to complete cancellation", http.StatusInternalServerError)
		return
	}

	log.Printf("Invite ID %d and its notification successfully canceled by user ID %d", inviteIDInt, userID)

	// Success response
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Invite and notification canceled successfully",
	})
}

func GetGroupInvitesNotificationsHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Verify token and get user ID
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Fetch notifications with user and group details
	rows, err := db.DB.Query(`
        SELECT 
            gin.id,
            gin.sender_id,
            gin.group_id,
            gin.type,
            gin.message,
            gin.status,
            gin.created_at,
            u.nickname AS user_nickname,
            u.avatar AS user_avatar,
            g.name AS group_name,
            CASE WHEN gm.status IS NOT NULL THEN true ELSE false END as seen
        FROM group_invite_notifications gin
        JOIN users u ON gin.sender_id = u.id
        JOIN groups g ON gin.group_id = g.id
        LEFT JOIN group_members gm ON gin.group_id = gm.group_id AND gin.receiver_id = gm.user_id
        WHERE gin.receiver_id = ? AND gin.status = 'unread'
        ORDER BY gin.created_at DESC
    `, userID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Notification struct {
		ID           int       `json:"id"`
		SenderID     int       `json:"sender_id"`
		GroupID      int       `json:"group_id"`
		Type         string    `json:"type"`
		Message      string    `json:"message"`
		Status       string    `json:"status"`
		CreatedAt    time.Time `json:"created_at"`
		UserNickname string    `json:"user_nickname"`
		UserAvatar   string    `json:"user_avatar"`
		GroupName    string    `json:"group_name"`
		Seen         bool      `json:"seen"`
	}

	notifications := []Notification{}
	for rows.Next() {
		var notif Notification
		if err := rows.Scan(
			&notif.ID,
			&notif.SenderID,
			&notif.GroupID,
			&notif.Type,
			&notif.Message,
			&notif.Status,
			&notif.CreatedAt,
			&notif.UserNickname,
			&notif.UserAvatar,
			&notif.GroupName,
			&notif.Seen,
		); err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		notifications = append(notifications, notif)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notifications)
}

func MarkNotificationAsReadHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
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

	// Update notification status to 'read'
	_, err := db.DB.Exec(`
        UPDATE group_invite_notifications
        SET status = 'read'
        WHERE id = ?
    `, input.NotificationID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Notification marked as read",
	})
}

func JoinGroupHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request body
	var request struct {
		GroupID int `json:"group_id"`
		UserID  int `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Verify token and get user ID
	authHeader := r.Header.Get("Authorization")
	token := strings.TrimPrefix(authHeader, "Bearer ")
	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Start transaction
	tx, err := db.DB.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Update or insert into group_members
	_, err = tx.Exec(`
        UPDATE group_members 
        SET status = 'accepted' 
        WHERE group_id = ? AND user_id = ?`,
		request.GroupID, userID)
	if err != nil {
		http.Error(w, "Failed to update group member status", http.StatusInternalServerError)
		return
	}

	// Update notification status
	_, err = tx.Exec(`
        UPDATE group_invite_notifications 
        SET status = 'read' 
        WHERE group_id = ? AND receiver_id = ?`,
		request.GroupID, userID)
	if err != nil {
		http.Error(w, "Failed to update notification status", http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Successfully joined group",
	})
}

func DeclineGroupInviteHandler3(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request body
	var request struct {
		GroupID int `json:"group_id"`
		UserID  int `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Verify token and get user ID
	authHeader := r.Header.Get("Authorization")
	token := strings.TrimPrefix(authHeader, "Bearer ")
	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Start transaction
	tx, err := db.DB.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Update group_members status
	_, err = tx.Exec(`
        UPDATE group_members 
        SET status = 'declined' 
        WHERE group_id = ? AND user_id = ?`,
		request.GroupID, userID)
	if err != nil {
		http.Error(w, "Failed to update group member status", http.StatusInternalServerError)
		return
	}

	// Update notification status
	_, err = tx.Exec(`
        UPDATE group_invite_notifications 
        SET status = 'read' 
        WHERE group_id = ? AND receiver_id = ?`,
		request.GroupID, userID)
	if err != nil {
		http.Error(w, "Failed to update notification status", http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Successfully declined group invitation",
	})
}

func CancelGroupInviteHandler2(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse input
	var input struct {
		GroupID int `json:"group_id"`
		UserID  int `json:"user_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		log.Printf("[ERROR] Failed to decode input: %v", err)
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// Verify authentication
	authHeader := r.Header.Get("Authorization")
	token := strings.TrimPrefix(authHeader, "Bearer ")
	var currentUserID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&currentUserID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// In a real application, you might want to verify that the currentUserID
	// is either the group creator or the invited user

	// Delete the notification related to this invite
	_, err = db.DB.Exec(`
		DELETE FROM group_invite_notifications
		WHERE group_id = ? AND receiver_id = ?`,
		input.GroupID, input.UserID,
	)
	if err != nil {
		log.Printf("[ERROR] Failed to delete notification: %v", err)
		http.Error(w, "Failed to cancel invite", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Group invite canceled successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("[ERROR] Failed to encode response: %v", err)
	}
}

func HandleGroupRequestHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse input
	var input struct {
		GroupID int    `json:"group_id"`
		UserID  int    `json:"user_id"`
		Action  string `json:"action"` // 'accept' or 'deny'
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		log.Printf("[ERROR] Failed to decode input: %v", err)
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// Verify authentication
	authHeader := r.Header.Get("Authorization")
	token := strings.TrimPrefix(authHeader, "Bearer ")
	var currentUserID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&currentUserID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Make sure the authenticated user is the one accepting/declining the invite
	if currentUserID != input.UserID {
		http.Error(w, "You can only respond to your own invites", http.StatusForbidden)
		return
	}

	// Start transaction
	tx, err := db.DB.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Get group details and verify invite exists
	var groupName string
	err = tx.QueryRow(`
        SELECT g.name 
        FROM groups g
        JOIN group_invites gi ON g.id = gi.group_id
        WHERE g.id = ? AND gi.user_id = ? AND gi.status = 'pending'
    `, input.GroupID, input.UserID).Scan(&groupName)
	if err != nil {
		log.Printf("[ERROR] Failed to fetch group or invite: %v", err)
		http.Error(w, "Invalid group or invite not found", http.StatusNotFound)
		return
	}

	// Process the action
	if input.Action == "accept" {
		// First update the invite status
		_, err = tx.Exec(`
            UPDATE group_invites 
            SET status = 'accepted' 
            WHERE group_id = ? AND user_id = ? AND status = 'pending'
        `, input.GroupID, input.UserID)
		if err != nil {
			http.Error(w, "Failed to update invite status", http.StatusInternalServerError)
			return
		}

		// Then add to group_members
		_, err = tx.Exec(`
            INSERT INTO group_members (group_id, user_id, status)
            VALUES (?, ?, 'accepted')
        `, input.GroupID, input.UserID)
		if err != nil {
			http.Error(w, "Failed to add member to group", http.StatusInternalServerError)
			return
		}
	} else if input.Action == "deny" {
		// Just update the invite status
		_, err = tx.Exec(`
            UPDATE group_invites 
            SET status = 'declined' 
            WHERE group_id = ? AND user_id = ? AND status = 'pending'
        `, input.GroupID, input.UserID)
		if err != nil {
			http.Error(w, "Failed to update invite status", http.StatusInternalServerError)
			return
		}
	} else {
		http.Error(w, "Invalid action", http.StatusBadRequest)
		return
	}

	// Mark notification as read
	_, err = tx.Exec(`
        UPDATE notifications 
        SET seen = 1 
        WHERE receiver_id = ? AND group_id = ? AND type = 'group_invite'
    `, input.UserID, input.GroupID)
	if err != nil {
		log.Printf("[WARNING] Failed to mark notification as read: %v", err)
		// Don't return error here as it's not critical
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		http.Error(w, "Failed to complete request", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success":    true,
		"message":    fmt.Sprintf("Successfully %s group invitation", input.Action+"ed"),
		"group_name": groupName,
		"action":     input.Action,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func DeclineGroupInviteHandler2(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Verify token and get user ID (the one declining)
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Parse request body
	var input struct {
		GroupID        int `json:"group_id"`
		NotificationID int `json:"notification_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Start transaction
	tx, err := db.DB.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// 1. Remove the group member record with 'invited' status
	_, err = tx.Exec(`
        DELETE FROM group_members 
        WHERE group_id = ? AND user_id = ? AND status = 'invited'
    `, input.GroupID, userID)
	if err != nil {
		http.Error(w, "Failed to remove invitation", http.StatusInternalServerError)
		return
	}

	// 2. Remove the notification
	_, err = tx.Exec(`
        DELETE FROM group_invite_notifications
        WHERE id = ? AND receiver_id = ?
    `, input.NotificationID, userID)
	if err != nil {
		http.Error(w, "Failed to remove notification", http.StatusInternalServerError)
		return
	}

	if err = tx.Commit(); err != nil {
		http.Error(w, "Failed to complete decline process", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Invitation declined successfully",
	})
}

func RemoveGroupInviteHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Verify token and get user ID
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Parse request body
	var input struct {
		GroupID int `json:"group_id"`
		UserID  int `json:"user_id"` // The user who was invited
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Start transaction
	tx, err := db.DB.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// 1. Remove the group invite
	_, err = tx.Exec(`
        DELETE FROM group_invites 
        WHERE group_id = ? AND user_id = ?
    `, input.GroupID, input.UserID)
	if err != nil {
		http.Error(w, "Failed to remove invite", http.StatusInternalServerError)
		return
	}

	// 2. Remove the associated notification
	_, err = tx.Exec(`
        DELETE FROM group_invite_notifications
        WHERE group_id = ? AND receiver_id = ?
    `, input.GroupID, input.UserID)
	if err != nil {
		http.Error(w, "Failed to remove notification", http.StatusInternalServerError)
		return
	}

	if err = tx.Commit(); err != nil {
		http.Error(w, "Failed to complete removal", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Invite removed successfully",
	})
}

func CleanupAcceptedInviteHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request body
	var input struct {
		GroupID int `json:"group_id"`
		UserID  int `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Start transaction
	tx, err := db.DB.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Remove from group_invites
	_, err = tx.Exec(`
        DELETE FROM group_invites 
        WHERE group_id = ? AND user_id = ?
    `, input.GroupID, input.UserID)
	if err != nil {
		http.Error(w, "Failed to remove invite", http.StatusInternalServerError)
		return
	}

	// Remove notification if exists
	_, err = tx.Exec(`
        DELETE FROM group_invite_notifications
        WHERE group_id = ? AND receiver_id = ?
    `, input.GroupID, input.UserID)
	if err != nil {
		// Don't fail if notification doesn't exist
		log.Printf("Warning: Failed to remove notification: %v", err)
	}

	if err = tx.Commit(); err != nil {
		http.Error(w, "Failed to complete cleanup", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Invite cleaned up successfully",
	})
}

func DeclineGroupInviteHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Verify token and get user ID (the one declining)
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Parse request body
	var input struct {
		GroupID        int `json:"group_id"`
		NotificationID int `json:"notification_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Start transaction
	tx, err := db.DB.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// 1. Update group_invites status to 'declined'
	_, err = tx.Exec(`
        UPDATE group_invites 
        SET status = 'declined'
        WHERE group_id = ? AND user_id = ? AND status = 'pending'
    `, input.GroupID, userID)
	if err != nil {
		http.Error(w, "Failed to update invite status", http.StatusInternalServerError)
		return
	}

	// 2. Remove from group_members if exists (cleanup)
	_, err = tx.Exec(`
        DELETE FROM group_members 
        WHERE group_id = ? AND user_id = ? AND status = 'invited'
    `, input.GroupID, userID)
	if err != nil {
		http.Error(w, "Failed to clean up group members", http.StatusInternalServerError)
		return
	}

	// 3. Remove the notification from group_invite_notifications
	_, err = tx.Exec(`
        DELETE FROM group_invite_notifications
        WHERE id = ? AND receiver_id = ?
    `, input.NotificationID, userID)
	if err != nil {
		http.Error(w, "Failed to remove notification", http.StatusInternalServerError)
		return
	}

	// 4. Also mark the general notification as read
	_, err = tx.Exec(`
        UPDATE notifications 
        SET seen = 1 
        WHERE receiver_id = ? AND group_id = ? AND type = 'group_invite'
    `, userID, input.GroupID)
	if err != nil {
		log.Printf("[WARNING] Failed to mark general notification as read: %v", err)
		// Don't return error here as it's not critical
	}

	if err = tx.Commit(); err != nil {
		http.Error(w, "Failed to complete decline process", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Invitation declined successfully",
	})
}

func AcceptGroupInviteHandler(w http.ResponseWriter, r *http.Request) {
	models.EnableCors(&w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Verify token and get user ID (the one accepting)
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "No authorization header", http.StatusUnauthorized)
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")

	var userID int
	err := db.DB.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?",
		token, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
		return
	}

	// Parse request body
	var input struct {
		GroupID        int `json:"group_id"`
		NotificationID int `json:"notification_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Start transaction
	tx, err := db.DB.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// 1. Update group_invites status to 'accepted'
	_, err = tx.Exec(`
        UPDATE group_invites 
        SET status = 'accepted'
        WHERE group_id = ? AND user_id = ? AND status = 'pending'
    `, input.GroupID, userID)
	if err != nil {
		http.Error(w, "Failed to update invite status", http.StatusInternalServerError)
		return
	}

	// 2. Add to group_members or update status if exists
	var exists bool
	err = tx.QueryRow(`
        SELECT EXISTS(
            SELECT 1 FROM group_members 
            WHERE group_id = ? AND user_id = ?
        )
    `, input.GroupID, userID).Scan(&exists)

	if exists {
		// Update existing record
		_, err = tx.Exec(`
            UPDATE group_members 
            SET status = 'accepted'
            WHERE group_id = ? AND user_id = ?
        `, input.GroupID, userID)
	} else {
		// Create new record
		_, err = tx.Exec(`
            INSERT INTO group_members (group_id, user_id, status)
            VALUES (?, ?, 'accepted')
        `, input.GroupID, userID)
	}

	if err != nil {
		http.Error(w, "Failed to update group members", http.StatusInternalServerError)
		return
	}

	// 3. Remove the notification from group_invite_notifications
	_, err = tx.Exec(`
        DELETE FROM group_invite_notifications
        WHERE id = ? AND receiver_id = ?
    `, input.NotificationID, userID)
	if err != nil {
		http.Error(w, "Failed to remove notification", http.StatusInternalServerError)
		return
	}

	// 4. Also mark the general notification as read
	_, err = tx.Exec(`
        UPDATE notifications 
        SET seen = 1 
        WHERE receiver_id = ? AND group_id = ? AND type = 'group_invite'
    `, userID, input.GroupID)
	if err != nil {
		log.Printf("[WARNING] Failed to mark general notification as read: %v", err)
		// Don't return error here as it's not critical
	}

	if err = tx.Commit(); err != nil {
		http.Error(w, "Failed to complete accept process", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Invitation accepted successfully",
	})
}
