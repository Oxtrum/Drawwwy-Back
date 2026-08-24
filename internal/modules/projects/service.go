package projects

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

const (
	defaultListLimit = 50
	maxListLimit     = 100
)

type ProjectRepository interface {
	ListAccessible(ctx context.Context, userID int64, limit, offset int) ([]ProjectSummary, bool, error)
	GetByID(ctx context.Context, id int64) (*Project, error)
	MemberRole(ctx context.Context, projectID, userID int64) (ProjectAccess, error)
	AddMemberByEmail(ctx context.Context, projectID int64, email string, role ProjectAccess, actorID int64) error
	ListMembers(ctx context.Context, projectID int64) ([]ProjectMember, error)
	UpdateMemberRole(ctx context.Context, projectID, userID int64, role ProjectAccess) error
	RevokeMember(ctx context.Context, projectID, userID int64) error
	ListVersions(ctx context.Context, projectID int64) ([]ProjectVersionSummary, error)
	CreateWithVersion(ctx context.Context, p *Project, actorID int64, reason string) error
	UpdateWithVersion(ctx context.Context, p *Project, expectedRevision int, actorID int64, reason string) error
	SoftDelete(ctx context.Context, id int64) error
}

type publicProjectRepository interface {
	GetByPublicID(ctx context.Context, publicID string) (*Project, error)
}

type Service struct {
	repo ProjectRepository
}

func NewService(repo ProjectRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, userID int64, limit, offset int) (*ProjectList, error) {
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}
	if offset < 0 {
		return nil, newValidationError("offset invalido")
	}
	projects, hasMore, err := s.repo.ListAccessible(ctx, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	for i := range projects {
		role, err := s.repo.MemberRole(ctx, projects[i].ID, userID)
		if err != nil {
			return nil, err
		}
		access, capabilities, _ := accessFor(&Project{UserID: projects[i].UserID}, userID, role)
		projects[i].Access, projects[i].Capabilities = access, capabilities
	}
	result := &ProjectList{Items: projects}
	if hasMore {
		nextOffset := offset + len(projects)
		result.NextOffset = &nextOffset
	}
	return result, nil
}

func (s *Service) GetByID(ctx context.Context, userID int64, id int64) (*Project, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.authorize(ctx, p, userID, permissionRead); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) GetByPublicID(ctx context.Context, userID int64, publicID string) (*Project, error) {
	if !validPublicID(publicID) {
		return nil, newValidationError("referencia publica invalida")
	}
	repo, ok := s.repo.(publicProjectRepository)
	if !ok {
		return nil, ErrNotFound
	}
	p, err := repo.GetByPublicID(ctx, publicID)
	if err != nil {
		return nil, err
	}
	if err := s.authorize(ctx, p, userID, permissionRead); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) Create(ctx context.Context, userID int64, input CreateProjectInput) (*Project, error) {
	name, err := normalizeName(input.Name)
	if err != nil {
		return nil, err
	}
	doc := input.Doc
	if len(doc) == 0 {
		doc = defaultDrwyDoc(name)
	}
	if err := validateProjectDoc(doc); err != nil {
		return nil, err
	}
	if err := validateThumbnailURL(input.ThumbnailURL); err != nil {
		return nil, err
	}
	p := &Project{
		UserID: userID, Name: name, Doc: doc, DocumentFormat: "drwy",
		DocumentFormatVersion: 1, Revision: 1, ThumbnailURL: input.ThumbnailURL,
	}
	if err := s.createWithPublicID(ctx, p, userID, "created"); err != nil {
		return nil, err
	}
	return s.GetByID(ctx, userID, p.ID)
}

func (s *Service) Update(ctx context.Context, userID int64, id int64, input UpdateProjectInput) (*Project, error) {
	if input.Revision == nil {
		return nil, newValidationError("revision requerida")
	}
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.authorize(ctx, existing, userID, permissionEdit); err != nil {
		return nil, err
	}
	if *input.Revision != existing.Revision {
		return nil, ErrConflict
	}
	if input.Name != "" {
		name, err := normalizeName(input.Name)
		if err != nil {
			return nil, err
		}
		existing.Name = name
	}
	if input.Doc != nil {
		if err := validateProjectDoc(input.Doc); err != nil {
			return nil, err
		}
		existing.Doc = input.Doc
	}
	if input.ThumbnailURL != nil {
		if err := validateThumbnailURL(input.ThumbnailURL); err != nil {
			return nil, err
		}
		existing.ThumbnailURL = input.ThumbnailURL
	}
	// The board title lives both in the project metadata and in the .drwy
	// envelope. Keep them atomic even when an API client sends mismatched data.
	if input.Name != "" {
		if existing.Doc, err = documentWithName(existing.Doc, existing.Name); err != nil {
			return nil, err
		}
	}
	if err := s.repo.UpdateWithVersion(ctx, existing, *input.Revision, userID, "updated"); err != nil {
		return nil, err
	}
	_ = s.present(ctx, existing, userID)
	return existing, nil
}

func (s *Service) Rename(ctx context.Context, userID int64, id int64, input RenameInput) (*Project, error) {
	if input.Revision == nil {
		return nil, newValidationError("revision requerida")
	}
	name, err := normalizeName(input.Name)
	if err != nil {
		return nil, err
	}
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.authorize(ctx, existing, userID, permissionEdit); err != nil {
		return nil, err
	}
	if *input.Revision != existing.Revision {
		return nil, ErrConflict
	}
	doc, err := documentWithName(existing.Doc, name)
	if err != nil {
		return nil, err
	}
	existing.Name = name
	existing.Doc = doc
	if err := s.repo.UpdateWithVersion(ctx, existing, *input.Revision, userID, "renamed"); err != nil {
		return nil, err
	}
	_ = s.present(ctx, existing, userID)
	return existing, nil
}

