DROP INDEX IF EXISTS idx_projects_user_updated_at;

ALTER TABLE projects
    DROP COLUMN IF EXISTS revision,
    DROP COLUMN IF EXISTS document_format_version,
    DROP COLUMN IF EXISTS document_format;
