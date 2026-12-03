package models

import (
	"time"
)

type Message struct {
	ID             int64      `json:"id"`
	SenderID       int64      `json:"sender_id"`
	ReceiverID     int64      `json:"receiver_id"`
	ParentID       *int64     `json:"parent_id"`
	Message        *string    `json:"message"`
	Attachment     *string    `json:"attachment"`
	AttachmentType *string    `json:"attachment_type"`
	OriginalName   *string    `json:"original_name"`
	IsRead         bool       `json:"is_read"`
	DeletedAt      *time.Time `json:"deleted_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Sender    *User             `json:"sender,omitzero" model:"belongs_to,foreign_key=sender_id"`
	Receiver  *User             `json:"receiver,omitzero" model:"belongs_to,foreign_key=receiver_id"`
	Parent    *Message          `json:"parent,omitzero" model:"belongs_to,foreign_key=parent_id"`
	Replies   []Message         `json:"replies,omitzero" model:"has_many,foreign_key=parent_id"`
	Deletions []MessageDeletion `json:"deletions,omitzero" model:"has_many,foreign_key=message_id"`
}