func (s *Service) Duplicate(ctx context.Context, userID int64, id int64, input DuplicateProjectInput) (*Project, error) {
	source, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.authorize(ctx, source, userID, permissionDuplicate); err != nil {
		return nil, err
	}
	name := input.Name
	if strings.TrimSpace(name) == "" {
		name = duplicateName(source.Name)
	}
	name, err = normalizeName(name)
	if err != nil {
		return nil, err
	}
	doc, err := documentWithName(source.Doc, name)
	if err != nil {
		return nil, err
	}
	p := &Project{
		UserID: userID, Name: name, Doc: doc, DocumentFormat: source.DocumentFormat,
		DocumentFormatVersion: source.DocumentFormatVersion, Revision: 1, ThumbnailURL: source.ThumbnailURL,
	}
	if err := s.createWithPublicID(ctx, p, userID, "duplicated"); err != nil {
		return nil, err
	}
	return s.GetByID(ctx, userID, p.ID)
}

func (s *Service) createWithPublicID(ctx context.Context, project *Project, actorID int64, reason string) error {
	for attempt := 0; attempt < publicIDCreationMaxRetries; attempt++ {
		publicID, err := newPublicID()
		if err != nil {
			return err
		}
		project.PublicID = &publicID
		err = s.repo.CreateWithVersion(ctx, project, actorID, reason)
		if !isPublicIDCollision(err) {
			return err
		}
	}
	return errors.New("no se pudo asignar una referencia publica unica")
}

func (s *Service) Delete(ctx context.Context, userID int64, id int64) error {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.authorize(ctx, p, userID, permissionDelete); err != nil {
		return err
	}
	return s.repo.SoftDelete(ctx, id)
}

func (s *Service) authorize(ctx context.Context, project *Project, userID int64, permission projectPermission) error {
	role, err := s.repo.MemberRole(ctx, project.ID, userID)
	if err != nil {
		return err
	}
	return authorize(project, userID, role, permission)
}

func (s *Service) present(ctx context.Context, project *Project, userID int64) error {
	role, err := s.repo.MemberRole(ctx, project.ID, userID)
	if err != nil {
		return err
	}
	applyPresentation(project, userID, role)
	return nil
}

func validMemberRole(role ProjectAccess) bool {
	return role == ProjectAccessEditor || role == ProjectAccessViewer
}

func (s *Service) AddMember(ctx context.Context, userID, projectID int64, input AddMemberInput) error {
	p, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	if err := s.authorize(ctx, p, userID, permissionManageSharing); err != nil {
		return err
	}
	if !validMemberRole(input.Role) {
		return newValidationError("rol invalido")
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email == "" {
		return newValidationError("email requerido")
	}
	if err := s.repo.AddMemberByEmail(ctx, projectID, email, input.Role, userID); err != nil {
		return err
	}
	return nil
}

func (s *Service) Members(ctx context.Context, userID, projectID int64) ([]ProjectMember, error) {
	p, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if err := s.authorize(ctx, p, userID, permissionRead); err != nil {
		return nil, err
	}
	members, err := s.repo.ListMembers(ctx, projectID)
	if err != nil {
		return nil, err
	}
	return append([]ProjectMember{{User: p.Owner, Role: ProjectAccessOwner, CreatedAt: p.CreatedAt}}, members...), nil
}

func (s *Service) ChangeMember(ctx context.Context, userID, projectID, memberID int64, input UpdateMemberInput) error {
	p, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	if err := s.authorize(ctx, p, userID, permissionManageSharing); err != nil {
		return err
	}
	if !validMemberRole(input.Role) {
		return newValidationError("rol invalido")
	}
	return s.repo.UpdateMemberRole(ctx, projectID, memberID, input.Role)
}

func (s *Service) RemoveMember(ctx context.Context, userID, projectID, memberID int64) error {
	p, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	if err := s.authorize(ctx, p, userID, permissionManageSharing); err != nil {
		return err
	}
	return s.repo.RevokeMember(ctx, projectID, memberID)
}

func (s *Service) Versions(ctx context.Context, userID, projectID int64) ([]ProjectVersionSummary, error) {
	p, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if err := s.authorize(ctx, p, userID, permissionRead); err != nil {
		return nil, err
	}
	return s.repo.ListVersions(ctx, projectID)
}

func documentWithName(raw json.RawMessage, name string) (json.RawMessage, error) {
	var envelope map[string]any
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, newValidationError("doc debe ser JSON valido")
	}
	envelope["title"] = name
	document, ok := envelope["document"].(map[string]any)
	if !ok {
		return nil, newValidationError("document requerido")
	}
	doc, ok := document["doc"].(map[string]any)
	if !ok {
		return nil, newValidationError("document.doc requerido")
	}
	doc["name"] = name
	updated, err := json.Marshal(envelope)
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func duplicateName(source string) string {
	const prefix = "Copia de "
	maxSourceLength := MaxProjectNameLength - len(prefix)
	if len(source) > maxSourceLength {
		source = source[:maxSourceLength]
	}
	return prefix + source
}

func IsValidationError(err error) bool        { return errors.Is(err, ErrValidation) }
func IsConflictError(err error) bool          { return errors.Is(err, ErrConflict) }
func IsNotFoundError(err error) bool          { return errors.Is(err, ErrNotFound) }
func ValidationErrorMessage(err error) string { return validationMessage(err) }
