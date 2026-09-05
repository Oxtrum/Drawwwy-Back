package projects

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type recordingProjectDB struct {
	query string
	args  []any
	row   pgx.Row
}

func (db *recordingProjectDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("unexpected Query call")
}

func (db *recordingProjectDB) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	db.query = sql
	db.args = args
	return db.row
}

func (db *recordingProjectDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, errors.New("unexpected Exec call")
}

type projectRow struct {
	scan func(dest ...any) error
}

func (row projectRow) Scan(dest ...any) error {
	return row.scan(dest...)
}

func TestCreateWritesOnlyCurrentProject(t *testing.T) {
	now := time.Now().UTC()
	db := &recordingProjectDB{row: projectRow{scan: func(dest ...any) error {
		*dest[0].(*int64) = 42
		*dest[1].(*time.Time) = now
		*dest[2].(*time.Time) = now
		return nil
	}}}
	repo := &Repository{pool: db}
	project := &Project{UserID: 7, Name: "Diagrama", Revision: 1}

	if err := repo.Create(context.Background(), project); err != nil {
		t.Fatalf("Create returned an error: %v", err)
	}
	if !strings.Contains(db.query, "INSERT INTO projects") {
		t.Fatalf("expected projects insert, got %q", db.query)
	}
	if strings.Contains(db.query, "project_versions") {
		t.Fatalf("create must not write project_versions: %q", db.query)
	}
	if project.ID != 42 || !project.CreatedAt.Equal(now) || !project.UpdatedAt.Equal(now) {
		t.Fatalf("project was not populated from RETURNING: %+v", project)
	}
}

func TestUpdateCurrentDoesNotCreateHistory(t *testing.T) {
	now := time.Now().UTC()
	db := &recordingProjectDB{row: projectRow{scan: func(dest ...any) error {
		*dest[0].(*int) = 4
		*dest[1].(*time.Time) = now
		return nil
	}}}
	repo := &Repository{pool: db}
	project := &Project{ID: 42, UserID: 7, Name: "Diagrama", Revision: 3}

	if err := repo.UpdateCurrent(context.Background(), project, 3); err != nil {
		t.Fatalf("UpdateCurrent returned an error: %v", err)
	}
	if !strings.Contains(db.query, "UPDATE projects") {
		t.Fatalf("expected projects update, got %q", db.query)
	}
	if strings.Contains(db.query, "project_versions") {
		t.Fatalf("update must not write project_versions: %q", db.query)
	}
	if project.Revision != 4 || !project.UpdatedAt.Equal(now) {
		t.Fatalf("project was not populated from RETURNING: %+v", project)
	}
}

func TestUpdateCurrentPreservesRevisionConflict(t *testing.T) {
	db := &recordingProjectDB{row: projectRow{scan: func(...any) error {
		return pgx.ErrNoRows
	}}}
	repo := &Repository{pool: db}

	err := repo.UpdateCurrent(context.Background(), &Project{ID: 42}, 2)
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}
