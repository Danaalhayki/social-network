package db

import (
	"database/sql"
	"social/backend/pkg/models"
	"time"
)

// Execer interface for types that can execute a SQL query.
type Execer interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
}

// QueryRower interface for types that can execute a SQL query and return a single row.
type QueryRower interface {
	QueryRow(query string, args ...interface{}) *sql.Row
}

// GetGroupMessages retrieves messages for a group chat
func GetGroupMessages(groupID, offset, limit int) ([]models.GroupMessage, error) {
	var messages []models.GroupMessage

	if limit <= 0 {
		limit = 50 // Default limit
	}

	rows, err := DB.Query(`
		SELECT id, group_id, sender_id, content, created_at
		FROM group_messages
		WHERE group_id = ?
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, groupID, limit, offset)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var msg models.GroupMessage
		err := rows.Scan(&msg.ID, &msg.GroupID, &msg.SenderID, &msg.Content, &msg.Timestamp)
		if err != nil {
			continue
		}
		messages = append(messages, msg)
	}

	return messages, nil
}

// InsertGroupMessage inserts a new message into the group_messages table
func InsertGroupMessage(content string, senderID, groupID int, timestamp time.Time) error {
	_, err := DB.Exec(`
		INSERT INTO group_messages (group_id, sender_id, content, created_at)
		VALUES (?, ?, ?, ?)
	`, groupID, senderID, content, timestamp)

	return err
}
