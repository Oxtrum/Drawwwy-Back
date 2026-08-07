CREATE TABLE project_versions (
    id            BIGSERIAL PRIMARY KEY,
    project_id    BIGINT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    revision      INTEGER NOT NULL,
    name          TEXT NOT NULL,
    doc           JSONB NOT NULL,
    thumbnail_url TEXT,
    created_by    BIGINT REFERENCES users(id),
    reason        TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(project_id, revision)
);

CREATE INDEX idx_project_versions_project_revision
    ON project_versions(project_id, revision DESC);
