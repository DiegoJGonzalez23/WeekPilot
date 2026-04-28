-- name: CreatePlanBlock :one
INSERT INTO plan_blocks (
    id,
    plan_id,
    user_id,
    task_id,
    title,
    category,
    start_at,
    end_at,
    source,
    locked,
    completion_status,
    rationale_text
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
)
RETURNING
    id,
    plan_id,
    user_id,
    task_id,
    title,
    category,
    start_at,
    end_at,
    source,
    locked,
    completion_status,
    rationale_text,
    created_at,
    updated_at;

-- name: ListPlanBlocksByPlan :many
SELECT
    id,
    plan_id,
    user_id,
    task_id,
    title,
    category,
    start_at,
    end_at,
    source,
    locked,
    completion_status,
    rationale_text,
    created_at,
    updated_at
FROM plan_blocks
WHERE plan_id = $1
ORDER BY start_at ASC;

-- name: GetPlanBlock :one
SELECT
    id,
    plan_id,
    user_id,
    task_id,
    title,
    category,
    start_at,
    end_at,
    source,
    locked,
    completion_status,
    rationale_text,
    created_at,
    updated_at
FROM plan_blocks
WHERE id = $1
LIMIT 1;

-- name: UpdatePlanBlockStatus :one
UPDATE plan_blocks
SET
    completion_status = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING
    id,
    plan_id,
    user_id,
    task_id,
    title,
    category,
    start_at,
    end_at,
    source,
    locked,
    completion_status,
    rationale_text,
    created_at,
    updated_at;

