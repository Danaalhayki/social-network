package db

import (
	"database/sql"
	"social/backend/pkg/models"
	"time"
)

// InsertMessages saves a chat message to the database
func InsertMessages(content string, senderID int, receiverID int, createdAt time.Time) error {
	stmt := `
	INSERT INTO messages (sender_id, receiver_id, content, created_at)
	VALUES (?, ?, ?, ?)`
	_, err := DB.Exec(stmt, senderID, receiverID, content, createdAt)
	return err
}

// InsertMessageWithMedia saves a chat message with optional image/gif to the database
func InsertMessageWithMedia(content, image, gif string, senderID int, receiverID int, createdAt time.Time) error {
	stmt := `
	INSERT INTO messages (sender_id, receiver_id, content, image, gif, created_at)
	VALUES (?, ?, ?, ?, ?, ?)`
	_, err := DB.Exec(stmt, senderID, receiverID, content, image, gif, createdAt)
	return err
}

// GetMessages fetches the message history between two users
func GetMessages(senderID, receiverID, offset, limit int) ([]models.Message, error) {
	stmt := `
	SELECT sender_id, receiver_id, content, image, gif, created_at
	FROM messages
	WHERE (sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)
	ORDER BY created_at DESC
	LIMIT ? OFFSET ?`

	rows, err := DB.Query(stmt, senderID, receiverID, receiverID, senderID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []models.Message
	for rows.Next() {
		var m models.Message
		var image, gif sql.NullString
		err := rows.Scan(&m.SenderID, &m.ReceiverID, &m.Text, &image, &gif, &m.Timestamp)
		if err != nil {
			continue
		}
		if image.Valid {
			m.Image = image.String
		}
		if gif.Valid {
			m.Gif = gif.String
		}
		messages = append(messages, m)
	}
	return messages, nil
}
