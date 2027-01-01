package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	apperr "github.com/projectos/api/internal/errors"
	"github.com/projectos/api/internal/events"
)

type PostgresRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresRepo(pool *pgxpool.Pool) *PostgresRepo {
	return &PostgresRepo{pool: pool}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func isCheckViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23514"
}

func (r *PostgresRepo) GetUser(ctx context.Context, userID string) (*UserSummary, error) {
	var u UserSummary
	err := r.pool.QueryRow(ctx, `
		SELECT id, email, full_name, display_name, avatar_url, job_title, department
		FROM users WHERE id = $1 AND deleted_at IS NULL
	`, userID).Scan(&u.ID, &u.Email, &u.FullName, &u.DisplayName, &u.AvatarURL, &u.JobTitle, &u.Department)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("User not found.")
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return &u, nil
}

func (r *PostgresRepo) ListOrganizationsForUser(ctx context.Context, userID string) ([]Organization, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT o.id, o.name, o.slug, o.description, o.created_at, o.updated_at
		FROM organizations o
		INNER JOIN memberships m ON m.organization_id = o.id
		WHERE m.user_id = $1 AND m.deleted_at IS NULL AND m.status = 'active' AND o.deleted_at IS NULL
		ORDER BY o.name ASC
	`, userID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := make([]Organization, 0)
	for rows.Next() {
		var o Organization
		if err := rows.Scan(&o.ID, &o.Name, &o.Slug, &o.Description, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, o)
	}
	return out, nil
}

func (r *PostgresRepo) GetOrganization(ctx context.Context, orgID string) (*Organization, error) {
	var o Organization
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, slug, description, created_at, updated_at
		FROM organizations WHERE id = $1 AND deleted_at IS NULL
	`, orgID).Scan(&o.ID, &o.Name, &o.Slug, &o.Description, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("Organization not found.")
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return &o, nil
}

func (r *PostgresRepo) ListOrganizationMembers(ctx context.Context, orgID string) ([]OrganizationMember, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT m.id, u.id, u.email, u.full_name, u.display_name, u.avatar_url, u.job_title, u.department,
		       r.key, r.name, m.status, m.joined_at
		FROM memberships m
		INNER JOIN users u ON u.id = m.user_id
		INNER JOIN roles r ON r.id = m.role_id
		WHERE m.organization_id = $1 AND m.deleted_at IS NULL AND u.deleted_at IS NULL
		ORDER BY u.display_name ASC
	`, orgID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := make([]OrganizationMember, 0)
	for rows.Next() {
		var om OrganizationMember
		if err := rows.Scan(
			&om.MembershipID, &om.User.ID, &om.User.Email, &om.User.FullName, &om.User.DisplayName,
			&om.User.AvatarURL, &om.User.JobTitle, &om.User.Department,
			&om.RoleKey, &om.RoleName, &om.Status, &om.JoinedAt,
		); err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, om)
	}
	return out, nil
}

func (r *PostgresRepo) ListWorkTypes(ctx context.Context, orgID string) ([]WorkType, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, key, name, color, icon
		FROM work_types
		WHERE organization_id IS NULL OR organization_id = $1
		ORDER BY name ASC
	`, orgID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := make([]WorkType, 0)
	for rows.Next() {
		var wt WorkType
		if err := rows.Scan(&wt.ID, &wt.Key, &wt.Name, &wt.Color, &wt.Icon); err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, wt)
	}
	return out, nil
}

func (r *PostgresRepo) ListStatuses(ctx context.Context, orgID, workflowID string) ([]WorkflowStatus, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT s.id, s.workflow_id, s.key, s.name, s.category, s.color, s.position, s.is_initial, s.is_terminal
		FROM statuses s
		WHERE s.organization_id = $1 AND ($2 = '' OR s.workflow_id = $2::uuid)
		ORDER BY s.position ASC
	`, orgID, workflowID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := make([]WorkflowStatus, 0)
	for rows.Next() {
		var s WorkflowStatus
		if err := rows.Scan(&s.ID, &s.WorkflowID, &s.Key, &s.Name, &s.Category, &s.Color, &s.Position, &s.IsInitial, &s.IsTerminal); err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, s)
	}
	return out, nil
}

const projectSelectSQL = `
	SELECT p.id, p.organization_id, p.key, p.name, p.description, p.category, p.template,
	       p.status, p.priority, p.visibility, p.lead_id, lead_u.display_name, p.client_name,
	       p.workflow_id, to_char(p.start_date, 'YYYY-MM-DD'), to_char(p.target_date, 'YYYY-MM-DD'),
	       p.planned_progress_pct::float8,
	       COALESCE(ROUND(100.0 * COUNT(wi.id) FILTER (WHERE st.is_terminal) / NULLIF(COUNT(wi.id), 0), 1), 0)::float8 AS actual_pct,
	       COUNT(wi.id) FILTER (WHERE st.is_terminal IS DISTINCT FROM TRUE)::int AS open_items,
	       COUNT(wi.id) FILTER (WHERE st.is_terminal IS DISTINCT FROM TRUE AND wt.key = 'bug' AND wi.priority = 'critical')::int AS critical_bugs,
	       COUNT(wi.id) FILTER (WHERE st.is_terminal IS DISTINCT FROM TRUE AND wi.is_blocked)::int AS blocked_items,
	       p.version, p.created_at, p.updated_at, p.archived_at
	FROM projects p
	LEFT JOIN users lead_u ON lead_u.id = p.lead_id
	LEFT JOIN work_items wi ON wi.project_id = p.id AND wi.organization_id = p.organization_id AND wi.deleted_at IS NULL
	LEFT JOIN statuses st ON st.id = wi.status_id
	LEFT JOIN work_types wt ON wt.id = wi.work_type_id
`

func scanProject(row pgx.Row) (Project, error) {
	var p Project
	err := row.Scan(
		&p.ID, &p.OrganizationID, &p.Key, &p.Name, &p.Description, &p.Category, &p.Template,
		&p.Status, &p.Priority, &p.Visibility, &p.LeadID, &p.LeadName, &p.ClientName,
		&p.WorkflowID, &p.StartDate, &p.TargetDate, &p.PlannedProgressPct, &p.ActualProgressPct,
		&p.OpenItemsCount, &p.CriticalBugsCount, &p.BlockedItemsCount,
		&p.Version, &p.CreatedAt, &p.UpdatedAt, &p.ArchivedAt,
	)
	return p, err
}

func (r *PostgresRepo) ListProjects(ctx context.Context, orgID, status, search string, includeArchived bool, sortBy, sortDir string, page, pageSize int) ([]Project, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 25
	}
	offset := (page - 1) * pageSize

	var total int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int
		FROM projects p
		WHERE p.organization_id = $1
		  AND p.deleted_at IS NULL
		  AND ($2::boolean OR p.status <> 'archived')
		  AND ($3 = '' OR p.status = $3)
		  AND ($4 = '' OR p.name ILIKE '%' || $4 || '%' OR p.key ILIKE '%' || $4 || '%')
	`, orgID, includeArchived, status, search).Scan(&total)
	if err != nil {
		return nil, 0, apperr.Internal(err)
	}

	orderCol := "p.updated_at"
	switch sortBy {
	case "name":
		orderCol = "p.name"
	case "key":
		orderCol = "p.key"
	case "target_date":
		orderCol = "p.target_date"
	case "priority":
		orderCol = "CASE p.priority WHEN 'critical' THEN 4 WHEN 'high' THEN 3 WHEN 'medium' THEN 2 ELSE 1 END"
	}
	dir := "DESC"
	if strings.EqualFold(sortDir, "asc") {
		dir = "ASC"
	}

	rows, err := r.pool.Query(ctx, projectSelectSQL+fmt.Sprintf(`
		WHERE p.organization_id = $1
		  AND p.deleted_at IS NULL
		  AND ($2::boolean OR p.status <> 'archived')
		  AND ($3 = '' OR p.status = $3)
		  AND ($4 = '' OR p.name ILIKE '%%' || $4 || '%%' OR p.key ILIKE '%%' || $4 || '%%')
		GROUP BY p.id, lead_u.display_name
		ORDER BY %s %s NULLS LAST, p.key ASC
		LIMIT $5 OFFSET $6
	`, orderCol, dir), orgID, includeArchived, status, search, pageSize, offset)
	if err != nil {
		return nil, 0, apperr.Internal(err)
	}
	defer rows.Close()
	out := make([]Project, 0)
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, 0, apperr.Internal(err)
		}
		out = append(out, p)
	}
	return out, total, nil
}

