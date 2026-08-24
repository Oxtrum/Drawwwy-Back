ALTER TABLE projects ADD COLUMN public_id VARCHAR(16);

ALTER TABLE projects
    ADD CONSTRAINT projects_public_id_format
    CHECK (public_id IS NULL OR public_id ~ '^[A-Za-z0-9_-]{16}$');

CREATE UNIQUE INDEX idx_projects_public_id_unique
    ON projects(public_id)
    WHERE public_id IS NOT NULL;
