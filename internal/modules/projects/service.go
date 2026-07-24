package projects

import (
	"context"
)

type ProjectRepository interface {
	List(ctx context.Context, userID int64) ([]Project, error)
	GetByID(ctx context.Context, userID int64, id int64) (*Project, error)
	Create(ctx context.Context, userID int64, p *Project) error
	Update(ctx context.Context, userID int64, id int64, p *Project) error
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
	p := &Project{
		UserID: userID,
		Name:   input.Name,
		Doc:    input.Doc,
	}
	if p.Doc == nil {
		p.Doc = []byte("{}")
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
		existing.Name = input.Name
	}
	if input.Doc != nil {
		existing.Doc = input.Doc
	}
	if err := s.repo.Update(ctx, userID, id, existing); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, userID, id)
}

func (s *Service) Rename(ctx context.Context, userID int64, id int64, name string) (*Project, error) {
	if err := s.repo.Rename(ctx, userID, id, name); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, userID, id)
}

func (s *Service) Delete(ctx context.Context, userID int64, id int64) error {
	return s.repo.SoftDelete(ctx, userID, id)
}
