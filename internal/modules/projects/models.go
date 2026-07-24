package projects

import (
	"encoding/json"
	"time"
)

type Project struct {
	ID     int64           `json:"id"`
	UserID int64           `json:"user_id"`
	Name   string          `json:"name"`
	Doc    json.RawMessage `json:"doc"`
	// ThumbnailURL se agrega después
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

type CreateProjectInput struct {
	Name string          `json:"name"`
	Doc  json.RawMessage `json:"doc,omitempty"`
}

type UpdateProjectInput struct {
	Name string          `json:"name,omitempty"`
	Doc  json.RawMessage `json:"doc,omitempty"`
}

type RenameInput struct {
	Name string `json:"name"`
}
