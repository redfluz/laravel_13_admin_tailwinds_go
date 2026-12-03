package models

import "time"

type PagePermission struct {
	ID        int64     `json:"id"`
	RoleID    int64     `json:"role_id"`
	PageID    int64     `json:"page_id"`
	CanRead   bool      `json:"can_read"`
	CanAdd    bool      `json:"can_add"`
	CanUpdate bool      `json:"can_update"`
	CanRemove bool      `json:"can_remove"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (PagePermission) TableName() string {
	return "page_permissions"
}
