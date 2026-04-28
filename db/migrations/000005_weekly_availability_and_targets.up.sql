CREATE TABLE weekly_availability (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    weekday SMALLINT NOT NULL CHECK (weekday BETWEEN 1 AND 7),
    start_time TIME NOT NULL,
    end_time TIME NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (end_time > start_time)
);

CREATE INDEX weekly_availability_user_weekday_idx
    ON weekly_availability (user_id, weekday, start_time);

CREATE TABLE weekly_targets (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category TEXT NOT NULL CHECK (category IN ('general', 'deep_work', 'workout', 'reading', 'admin', 'personal')),
    sessions_per_week INTEGER NOT NULL CHECK (sessions_per_week > 0 AND sessions_per_week <= 14),
    duration_minutes INTEGER NOT NULL CHECK (duration_minutes > 0),
    preferred_start_time TIME,
    preferred_end_time TIME,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX weekly_targets_user_category_idx
    ON weekly_targets (user_id, category);

INSERT INTO weekly_availability (id, user_id, weekday, start_time, end_time)
VALUES
    ('00000000-0000-0000-0000-000000000101', '00000000-0000-0000-0000-000000000001', 1, '08:00', '22:00'),
    ('00000000-0000-0000-0000-000000000102', '00000000-0000-0000-0000-000000000001', 2, '08:00', '22:00'),
    ('00000000-0000-0000-0000-000000000103', '00000000-0000-0000-0000-000000000001', 3, '08:00', '22:00'),
    ('00000000-0000-0000-0000-000000000104', '00000000-0000-0000-0000-000000000001', 4, '08:00', '22:00'),
    ('00000000-0000-0000-0000-000000000105', '00000000-0000-0000-0000-000000000001', 5, '08:00', '22:00'),
    ('00000000-0000-0000-0000-000000000106', '00000000-0000-0000-0000-000000000001', 6, '10:00', '20:00'),
    ('00000000-0000-0000-0000-000000000107', '00000000-0000-0000-0000-000000000001', 7, '10:00', '20:00');

INSERT INTO weekly_targets (
    id,
    user_id,
    category,
    sessions_per_week,
    duration_minutes,
    preferred_start_time,
    preferred_end_time
)
VALUES
    ('00000000-0000-0000-0000-000000000201', '00000000-0000-0000-0000-000000000001', 'workout', 4, 60, '17:00', '21:00'),
    ('00000000-0000-0000-0000-000000000202', '00000000-0000-0000-0000-000000000001', 'reading', 2, 45, '21:00', '23:30');
