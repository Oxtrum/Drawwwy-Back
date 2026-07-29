package projects

import (
	"encoding/json"
	"time"
)

type Project struct {
	ID                    int64           `json:"id"`
	UserID                int64           `json:"user_id"`
	Name                  string          `json:"name"`
	Doc                   json.RawMessage `json:"doc"`
	DocumentFormat        string          `json:"document_format"`
	DocumentFormatVersion int             `json:"document_format_version"`
	Revision              int             `json:"revision"`
	ThumbnailURL          *string         `json:"thumbnail_url,omitempty"`
	CreatedAt             time.Time       `json:"created_at"`
	UpdatedAt             time.Time       `json:"updated_at"`
	DeletedAt             *time.Time      `json:"deleted_at,omitempty"`
}

type CreateProjectInput struct {
	Name         string          `json:"name"`
	Doc          json.RawMessage `json:"doc,omitempty"`
	ThumbnailURL *string         `json:"thumbnail_url,omitempty"`
}

type UpdateProjectInput struct {
	Name         string          `json:"name,omitempty"`
	Doc          json.RawMessage `json:"doc,omitempty"`
	ThumbnailURL *string         `json:"thumbnail_url,omitempty"`
	Revision     *int            `json:"revision,omitempty"`
}

type RenameInput struct {
	Name string `json:"name"`
}
