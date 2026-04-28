ALTER TABLE tasks
ADD COLUMN category TEXT NOT NULL DEFAULT 'general'
    CHECK (category IN ('general', 'deep_work', 'workout', 'reading', 'admin', 'personal')),
ADD COLUMN preferred_start_time TIME,
ADD COLUMN preferred_end_time TIME;

CREATE INDEX tasks_category_idx ON tasks (category);

