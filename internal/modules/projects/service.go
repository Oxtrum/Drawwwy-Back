package projects

import (
	"context"
	"errors"
)

type ProjectRepository interface {
	List(ctx context.Context, userID int64) ([]Project, error)
	GetByID(ctx context.Context, userID int64, id int64) (*Project, error)
	Create(ctx context.Context, userID int64, p *Project) error
	Update(ctx context.Context, userID int64, id int64, p *Project, expectedRevision *int) error
	Rename(ctx context.Context, userID int64, id int64, name string) error
	SoftDelete(ctx context.Context, userID int64, id int64) error
}

type Service struct {
	repo ProjectRepository
}

func NewService(repo ProjectRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, userID int64) ([]Project, error) {
	return s.repo.List(ctx, userID)
}

func (s *Service) GetByID(ctx context.Context, userID int64, id int64) (*Project, error) {
	return s.repo.GetByID(ctx, userID, id)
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
		UserID:                userID,
		Name:                  name,
		Doc:                   doc,
		DocumentFormat:        "drwy",
		DocumentFormatVersion: 1,
		Revision:              1,
		ThumbnailURL:          input.ThumbnailURL,
	}
	if err := s.repo.Create(ctx, userID, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) Update(ctx context.Context, userID int64, id int64, input UpdateProjectInput) (*Project, error) {
	existing, err := s.repo.GetByID(ctx, userID, id)
	if err != nil {
		return nil, err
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
	if input.Revision != nil && *input.Revision != existing.Revision {
		return nil, ErrConflict
	}
	if err := s.repo.Update(ctx, userID, id, existing, input.Revision); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, userID, id)
}

func (s *Service) Rename(ctx context.Context, userID int64, id int64, name string) (*Project, error) {
	trimmed, err := normalizeName(name)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Rename(ctx, userID, id, trimmed); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, userID, id)
}

func (s *Service) Delete(ctx context.Context, userID int64, id int64) error {
	return s.repo.SoftDelete(ctx, userID, id)
}

func IsValidationError(err error) bool {
	return errors.Is(err, ErrValidation)
}

func IsConflictError(err error) bool {
	return errors.Is(err, ErrConflict)
}

func ValidationErrorMessage(err error) string {
	return validationMessage(err)
}
