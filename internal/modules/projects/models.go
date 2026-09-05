package projects

import (
	"encoding/json"
	"time"
)

type Project struct {
	ID                    int64           `json:"id"`
	PublicID              *string         `json:"public_id,omitempty"`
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
	Owner                 ProjectOwner    `json:"owner"`
	Access                ProjectAccess   `json:"access"`
	Capabilities          Capabilities    `json:"capabilities"`
}

// ProjectSummary is intentionally document-free. Dashboards must not download
// every JSONB document just to render project cards.
type ProjectSummary struct {
	ID           int64         `json:"id"`
	PublicID     *string       `json:"public_id,omitempty"`
	UserID       int64         `json:"user_id"`
	Name         string        `json:"name"`
	Revision     int           `json:"revision"`
	ThumbnailURL *string       `json:"thumbnail_url,omitempty"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
	Owner        ProjectOwner  `json:"owner"`
	Access       ProjectAccess `json:"access"`
	Capabilities Capabilities  `json:"capabilities"`
}

type ProjectList struct {
	Items      []ProjectSummary `json:"items"`
	NextOffset *int             `json:"next_offset,omitempty"`
}

// ProjectReference identifies a project through exactly one public API key.
// Handlers build it without querying the database; repositories resolve it in
// the same statement that checks the caller's access.
type ProjectReference struct {
	ID       int64
	PublicID string
}

type ProjectOwner struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url,omitempty"`
}

// ProjectAccess and Capabilities are deliberately explicit at the API edge.
// Today every accessible project is owned by the caller; future membership
// phases can add editor/viewer without changing consumers of this contract.
type ProjectAccess string

const (
	ProjectAccessOwner  ProjectAccess = "owner"
	ProjectAccessEditor ProjectAccess = "editor"
	ProjectAccessViewer ProjectAccess = "viewer"
)

type Capabilities struct {
	Read          bool `json:"read"`
	Edit          bool `json:"edit"`
	ManageSharing bool `json:"manage_sharing"`
	Delete        bool `json:"delete"`
	Duplicate     bool `json:"duplicate"`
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
	Name     string `json:"name"`
	Revision *int   `json:"revision"`
}

type DuplicateProjectInput struct {
	Name string `json:"name,omitempty"`
}

type ProjectMember struct {
	User      ProjectOwner  `json:"user"`
	Role      ProjectAccess `json:"role"`
	CreatedAt time.Time     `json:"created_at"`
}

type AddMemberInput struct {
	Email string        `json:"email"`
	Role  ProjectAccess `json:"role"`
}

type UpdateMemberInput struct {
	Role ProjectAccess `json:"role"`
}

type ProjectVersionSummary struct {
	Revision  int           `json:"revision"`
	Name      string        `json:"name"`
	Reason    string        `json:"reason"`
	CreatedAt time.Time     `json:"created_at"`
	CreatedBy *ProjectOwner `json:"created_by,omitempty"`
}
