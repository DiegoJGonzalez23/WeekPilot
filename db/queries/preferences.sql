-- name: ListWeeklyAvailabilityByUser :many
SELECT
    id,
    user_id,
    weekday,
    start_time,
    end_time,
    created_at,
    updated_at
FROM weekly_availability
WHERE user_id = $1
ORDER BY weekday ASC, start_time ASC;

-- name: DeleteWeeklyAvailabilityByUser :exec
DELETE FROM weekly_availability
WHERE user_id = $1;

-- name: CreateWeeklyAvailability :one
INSERT INTO weekly_availability (
    id,
    user_id,
    weekday,
    start_time,
    end_time
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING
    id,
    user_id,
    weekday,
    start_time,
    end_time,
    created_at,
    updated_at;

-- name: ListWeeklyTargetsByUser :many
SELECT
    id,
    user_id,
    category,
    sessions_per_week,
    duration_minutes,
    preferred_start_time,
    preferred_end_time,
    created_at,
    updated_at
FROM weekly_targets
WHERE user_id = $1
ORDER BY category ASC, created_at ASC;

-- name: DeleteWeeklyTargetsByUser :exec
DELETE FROM weekly_targets
WHERE user_id = $1;

-- name: CreateWeeklyTarget :one
INSERT INTO weekly_targets (
    id,
    user_id,
    category,
    sessions_per_week,
    duration_minutes,
    preferred_start_time,
    preferred_end_time
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING
    id,
    user_id,
    category,
    sessions_per_week,
    duration_minutes,
    preferred_start_time,
    preferred_end_time,
    created_at,
    updated_at;
