-- name: ListProjectsByOrg :many
SELECT
    p.id, p.organization_id, p.workflow_id, p.key, p.name, p.description,
    p.category, p.template, p.status, p.priority, p.visibility, p.lead_id,
    p.client_name, p.start_date, p.target_date, p.planned_progress_pct,
    p.version, p.created_at, p.updated_at, p.archived_at
FROM projects p
WHERE p.organization_id = $1
  AND p.deleted_at IS NULL
  AND ($2::boolean OR p.status <> 'archived')
ORDER BY p.updated_at DESC
LIMIT $3 OFFSET $4;

-- name: GetProjectByID :one
SELECT *
FROM projects
WHERE organization_id = $1 AND id = $2 AND deleted_at IS NULL;

-- name: IncrementProjectCounter :one
INSERT INTO project_counters (organization_id, project_id, last_number, updated_at)
VALUES ($1, $2, 1, NOW())
ON CONFLICT (project_id) DO UPDATE
SET last_number = project_counters.last_number + 1,
    updated_at = NOW()
RETURNING last_number;
