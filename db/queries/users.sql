-- name: GetUser :one
SELECT
    id,
    email,
    name,
    timezone,
    created_at
FROM users
WHERE id = $1
LIMIT 1;

-- name: GetUserPreferencesByUser :one
SELECT
    id,
    user_id,
    wake_time,
    sleep_time,
    deep_work_start_time,
    deep_work_end_time,
    general_start_time,
    general_end_time,
    workout_start_time,
    workout_end_time,
    reading_start_time,
    reading_end_time,
    admin_start_time,
    admin_end_time,
    personal_start_time,
    personal_end_time,
    buffer_minutes,
    default_task_duration_minutes,
    created_at,
    updated_at
FROM user_preferences
WHERE user_id = $1
LIMIT 1;

-- name: UpdateUserPreferences :one
UPDATE user_preferences
SET
    wake_time = $2,
    sleep_time = $3,
    deep_work_start_time = $4,
    deep_work_end_time = $5,
    general_start_time = $6,
    general_end_time = $7,
    workout_start_time = $8,
    workout_end_time = $9,
    reading_start_time = $10,
    reading_end_time = $11,
    admin_start_time = $12,
    admin_end_time = $13,
    personal_start_time = $14,
    personal_end_time = $15,
    buffer_minutes = $16,
    default_task_duration_minutes = $17,
    updated_at = NOW()
WHERE user_id = $1
RETURNING
    id,
    user_id,
    wake_time,
    sleep_time,
    deep_work_start_time,
    deep_work_end_time,
    general_start_time,
    general_end_time,
    workout_start_time,
    workout_end_time,
    reading_start_time,
    reading_end_time,
    admin_start_time,
    admin_end_time,
    personal_start_time,
    personal_end_time,
    buffer_minutes,
    default_task_duration_minutes,
    created_at,
    updated_at;
