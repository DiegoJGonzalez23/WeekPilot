-- name: CreatePlan :one
INSERT INTO plans (
    id,
    user_id,
    week_start_date,
    version_number,
    status,
    generation_reason
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING
    id,
    user_id,
    week_start_date,
    version_number,
    status,
    generation_reason,
    created_at;

-- name: SupersedeActivePlansForWeek :exec
UPDATE plans
SET status = 'superseded'
WHERE user_id = $1
  AND week_start_date = $2
  AND status = 'active';

-- name: GetCurrentWeekPlan :one
SELECT
    id,
    user_id,
    week_start_date,
    version_number,
    status,
    generation_reason,
    created_at
FROM plans
WHERE user_id = $1
  AND week_start_date = $2
  AND status = 'active'
LIMIT 1;

-- name: GetPlan :one
SELECT
    id,
    user_id,
    week_start_date,
    version_number,
    status,
    generation_reason,
    created_at
FROM plans
WHERE id = $1
LIMIT 1;

-- name: GetNextPlanVersion :one
SELECT COALESCE(MAX(version_number), 0) + 1 AS next_version
FROM plans
WHERE user_id = $1
  AND week_start_date = $2;

-- name: ListPlansForWeek :many
SELECT
    id,
    user_id,
    week_start_date,
    version_number,
    status,
    generation_reason,
    created_at
FROM plans
WHERE user_id = $1
  AND week_start_date = $2
ORDER BY version_number DESC, created_at DESC;
