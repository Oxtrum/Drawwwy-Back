package projects

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type projectDB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type Repository struct {
	pool projectDB
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

const projectCols = `p.id, p.public_id, p.user_id, p.name, p.doc, p.document_format, p.document_format_version, p.revision, p.thumbnail_url, p.created_at, p.updated_at, p.deleted_at, u.id, u.name, u.avatar_url`
const projectSummaryCols = `p.id, p.public_id, p.user_id, p.name, p.revision, p.thumbnail_url, p.created_at, p.updated_at, u.id, u.name, u.avatar_url`
const projectFrom = ` FROM projects p JOIN users u ON u.id = p.user_id `

func scanProjectSummary(row pgx.Row) (*ProjectSummary, error) {
	p := &ProjectSummary{}
	err := row.Scan(
		&p.ID, &p.PublicID, &p.UserID, &p.Name, &p.Revision, &p.ThumbnailURL, &p.CreatedAt,
		&p.UpdatedAt, &p.Owner.ID, &p.Owner.Name, &p.Owner.AvatarURL, &p.Access,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *Repository) ListOwned(ctx context.Context, userID int64, limit, offset int) ([]ProjectSummary, bool, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+projectSummaryCols+`, 'owner'`+projectFrom+`WHERE p.user_id = $1 AND p.deleted_at IS NULL ORDER BY p.updated_at DESC, p.id DESC LIMIT $2 OFFSET $3`,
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
	rows, err := r.pool.Query(ctx, `SELECT `+projectSummaryCols+`, CASE WHEN p.user_id = $1 THEN 'owner' ELSE pm.role END`+projectFrom+`LEFT JOIN project_members pm ON pm.project_id = p.id AND pm.user_id = $1 AND pm.revoked_at IS NULL WHERE p.deleted_at IS NULL AND (p.user_id = $1 OR pm.user_id IS NOT NULL) ORDER BY p.updated_at DESC, p.id DESC LIMIT $2 OFFSET $3`, userID, limit+1, offset)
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

func (r *Repository) GetAccessible(ctx context.Context, userID int64, reference ProjectReference) (*Project, error) {
	where := "p.id = $2"
	value := any(reference.ID)
	if reference.PublicID != "" {
		where = "p.public_id = $2"
		value = reference.PublicID
	}
	row := r.pool.QueryRow(ctx,
		`SELECT `+projectCols+`, CASE WHEN p.user_id = $1 THEN 'owner' ELSE pm.role END`+projectFrom+`LEFT JOIN project_members pm ON pm.project_id = p.id AND pm.user_id = $1 AND pm.revoked_at IS NULL WHERE `+where+` AND p.deleted_at IS NULL AND (p.user_id = $1 OR pm.user_id IS NOT NULL)`,
		userID, value)
	p := &Project{}
	var deletedAt *time.Time
	err := row.Scan(
		&p.ID, &p.PublicID, &p.UserID, &p.Name, &p.Doc, &p.DocumentFormat,
		&p.DocumentFormatVersion, &p.Revision, &p.ThumbnailURL, &p.CreatedAt,
		&p.UpdatedAt, &deletedAt, &p.Owner.ID, &p.Owner.Name, &p.Owner.AvatarURL, &p.Access,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	p.DeletedAt = deletedAt
	return p, err
}

func (r *Repository) Create(ctx context.Context, p *Project) error {
	return r.pool.QueryRow(ctx,
		`INSERT INTO projects (public_id, user_id, name, doc, document_format, document_format_version, revision, thumbnail_url)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 RETURNING id, created_at, updated_at`,
		p.PublicID, p.UserID, p.Name, p.Doc, p.DocumentFormat, p.DocumentFormatVersion, p.Revision, p.ThumbnailURL,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func (r *Repository) UpdateCurrent(ctx context.Context, p *Project, expectedRevision int) error {
	err := r.pool.QueryRow(ctx,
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
	return nil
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
