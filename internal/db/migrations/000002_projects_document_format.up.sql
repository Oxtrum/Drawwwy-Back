ALTER TABLE projects
    ADD COLUMN document_format TEXT NOT NULL DEFAULT 'drwy',
    ADD COLUMN document_format_version INTEGER NOT NULL DEFAULT 1,
    ADD COLUMN revision INTEGER NOT NULL DEFAULT 1;

CREATE INDEX idx_projects_user_updated_at ON projects(user_id, updated_at DESC)
    WHERE deleted_at IS NULL;
