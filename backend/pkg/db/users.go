package db

import (
	"fmt"
	"log"
	"social/backend/pkg/models"
	"strconv"

	"encoding/json"
	"net/http"
)

// CreateUser inserts a new user into the database
func CreateUser(user models.User) error {
	sqlStm := `INSERT INTO users (email, nickname, password, gender, age, firstname, lastname) VALUES (?, ?, ?, ?, ?, ?, ?)`

	stm, err := DB.Prepare(sqlStm)
	if err != nil {
		return err
	}
	defer stm.Close()

	ageInt, err := strconv.Atoi(user.Age)
	if err != nil {
		log.Println(err)
		return err
	}

	log.Println("Inserting user:", user.Firstname, user.Lastname)
	_, err = stm.Exec(user.Email, user.Username, user.Password, user.Gender, ageInt, user.Firstname, user.Lastname)
	return err
}

// GetUsers retrieves all users from the database
func GetUsers() ([]models.User, error) {
	sqlStm := `SELECT id, email, nickname, password FROM users`
	stm, err := DB.Prepare(sqlStm)
	if err != nil {
		return nil, err
	}
	defer stm.Close()

	rows, err := stm.Query()
	if err != nil {
		return nil, err
	}

	var users []models.User
	for rows.Next() {
		user := models.User{}
		err := rows.Scan(&user.ID, &user.Email, &user.Username, &user.Password)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

// GetConnectedUsers retrieves users that have a follow relationship with the current user
func GetConnectedUsers(userID int) ([]models.User, error) {
	sqlStm := `
		SELECT DISTINCT u.id, u.email, u.nickname, u.password 
		FROM users u
		LEFT JOIN followers f1 ON f1.followed_id = u.id AND f1.follower_id = ? AND f1.status = 'accepted'
		LEFT JOIN followers f2 ON f2.follower_id = u.id AND f2.followed_id = ? AND f2.status = 'accepted'
		WHERE (f1.id IS NOT NULL OR f2.id IS NOT NULL)
		AND u.id != ?
	`
	stm, err := DB.Prepare(sqlStm)
	if err != nil {
		return nil, err
	}
	defer stm.Close()

	rows, err := stm.Query(userID, userID, userID)
	if err != nil {
		return nil, err
	}

	var users []models.User
	for rows.Next() {
		user := models.User{}
		err := rows.Scan(&user.ID, &user.Email, &user.Username, &user.Password)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

// ChangeOnlineStatus updates the user's online status
func ChangeOnlineStatus(userID int, online bool) error {
	status := 0
	if online {
		status = 1
	}
	result, err := DB.Exec("UPDATE users SET online = ? WHERE id = ?", status, userID)
	if err != nil {
		return fmt.Errorf("failed to update online status: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no user found with id: %d", userID)
	}
	return nil
}

// GetUserStatus returns whether the user is online (true) or offline (false)
func GetUserStatus(userID int) (bool, error) {
	var onlineInt int
	err := DB.QueryRow("SELECT online FROM users WHERE id = ?", userID).Scan(&onlineInt)
	if err != nil {
		return false, err
	}
	return onlineInt == 1, nil
}

// GetUserUsernameByID retrieves the username for a given user ID
func GetUserUsernameByID(uid int) (string, error) {
	var username string
	err := DB.QueryRow("SELECT nickname FROM users WHERE id = ?", uid).Scan(&username)
	return username, err
}

// GetUserIDByUsername retrieves the user ID for a given username
func GetUserIDByUsername(username string) (int, error) {
	var userID int
	err := DB.QueryRow("SELECT id FROM users WHERE nickname = ?", username).Scan(&userID)
	return userID, err
}

// GetUsersWithInteractions returns most recent 1-to-1 conversations
func GetUsersWithInteractions(userID int) ([]models.Message, error) {
	stmt := `
	WITH recent_messages AS (
		SELECT 
			CASE 
				WHEN sender_id < receiver_id THEN sender_id
				ELSE receiver_id
			END AS pair1,
			CASE 
				WHEN sender_id < receiver_id THEN receiver_id
				ELSE sender_id
			END AS pair2,
			MAX(created_at) AS most_recent
		FROM messages
		GROUP BY 
			CASE 
				WHEN sender_id < receiver_id THEN sender_id
				ELSE receiver_id
			END,
			CASE 
				WHEN sender_id < receiver_id THEN receiver_id
				ELSE sender_id
			END
	)
	SELECT m.sender_id, m.receiver_id, m.content, m.created_at
	FROM messages m
	JOIN recent_messages rm
	ON (CASE WHEN m.sender_id < m.receiver_id THEN m.sender_id ELSE m.receiver_id END) = rm.pair1
	AND (CASE WHEN m.sender_id < m.receiver_id THEN m.receiver_id ELSE m.sender_id END) = rm.pair2
	AND m.created_at = rm.most_recent
	WHERE m.sender_id = ? OR m.receiver_id = ?
	ORDER BY m.created_at DESC`

	rows, err := DB.Query(stmt, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var interactions []models.Message
	for rows.Next() {
		var m models.Message
		err := rows.Scan(&m.SenderID, &m.ReceiverID, &m.Text, &m.Timestamp)
		if err != nil {
			continue
		}
		interactions = append(interactions, m)
	}

	return interactions, nil
}

type UserEmail struct {
	Email string `json:"email"`
}

func GetUserEmailsHandler(w http.ResponseWriter, r *http.Request) {
	// Verify authentication
	token := r.Header.Get("Authorization")
	if token == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	rows, err := DB.Query("SELECT email FROM users")
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var emails []UserEmail
	for rows.Next() {
		var email UserEmail
		if err := rows.Scan(&email.Email); err != nil {
			http.Error(w, "Scan error", http.StatusInternalServerError)
			return
		}
		emails = append(emails, email)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Rows error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(emails)
}

// UserSearchResult represents a user in search results
type UserSearchResult struct {
	ID        int    `json:"id"`
	Email     string `json:"email"`
	Username  string `json:"nickname"`
	Firstname string `json:"first_name"`
	Lastname  string `json:"last_name"`
	Avatar    string `json:"avatar"`
	IsPrivate bool   `json:"is_private"`
}

// SearchUsers searches for users by nickname, first name, last name, or email
func SearchUsers(query string, currentUserID int) ([]UserSearchResult, error) {
	if query == "" {
		return []UserSearchResult{}, nil
	}

	// Use LIKE with wildcards for partial matching, case-insensitive
	searchPattern := "%" + query + "%"

	sqlStm := `
		SELECT id, email, nickname, first_name, last_name, avatar, is_private
		FROM users
		WHERE (
			LOWER(nickname) LIKE LOWER(?) OR
			LOWER(first_name) LIKE LOWER(?) OR
			LOWER(last_name) LIKE LOWER(?) OR
			LOWER(email) LIKE LOWER(?)
		) AND id != ?
		ORDER BY
			CASE
				WHEN LOWER(nickname) = LOWER(?) THEN 1
				WHEN LOWER(nickname) LIKE LOWER(?) THEN 2
				WHEN LOWER(first_name) LIKE LOWER(?) OR LOWER(last_name) LIKE LOWER(?) THEN 3
				ELSE 4
			END,
			nickname ASC
		LIMIT 20
	`

	stm, err := DB.Prepare(sqlStm)
	if err != nil {
		return nil, err
	}
	defer stm.Close()

	rows, err := stm.Query(
		searchPattern, searchPattern, searchPattern, searchPattern, // WHERE clause
		currentUserID,                                      // exclude current user
		query, searchPattern, searchPattern, searchPattern, // ORDER BY clause
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []UserSearchResult
	for rows.Next() {
		user := UserSearchResult{}
		err := rows.Scan(&user.ID, &user.Email, &user.Username, &user.Firstname, &user.Lastname, &user.Avatar, &user.IsPrivate)
		if err != nil {
			return nil, err
		}

		// Set default avatar if empty
		if user.Avatar == "" {
			user.Avatar = "/backend/pkg/db/Img/Avatars/default_avatar.jpg"
		}

		// For private users, limit the information returned
		if user.IsPrivate {
			user.Email = ""
		}

		users = append(users, user)
	}

	return users, nil
}
