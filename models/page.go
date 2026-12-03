package models

import "time"

type Page struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	RoutePath string    `json:"route_path"`
	Icon      string    `json:"icon"`
	Order     int64     `json:"order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Page) TableName() string {
	return "pages"
}
