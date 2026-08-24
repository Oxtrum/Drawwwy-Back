package projects

import (
	"context"
	"errors"
	"fmt"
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

const projectCols = `p.id, p.public_id, p.user_id, p.name, p.doc, p.document_format, p.document_format_version, p.revision, p.thumbnail_url, p.created_at, p.updated_at, p.deleted_at, u.id, u.name, u.avatar_url`
const projectSummaryCols = `p.id, p.public_id, p.user_id, p.name, p.revision, p.thumbnail_url, p.created_at, p.updated_at, u.id, u.name, u.avatar_url`
const projectFrom = ` FROM projects p JOIN users u ON u.id = p.user_id `

func scanProject(row pgx.Row) (*Project, error) {
	p := &Project{}
	var deletedAt *time.Time
	err := row.Scan(
		&p.ID, &p.PublicID, &p.UserID, &p.Name, &p.Doc, &p.DocumentFormat,
		&p.DocumentFormatVersion, &p.Revision, &p.ThumbnailURL, &p.CreatedAt,
		&p.UpdatedAt, &deletedAt, &p.Owner.ID, &p.Owner.Name, &p.Owner.AvatarURL,
	)
	if err != nil {
		return nil, err
	}
	p.DeletedAt = deletedAt
	return p, nil
}

func scanProjectSummary(row pgx.Row) (*ProjectSummary, error) {
	p := &ProjectSummary{}
	err := row.Scan(
		&p.ID, &p.PublicID, &p.UserID, &p.Name, &p.Revision, &p.ThumbnailURL, &p.CreatedAt,
		&p.UpdatedAt, &p.Owner.ID, &p.Owner.Name, &p.Owner.AvatarURL,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *Repository) ListOwned(ctx context.Context, userID int64, limit, offset int) ([]ProjectSummary, bool, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+projectSummaryCols+projectFrom+`WHERE p.user_id = $1 AND p.deleted_at IS NULL ORDER BY p.updated_at DESC, p.id DESC LIMIT $2 OFFSET $3`,
		userID, limit+1, offset,
	)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	projects := make([]ProjectSummary, 0)
	for rows.Next() {
		p, err := scanProjectSummary(rows)
		if err != nil {
			return nil, false, err
		}
		projects = append(projects, *p)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	hasMore := len(projects) > limit
	if hasMore {
		projects = projects[:limit]
	}
	return projects, hasMore, nil
}

func (r *Repository) ListAccessible(ctx context.Context, userID int64, limit, offset int) ([]ProjectSummary, bool, error) {
	// EXISTS preserves the one-row-per-project contract even if historical
	// membership data contains duplicate active records.
	rows, err := r.pool.Query(ctx, `SELECT `+projectSummaryCols+projectFrom+`WHERE p.deleted_at IS NULL AND (p.user_id = $1 OR EXISTS (SELECT 1 FROM project_members pm WHERE pm.project_id = p.id AND pm.user_id = $1 AND pm.revoked_at IS NULL)) ORDER BY p.updated_at DESC, p.id DESC LIMIT $2 OFFSET $3`, userID, limit+1, offset)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	projects := make([]ProjectSummary, 0)
	for rows.Next() {
		p, err := scanProjectSummary(rows)
		if err != nil {
			return nil, false, err
		}
		projects = append(projects, *p)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	hasMore := len(projects) > limit
	if hasMore {
		projects = projects[:limit]
	}
	return projects, hasMore, nil
}

func (r *Repository) MemberRole(ctx context.Context, projectID, userID int64) (ProjectAccess, error) {
	var role string
	err := r.pool.QueryRow(ctx, `SELECT role FROM project_members WHERE project_id = $1 AND user_id = $2 AND revoked_at IS NULL`, projectID, userID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return ProjectAccess(role), err
}

func (r *Repository) AddMemberByEmail(ctx context.Context, projectID int64, email string, role ProjectAccess, actorID int64) error {
	tag, err := r.pool.Exec(ctx, `INSERT INTO project_members (project_id, user_id, role, created_by, revoked_at) SELECT $1, id, $3, $4, NULL FROM users WHERE lower(email) = lower($2) AND deleted_at IS NULL ON CONFLICT (project_id, user_id) DO UPDATE SET role = EXCLUDED.role, created_by = EXCLUDED.created_by, revoked_at = NULL`, projectID, email, role, actorID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) ListMembers(ctx context.Context, projectID int64) ([]ProjectMember, error) {
	rows, err := r.pool.Query(ctx, `SELECT u.id, u.name, u.avatar_url, pm.role, pm.created_at FROM project_members pm JOIN users u ON u.id = pm.user_id WHERE pm.project_id = $1 AND pm.revoked_at IS NULL ORDER BY pm.created_at`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	members := []ProjectMember{}
	for rows.Next() {
		var m ProjectMember
		if err := rows.Scan(&m.User.ID, &m.User.Name, &m.User.AvatarURL, &m.Role, &m.CreatedAt); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

func (r *Repository) UpdateMemberRole(ctx context.Context, projectID, userID int64, role ProjectAccess) error {
	tag, err := r.pool.Exec(ctx, `UPDATE project_members SET role = $3 WHERE project_id = $1 AND user_id = $2 AND revoked_at IS NULL`, projectID, userID, role)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) RevokeMember(ctx context.Context, projectID, userID int64) error {
	tag, err := r.pool.Exec(ctx, `UPDATE project_members SET revoked_at = NOW() WHERE project_id = $1 AND user_id = $2 AND revoked_at IS NULL`, projectID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) ListVersions(ctx context.Context, projectID int64) ([]ProjectVersionSummary, error) {
	rows, err := r.pool.Query(ctx, `SELECT v.revision, v.name, v.reason, v.created_at, u.id, u.name, u.avatar_url FROM project_versions v LEFT JOIN users u ON u.id = v.created_by WHERE v.project_id = $1 ORDER BY v.revision DESC LIMIT 50`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	versions := []ProjectVersionSummary{}
	for rows.Next() {
		var v ProjectVersionSummary
		var owner ProjectOwner
		var userID *int64
		var name *string
		var avatar *string
		if err := rows.Scan(&v.Revision, &v.Name, &v.Reason, &v.CreatedAt, &userID, &name, &avatar); err != nil {
			return nil, err
		}
		if userID != nil {
			owner.ID = *userID
			if name != nil {
				owner.Name = *name
			}
			owner.AvatarURL = avatar
			v.CreatedBy = &owner
		}
		versions = append(versions, v)
	}
	return versions, rows.Err()
}

// GetByID deliberately does not include an ownership predicate. Authorization
// belongs to the service policy so it can later resolve members and links too.
func (r *Repository) GetByID(ctx context.Context, id int64) (*Project, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+projectCols+projectFrom+`WHERE p.id = $1 AND p.deleted_at IS NULL`, id)
	p, err := scanProject(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return p, err
}

func (r *Repository) GetByPublicID(ctx context.Context, publicID string) (*Project, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+projectCols+projectFrom+`WHERE p.public_id = $1 AND p.deleted_at IS NULL`, publicID)
	p, err := scanProject(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return p, err
}

func (r *Repository) CreateWithVersion(ctx context.Context, p *Project, actorID int64, reason string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	err = tx.QueryRow(ctx,
		`INSERT INTO projects (public_id, user_id, name, doc, document_format, document_format_version, revision, thumbnail_url)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 RETURNING id, created_at, updated_at`,
		p.PublicID, p.UserID, p.Name, p.Doc, p.DocumentFormat, p.DocumentFormatVersion, p.Revision, p.ThumbnailURL,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return err
	}
	if err := insertVersion(ctx, tx, p, actorID, reason); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repository) UpdateWithVersion(ctx context.Context, p *Project, expectedRevision int, actorID int64, reason string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	err = tx.QueryRow(ctx,
		`UPDATE projects
		 SET name = $1, doc = $2, document_format = $3, document_format_version = $4,
		     thumbnail_url = $5, revision = revision + 1, updated_at = NOW()
		 WHERE id = $6 AND deleted_at IS NULL AND revision = $7
		 RETURNING revision, updated_at`,
		p.Name, p.Doc, "drwy", 1, p.ThumbnailURL, p.ID, expectedRevision,
	).Scan(&p.Revision, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrConflict
	}
	if err != nil {
		return err
	}
	if err := insertVersion(ctx, tx, p, actorID, reason); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repository) SoftDelete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE projects SET deleted_at = NOW(), updated_at = NOW(), revision = revision + 1 WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func insertVersion(ctx context.Context, tx pgx.Tx, p *Project, actorID int64, reason string) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO project_versions (project_id, revision, name, doc, thumbnail_url, created_by, reason)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		p.ID, p.Revision, p.Name, p.Doc, p.ThumbnailURL, actorID, reason,
	)
	if err != nil {
		return fmt.Errorf("insert project version: %w", err)
	}
	return nil
}
