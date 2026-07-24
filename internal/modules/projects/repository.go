package projects

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

const projectCols = `id, user_id, name, doc, created_at, updated_at, deleted_at`

func scanProject(row pgx.Row) (*Project, error) {
	p := &Project{}
	var deletedAt *time.Time
	err := row.Scan(&p.ID, &p.UserID, &p.Name, &p.Doc, &p.CreatedAt, &p.UpdatedAt, &deletedAt)
	if err != nil {
		return nil, err
	}
	p.DeletedAt = deletedAt
	return p, nil
}

func scanProjectRows(rows pgx.Rows) ([]Project, error) {
	defer rows.Close()
	var projects []Project
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		projects = append(projects, *p)
	}
	return projects, nil
}

func (r *Repository) List(ctx context.Context, userID int64) ([]Project, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+projectCols+` FROM projects WHERE user_id = $1 AND deleted_at IS NULL ORDER BY updated_at DESC`,
		userID)
	if err != nil {
		return nil, err
	}
	return scanProjectRows(rows)
}

func (r *Repository) GetByID(ctx context.Context, userID int64, id int64) (*Project, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+projectCols+` FROM projects WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`,
		id, userID)
	p, err := scanProject(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("proyecto no encontrado")
	}
	return p, err
}

func (r *Repository) Create(ctx context.Context, userID int64, p *Project) error {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO projects (user_id, name, doc) VALUES ($1, $2, $3) RETURNING id, created_at, updated_at`,
		userID, p.Name, p.Doc,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	return err
}

func (r *Repository) Update(ctx context.Context, userID int64, id int64, p *Project) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE projects SET name = $1, doc = $2 WHERE id = $3 AND user_id = $4 AND deleted_at IS NULL`,
		p.Name, p.Doc, id, userID)
	return err
}

func (r *Repository) Rename(ctx context.Context, userID int64, id int64, name string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE projects SET name = $1 WHERE id = $2 AND user_id = $3 AND deleted_at IS NULL`,
		name, id, userID)
	return err
}

func (r *Repository) SoftDelete(ctx context.Context, userID int64, id int64) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE projects SET deleted_at = NOW() WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`,
		id, userID)
	return err
}
