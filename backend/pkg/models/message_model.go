package models

import "time"

type Message struct {
	SenderID       int       `json:"senderId"`
	ReceiverID     int       `json:"receiverID"`
	SenderUsername string    `json:"senderUsername,omitempty"`
	Text           string    `json:"text"`
	Image          string    `json:"image,omitempty"`
	Gif            string    `json:"gif,omitempty"`
	Timestamp      time.Time `json:"timestamp"`
	Type           string    `json:"type,omitempty"`
	Offset			int 	  `json:"offset"`
	Limit			int		  `json:"limit"`
}


// GroupMessage represents a message in a group chat
// GroupMessage represents a message in a group chat
type GroupMessage struct {
	ID             int       `json:"id"`
	GroupID        int       `json:"groupId"`
	SenderID       int       `json:"senderId"`
	SenderUsername string    `json:"senderUsername,omitempty"`
	SenderNickname string    `json:"senderNickname,omitempty"`
	Content        string    `json:"content"`
	Timestamp      time.Time `json:"timestamp"`
	Type           string    `json:"type,omitempty"` // For WebSocket message type
	Offset         int       `json:"offset,omitempty"`
	Limit          int       `json:"limit,omitempty"`
}