func (r *PostgresRepo) GetProject(ctx context.Context, orgID, projectID string) (*Project, error) {
	isUUID := uuid.Validate(projectID) == nil
	var clause string
	if isUUID {
		clause = "p.id = $2::uuid"
	} else {
		clause = "UPPER(p.key) = UPPER($2)"
	}
	row := r.pool.QueryRow(ctx, projectSelectSQL+`
		WHERE p.organization_id = $1 AND `+clause+` AND p.deleted_at IS NULL
		GROUP BY p.id, lead_u.display_name
	`, orgID, projectID)
	p, err := scanProject(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("Project not found.")
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return &p, nil
}

func (r *PostgresRepo) CreateProject(ctx context.Context, p CreateProjectParams) (*Project, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer tx.Rollback(ctx)

	var workflowID string
	err = tx.QueryRow(ctx, `
		SELECT id FROM workflows WHERE organization_id = $1 AND is_default = TRUE LIMIT 1
	`, p.OrgID).Scan(&workflowID)
	if err != nil {
		return nil, apperr.BadRequest("Organization does not have a default workflow configured.")
	}

	var projectID string
	err = tx.QueryRow(ctx, `
		INSERT INTO projects (
			organization_id, workflow_id, key, name, description, category, template,
			status, priority, visibility, lead_id, client_name,
			start_date, target_date, created_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12,
			NULLIF($13, '')::date, NULLIF($14, '')::date, $15
		) RETURNING id
	`, p.OrgID, workflowID, p.Key, p.Name, p.Description, p.Category, p.Template,
		p.Status, p.Priority, p.Visibility, p.LeadID, p.ClientName,
		deref(p.StartDate), deref(p.TargetDate), p.ActorID).Scan(&projectID)
	if isUniqueViolation(err) {
		return nil, apperr.Conflict("DUPLICATE_PROJECT_KEY", fmt.Sprintf("A project with key %s already exists in this organization.", p.Key), nil)
	}
	if isCheckViolation(err) {
		return nil, apperr.Validation("Project fields failed validation constraints.", nil)
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO project_counters (organization_id, project_id, last_number)
		VALUES ($1, $2, 0)
	`, p.OrgID, projectID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO activity_logs (organization_id, project_id, entity_type, entity_id, entity_key, action, actor_id, summary)
		VALUES ($1, $2, 'project', $2, $3, 'created', $4, $5)
	`, p.OrgID, projectID, p.Key, p.ActorID, fmt.Sprintf("Created project %s (%s)", p.Name, p.Key))
	if err != nil {
		return nil, apperr.Internal(err)
	}

	if err := events.EnqueueOutbox(ctx, tx, events.DomainEvent{
		Type:           "project.created",
		OrganizationID: p.OrgID,
		EntityType:     "project",
		EntityID:       projectID,
		Payload:        map[string]any{"key": p.Key, "name": p.Name},
	}); err != nil {
		return nil, apperr.Internal(err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}
	return r.GetProject(ctx, p.OrgID, projectID)
}

func (r *PostgresRepo) UpdateProject(ctx context.Context, p UpdateProjectParams) (*Project, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer tx.Rollback(ctx)

	var currentVersion int
	var projectKey string
	err = tx.QueryRow(ctx, `
		SELECT version, key FROM projects WHERE organization_id = $1 AND id = $2 AND deleted_at IS NULL FOR UPDATE
	`, p.OrgID, p.ProjectID).Scan(&currentVersion, &projectKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("Project not found.")
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if currentVersion != p.Version {
		return nil, apperr.Conflict("VERSION_CONFLICT", "This project was updated by another session. Reload to review the latest version before saving.", map[string]any{
			"currentVersion": currentVersion,
			"sentVersion":    p.Version,
		})
	}

	_, err = tx.Exec(ctx, `
		UPDATE projects
		SET name = COALESCE($3, name),
		    description = COALESCE($4, description),
		    category = COALESCE($5, category),
		    status = COALESCE($6, status),
		    priority = COALESCE($7, priority),
		    visibility = COALESCE($8, visibility),
		    lead_id = COALESCE($9, lead_id),
		    client_name = COALESCE($10, client_name),
		    start_date = CASE WHEN $11::text IS NULL THEN start_date WHEN $11::text = '' THEN NULL ELSE $11::date END,
		    target_date = CASE WHEN $12::text IS NULL THEN target_date WHEN $12::text = '' THEN NULL ELSE $12::date END,
		    version = version + 1
		WHERE organization_id = $1 AND id = $2
	`, p.OrgID, p.ProjectID, p.Name, p.Description, p.Category, p.Status, p.Priority, p.Visibility, p.LeadID, p.ClientName, p.StartDate, p.TargetDate)
	if isCheckViolation(err) {
		return nil, apperr.Validation("Invalid project date range or field value.", nil)
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO activity_logs (organization_id, project_id, entity_type, entity_id, entity_key, action, actor_id, summary)
		VALUES ($1, $2, 'project', $2, $3, 'updated', $4, $5)
	`, p.OrgID, p.ProjectID, projectKey, p.ActorID, fmt.Sprintf("Updated project %s", projectKey))
	if err != nil {
		return nil, apperr.Internal(err)
	}

	if err := events.EnqueueOutbox(ctx, tx, events.DomainEvent{
		Type:           "project.updated",
		OrganizationID: p.OrgID,
		EntityType:     "project",
		EntityID:       p.ProjectID,
		Payload:        map[string]any{"key": projectKey, "version": currentVersion + 1},
	}); err != nil {
		return nil, apperr.Internal(err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}
	return r.GetProject(ctx, p.OrgID, p.ProjectID)
}

func (r *PostgresRepo) ArchiveProject(ctx context.Context, orgID, actorID, projectID string, version int) (*Project, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer tx.Rollback(ctx)

	var currentVersion int
	var projectKey string
	err = tx.QueryRow(ctx, `
		SELECT version, key FROM projects WHERE organization_id = $1 AND id = $2 AND deleted_at IS NULL FOR UPDATE
	`, orgID, projectID).Scan(&currentVersion, &projectKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("Project not found.")
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if currentVersion != version {
		return nil, apperr.Conflict("VERSION_CONFLICT", "Project version mismatch. Refresh before archiving.", map[string]any{
			"currentVersion": currentVersion,
		})
	}

	_, err = tx.Exec(ctx, `
		UPDATE projects
		SET status = 'archived', archived_at = NOW(), version = version + 1
		WHERE organization_id = $1 AND id = $2
	`, orgID, projectID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO activity_logs (organization_id, project_id, entity_type, entity_id, entity_key, action, actor_id, summary)
		VALUES ($1, $2, 'project', $2, $3, 'archived', $4, $5)
	`, orgID, projectID, projectKey, actorID, fmt.Sprintf("Archived project %s", projectKey))

	_ = events.EnqueueOutbox(ctx, tx, events.DomainEvent{
		Type:           "project.archived",
		OrganizationID: orgID,
		EntityType:     "project",
		EntityID:       projectID,
		Payload:        map[string]any{"key": projectKey},
	})

	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}
	return r.GetProject(ctx, orgID, projectID)
}

func (r *PostgresRepo) RestoreProject(ctx context.Context, orgID, actorID, projectID string, version int) (*Project, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer tx.Rollback(ctx)

	var currentVersion int
	var projectKey string
	err = tx.QueryRow(ctx, `
		SELECT version, key FROM projects WHERE organization_id = $1 AND id = $2 AND deleted_at IS NULL FOR UPDATE
	`, orgID, projectID).Scan(&currentVersion, &projectKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("Project not found.")
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if currentVersion != version {
		return nil, apperr.Conflict("VERSION_CONFLICT", "Project version mismatch. Refresh before restoring.", map[string]any{
			"currentVersion": currentVersion,
		})
	}

	_, err = tx.Exec(ctx, `
		UPDATE projects
		SET status = 'active', archived_at = NULL, version = version + 1
		WHERE organization_id = $1 AND id = $2
	`, orgID, projectID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO activity_logs (organization_id, project_id, entity_type, entity_id, entity_key, action, actor_id, summary)
		VALUES ($1, $2, 'project', $2, $3, 'restored', $4, $5)
	`, orgID, projectID, projectKey, actorID, fmt.Sprintf("Restored project %s", projectKey))

	_ = events.EnqueueOutbox(ctx, tx, events.DomainEvent{
		Type:           "project.restored",
		OrganizationID: orgID,
		EntityType:     "project",
		EntityID:       projectID,
		Payload:        map[string]any{"key": projectKey},
	})

	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}
	return r.GetProject(ctx, orgID, projectID)
}

func (r *PostgresRepo) GetOutboxStatus(ctx context.Context, orgID string) (*OutboxStatus, error) {
	st := &OutboxStatus{RecentFailures: []OutboxFailureEntry{}}
	err := r.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE status = 'pending')::int,
			COUNT(*) FILTER (WHERE status = 'processing')::int,
			COUNT(*) FILTER (WHERE status = 'published')::int,
			COUNT(*) FILTER (WHERE status = 'failed')::int,
			EXTRACT(EPOCH FROM (NOW() - MIN(created_at) FILTER (WHERE status = 'pending')))::float8
		FROM outbox_events
		WHERE organization_id = $1
	`, orgID).Scan(&st.PendingCount, &st.ProcessingCount, &st.PublishedCount, &st.FailedCount, &st.OldestPendingSecs)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*)::int FROM processed_events`).Scan(&st.ProcessedEvents)

	frows, err := r.pool.Query(ctx, `
		SELECT id, event_type, attempts, last_error, created_at
		FROM outbox_events
		WHERE organization_id = $1 AND status = 'failed'
		ORDER BY created_at DESC LIMIT 10
	`, orgID)
	if err == nil {
		for frows.Next() {
			var f OutboxFailureEntry
			if err := frows.Scan(&f.ID, &f.EventType, &f.Attempts, &f.LastError, &f.CreatedAt); err == nil {
				st.RecentFailures = append(st.RecentFailures, f)
			}
		}
		frows.Close()
	}
	return st, nil
}

const workItemSelectSQL = `
	SELECT wi.id, wi.organization_id, wi.project_id, p.key, p.name, wi.item_number, wi.item_key,
	       wi.work_type_id, wt.key, wt.name,
	       wi.status_id, st.key, st.name, st.category,
	       wi.summary, wi.description, wi.acceptance_criteria,
	       wi.priority, wi.severity, wi.is_blocked, wi.blocked_reason, wi.parent_id,
	       wi.primary_owner_id, owner_u.display_name, wi.reporter_id, rep_u.display_name,
	       wi.reviewer_id, wi.qa_owner_id, wi.component, wi.sprint_name, wi.release_version,
	       to_char(wi.start_date, 'YYYY-MM-DD'), to_char(wi.due_date, 'YYYY-MM-DD'),
	       wi.story_points::float8, wi.original_estimate_minutes, wi.remaining_estimate_minutes, wi.time_spent_minutes,
	       wi.board_position,
	       (SELECT COUNT(*)::int FROM comments c WHERE c.work_item_id = wi.id AND c.deleted_at IS NULL),
	       (SELECT COUNT(*)::int FROM work_items sub WHERE sub.parent_id = wi.id AND sub.deleted_at IS NULL),
	       (SELECT COUNT(*)::int FROM work_items sub INNER JOIN statuses ss ON ss.id = sub.status_id WHERE sub.parent_id = wi.id AND sub.deleted_at IS NULL AND ss.is_terminal),
	       wi.version, wi.created_at, wi.updated_at
	FROM work_items wi
	INNER JOIN projects p ON p.id = wi.project_id
	INNER JOIN work_types wt ON wt.id = wi.work_type_id
	INNER JOIN statuses st ON st.id = wi.status_id
	LEFT JOIN users owner_u ON owner_u.id = wi.primary_owner_id
	LEFT JOIN users rep_u ON rep_u.id = wi.reporter_id
`

func scanWorkItem(row pgx.Row) (WorkItem, error) {
	var wi WorkItem
	err := row.Scan(
		&wi.ID, &wi.OrganizationID, &wi.ProjectID, &wi.ProjectKey, &wi.ProjectName, &wi.ItemNumber, &wi.Key,
		&wi.WorkTypeID, &wi.WorkTypeKey, &wi.WorkTypeName,
		&wi.StatusID, &wi.StatusKey, &wi.StatusName, &wi.StatusCategory,
		&wi.Summary, &wi.Description, &wi.AcceptanceCriteria,
		&wi.Priority, &wi.Severity, &wi.IsBlocked, &wi.BlockedReason, &wi.ParentID,
		&wi.PrimaryOwnerID, &wi.PrimaryOwnerName, &wi.ReporterID, &wi.ReporterName,
		&wi.ReviewerID, &wi.QAOwnerID, &wi.Component, &wi.SprintName, &wi.ReleaseVersion,
		&wi.StartDate, &wi.DueDate,
		&wi.StoryPoints, &wi.OriginalEstimateMinutes, &wi.RemainingEstimateMinutes, &wi.TimeSpentMinutes,
		&wi.BoardPosition,
		&wi.CommentsCount, &wi.SubtasksCount, &wi.SubtasksDoneCount,
		&wi.Version, &wi.CreatedAt, &wi.UpdatedAt,
	)
	wi.Labels = []Label{}
	wi.Contributors = []UserSummary{}
	return wi, err
}

func (r *PostgresRepo) hydrateWorkItemLabels(ctx context.Context, orgID string, items []WorkItem) {
	if len(items) == 0 {
		return
	}
	ids := make([]string, len(items))
	idx := make(map[string]int, len(items))
	for i, it := range items {
		ids[i] = it.ID
		idx[it.ID] = i
	}
	rows, err := r.pool.Query(ctx, `
		SELECT wil.work_item_id, l.id, l.name, l.color
		FROM work_item_labels wil
		INNER JOIN labels l ON l.id = wil.label_id
		WHERE wil.organization_id = $1 AND wil.work_item_id = ANY($2::uuid[])
		ORDER BY l.name ASC
	`, orgID, ids)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var wiID string
		var l Label
		if err := rows.Scan(&wiID, &l.ID, &l.Name, &l.Color); err == nil {
			if i, ok := idx[wiID]; ok {
				items[i].Labels = append(items[i].Labels, l)
			}
		}
	}
}

func (r *PostgresRepo) ListWorkItems(ctx context.Context, f WorkItemFilter) ([]WorkItem, int, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 || f.PageSize > 200 {
		f.PageSize = 50
	}
	offset := (f.Page - 1) * f.PageSize

	where := []string{"wi.organization_id = $1", "wi.deleted_at IS NULL"}
	args := []any{f.OrgID}
	argIdx := 2
	addArg := func(clause string, val any) {
		where = append(where, fmt.Sprintf(clause, argIdx))
		args = append(args, val)
		argIdx++
	}
	if f.ProjectID != "" {
		addArg("wi.project_id = $%d::uuid", f.ProjectID)
	}
	if f.StatusID != "" {
		addArg("wi.status_id = $%d::uuid", f.StatusID)
	}
	if f.Priority != "" {
		addArg("wi.priority = $%d", f.Priority)
	}
	if f.AssignedTo != "" {
		addArg("wi.primary_owner_id = $%d::uuid", f.AssignedTo)
	}
	if f.IsBlocked != nil {
		addArg("wi.is_blocked = $%d", *f.IsBlocked)
	}
	if f.Search != "" {
		where = append(where, fmt.Sprintf("(wi.search_vector @@ websearch_to_tsquery('english', $%d) OR wi.item_key ILIKE '%%' || $%d || '%%' OR wi.summary ILIKE '%%' || $%d || '%%')", argIdx, argIdx, argIdx))
		args = append(args, f.Search)
		argIdx++
	}
	whereSQL := strings.Join(where, " AND ")

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*)::int FROM work_items wi WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, apperr.Internal(err)
	}

	sortCol := "wi.updated_at"
	switch f.SortBy {
	case "created_at":
		sortCol = "wi.created_at"
	case "due_date":
		sortCol = "wi.due_date"
	case "item_number":
		sortCol = "wi.item_number"
	case "priority":
		sortCol = "CASE wi.priority WHEN 'critical' THEN 4 WHEN 'high' THEN 3 WHEN 'medium' THEN 2 ELSE 1 END"
	}
	sortDir := "DESC"
	if strings.EqualFold(f.SortDir, "asc") {
		sortDir = "ASC"
	}

	queryArgs := append(args, f.PageSize, offset)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`%s WHERE %s ORDER BY %s %s NULLS LAST, wi.item_key ASC LIMIT $%d OFFSET $%d`,
		workItemSelectSQL, whereSQL, sortCol, sortDir, argIdx, argIdx+1), queryArgs...)
	if err != nil {
		return nil, 0, apperr.Internal(err)
	}
	defer rows.Close()
	out := make([]WorkItem, 0)
	for rows.Next() {
		wi, err := scanWorkItem(rows)
		if err != nil {
			return nil, 0, apperr.Internal(err)
		}
		out = append(out, wi)
	}
	r.hydrateWorkItemLabels(ctx, f.OrgID, out)
	return out, total, nil
}

func (r *PostgresRepo) GetWorkItem(ctx context.Context, orgID, idOrKey string) (*WorkItem, error) {
	clause := "UPPER(wi.item_key) = UPPER($2)"
	if uuid.Validate(idOrKey) == nil {
		clause = "wi.id = $2::uuid"
	}
	row := r.pool.QueryRow(ctx, workItemSelectSQL+` WHERE wi.organization_id = $1 AND `+clause+` AND wi.deleted_at IS NULL`, orgID, idOrKey)
	wi, err := scanWorkItem(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("Work item not found.")
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	slice := []WorkItem{wi}
	r.hydrateWorkItemLabels(ctx, orgID, slice)
	return &slice[0], nil
}

func (r *PostgresRepo) CreateWorkItem(ctx context.Context, p CreateWorkItemParams) (*WorkItem, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer tx.Rollback(ctx)

	var projectKey, workflowID string
	err = tx.QueryRow(ctx, `
		SELECT key, workflow_id FROM projects WHERE organization_id = $1 AND id = $2 AND deleted_at IS NULL
	`, p.OrgID, p.ProjectID).Scan(&projectKey, &workflowID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("Target project not found in this organization.")
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}

	var workTypeID string
	err = tx.QueryRow(ctx, `
		SELECT id FROM work_types WHERE (organization_id IS NULL OR organization_id = $1) AND key = $2 LIMIT 1
	`, p.OrgID, p.WorkTypeKey).Scan(&workTypeID)
	if err != nil {
		return nil, apperr.Validation("Invalid work type key.", map[string]string{"workTypeKey": "Unsupported work type."})
	}

	var initialStatusID string
	err = tx.QueryRow(ctx, `
		SELECT id FROM statuses WHERE organization_id = $1 AND workflow_id = $2 ORDER BY is_initial DESC, position ASC LIMIT 1
	`, p.OrgID, workflowID).Scan(&initialStatusID)
	if err != nil {
		return nil, apperr.BadRequest("Workflow has no initial status.")
	}

	// Concurrency-safe sequential key allocation via row-locked counter upsert.
	var itemNumber int
	err = tx.QueryRow(ctx, `
		INSERT INTO project_counters (organization_id, project_id, last_number, updated_at)
		VALUES ($1, $2, 1, NOW())
		ON CONFLICT (project_id) DO UPDATE
		SET last_number = project_counters.last_number + 1, updated_at = NOW()
		RETURNING last_number
	`, p.OrgID, p.ProjectID).Scan(&itemNumber)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	itemKey := fmt.Sprintf("%s-%d", projectKey, itemNumber)

	var maxPos float64
	_ = tx.QueryRow(ctx, `
		SELECT COALESCE(MAX(board_position), 0) FROM work_items WHERE organization_id = $1 AND status_id = $2 AND deleted_at IS NULL
	`, p.OrgID, initialStatusID).Scan(&maxPos)

	var workItemID string
	err = tx.QueryRow(ctx, `
		INSERT INTO work_items (
			organization_id, project_id, item_number, item_key, work_type_id, status_id,
			parent_id, summary, description, acceptance_criteria, priority, severity,
			is_blocked, blocked_reason, primary_owner_id, reporter_id, reviewer_id, qa_owner_id,
			component, sprint_name, release_version, start_date, due_date,
			story_points, original_estimate_minutes, remaining_estimate_minutes, board_position
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12,
			$13, $14, $15, $16, $17, $18,
			$19, $20, $21, NULLIF($22, '')::date, NULLIF($23, '')::date,
			$24, $25, $25, $26
		) RETURNING id
	`, p.OrgID, p.ProjectID, itemNumber, itemKey, workTypeID, initialStatusID,
		p.ParentID, p.Summary, p.Description, p.AcceptanceCriteria, p.Priority, p.Severity,
		p.IsBlocked, p.BlockedReason, p.PrimaryOwnerID, p.ActorID, p.ReviewerID, p.QAOwnerID,
		p.Component, p.SprintName, p.ReleaseVersion, deref(p.StartDate), deref(p.DueDate),
		p.StoryPoints, p.OriginalEstimateMinutes, maxPos+1000).Scan(&workItemID)
	if isCheckViolation(err) {
		return nil, apperr.Validation("Work item failed validation constraints (check dates or parent relationship).", nil)
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}

	if p.PrimaryOwnerID != nil {
		_, _ = tx.Exec(ctx, `
			INSERT INTO work_item_assignments (organization_id, work_item_id, user_id, assignment_role, assigned_by)
			VALUES ($1, $2, $3, 'primary_owner', $4) ON CONFLICT DO NOTHING
		`, p.OrgID, workItemID, *p.PrimaryOwnerID, p.ActorID)
	}

	for _, name := range p.Labels {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		var labelID string
		err = tx.QueryRow(ctx, `
			INSERT INTO labels (organization_id, name) VALUES ($1, $2)
			ON CONFLICT (organization_id, name) DO UPDATE SET name = EXCLUDED.name
			RETURNING id
		`, p.OrgID, name).Scan(&labelID)
		if err == nil {
			_, _ = tx.Exec(ctx, `
				INSERT INTO work_item_labels (organization_id, work_item_id, label_id)
				VALUES ($1, $2, $3) ON CONFLICT DO NOTHING
			`, p.OrgID, workItemID, labelID)
		}
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO status_history (organization_id, work_item_id, from_status_id, to_status_id, changed_by, comment)
		VALUES ($1, $2, NULL, $3, $4, 'Created')
	`, p.OrgID, workItemID, initialStatusID, p.ActorID)

	_, _ = tx.Exec(ctx, `
		INSERT INTO activity_logs (organization_id, project_id, entity_type, entity_id, entity_key, action, actor_id, summary)
		VALUES ($1, $2, 'work_item', $3, $4, 'created', $5, $6)
	`, p.OrgID, p.ProjectID, workItemID, itemKey, p.ActorID, fmt.Sprintf("Created %s: %s", itemKey, p.Summary))

	if err := events.EnqueueOutbox(ctx, tx, events.DomainEvent{
		Type:           "work_item.created",
		OrganizationID: p.OrgID,
		EntityType:     "work_item",
		EntityID:       workItemID,
		Payload:        map[string]any{"key": itemKey, "projectId": p.ProjectID, "summary": p.Summary},
	}); err != nil {
		return nil, apperr.Internal(err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}
	return r.GetWorkItem(ctx, p.OrgID, workItemID)
}

func (r *PostgresRepo) UpdateWorkItem(ctx context.Context, p UpdateWorkItemParams) (*WorkItem, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer tx.Rollback(ctx)

	var currentVersion int
	var itemKey, projectID, currentSummary string
	err = tx.QueryRow(ctx, `
		SELECT version, item_key, project_id, summary
		FROM work_items
		WHERE organization_id = $1 AND id = $2 AND deleted_at IS NULL
		FOR UPDATE
	`, p.OrgID, p.WorkItemID).Scan(&currentVersion, &itemKey, &projectID, &currentSummary)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("Work item not found.")
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if currentVersion != p.Version {
		return nil, apperr.Conflict("VERSION_CONFLICT", "This work item was updated by another session. Your draft has been preserved — review the latest version before saving.", map[string]any{
			"currentVersion": currentVersion,
			"sentVersion":    p.Version,
			"latestSummary":  currentSummary,
		})
	}

	_, err = tx.Exec(ctx, `
		UPDATE work_items
		SET summary = COALESCE($3, summary),
		    description = COALESCE($4, description),
		    acceptance_criteria = COALESCE($5, acceptance_criteria),
		    priority = COALESCE($6, priority),
		    severity = COALESCE($7, severity),
		    is_blocked = COALESCE($8, is_blocked),
		    blocked_reason = CASE WHEN $8 IS FALSE THEN NULL ELSE COALESCE($9, blocked_reason) END,
		    parent_id = CASE WHEN $10::text IS NULL THEN parent_id WHEN $10::text = '' THEN NULL ELSE $10::uuid END,
		    primary_owner_id = CASE WHEN $11::text IS NULL THEN primary_owner_id WHEN $11::text = '' THEN NULL ELSE $11::uuid END,
		    reviewer_id = CASE WHEN $12::text IS NULL THEN reviewer_id WHEN $12::text = '' THEN NULL ELSE $12::uuid END,
		    qa_owner_id = CASE WHEN $13::text IS NULL THEN qa_owner_id WHEN $13::text = '' THEN NULL ELSE $13::uuid END,
		    component = COALESCE($14, component),
		    sprint_name = COALESCE($15, sprint_name),
		    release_version = COALESCE($16, release_version),
		    start_date = CASE WHEN $17::text IS NULL THEN start_date WHEN $17::text = '' THEN NULL ELSE $17::date END,
		    due_date = CASE WHEN $18::text IS NULL THEN due_date WHEN $18::text = '' THEN NULL ELSE $18::date END,
		    story_points = COALESCE($19, story_points),
		    original_estimate_minutes = COALESCE($20, original_estimate_minutes),
		    remaining_estimate_minutes = COALESCE($21, remaining_estimate_minutes),
		    time_spent_minutes = COALESCE($22, time_spent_minutes),
		    version = version + 1
		WHERE organization_id = $1 AND id = $2
	`, p.OrgID, p.WorkItemID, p.Summary, p.Description, p.AcceptanceCriteria,
		p.Priority, p.Severity, p.IsBlocked, p.BlockedReason, p.ParentID,
		p.PrimaryOwnerID, p.ReviewerID, p.QAOwnerID, p.Component, p.SprintName,
		p.ReleaseVersion, p.StartDate, p.DueDate, p.StoryPoints,
		p.OriginalEstimateMinutes, p.RemainingEstimateMinutes, p.TimeSpentMinutes)
	if isCheckViolation(err) {
		return nil, apperr.Validation("Work item update violated a constraint (e.g., parent cycle or invalid date range).", nil)
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}

	changed := map[string]any{}
	if p.Summary != nil {
		changed["summary"] = *p.Summary
	}
	if p.Description != nil {
		changed["description"] = true
	}
	if p.Priority != nil {
		changed["priority"] = *p.Priority
	}
	if p.IsBlocked != nil {
		changed["isBlocked"] = *p.IsBlocked
	}
	changedJSON, _ := json.Marshal(changed)
	snapshotJSON, _ := json.Marshal(map[string]any{"version": currentVersion + 1, "itemKey": itemKey})

	_, _ = tx.Exec(ctx, `
		INSERT INTO work_item_revisions (organization_id, work_item_id, version, changed_by, changed_fields, snapshot)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, p.OrgID, p.WorkItemID, currentVersion+1, p.ActorID, changedJSON, snapshotJSON)

	_, _ = tx.Exec(ctx, `
		INSERT INTO activity_logs (organization_id, project_id, entity_type, entity_id, entity_key, action, actor_id, summary)
		VALUES ($1, $2, 'work_item', $3, $4, 'updated', $5, $6)
	`, p.OrgID, projectID, p.WorkItemID, itemKey, p.ActorID, fmt.Sprintf("Updated %s", itemKey))

	if err := events.EnqueueOutbox(ctx, tx, events.DomainEvent{
		Type:           "work_item.updated",
		OrganizationID: p.OrgID,
		EntityType:     "work_item",
		EntityID:       p.WorkItemID,
		Payload:        map[string]any{"key": itemKey, "version": currentVersion + 1},
	}); err != nil {
		return nil, apperr.Internal(err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}
	return r.GetWorkItem(ctx, p.OrgID, p.WorkItemID)
}

func (r *PostgresRepo) GetWorkItemHistory(ctx context.Context, orgID, workItemID string) ([]HistoryEntry, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, kind, actor_name, summary, from_val, to_val, ver, created_at
		FROM (
			SELECT sh.id, 'status_change' AS kind, COALESCE(u.display_name, 'System') AS actor_name,
			       COALESCE(sh.comment, 'Status changed') AS summary,
			       fs.name AS from_val, ts.name AS to_val, NULL::int AS ver, sh.created_at
			FROM status_history sh
			LEFT JOIN users u ON u.id = sh.changed_by
			LEFT JOIN statuses fs ON fs.id = sh.from_status_id
			INNER JOIN statuses ts ON ts.id = sh.to_status_id
			WHERE sh.organization_id = $1 AND sh.work_item_id = $2
			UNION ALL
			SELECT rv.id, 'revision' AS kind, COALESCE(u.display_name, 'System') AS actor_name,
			       'Saved revision v' || rv.version::text AS summary,
			       NULL::text, rv.changed_fields::text, rv.version, rv.created_at
			FROM work_item_revisions rv
			LEFT JOIN users u ON u.id = rv.changed_by
			WHERE rv.organization_id = $1 AND rv.work_item_id = $2
		) h
		ORDER BY created_at DESC
		LIMIT 100
	`, orgID, workItemID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := make([]HistoryEntry, 0)
	for rows.Next() {
		var h HistoryEntry
		if err := rows.Scan(&h.ID, &h.Kind, &h.ActorName, &h.Summary, &h.FromValue, &h.ToValue, &h.Version, &h.CreatedAt); err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, h)
	}
	return out, nil
}

func (r *PostgresRepo) GetAvailableTransitions(ctx context.Context, orgID, workItemID string) ([]WorkflowTransition, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT t.id, t.from_status_id, t.to_status_id, s.key, s.name, t.name
		FROM work_items wi
		INNER JOIN projects p ON p.id = wi.project_id
		INNER JOIN transitions t ON t.workflow_id = p.workflow_id AND t.organization_id = wi.organization_id
		INNER JOIN statuses s ON s.id = t.to_status_id
		WHERE wi.organization_id = $1 AND wi.id = $2 AND wi.deleted_at IS NULL
		  AND (t.from_status_id IS NULL OR t.from_status_id = wi.status_id)
		  AND t.to_status_id <> wi.status_id
		ORDER BY s.position ASC
	`, orgID, workItemID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := make([]WorkflowTransition, 0)
	for rows.Next() {
		var wt WorkflowTransition
		if err := rows.Scan(&wt.ID, &wt.FromStatusID, &wt.ToStatusID, &wt.ToStatusKey, &wt.ToStatusName, &wt.Name); err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, wt)
	}
	return out, nil
}

func (r *PostgresRepo) TransitionWorkItem(ctx context.Context, orgID, actorID, workItemID, toStatusID, comment string, version int) (*WorkItem, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer tx.Rollback(ctx)

	var currentStatusID, workflowID, itemKey, projectID string
	var currentVersion int
	err = tx.QueryRow(ctx, `
		SELECT wi.status_id, p.workflow_id, wi.version, wi.item_key, wi.project_id
		FROM work_items wi
		INNER JOIN projects p ON p.id = wi.project_id
		WHERE wi.organization_id = $1 AND wi.id = $2 AND wi.deleted_at IS NULL
		FOR UPDATE OF wi
	`, orgID, workItemID).Scan(&currentStatusID, &workflowID, &currentVersion, &itemKey, &projectID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("Work item not found.")
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if currentVersion != version {
		return nil, apperr.Conflict("VERSION_CONFLICT", "Work item changed since it was loaded. Refresh before transitioning.", map[string]any{
			"currentVersion": currentVersion,
		})
	}

	var toStatusName string
	err = tx.QueryRow(ctx, `
		SELECT s.name
		FROM transitions t
		INNER JOIN statuses s ON s.id = t.to_status_id
		WHERE t.organization_id = $1 AND t.workflow_id = $2
		  AND (t.from_status_id IS NULL OR t.from_status_id = $3)
		  AND t.to_status_id = $4
		LIMIT 1
	`, orgID, workflowID, currentStatusID, toStatusID).Scan(&toStatusName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.Validation("This status transition is not allowed by the project workflow.", nil)
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE work_items SET status_id = $3, version = version + 1 WHERE organization_id = $1 AND id = $2
	`, orgID, workItemID, toStatusID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	var commentPtr *string
	if strings.TrimSpace(comment) != "" {
		c := strings.TrimSpace(comment)
		commentPtr = &c
	}
	_, _ = tx.Exec(ctx, `
		INSERT INTO status_history (organization_id, work_item_id, from_status_id, to_status_id, changed_by, comment)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, orgID, workItemID, currentStatusID, toStatusID, actorID, commentPtr)

	_, _ = tx.Exec(ctx, `
		INSERT INTO activity_logs (organization_id, project_id, entity_type, entity_id, entity_key, action, actor_id, summary)
		VALUES ($1, $2, 'work_item', $3, $4, 'status_changed', $5, $6)
	`, orgID, projectID, workItemID, itemKey, actorID, fmt.Sprintf("Moved %s to %s", itemKey, toStatusName))

	_ = events.EnqueueOutbox(ctx, tx, events.DomainEvent{
		Type:           "work_item.status_changed",
		OrganizationID: orgID,
		EntityType:     "work_item",
		EntityID:       workItemID,
		Payload:        map[string]any{"key": itemKey, "statusId": toStatusID, "statusName": toStatusName, "version": currentVersion + 1},
	})

	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}
	return r.GetWorkItem(ctx, orgID, workItemID)
}

func (r *PostgresRepo) ListComments(ctx context.Context, orgID, workItemID string) ([]Comment, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT c.id, c.work_item_id, c.author_id, u.display_name, c.body, c.is_internal, c.created_at, c.updated_at
		FROM comments c
		INNER JOIN users u ON u.id = c.author_id
		WHERE c.organization_id = $1 AND c.work_item_id = $2 AND c.deleted_at IS NULL
		ORDER BY c.created_at ASC
	`, orgID, workItemID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := make([]Comment, 0)
	for rows.Next() {
		var c Comment
		if err := rows.Scan(&c.ID, &c.WorkItemID, &c.AuthorID, &c.AuthorName, &c.Body, &c.IsInternal, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, c)
	}
	return out, nil
}

func (r *PostgresRepo) CreateComment(ctx context.Context, orgID, actorID, workItemID, body string, isInternal bool) (*Comment, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer tx.Rollback(ctx)

	var itemKey, projectID string
	err = tx.QueryRow(ctx, `
		SELECT item_key, project_id FROM work_items WHERE organization_id = $1 AND id = $2 AND deleted_at IS NULL
	`, orgID, workItemID).Scan(&itemKey, &projectID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("Work item not found.")
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}

	var c Comment
	err = tx.QueryRow(ctx, `
		INSERT INTO comments (organization_id, work_item_id, author_id, body, is_internal)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, work_item_id, author_id, body, is_internal, created_at, updated_at
	`, orgID, workItemID, actorID, body, isInternal).Scan(&c.ID, &c.WorkItemID, &c.AuthorID, &c.Body, &c.IsInternal, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	_ = tx.QueryRow(ctx, `SELECT display_name FROM users WHERE id = $1`, actorID).Scan(&c.AuthorName)

	_, _ = tx.Exec(ctx, `
		INSERT INTO activity_logs (organization_id, project_id, entity_type, entity_id, entity_key, action, actor_id, summary)
		VALUES ($1, $2, 'work_item', $3, $4, 'commented', $5, $6)
	`, orgID, projectID, workItemID, itemKey, actorID, fmt.Sprintf("Commented on %s", itemKey))

	_ = events.EnqueueOutbox(ctx, tx, events.DomainEvent{
		Type:           "work_item.commented",
		OrganizationID: orgID,
		EntityType:     "work_item",
		EntityID:       workItemID,
		Payload:        map[string]any{"key": itemKey, "commentId": c.ID},
	})

	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}
	return &c, nil
}

func (r *PostgresRepo) loadBoardColumns(ctx context.Context, orgID, boardID string) ([]BoardColumn, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, board_id, key, name, position, wip_limit, is_collapsed
		FROM board_columns
		WHERE organization_id = $1 AND board_id = $2
		ORDER BY position ASC
	`, orgID, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols := make([]BoardColumn, 0)
	for rows.Next() {
		var c BoardColumn
		if err := rows.Scan(&c.ID, &c.BoardID, &c.Key, &c.Name, &c.Position, &c.WipLimit, &c.IsCollapsed); err != nil {
			return nil, err
		}
		c.StatusIDs = []string{}
		cols = append(cols, c)
	}

	for i := range cols {
		srows, err := r.pool.Query(ctx, `
			SELECT status_id, is_default FROM column_statuses WHERE organization_id = $1 AND column_id = $2
		`, orgID, cols[i].ID)
		if err != nil {
			return nil, err
		}
		for srows.Next() {
			var sid string
			var isDef bool
			if err := srows.Scan(&sid, &isDef); err == nil {
				cols[i].StatusIDs = append(cols[i].StatusIDs, sid)
				if isDef || cols[i].DefaultStatusID == "" {
					cols[i].DefaultStatusID = sid
				}
			}
		}
		srows.Close()
	}
	return cols, nil
}

func (r *PostgresRepo) ListBoards(ctx context.Context, orgID, projectID string) ([]Board, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT b.id, b.organization_id, b.project_id, p.key, b.name, b.description, b.is_default
		FROM boards b
		LEFT JOIN projects p ON p.id = b.project_id
		WHERE b.organization_id = $1 AND b.deleted_at IS NULL
		  AND ($2 = '' OR b.project_id = $2::uuid OR b.project_id IS NULL)
		ORDER BY b.is_default DESC, b.name ASC
	`, orgID, projectID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	boards := make([]Board, 0)
	for rows.Next() {
		var b Board
		if err := rows.Scan(&b.ID, &b.OrganizationID, &b.ProjectID, &b.ProjectKey, &b.Name, &b.Description, &b.IsDefault); err != nil {
			return nil, apperr.Internal(err)
		}
		boards = append(boards, b)
	}
	for i := range boards {
		cols, err := r.loadBoardColumns(ctx, orgID, boards[i].ID)
		if err != nil {
			return nil, apperr.Internal(err)
		}
		boards[i].Columns = cols
	}
	return boards, nil
}

func (r *PostgresRepo) GetBoard(ctx context.Context, orgID, boardID string) (*Board, error) {
	var b Board
	err := r.pool.QueryRow(ctx, `
		SELECT b.id, b.organization_id, b.project_id, p.key, b.name, b.description, b.is_default
		FROM boards b
		LEFT JOIN projects p ON p.id = b.project_id
		WHERE b.organization_id = $1 AND b.id = $2 AND b.deleted_at IS NULL
	`, orgID, boardID).Scan(&b.ID, &b.OrganizationID, &b.ProjectID, &b.ProjectKey, &b.Name, &b.Description, &b.IsDefault)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("Board not found.")
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	cols, err := r.loadBoardColumns(ctx, orgID, b.ID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	b.Columns = cols
	return &b, nil
}

func (r *PostgresRepo) GetBoardItems(ctx context.Context, orgID, boardID string) ([]WorkItem, error) {
	b, err := r.GetBoard(ctx, orgID, boardID)
	if err != nil {
		return nil, err
	}
	projFilter := ""
	if b.ProjectID != nil {
		projFilter = " AND wi.project_id = $2::uuid"
	}
	args := []any{orgID}
	if b.ProjectID != nil {
		args = append(args, *b.ProjectID)
	}
	rows, err := r.pool.Query(ctx, workItemSelectSQL+`
		WHERE wi.organization_id = $1 AND wi.deleted_at IS NULL`+projFilter+`
		ORDER BY wi.board_position ASC, wi.item_key ASC
		LIMIT 500
	`, args...)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := make([]WorkItem, 0)
	for rows.Next() {
		wi, err := scanWorkItem(rows)
		if err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, wi)
	}
	r.hydrateWorkItemLabels(ctx, orgID, out)
	return out, nil
}

func (r *PostgresRepo) MoveBoardItem(ctx context.Context, orgID, actorID, boardID, workItemID, targetColumnID string, targetPos float64, version int) (*WorkItem, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer tx.Rollback(ctx)

	var targetStatusID, colName string
	err = tx.QueryRow(ctx, `
		SELECT cs.status_id, bc.name
		FROM board_columns bc
		INNER JOIN column_statuses cs ON cs.column_id = bc.id
		WHERE bc.organization_id = $1 AND bc.board_id = $2 AND bc.id = $3
		ORDER BY cs.is_default DESC
		LIMIT 1
	`, orgID, boardID, targetColumnID).Scan(&targetStatusID, &colName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("Target board column not found.")
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}

	var currentStatusID, workflowID, itemKey, projectID string
	var currentVersion int
	err = tx.QueryRow(ctx, `
		SELECT wi.status_id, p.workflow_id, wi.version, wi.item_key, wi.project_id
		FROM work_items wi
		INNER JOIN projects p ON p.id = wi.project_id
		WHERE wi.organization_id = $1 AND wi.id = $2 AND wi.deleted_at IS NULL
		FOR UPDATE OF wi
	`, orgID, workItemID).Scan(&currentStatusID, &workflowID, &currentVersion, &itemKey, &projectID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("Work item not found.")
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if currentVersion != version {
		return nil, apperr.Conflict("VERSION_CONFLICT", "Task moved or edited by another session. Restoring latest board position.", map[string]any{
			"currentVersion": currentVersion,
		})
	}

	if currentStatusID != targetStatusID {
		var allowed int
		err = tx.QueryRow(ctx, `
			SELECT 1 FROM transitions
			WHERE organization_id = $1 AND workflow_id = $2
			  AND (from_status_id IS NULL OR from_status_id = $3)
			  AND to_status_id = $4
			LIMIT 1
		`, orgID, workflowID, currentStatusID, targetStatusID).Scan(&allowed)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperr.Validation("Moving this card to "+colName+" violates workflow transition rules.", nil)
		}
		if err != nil {
			return nil, apperr.Internal(err)
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE work_items
		SET status_id = $3, board_position = $4, version = version + 1
		WHERE organization_id = $1 AND id = $2
	`, orgID, workItemID, targetStatusID, targetPos)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	if currentStatusID != targetStatusID {
		_, _ = tx.Exec(ctx, `
			INSERT INTO status_history (organization_id, work_item_id, from_status_id, to_status_id, changed_by, comment)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, orgID, workItemID, currentStatusID, targetStatusID, actorID, "Moved on board to "+colName)
		_, _ = tx.Exec(ctx, `
			INSERT INTO activity_logs (organization_id, project_id, entity_type, entity_id, entity_key, action, actor_id, summary)
			VALUES ($1, $2, 'work_item', $3, $4, 'board_moved', $5, $6)
		`, orgID, projectID, workItemID, itemKey, actorID, fmt.Sprintf("Moved %s to %s", itemKey, colName))
	}

	_ = events.EnqueueOutbox(ctx, tx, events.DomainEvent{
		Type:           "work_item.moved",
		OrganizationID: orgID,
		EntityType:     "work_item",
		EntityID:       workItemID,
		Payload:        map[string]any{"key": itemKey, "columnId": targetColumnID, "statusId": targetStatusID, "position": targetPos, "version": currentVersion + 1},
	})

	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}
	return r.GetWorkItem(ctx, orgID, workItemID)
}

func (r *PostgresRepo) GetDashboardSummary(ctx context.Context, orgID string) (*DashboardSummary, error) {
	ds := &DashboardSummary{
		StatusBreakdown:   []StatusCount{},
		PriorityBreakdown: []PriorityCount{},
		GeneratedAt:       time.Now().UTC(),
	}

	_ = r.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int,
		       COUNT(*) FILTER (WHERE status = 'active')::int,
		       COUNT(*) FILTER (WHERE status = 'delayed')::int,
		       COUNT(*) FILTER (WHERE status = 'at_risk')::int,
		       COUNT(*) FILTER (WHERE status = 'completed')::int
		FROM projects WHERE organization_id = $1 AND deleted_at IS NULL AND status <> 'archived'
	`, orgID).Scan(&ds.TotalProjects, &ds.ActiveProjects, &ds.DelayedProjects, &ds.AtRiskProjects, &ds.CompletedProjects)

	_ = r.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int FROM memberships WHERE organization_id = $1 AND deleted_at IS NULL AND status = 'active'
	`, orgID).Scan(&ds.TotalEmployees)

	_ = r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FILTER (WHERE st.is_terminal IS DISTINCT FROM TRUE)::int,
		       COUNT(*) FILTER (WHERE st.is_terminal IS DISTINCT FROM TRUE AND wt.key = 'bug')::int,
		       COUNT(*) FILTER (WHERE st.is_terminal IS DISTINCT FROM TRUE AND wi.due_date IS NOT NULL AND wi.due_date < CURRENT_DATE)::int,
		       COUNT(*) FILTER (WHERE st.is_terminal IS DISTINCT FROM TRUE AND wt.key = 'bug' AND wi.priority = 'critical')::int,
		       COUNT(*) FILTER (WHERE st.is_terminal IS DISTINCT FROM TRUE AND wi.is_blocked)::int,
		       COUNT(*) FILTER (WHERE st.category = 'in_progress')::int,
		       COUNT(*) FILTER (WHERE st.is_terminal)::int
		FROM work_items wi
		INNER JOIN statuses st ON st.id = wi.status_id
		INNER JOIN work_types wt ON wt.id = wi.work_type_id
		WHERE wi.organization_id = $1 AND wi.deleted_at IS NULL
	`, orgID).Scan(&ds.OpenWorkItems, &ds.OpenBugs, &ds.OverdueTasks, &ds.CriticalBugs, &ds.BlockedItems, &ds.InProgressItems, &ds.DoneItems)

	srows, err := r.pool.Query(ctx, `
		SELECT st.key, st.name, COUNT(wi.id)::int
		FROM statuses st
		LEFT JOIN work_items wi ON wi.status_id = st.id AND wi.organization_id = st.organization_id AND wi.deleted_at IS NULL
		WHERE st.organization_id = $1
		GROUP BY st.key, st.name, st.position
		ORDER BY st.position ASC
	`, orgID)
	if err == nil {
		for srows.Next() {
			var sc StatusCount
			if err := srows.Scan(&sc.StatusKey, &sc.StatusName, &sc.Count); err == nil {
				ds.StatusBreakdown = append(ds.StatusBreakdown, sc)
			}
		}
		srows.Close()
	}

	prows, err := r.pool.Query(ctx, `
		SELECT priority, COUNT(*)::int
		FROM work_items WHERE organization_id = $1 AND deleted_at IS NULL
		GROUP BY priority
	`, orgID)
	if err == nil {
		for prows.Next() {
			var pc PriorityCount
			if err := prows.Scan(&pc.Priority, &pc.Count); err == nil {
				ds.PriorityBreakdown = append(ds.PriorityBreakdown, pc)
			}
		}
		prows.Close()
	}

	ds.PendingApprovalsSample = ds.BlockedItems // Honest indicator surfaced as awaiting unblock/approval
	return ds, nil
}

func (r *PostgresRepo) GetDashboardActivity(ctx context.Context, orgID string, limit int) ([]ActivityEntry, error) {
	if limit < 1 || limit > 100 {
		limit = 20
	}
	rows, err := r.pool.Query(ctx, `
		SELECT a.id, a.entity_type, a.entity_id, a.entity_key, a.action, COALESCE(u.display_name, 'System'), a.summary, a.created_at
		FROM activity_logs a
		LEFT JOIN users u ON u.id = a.actor_id
		WHERE a.organization_id = $1
		ORDER BY a.created_at DESC
		LIMIT $2
	`, orgID, limit)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := make([]ActivityEntry, 0)
	for rows.Next() {
		var a ActivityEntry
		if err := rows.Scan(&a.ID, &a.EntityType, &a.EntityID, &a.EntityKey, &a.Action, &a.ActorName, &a.Summary, &a.CreatedAt); err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, a)
	}
	return out, nil
}

func (r *PostgresRepo) GetProjectProgress(ctx context.Context, orgID string) ([]ProjectProgressRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT p.id, p.key, p.name, p.client_name, lead_u.display_name, p.status, p.priority,
		       to_char(p.start_date, 'YYYY-MM-DD'), to_char(p.target_date, 'YYYY-MM-DD'),
		       p.planned_progress_pct::float8,
		       COALESCE(ROUND(100.0 * COUNT(wi.id) FILTER (WHERE st.is_terminal) / NULLIF(COUNT(wi.id), 0), 1), 0)::float8 AS actual_pct,
		       COUNT(wi.id)::int AS total_items,
		       COUNT(wi.id) FILTER (WHERE st.is_terminal)::int AS done_items,
		       COUNT(wi.id) FILTER (WHERE st.is_terminal IS DISTINCT FROM TRUE AND wt.key = 'bug' AND wi.priority = 'critical')::int AS critical_bugs,
		       COUNT(wi.id) FILTER (WHERE st.is_terminal IS DISTINCT FROM TRUE AND wi.is_blocked)::int AS blocked_items
		FROM projects p
		LEFT JOIN users lead_u ON lead_u.id = p.lead_id
		LEFT JOIN work_items wi ON wi.project_id = p.id AND wi.organization_id = p.organization_id AND wi.deleted_at IS NULL
		LEFT JOIN statuses st ON st.id = wi.status_id
		LEFT JOIN work_types wt ON wt.id = wi.work_type_id
		WHERE p.organization_id = $1 AND p.deleted_at IS NULL AND p.status <> 'archived'
		GROUP BY p.id, lead_u.display_name
		ORDER BY p.planned_progress_pct DESC, p.name ASC
	`, orgID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := make([]ProjectProgressRow, 0)
	for rows.Next() {
		var row ProjectProgressRow
		if err := rows.Scan(
			&row.ProjectID, &row.ProjectKey, &row.ProjectName, &row.ClientName, &row.LeadName,
			&row.Status, &row.Priority, &row.StartDate, &row.TargetDate,
			&row.PlannedProgressPct, &row.ActualProgressPct,
			&row.TotalItems, &row.DoneItems, &row.CriticalBugs, &row.BlockedItems,
		); err != nil {
			return nil, apperr.Internal(err)
		}
		row.ProgressGapPct = row.PlannedProgressPct - row.ActualProgressPct
		switch {
		case row.CriticalBugs > 0 && row.ProgressGapPct > 30:
			row.RiskLevel = "critical"
		case row.Status == "delayed" || row.Status == "at_risk" || row.ProgressGapPct > 25:
			row.RiskLevel = "high"
		case row.BlockedItems > 0 || row.ProgressGapPct > 10:
			row.RiskLevel = "medium"
		default:
			row.RiskLevel = "low"
		}
		out = append(out, row)
	}
	return out, nil
}

func (r *PostgresRepo) Search(ctx context.Context, orgID, query string) (*SearchResult, error) {
	q := strings.TrimSpace(query)
	res := &SearchResult{
		Projects:  []SearchProject{},
		WorkItems: []SearchWorkItem{},
		Users:     []SearchUser{},
		Labels:    []Label{},
	}
	if q == "" {
		return res, nil
	}

	prows, err := r.pool.Query(ctx, `
		SELECT id, key, name, status FROM projects
		WHERE organization_id = $1 AND deleted_at IS NULL
		  AND (name ILIKE '%' || $2 || '%' OR key ILIKE '%' || $2 || '%')
		ORDER BY name ASC LIMIT 8
	`, orgID, q)
	if err == nil {
		for prows.Next() {
			var sp SearchProject
			if err := prows.Scan(&sp.ID, &sp.Key, &sp.Name, &sp.Status); err == nil {
				res.Projects = append(res.Projects, sp)
			}
		}
		prows.Close()
	}

	wrows, err := r.pool.Query(ctx, `
		SELECT wi.id, wi.item_key, wi.summary, p.key, st.name, wi.priority
		FROM work_items wi
		INNER JOIN projects p ON p.id = wi.project_id
		INNER JOIN statuses st ON st.id = wi.status_id
		WHERE wi.organization_id = $1 AND wi.deleted_at IS NULL
		  AND (
			wi.search_vector @@ websearch_to_tsquery('english', $2)
			OR wi.item_key ILIKE '%' || $2 || '%'
			OR wi.summary ILIKE '%' || $2 || '%'
		  )
		ORDER BY ts_rank(wi.search_vector, websearch_to_tsquery('english', $2)) DESC, wi.updated_at DESC
		LIMIT 12
	`, orgID, q)
	if err == nil {
		for wrows.Next() {
			var sw SearchWorkItem
			if err := wrows.Scan(&sw.ID, &sw.Key, &sw.Summary, &sw.ProjectKey, &sw.StatusName, &sw.Priority); err == nil {
				res.WorkItems = append(res.WorkItems, sw)
			}
		}
		wrows.Close()
	}

	urows, err := r.pool.Query(ctx, `
		SELECT u.id, u.display_name, u.email, r.name
		FROM memberships m
		INNER JOIN users u ON u.id = m.user_id
		INNER JOIN roles r ON r.id = m.role_id
		WHERE m.organization_id = $1 AND m.deleted_at IS NULL AND u.deleted_at IS NULL
		  AND (u.display_name ILIKE '%' || $2 || '%' OR u.email ILIKE '%' || $2 || '%')
		LIMIT 6
	`, orgID, q)
	if err == nil {
		for urows.Next() {
			var su SearchUser
			if err := urows.Scan(&su.ID, &su.DisplayName, &su.Email, &su.RoleName); err == nil {
				res.Users = append(res.Users, su)
			}
		}
		urows.Close()
	}

	lrows, err := r.pool.Query(ctx, `
		SELECT id, name, color FROM labels
		WHERE organization_id = $1 AND name ILIKE '%' || $2 || '%'
		LIMIT 6
	`, orgID, q)
	if err == nil {
		for lrows.Next() {
			var l Label
			if err := lrows.Scan(&l.ID, &l.Name, &l.Color); err == nil {
				res.Labels = append(res.Labels, l)
			}
		}
		lrows.Close()
	}

	return res, nil
}

func (r *PostgresRepo) ListNotifications(ctx context.Context, orgID, userID string, unreadOnly bool) ([]NotificationItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, kind, title, body, entity_type, entity_id, is_read, read_at, created_at
		FROM notifications
		WHERE organization_id = $1 AND recipient_id = $2
		  AND (NOT $3::boolean OR is_read = FALSE)
		ORDER BY created_at DESC
		LIMIT 50
	`, orgID, userID, unreadOnly)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := make([]NotificationItem, 0)
	for rows.Next() {
		var n NotificationItem
		if err := rows.Scan(&n.ID, &n.Kind, &n.Title, &n.Body, &n.EntityType, &n.EntityID, &n.IsRead, &n.ReadAt, &n.CreatedAt); err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, n)
	}
	return out, nil
}

func (r *PostgresRepo) MarkNotificationRead(ctx context.Context, orgID, userID, notificationID string) (*NotificationItem, error) {
	var n NotificationItem
	err := r.pool.QueryRow(ctx, `
		UPDATE notifications
		SET is_read = TRUE, read_at = COALESCE(read_at, NOW())
		WHERE organization_id = $1 AND recipient_id = $2 AND id = $3
		RETURNING id, kind, title, body, entity_type, entity_id, is_read, read_at, created_at
	`, orgID, userID, notificationID).Scan(&n.ID, &n.Kind, &n.Title, &n.Body, &n.EntityType, &n.EntityID, &n.IsRead, &n.ReadAt, &n.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("Notification not found.")
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return &n, nil
}

func (r *PostgresRepo) GetPreferences(ctx context.Context, orgID, userID string) (*UserPreferences, error) {
	var p UserPreferences
	var pinnedRaw []byte
	err := r.pool.QueryRow(ctx, `
		SELECT theme, reduced_motion, sidebar_collapsed, pinned_routes, locale, density, updated_at
		FROM user_preferences WHERE organization_id = $1 AND user_id = $2
	`, orgID, userID).Scan(&p.Theme, &p.ReducedMotion, &p.SidebarCollapsed, &pinnedRaw, &p.Locale, &p.Density, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return &UserPreferences{
			Theme:            "system",
			ReducedMotion:    "no-preference",
			SidebarCollapsed: false,
			PinnedRoutes:     []string{"/", "/projects", "/boards", "/work-items"},
			Locale:           "en",
			Density:          "comfortable",
			UpdatedAt:        time.Now().UTC(),
		}, nil
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	_ = json.Unmarshal(pinnedRaw, &p.PinnedRoutes)
	if p.PinnedRoutes == nil {
		p.PinnedRoutes = []string{}
	}
	return &p, nil
}

func (r *PostgresRepo) UpdatePreferences(ctx context.Context, orgID, userID string, p UserPreferences) (*UserPreferences, error) {
	pinnedRaw, _ := json.Marshal(p.PinnedRoutes)
	var out UserPreferences
	var outPinned []byte
	err := r.pool.QueryRow(ctx, `
		INSERT INTO user_preferences (organization_id, user_id, theme, reduced_motion, sidebar_collapsed, pinned_routes, locale, density)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (organization_id, user_id) DO UPDATE
		SET theme = EXCLUDED.theme,
		    reduced_motion = EXCLUDED.reduced_motion,
		    sidebar_collapsed = EXCLUDED.sidebar_collapsed,
		    pinned_routes = EXCLUDED.pinned_routes,
		    locale = EXCLUDED.locale,
		    density = EXCLUDED.density
		RETURNING theme, reduced_motion, sidebar_collapsed, pinned_routes, locale, density, updated_at
	`, orgID, userID, p.Theme, p.ReducedMotion, p.SidebarCollapsed, pinnedRaw, p.Locale, p.Density).
		Scan(&out.Theme, &out.ReducedMotion, &out.SidebarCollapsed, &outPinned, &out.Locale, &out.Density, &out.UpdatedAt)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	_ = json.Unmarshal(outPinned, &out.PinnedRoutes)
	return &out, nil
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
