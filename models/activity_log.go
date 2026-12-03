package models

import (
	"time"

	"go.laravel.com/db"
)

type ActivityLog struct {
	ID               int64                    `json:"id"`
	LogName          *string                  `json:"log_name"`
	Description      string                   `json:"description"`
	SubjectType      *string                  `json:"subject_type"`
	SubjectID        *string                  `json:"subject_id"`
	CauserType       *string                  `json:"causer_type"`
	CauserID         *string                  `json:"causer_id"`
	Event            *string                  `json:"event"`
	AttributeChanges *db.JSON[map[string]any] `json:"attribute_changes"`
	Properties       db.JSON[map[string]any]  `json:"properties"`
	CreatedAt        time.Time                `json:"created_at"`
	UpdatedAt        time.Time                `json:"updated_at"`
}

func (ActivityLog) TableName() string {
	return "activity_log"
}
