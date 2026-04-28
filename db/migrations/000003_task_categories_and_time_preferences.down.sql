DROP INDEX IF EXISTS tasks_category_idx;

ALTER TABLE tasks
DROP COLUMN IF EXISTS preferred_end_time,
DROP COLUMN IF EXISTS preferred_start_time,
DROP COLUMN IF EXISTS category;

