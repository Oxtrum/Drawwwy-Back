DROP INDEX IF EXISTS idx_projects_public_id_unique;

ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_public_id_format;

ALTER TABLE projects DROP COLUMN IF EXISTS public_id;
