-- name: CreateCheckin :one
INSERT INTO checkins (
    id,
    user_id,
    plan_block_id,
    status,
    note,
    checked_in_at
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING
    id,
    user_id,
    plan_block_id,
    status,
    note,
    checked_in_at;

