package projects

import (
	"context"
	"testing"
)

type queryBudgetRepository struct {
	projects      []ProjectSummary
	project       *Project
	listCalls     int
	getCalls      int
	updateCalls   int
	lastReference ProjectReference
}

func (r *queryBudgetRepository) ListAccessible(context.Context, int64, int, int) ([]ProjectSummary, bool, error) {
	r.listCalls++
	return r.projects, false, nil
}

func (r *queryBudgetRepository) GetAccessible(_ context.Context, _ int64, reference ProjectReference) (*Project, error) {
	r.getCalls++
	r.lastReference = reference
	copy := *r.project
	return &copy, nil
}

func (*queryBudgetRepository) AddMemberByEmail(context.Context, int64, string, ProjectAccess, int64) error {
	return nil
}

func (*queryBudgetRepository) ListMembers(context.Context, int64) ([]ProjectMember, error) {
	return nil, nil
}

func (*queryBudgetRepository) UpdateMemberRole(context.Context, int64, int64, ProjectAccess) error {
	return nil
}

func (*queryBudgetRepository) RevokeMember(context.Context, int64, int64) error {
	return nil
}

func (*queryBudgetRepository) ListVersions(context.Context, int64) ([]ProjectVersionSummary, error) {
	return nil, nil
}

func (*queryBudgetRepository) Create(context.Context, *Project) error {
	return nil
}

func (r *queryBudgetRepository) UpdateCurrent(_ context.Context, project *Project, _ int) error {
	r.updateCalls++
	project.Revision++
	return nil
}

func (*queryBudgetRepository) SoftDelete(context.Context, int64) error {
	return nil
}

func TestListUsesAccessReturnedByListQuery(t *testing.T) {
	repo := &queryBudgetRepository{projects: []ProjectSummary{{
		ID: 4, UserID: 7, Access: ProjectAccessOwner,
	}}}
	service := NewService(repo)

	result, err := service.List(context.Background(), 7, 50, 0)
	if err != nil {
		t.Fatalf("List returned an error: %v", err)
	}
	if repo.listCalls != 1 || repo.getCalls != 0 {
		t.Fatalf("expected one list call and no per-project lookup, got list=%d get=%d", repo.listCalls, repo.getCalls)
	}
	if len(result.Items) != 1 || !result.Items[0].Capabilities.Edit {
		t.Fatalf("expected owner capabilities, got %+v", result.Items)
	}
}

func TestPublicGetResolvesAndAuthorizesOnce(t *testing.T) {
	repo := &queryBudgetRepository{project: &Project{
		ID: 4, UserID: 7, Access: ProjectAccessOwner,
	}}
	service := NewService(repo)

	project, err := service.GetByPublicID(context.Background(), 7, "abcdefghijklmnop")
	if err != nil {
		t.Fatalf("GetByPublicID returned an error: %v", err)
	}
	if repo.getCalls != 1 || repo.lastReference.PublicID != "abcdefghijklmnop" {
		t.Fatalf("expected one public reference lookup, got calls=%d reference=%+v", repo.getCalls, repo.lastReference)
	}
	if !project.Capabilities.Read {
		t.Fatalf("expected readable project, got %+v", project.Capabilities)
	}
}

func TestUpdateLoadsOnceAndReusesAccessForResponse(t *testing.T) {
	repo := &queryBudgetRepository{project: &Project{
		ID: 4, UserID: 7, Name: "Original", Doc: defaultDrwyDoc("Original"),
		Revision: 3, Access: ProjectAccessOwner,
	}}
	service := NewService(repo)
	revision := 3

	project, err := service.Update(context.Background(), 7, ProjectReference{ID: 4}, UpdateProjectInput{
		Name: "Actualizado", Revision: &revision,
	})
	if err != nil {
		t.Fatalf("Update returned an error: %v", err)
	}
	if repo.getCalls != 1 || repo.updateCalls != 1 {
		t.Fatalf("expected one lookup and one update, got get=%d update=%d", repo.getCalls, repo.updateCalls)
	}
	if project.Revision != 4 || !project.Capabilities.Edit {
		t.Fatalf("unexpected updated project: %+v", project)
	}
}
