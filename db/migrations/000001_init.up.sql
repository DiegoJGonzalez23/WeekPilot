CREATE TABLE users (
    id UUID PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    timezone TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE user_preferences (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    wake_time TIME NOT NULL,
    sleep_time TIME NOT NULL,
    deep_work_start_time TIME NOT NULL,
    deep_work_end_time TIME NOT NULL,
    buffer_minutes INTEGER NOT NULL CHECK (buffer_minutes >= 0),
    default_task_duration_minutes INTEGER NOT NULL CHECK (default_task_duration_minutes > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE tasks (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    description TEXT,
    due_at TIMESTAMPTZ,
    estimated_duration_minutes INTEGER NOT NULL CHECK (estimated_duration_minutes > 0),
    priority SMALLINT NOT NULL CHECK (priority BETWEEN 1 AND 3),
    status TEXT NOT NULL CHECK (status IN ('open', 'scheduled', 'in_progress', 'done', 'cancelled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE plans (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    week_start_date DATE NOT NULL,
    version_number INTEGER NOT NULL CHECK (version_number > 0),
    status TEXT NOT NULL CHECK (status IN ('active', 'superseded')),
    generation_reason TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, week_start_date, version_number)
);

CREATE UNIQUE INDEX plans_one_active_per_week_idx
    ON plans (user_id, week_start_date)
    WHERE status = 'active';

CREATE TABLE plan_blocks (
    id UUID PRIMARY KEY,
    plan_id UUID NOT NULL REFERENCES plans(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    task_id UUID REFERENCES tasks(id) ON DELETE SET NULL,
    title TEXT NOT NULL,
    category TEXT NOT NULL,
    start_at TIMESTAMPTZ NOT NULL,
    end_at TIMESTAMPTZ NOT NULL,
    source TEXT NOT NULL CHECK (source IN ('task', 'system')),
    locked BOOLEAN NOT NULL DEFAULT FALSE,
    completion_status TEXT NOT NULL CHECK (completion_status IN ('scheduled', 'completed', 'missed', 'skipped')),
    rationale_text TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (end_at > start_at)
);

CREATE INDEX tasks_user_id_idx ON tasks (user_id);
CREATE INDEX tasks_due_at_idx ON tasks (due_at);
CREATE INDEX plans_user_id_week_start_date_idx ON plans (user_id, week_start_date);
CREATE INDEX plan_blocks_plan_id_idx ON plan_blocks (plan_id);
CREATE INDEX plan_blocks_user_id_start_at_idx ON plan_blocks (user_id, start_at);
CREATE INDEX plan_blocks_task_id_idx ON plan_blocks (task_id);

CREATE TABLE checkins (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    plan_block_id UUID NOT NULL REFERENCES plan_blocks(id) ON DELETE CASCADE,
    status TEXT NOT NULL CHECK (status IN ('completed', 'missed')),
    note TEXT,
    checked_in_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX checkins_plan_block_id_idx ON checkins (plan_block_id);
CREATE INDEX checkins_user_id_checked_in_at_idx ON checkins (user_id, checked_in_at);

