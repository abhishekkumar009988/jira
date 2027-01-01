-- name: GetWorkItemByID :one
SELECT *
FROM work_items
WHERE organization_id = $1 AND id = $2 AND deleted_at IS NULL;

-- name: UpdateWorkItemVersioned :one
UPDATE work_items
SET summary = $3,
    description = $4,
    acceptance_criteria = $5,
    priority = $6,
    severity = $7,
    is_blocked = $8,
    blocked_reason = $9,
    version = version + 1
WHERE organization_id = $1 AND id = $2 AND version = $10 AND deleted_at IS NULL
RETURNING *;

-- name: SearchWorkItems :many
SELECT id, item_key, summary, priority, status_id, project_id,
       ts_rank(search_vector, websearch_to_tsquery('english', $2)) AS rank
FROM work_items
WHERE organization_id = $1
  AND deleted_at IS NULL
  AND (
    search_vector @@ websearch_to_tsquery('english', $2)
    OR item_key ILIKE '%' || $2 || '%'
    OR summary ILIKE '%' || $2 || '%'
  )
ORDER BY rank DESC, updated_at DESC
LIMIT $3;
