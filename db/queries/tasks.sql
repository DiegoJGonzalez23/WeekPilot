-- name: CreateTask :one
INSERT INTO tasks (
    id,
    user_id,
    title,
    description,
    category,
    due_at,
    preferred_start_time,
    preferred_end_time,
    estimated_duration_minutes,
    priority,
    status
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING
    id,
    user_id,
    title,
    description,
    category,
    due_at,
    preferred_start_time,
    preferred_end_time,
    estimated_duration_minutes,
    priority,
    status,
    created_at,
    updated_at;

-- name: GetTask :one
SELECT
    id,
    user_id,
    title,
    description,
    category,
    due_at,
    preferred_start_time,
    preferred_end_time,
    estimated_duration_minutes,
    priority,
    status,
    created_at,
    updated_at
FROM tasks
WHERE id = $1
LIMIT 1;

-- name: ListTasksByUser :many
SELECT
    id,
    user_id,
    title,
    description,
    category,
    due_at,
    preferred_start_time,
    preferred_end_time,
    estimated_duration_minutes,
    priority,
    status,
    created_at,
    updated_at
FROM tasks
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: ListOpenTasksForWeek :many
SELECT
    id,
    user_id,
    title,
    description,
    category,
    due_at,
    preferred_start_time,
    preferred_end_time,
    estimated_duration_minutes,
    priority,
    status,
    created_at,
    updated_at
FROM tasks
WHERE user_id = $1
  AND status IN ('open', 'scheduled', 'in_progress')
  AND (
    due_at IS NULL
    OR due_at >= $2
  )
ORDER BY due_at NULLS LAST, priority ASC, created_at ASC;

-- name: UpdateTask :one
UPDATE tasks
SET
    title = $2,
    description = $3,
    category = $4,
    due_at = $5,
    preferred_start_time = $6,
    preferred_end_time = $7,
    estimated_duration_minutes = $8,
    priority = $9,
    status = $10,
    updated_at = NOW()
WHERE id = $1
RETURNING
    id,
    user_id,
    title,
    description,
    category,
    due_at,
    preferred_start_time,
    preferred_end_time,
    estimated_duration_minutes,
    priority,
    status,
    created_at,
    updated_at;

-- name: UpdateTaskStatus :exec
UPDATE tasks
SET
    status = $2,
    updated_at = NOW()
WHERE id = $1;
