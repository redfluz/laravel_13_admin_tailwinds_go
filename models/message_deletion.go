package models

import (
	"time"
)

type MessageDeletion struct {
	ID        int64     `json:"id"`
	MessageID int64     `json:"message_id"`
	UserID    int64     `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Message *Message `json:"message,omitzero" model:"belongs_to,foreign_key=message_id"`
	User    *User    `json:"user,omitzero" model:"belongs_to,foreign_key=user_id"`
}
