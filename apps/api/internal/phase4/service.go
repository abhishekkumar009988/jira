package phase4

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/projectos/api/internal/authorization"
	apperr "github.com/projectos/api/internal/errors"
	"github.com/projectos/api/internal/middleware"
)

type Service struct {
	pool   *pgxpool.Pool
	logger *slog.Logger
	notify func()
}

func NewService(pool *pgxpool.Pool, logger *slog.Logger) *Service {
	return &Service{pool: pool, logger: logger}
}

func (s *Service) SetNotifier(fn func()) { s.notify = fn }

func (s *Service) emitOutbox(ctx context.Context, orgID, evType, aggType, aggID string, payload map[string]any) {
	if orgID == "" || uuid.Validate(orgID) != nil {
		return
	}
	b, _ := json.Marshal(payload)
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO outbox_events (organization_id, event_type, aggregate_type, aggregate_id, payload)
		VALUES ($1, $2, $3, $4, $5)
	`, orgID, evType, aggType, aggID, b)
	if s.notify != nil {
		s.notify()
	}
}

// RegisterRoutes mounts all Phase 4 REST endpoints under the authenticated /api/v1 router.
func (s *Service) RegisterRoutes(r chi.Router) {
	// 4.02 Project Templates
	r.Get("/project-templates", s.listTemplates)
	r.Post("/project-templates", s.createTemplate)

	// 4.01 Favorites, Settings & 4.12 Progress
	r.Post("/projects/{id}/favorite", s.addFavorite)
	r.Delete("/projects/{id}/favorite", s.removeFavorite)
	r.Get("/projects/{id}/settings", s.getProjectSettings)
	r.Patch("/projects/{id}/settings", s.updateProjectSettings)
	r.Get("/projects/{id}/progress", s.getProjectProgress)

	// 4.06 Sprints & 4.07 Backlog
	r.Get("/sprints", s.listSprints)
	r.Post("/sprints", s.createSprint)
	r.Post("/sprints/{id}/start", s.startSprint)
	r.Post("/sprints/{id}/complete", s.completeSprint)
	r.Post("/sprints/{id}/items", s.addSprintItem)
	r.Get("/backlog", s.getBacklog)
	r.Patch("/work-items/{id}/backlog-rank", s.updateBacklogRank)

	// 4.11 Milestones
	r.Get("/milestones", s.listMilestones)
	r.Post("/milestones", s.createMilestone)
	r.Patch("/milestones/{id}", s.updateMilestone)

	// 4.04 Custom Fields
	r.Get("/custom-fields", s.listCustomFields)
	r.Post("/custom-fields", s.createCustomField)

	// 4.25 Work Item Custom Field Values
	r.Get("/work-items/{id}/custom-fields", s.listWorkItemCustomFields)
	r.Patch("/work-items/{id}/custom-fields", s.upsertWorkItemCustomField)
	r.Delete("/work-items/{id}/custom-fields", s.deleteWorkItemCustomField)

	// 4.09 Dependencies
	r.Get("/work-items/{id}/links", s.listLinks)
	r.Post("/work-items/{id}/links", s.createLink)
	r.Delete("/work-items/{id}/links/{linkId}", s.deleteLink)

	// 4.18 Time Tracking & Timers
	r.Get("/work-logs", s.listWorkLogs)
	r.Post("/work-logs", s.createWorkLog)
	r.Get("/timers/active", s.getActiveTimer)
	r.Post("/timers/start", s.startTimer)
	r.Post("/timers/stop", s.stopTimer)

	// 4.16 Saved Views
	r.Get("/saved-views", s.listSavedViews)
	r.Post("/saved-views", s.createSavedView)
	r.Delete("/saved-views/{id}", s.deleteSavedView)

	// 4.14 Attachments
	r.Get("/work-items/{id}/attachments", s.listAttachments)
	r.Post("/work-items/{id}/attachments", s.createAttachment)

	// 4.08 Workflow Drafts
	r.Get("/workflow-drafts", s.listWorkflowDrafts)
	r.Post("/workflow-drafts", s.saveWorkflowDraft)
	r.Post("/workflow-drafts/{id}/publish", s.publishWorkflowDraft)

	// 4.17 Bulk Jobs
	r.Post("/bulk-jobs", s.createBulkJob)
	r.Get("/bulk-jobs/{id}", s.getBulkJob)

	// 4.21 Trash & Restore
	r.Get("/trash", s.listTrash)
	r.Post("/work-items/{id}/trash", s.trashWorkItem)
	r.Post("/trash/{id}/restore", s.restoreTrashItem)
}

func ok(w http.ResponseWriter, r *http.Request, code int, data any) {
	apperr.WriteJSON(w, code, data, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func fail(w http.ResponseWriter, r *http.Request, err *apperr.AppError) {
	apperr.WriteError(w, err, middleware.RequestIDFromContext(r.Context()))
}

func actorOf(w http.ResponseWriter, r *http.Request) (authorization.Actor, bool) {
	a, ok := authorization.ActorFromContext(r.Context())
	if !ok {
		fail(w, r, apperr.Unauthorized("Authentication required."))
		return authorization.Actor{}, false
	}
	return a, true
}

func decodeBody(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	return dec.Decode(dst)
}

// --- 4.02 Project Templates ---
func (s *Service) listTemplates(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	rows, err := s.pool.Query(r.Context(), `
		SELECT id, key, name, description, category, method, icon, color, version, is_system, config
		FROM project_templates
		WHERE (organization_id IS NULL OR organization_id = $1) AND archived_at IS NULL
		ORDER BY is_system DESC, name ASC
	`, actor.OrgID)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, key, name, desc, cat, method, icon, color string
		var ver int
		var isSys bool
		var cfg map[string]any
		if rows.Scan(&id, &key, &name, &desc, &cat, &method, &icon, &color, &ver, &isSys, &cfg) == nil {
			out = append(out, map[string]any{
				"id": id, "key": key, "name": name, "description": desc, "category": cat,
				"method": method, "icon": icon, "color": color, "version": ver, "isSystem": isSys, "config": cfg,
			})
		}
	}
	ok(w, r, http.StatusOK, out)
}

func (s *Service) createTemplate(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	var in struct {
		Key         string         `json:"key"`
		Name        string         `json:"name"`
		Description string         `json:"description"`
		Category    string         `json:"category"`
		Method      string         `json:"method"`
		Color       string         `json:"color"`
		Config      map[string]any `json:"config"`
	}
	if err := decodeBody(r, &in); err != nil || strings.TrimSpace(in.Name) == "" {
		fail(w, r, apperr.BadRequest("Template name and key are required."))
		return
	}
	if in.Method == "" {
		in.Method = "kanban"
	}
	if in.Category == "" {
		in.Category = "Custom"
	}
	if in.Color == "" {
		in.Color = "#3157D5"
	}
	if in.Key == "" {
		in.Key = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(in.Name), " ", "_"))
	}
	b, _ := json.Marshal(in.Config)
	var id string
	err := s.pool.QueryRow(r.Context(), `
		INSERT INTO project_templates (organization_id, key, name, description, category, method, color, config, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id
	`, actor.OrgID, in.Key, strings.TrimSpace(in.Name), in.Description, in.Category, in.Method, in.Color, b, actor.UserID).Scan(&id)
	if err != nil {
		fail(w, r, apperr.BadRequest("Could not create template: "+err.Error()))
		return
	}
	ok(w, r, http.StatusCreated, map[string]any{"id": id, "key": in.Key, "name": in.Name})
}

// --- 4.01 Favorites, Settings & 4.12 Progress ---
func (s *Service) addFavorite(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	pid := chi.URLParam(r, "id")
	_, err := s.pool.Exec(r.Context(), `
		INSERT INTO project_favorites (organization_id, project_id, user_id) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING
	`, actor.OrgID, pid, actor.UserID)
	if err != nil {
		fail(w, r, apperr.BadRequest("Invalid project."))
		return
	}
	ok(w, r, http.StatusOK, map[string]bool{"favorited": true})
}

func (s *Service) removeFavorite(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	_, _ = s.pool.Exec(r.Context(), `DELETE FROM project_favorites WHERE organization_id=$1 AND project_id=$2 AND user_id=$3`, actor.OrgID, chi.URLParam(r, "id"), actor.UserID)
	ok(w, r, http.StatusOK, map[string]bool{"favorited": false})
}

func (s *Service) getProjectSettings(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	pid := chi.URLParam(r, "id")
	var method, blocked, tz, mtag, icon, color string
	var incArch bool
	var weights map[string]any
	err := s.pool.QueryRow(r.Context(), `
		SELECT progress_method, blocked_policy, include_archived_done, timezone, method_tag, icon, color, stage_weights
		FROM project_settings WHERE organization_id=$1 AND project_id=$2
	`, actor.OrgID, pid).Scan(&method, &blocked, &incArch, &tz, &mtag, &icon, &color, &weights)
	if err != nil {
		ok(w, r, http.StatusOK, map[string]any{
			"progressMethod": "stage_weight", "blockedPolicy": "preserve_previous",
			"includeArchivedDone": false, "timezone": "Asia/Kolkata", "methodTag": "kanban",
			"stageWeights": DefaultStageWeights,
		})
		return
	}
	ok(w, r, http.StatusOK, map[string]any{
		"progressMethod": method, "blockedPolicy": blocked, "includeArchivedDone": incArch,
		"timezone": tz, "methodTag": mtag, "icon": icon, "color": color, "stageWeights": weights,
	})
}

func (s *Service) updateProjectSettings(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	pid := chi.URLParam(r, "id")
	var in struct {
		ProgressMethod string `json:"progressMethod"`
		BlockedPolicy  string `json:"blockedPolicy"`
		Timezone       string `json:"timezone"`
		MethodTag      string `json:"methodTag"`
	}
	if err := decodeBody(r, &in); err != nil {
		fail(w, r, apperr.BadRequest("Invalid settings payload."))
		return
	}
	if in.ProgressMethod == "" {
		in.ProgressMethod = "stage_weight"
	}
	if in.BlockedPolicy == "" {
		in.BlockedPolicy = "preserve_previous"
	}
	if in.Timezone == "" {
		in.Timezone = "Asia/Kolkata"
	}
	if in.MethodTag == "" {
		in.MethodTag = "kanban"
	}
	_, err := s.pool.Exec(r.Context(), `
		INSERT INTO project_settings (organization_id, project_id, progress_method, blocked_policy, timezone, method_tag)
		VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (project_id) DO UPDATE SET
		    progress_method=EXCLUDED.progress_method,
		    blocked_policy=EXCLUDED.blocked_policy,
		    timezone=EXCLUDED.timezone,
		    method_tag=EXCLUDED.method_tag,
		    updated_at=NOW()
	`, actor.OrgID, pid, in.ProgressMethod, in.BlockedPolicy, in.Timezone, in.MethodTag)
	if err != nil {
		fail(w, r, apperr.BadRequest("Unable to update project settings: "+err.Error()))
		return
	}
	ok(w, r, http.StatusOK, map[string]string{"status": "updated"})
}

func (s *Service) getProjectProgress(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	pid := chi.URLParam(r, "id")
	method := "stage_weight"
	blocked := "preserve_previous"
	weights := DefaultStageWeights
	var rawW map[string]float64
	_ = s.pool.QueryRow(r.Context(), `
		SELECT progress_method, blocked_policy, stage_weights FROM project_settings WHERE organization_id=$1 AND project_id=$2
	`, actor.OrgID, pid).Scan(&method, &blocked, &rawW)
	if len(rawW) > 0 {
		weights = rawW
	}
	rows, err := s.pool.Query(r.Context(), `
		SELECT wi.id, st.name, st.category, wi.is_blocked,
		       EXISTS(SELECT 1 FROM work_items c WHERE c.parent_id=wi.id AND c.deleted_at IS NULL) AS is_parent,
		       COALESCE(wi.original_estimate_minutes, 0)
		FROM work_items wi
		JOIN statuses st ON st.id=wi.status_id
		WHERE wi.organization_id=$1 AND wi.project_id=$2 AND wi.deleted_at IS NULL
	`, actor.OrgID, pid)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer rows.Close()
	items := []ProgressItem{}
	for rows.Next() {
		var it ProgressItem
		if rows.Scan(&it.ID, &it.StatusName, &it.StatusCategory, &it.IsBlocked, &it.IsParent, &it.EstimateMinutes) == nil {
			items = append(items, it)
		}
	}
	res := CalculateProgress(items, method, blocked, weights)
	ok(w, r, http.StatusOK, res)
}

// --- 4.06 Sprints & 4.07 Backlog ---
func (s *Service) listSprints(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	pid := r.URL.Query().Get("projectId")
	rows, err := s.pool.Query(r.Context(), `
		SELECT sp.id, sp.project_id, p.key, sp.name, sp.goal, sp.status, sp.start_date, sp.end_date,
		       sp.planned_points, sp.completed_points,
		       (SELECT count(*) FROM sprint_items si WHERE si.sprint_id=sp.id) AS item_count
		FROM sprints sp
		JOIN projects p ON p.id=sp.project_id
		WHERE sp.organization_id=$1 AND ($2='' OR sp.project_id::text=$2)
		ORDER BY CASE sp.status WHEN 'active' THEN 0 WHEN 'planned' THEN 1 ELSE 2 END, sp.created_at DESC
	`, actor.OrgID, pid)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, projID, pkey, name, goal, status string
		var sd, ed *time.Time
		var pp, cp float64
		var cnt int
		if rows.Scan(&id, &projID, &pkey, &name, &goal, &status, &sd, &ed, &pp, &cp, &cnt) == nil {
			out = append(out, map[string]any{
				"id": id, "projectId": projID, "projectKey": pkey, "name": name, "goal": goal,
				"status": status, "startDate": sd, "endDate": ed,
				"plannedPoints": pp, "completedPoints": cp, "itemCount": cnt,
			})
		}
	}
	ok(w, r, http.StatusOK, out)
}

func (s *Service) createSprint(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	var in struct {
		ProjectID string  `json:"projectId"`
		Name      string  `json:"name"`
		Goal      string  `json:"goal"`
		StartDate *string `json:"startDate"`
		EndDate   *string `json:"endDate"`
	}
	if err := decodeBody(r, &in); err != nil || strings.TrimSpace(in.Name) == "" || uuid.Validate(in.ProjectID) != nil {
		fail(w, r, apperr.BadRequest("Valid projectId and sprint name are required."))
		return
	}
	var id string
	err := s.pool.QueryRow(r.Context(), `
		INSERT INTO sprints (organization_id, project_id, name, goal, start_date, end_date, owner_id)
		VALUES ($1,$2,$3,$4,NULLIF($5,'')::date,NULLIF($6,'')::date,$7) RETURNING id
	`, actor.OrgID, in.ProjectID, strings.TrimSpace(in.Name), in.Goal, ptrStr(in.StartDate), ptrStr(in.EndDate), actor.UserID).Scan(&id)
	if err != nil {
		fail(w, r, apperr.BadRequest("Unable to create sprint: "+err.Error()))
		return
	}
	s.emitOutbox(r.Context(), actor.OrgID, "sprint.created", "sprint", id, map[string]any{"projectId": in.ProjectID, "name": in.Name})
	ok(w, r, http.StatusCreated, map[string]any{"id": id, "name": in.Name, "status": "planned"})
}

func (s *Service) startSprint(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	sid := chi.URLParam(r, "id")
	tag, err := s.pool.Exec(r.Context(), `
		UPDATE sprints SET status='active', started_at=NOW(), version=version+1, updated_at=NOW()
		WHERE id=$1 AND organization_id=$2 AND status='planned'
	`, sid, actor.OrgID)
	if err != nil || tag.RowsAffected() == 0 {
		fail(w, r, apperr.BadRequest("Only planned sprints can be started."))
		return
	}
	s.emitOutbox(r.Context(), actor.OrgID, "sprint.started", "sprint", sid, map[string]any{"status": "active"})
	ok(w, r, http.StatusOK, map[string]string{"status": "active"})
}

func (s *Service) completeSprint(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	sid := chi.URLParam(r, "id")
	var in struct {
		MoveIncompleteToSprintID string `json:"moveIncompleteToSprintId"`
	}
	_ = decodeBody(r, &in)
	tx, err := s.pool.Begin(r.Context())
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer func() { _ = tx.Rollback(r.Context()) }()
	var donePts float64
	_ = tx.QueryRow(r.Context(), `
		SELECT COALESCE(SUM(COALESCE(wi.story_points,0)), 0)
		FROM sprint_items si JOIN work_items wi ON wi.id=si.work_item_id JOIN statuses st ON st.id=wi.status_id
		WHERE si.organization_id=$1 AND si.sprint_id=$2 AND st.category='done'
	`, actor.OrgID, sid).Scan(&donePts)
	tag, err := tx.Exec(r.Context(), `
		UPDATE sprints SET status='completed', completed_at=NOW(), completed_points=$3, version=version+1, updated_at=NOW()
		WHERE id=$1 AND organization_id=$2 AND status='active'
	`, sid, actor.OrgID, donePts)
	if err != nil || tag.RowsAffected() == 0 {
		fail(w, r, apperr.BadRequest("Only active sprints can be completed."))
		return
	}
	if in.MoveIncompleteToSprintID != "" && uuid.Validate(in.MoveIncompleteToSprintID) == nil {
		_, _ = tx.Exec(r.Context(), `
			INSERT INTO sprint_items (organization_id, sprint_id, work_item_id, rank, added_by, initial_points)
			SELECT si.organization_id, $3, si.work_item_id, si.rank, $4, wi.story_points
			FROM sprint_items si JOIN work_items wi ON wi.id=si.work_item_id JOIN statuses st ON st.id=wi.status_id
			WHERE si.organization_id=$1 AND si.sprint_id=$2 AND st.category <> 'done'
			ON CONFLICT DO NOTHING
		`, actor.OrgID, sid, in.MoveIncompleteToSprintID, actor.UserID)
	}
	if err := tx.Commit(r.Context()); err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	s.emitOutbox(r.Context(), actor.OrgID, "sprint.completed", "sprint", sid, map[string]any{"completedPoints": donePts})
	ok(w, r, http.StatusOK, map[string]any{"status": "completed", "completedPoints": donePts})
}

func (s *Service) addSprintItem(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	sid := chi.URLParam(r, "id")
	var in struct {
		WorkItemID string `json:"workItemId"`
	}
	if err := decodeBody(r, &in); err != nil || uuid.Validate(in.WorkItemID) != nil {
		fail(w, r, apperr.BadRequest("Valid workItemId required."))
		return
	}
	_, err := s.pool.Exec(r.Context(), `
		INSERT INTO sprint_items (organization_id, sprint_id, work_item_id, added_by)
		VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING
	`, actor.OrgID, sid, in.WorkItemID, actor.UserID)
	if err != nil {
		fail(w, r, apperr.BadRequest("Unable to add item to sprint: "+err.Error()))
		return
	}
	ok(w, r, http.StatusOK, map[string]string{"status": "added"})
}

func (s *Service) getBacklog(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	pid := r.URL.Query().Get("projectId")
	rows, err := s.pool.Query(r.Context(), `
		SELECT wi.id, wi.item_key, wi.summary, wi.priority, wi.is_blocked, COALESCE(wi.story_points,0),
		       wi.backlog_rank, wi.project_id, p.key, st.name, wt.name,
		       (SELECT si.sprint_id::text FROM sprint_items si WHERE si.work_item_id=wi.id LIMIT 1) AS sprint_id
		FROM work_items wi
		JOIN projects p ON p.id=wi.project_id
		JOIN statuses st ON st.id=wi.status_id
		JOIN work_types wt ON wt.id=wi.work_type_id
		WHERE wi.organization_id=$1 AND wi.deleted_at IS NULL AND ($2='' OR wi.project_id::text=$2)
		ORDER BY wi.backlog_rank ASC, wi.created_at DESC
		LIMIT 200
	`, actor.OrgID, pid)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, ikey, sum, pri, projID, pkey, stName, wtName string
		var blocked bool
		var pts, rank float64
		var sid *string
		if rows.Scan(&id, &ikey, &sum, &pri, &blocked, &pts, &rank, &projID, &pkey, &stName, &wtName, &sid) == nil {
			items = append(items, map[string]any{
				"id": id, "key": ikey, "summary": sum, "priority": pri, "isBlocked": blocked,
				"storyPoints": pts, "backlogRank": rank, "projectId": projID, "projectKey": pkey,
				"status": stName, "workType": wtName, "sprintId": sid,
			})
		}
	}
	ok(w, r, http.StatusOK, items)
}

func (s *Service) updateBacklogRank(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	id := chi.URLParam(r, "id")
	var in struct {
		Rank float64 `json:"rank"`
	}
	if err := decodeBody(r, &in); err != nil {
		fail(w, r, apperr.BadRequest("Invalid rank."))
		return
	}
	_, err := s.pool.Exec(r.Context(), `UPDATE work_items SET backlog_rank=$3, updated_at=NOW() WHERE id=$1 AND organization_id=$2`, id, actor.OrgID, in.Rank)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	ok(w, r, http.StatusOK, map[string]any{"id": id, "rank": in.Rank})
}

// --- 4.11 Milestones ---
func (s *Service) listMilestones(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	pid := r.URL.Query().Get("projectId")
	rows, err := s.pool.Query(r.Context(), `
		SELECT m.id, m.project_id, p.key, m.name, m.description, m.target_date, m.status, m.completion_criteria
		FROM milestones m JOIN projects p ON p.id=m.project_id
		WHERE m.organization_id=$1 AND ($2='' OR m.project_id::text=$2)
		ORDER BY m.target_date ASC NULLS LAST, m.created_at DESC
	`, actor.OrgID, pid)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, projID, pkey, name, desc, status, crit string
		var td *time.Time
		if rows.Scan(&id, &projID, &pkey, &name, &desc, &td, &status, &crit) == nil {
			out = append(out, map[string]any{"id": id, "projectId": projID, "projectKey": pkey, "name": name, "description": desc, "targetDate": td, "status": status, "completionCriteria": crit})
		}
	}
	ok(w, r, http.StatusOK, out)
}

func (s *Service) createMilestone(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	var in struct {
		ProjectID          string  `json:"projectId"`
		Name               string  `json:"name"`
		Description        string  `json:"description"`
		TargetDate         *string `json:"targetDate"`
		CompletionCriteria string  `json:"completionCriteria"`
	}
	if err := decodeBody(r, &in); err != nil || strings.TrimSpace(in.Name) == "" || uuid.Validate(in.ProjectID) != nil {
		fail(w, r, apperr.BadRequest("Valid projectId and milestone name required."))
		return
	}
	var id string
	err := s.pool.QueryRow(r.Context(), `
		INSERT INTO milestones (organization_id, project_id, name, description, target_date, completion_criteria, owner_id)
		VALUES ($1,$2,$3,$4,NULLIF($5,'')::date,$6,$7) RETURNING id
	`, actor.OrgID, in.ProjectID, strings.TrimSpace(in.Name), in.Description, ptrStr(in.TargetDate), in.CompletionCriteria, actor.UserID).Scan(&id)
	if err != nil {
		fail(w, r, apperr.BadRequest("Unable to create milestone: "+err.Error()))
		return
	}
	ok(w, r, http.StatusCreated, map[string]any{"id": id, "name": in.Name, "status": "planned"})
}

func (s *Service) updateMilestone(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	var in struct {
		Status string `json:"status"`
	}
	if err := decodeBody(r, &in); err != nil {
		fail(w, r, apperr.BadRequest("Invalid milestone update."))
		return
	}
	_, err := s.pool.Exec(r.Context(), `UPDATE milestones SET status=$3, version=version+1, updated_at=NOW() WHERE id=$1 AND organization_id=$2`, chi.URLParam(r, "id"), actor.OrgID, in.Status)
	if err != nil {
		fail(w, r, apperr.BadRequest("Unable to update milestone."))
		return
	}
	ok(w, r, http.StatusOK, map[string]string{"status": in.Status})
}

// --- 4.04 Custom Fields ---
func (s *Service) listCustomFields(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	rows, err := s.pool.Query(r.Context(), `
		SELECT id, project_id, field_key, name, field_type, description, options, formula_expr, is_required, display_order
		FROM custom_field_definitions
		WHERE organization_id=$1 AND archived_at IS NULL
		ORDER BY display_order ASC, name ASC
	`, actor.OrgID)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, fkey, name, ftype, desc string
		var pid, formula *string
		var opts any
		var req bool
		var order int
		if rows.Scan(&id, &pid, &fkey, &name, &ftype, &desc, &opts, &formula, &req, &order) == nil {
			out = append(out, map[string]any{"id": id, "projectId": pid, "fieldKey": fkey, "name": name, "fieldType": ftype, "description": desc, "options": opts, "formulaExpr": formula, "isRequired": req, "displayOrder": order})
		}
	}
	ok(w, r, http.StatusOK, out)
}

func (s *Service) createCustomField(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	var in struct {
		FieldKey    string   `json:"fieldKey"`
		Name        string   `json:"name"`
		FieldType   string   `json:"fieldType"`
		Description string   `json:"description"`
		Options     []string `json:"options"`
		FormulaExpr string   `json:"formulaExpr"`
		IsRequired  bool     `json:"isRequired"`
	}
	if err := decodeBody(r, &in); err != nil || strings.TrimSpace(in.Name) == "" {
		fail(w, r, apperr.BadRequest("Field name and type are required."))
		return
	}
	if in.FieldKey == "" {
		in.FieldKey = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(in.Name), " ", "_"))
	}
	if in.FieldType == "formula" {
		if _, err := EvalFormula(in.FormulaExpr, map[string]float64{"estimate": 10, "spent": 5, "points": 3}); err != nil {
			fail(w, r, apperr.BadRequest("Invalid formula: "+err.Error()))
			return
		}
	}
	optB, _ := json.Marshal(in.Options)
	var id string
	err := s.pool.QueryRow(r.Context(), `
		INSERT INTO custom_field_definitions (organization_id, field_key, name, field_type, description, options, formula_expr, is_required, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,NULLIF($7,''),$8,$9) RETURNING id
	`, actor.OrgID, in.FieldKey, strings.TrimSpace(in.Name), in.FieldType, in.Description, optB, in.FormulaExpr, in.IsRequired, actor.UserID).Scan(&id)
	if err != nil {
		fail(w, r, apperr.BadRequest("Unable to create custom field: "+err.Error()))
		return
	}
	ok(w, r, http.StatusCreated, map[string]any{"id": id, "fieldKey": in.FieldKey, "name": in.Name})
}

// --- 4.25 Work Item Custom Field Values ---
func (s *Service) listWorkItemCustomFields(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	id := chi.URLParam(r, "workItemId")
	rows, err := s.pool.Query(r.Context(), `
		SELECT cfv.id, cf.field_key, cf.name, cf.field_type, cfv.string_value, cfv.number_value, cfv.boolean_value, cfv.json_value
		FROM work_item_custom_fields cfv
		JOIN custom_field_definitions cf ON cf.id=cfv.custom_field_id
		WHERE cfv.organization_id=$1 AND cfv.work_item_id=$2
		ORDER BY cf.display_order ASC, cf.name ASC
	`, actor.OrgID, id)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, fkey, name, ftype, sval, nval, bval, jval string
		if rows.Scan(&id, &fkey, &name, &ftype, &sval, &nval, &bval, &jval) == nil {
			var val any
			switch ftype {
			case "string":
				val = sval
			case "number":
				val = nval
			case "boolean":
				val = bval
			case "json":
				val = jval
			default:
				val = map[string]any{}
			}
			out = append(out, map[string]any{"id": id, "fieldKey": fkey, "name": name, "fieldType": ftype, "value": val})
		}
	}
	ok(w, r, http.StatusOK, out)
}

func (s *Service) upsertWorkItemCustomField(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	id := chi.URLParam(r, "workItemId")
	var in struct {
		FieldKey   string `json:"fieldKey"`
		FieldType  string `json:"fieldType"`
		StringValue string `json:"stringValue,omitempty"`
		NumberValue float64 `json:"numberValue,omitempty"`
		BooleanValue bool    `json:"booleanValue,omitempty"`
		JSONValue  string `json:"jsonValue,omitempty"`
	}
	if err := decodeBody(r, &in); err != nil {
		fail(w, r, apperr.BadRequest("Invalid payload."))
		return
	}
	// Find the custom field definition
	var cfID string
	err := s.pool.QueryRow(r.Context(), `SELECT id FROM custom_field_definitions WHERE field_key=$1 AND organization_id=$2`, in.FieldKey, actor.OrgID).Scan(&cfID)
	if err != nil {
		fail(w, r, apperr.BadRequest("Custom field not found."))
		return
	}
	// Upsert the custom field value
	tag, err := s.pool.Exec(r.Context(), `
		INSERT INTO work_item_custom_fields (organization_id, work_item_id, custom_field_id, string_value, number_value, boolean_value, json_value)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (organization_id, work_item_id, custom_field_id) DO UPDATE SET
			string_value=EXCLUDED.string_value,
			number_value=EXCLUDED.number_value,
			boolean_value=EXCLUDED.boolean_value,
			json_value=EXCLUDED.json_value,
			updated_at=NOW()
	`, actor.OrgID, id, cfID, in.StringValue, in.NumberValue, in.BooleanValue, in.JSONValue)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	ok(w, r, http.StatusOK, map[string]string{"status": "updated"})
}

func (s *Service) deleteWorkItemCustomField(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	id := chi.URLParam(r, "workItemId")
	cfID := chi.URLParam(r, "fieldId")
	_, _ = s.pool.Exec(r.Context(), `DELETE FROM work_item_custom_fields WHERE organization_id=$1 AND work_item_id=$2 AND custom_field_id=$3`, actor.OrgID, id, cfID)
	ok(w, r, http.StatusOK, map[string]string{"status": "deleted"})
}

// --- 4.09 Dependencies ---
func (s *Service) listLinks(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	id := chi.URLParam(r, "id")
	rows, err := s.pool.Query(r.Context(), `
		SELECT l.id, l.source_work_item_id, s.item_key, l.target_work_item_id, t.item_key, t.summary, l.link_type
		FROM work_item_links l
		JOIN work_items s ON s.id=l.source_work_item_id
		JOIN work_items t ON t.id=l.target_work_item_id
		WHERE l.organization_id=$1 AND (l.source_work_item_id=$2 OR l.target_work_item_id=$2)
		ORDER BY l.created_at DESC
	`, actor.OrgID, id)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var lid, sid, skey, tid, tkey, tsum, ltype string
		if rows.Scan(&lid, &sid, &skey, &tid, &tkey, &tsum, &ltype) == nil {
			out = append(out, map[string]any{"id": lid, "sourceId": sid, "sourceKey": skey, "targetId": tid, "targetKey": tkey, "targetSummary": tsum, "linkType": ltype})
		}
	}
	ok(w, r, http.StatusOK, out)
}

func (s *Service) createLink(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	src := chi.URLParam(r, "id")
	var in struct {
		TargetID string `json:"targetId"`
		LinkType string `json:"linkType"`
	}
	if err := decodeBody(r, &in); err != nil || uuid.Validate(in.TargetID) != nil || src == in.TargetID {
		fail(w, r, apperr.BadRequest("Valid distinct targetId required."))
		return
	}
	if in.LinkType == "" {
		in.LinkType = "blocks"
	}
	if in.LinkType == "blocks" || in.LinkType == "depends_on" {
		var cycle bool
		_ = s.pool.QueryRow(r.Context(), `
			WITH RECURSIVE reach AS (
				SELECT target_work_item_id AS id, 1 AS depth FROM work_item_links
				WHERE organization_id=$1 AND source_work_item_id=$2 AND link_type=$4
				UNION ALL
				SELECT l.target_work_item_id, r.depth+1 FROM work_item_links l
				JOIN reach r ON l.source_work_item_id=r.id
				WHERE l.organization_id=$1 AND l.link_type=$4 AND r.depth < 16
			)
			SELECT EXISTS(SELECT 1 FROM reach WHERE id=$3)
		`, actor.OrgID, in.TargetID, src, in.LinkType).Scan(&cycle)
		if cycle {
			fail(w, r, apperr.Conflict("DEPENDENCY_CYCLE", "This link would create a circular dependency.", nil))
			return
		}
	}
	var lid string
	err := s.pool.QueryRow(r.Context(), `
		INSERT INTO work_item_links (organization_id, source_work_item_id, target_work_item_id, link_type, created_by)
		VALUES ($1,$2,$3,$4,$5) RETURNING id
	`, actor.OrgID, src, in.TargetID, in.LinkType, actor.UserID).Scan(&lid)
	if err != nil {
		fail(w, r, apperr.BadRequest("Unable to create link: "+err.Error()))
		return
	}
	s.emitOutbox(r.Context(), actor.OrgID, "dependency.created", "work_item", src, map[string]any{"linkId": lid, "targetId": in.TargetID, "linkType": in.LinkType})
	ok(w, r, http.StatusCreated, map[string]any{"id": lid})
}

func (s *Service) deleteLink(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	_, _ = s.pool.Exec(r.Context(), `DELETE FROM work_item_links WHERE id=$1 AND organization_id=$2`, chi.URLParam(r, "linkId"), actor.OrgID)
	ok(w, r, http.StatusOK, map[string]string{"status": "deleted"})
}

// --- 4.18 Time Tracking & Timers ---
func (s *Service) listWorkLogs(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	rows, err := s.pool.Query(r.Context(), `
		SELECT wl.id, wl.work_item_id, wi.item_key, wi.summary, wl.user_id, u.display_name,
		       wl.duration_minutes, wl.work_date, wl.description, wl.is_billable, wl.created_at
		FROM work_logs wl
		JOIN work_items wi ON wi.id=wl.work_item_id
		JOIN users u ON u.id=wl.user_id
		WHERE wl.organization_id=$1 AND wl.deleted_at IS NULL
		  AND (wl.user_id=$2 OR $3)
		ORDER BY wl.work_date DESC, wl.created_at DESC
		LIMIT 100
	`, actor.OrgID, actor.UserID, actor.HasCapability("time_log.read_all") || actor.RoleKey == "owner" || actor.RoleKey == "admin" || actor.RoleKey == "project_manager")
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, wid, wkey, wsum, uid, uname, desc string
		var mins int
		var wdate, cat time.Time
		var bill bool
		if rows.Scan(&id, &wid, &wkey, &wsum, &uid, &uname, &mins, &wdate, &desc, &bill, &cat) == nil {
			out = append(out, map[string]any{"id": id, "workItemId": wid, "itemKey": wkey, "summary": wsum, "userId": uid, "userName": uname, "durationMinutes": mins, "workDate": wdate, "description": desc, "isBillable": bill, "createdAt": cat})
		}
	}
	ok(w, r, http.StatusOK, out)
}

func (s *Service) createWorkLog(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	var in struct {
		WorkItemID      string `json:"workItemId"`
		DurationMinutes int    `json:"durationMinutes"`
		Description     string `json:"description"`
		WorkDate        string `json:"workDate"`
	}
	if err := decodeBody(r, &in); err != nil || uuid.Validate(in.WorkItemID) != nil || in.DurationMinutes < 1 || in.DurationMinutes > 1440 {
		fail(w, r, apperr.BadRequest("Valid workItemId and durationMinutes (1..1440) required."))
		return
	}
	var pid string
	if err := s.pool.QueryRow(r.Context(), `SELECT project_id FROM work_items WHERE id=$1 AND organization_id=$2`, in.WorkItemID, actor.OrgID).Scan(&pid); err != nil {
		fail(w, r, apperr.NotFound("Work item not found."))
		return
	}
	var id string
	err := s.pool.QueryRow(r.Context(), `
		INSERT INTO work_logs (organization_id, project_id, work_item_id, user_id, duration_minutes, work_date, description)
		VALUES ($1,$2,$3,$4,$5,COALESCE(NULLIF($6,'')::date, CURRENT_DATE),$7) RETURNING id
	`, actor.OrgID, pid, in.WorkItemID, actor.UserID, in.DurationMinutes, in.WorkDate, in.Description).Scan(&id)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	_, _ = s.pool.Exec(r.Context(), `UPDATE work_items SET time_spent_minutes = COALESCE(time_spent_minutes,0) + $3, updated_at=NOW() WHERE id=$1 AND organization_id=$2`, in.WorkItemID, actor.OrgID, in.DurationMinutes)
	ok(w, r, http.StatusCreated, map[string]any{"id": id, "durationMinutes": in.DurationMinutes})
}

func (s *Service) getActiveTimer(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	var id, wid, wkey, wsum, desc string
	var started time.Time
	var acc int
	err := s.pool.QueryRow(r.Context(), `
		SELECT t.id, t.work_item_id, wi.item_key, wi.summary, t.started_at, t.accumulated_seconds, t.description
		FROM active_timers t JOIN work_items wi ON wi.id=t.work_item_id
		WHERE t.organization_id=$1 AND t.user_id=$2
	`, actor.OrgID, actor.UserID).Scan(&id, &wid, &wkey, &wsum, &started, &acc, &desc)
	if err != nil {
		ok(w, r, http.StatusOK, nil)
		return
	}
	elapsed := acc + int(time.Since(started).Seconds())
	ok(w, r, http.StatusOK, map[string]any{"id": id, "workItemId": wid, "itemKey": wkey, "summary": wsum, "startedAt": started, "elapsedSeconds": elapsed, "description": desc})
}

func (s *Service) startTimer(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	var in struct {
		WorkItemID  string `json:"workItemId"`
		Description string `json:"description"`
	}
	if err := decodeBody(r, &in); err != nil || uuid.Validate(in.WorkItemID) != nil {
		fail(w, r, apperr.BadRequest("Valid workItemId required."))
		return
	}
	var id string
	err := s.pool.QueryRow(r.Context(), `
		INSERT INTO active_timers (organization_id, work_item_id, user_id, started_at, description)
		VALUES ($1,$2,$3,NOW(),$4)
		ON CONFLICT (organization_id, user_id) DO UPDATE SET work_item_id=EXCLUDED.work_item_id, started_at=NOW(), paused_at=NULL, accumulated_seconds=0, description=EXCLUDED.description
		RETURNING id
	`, actor.OrgID, in.WorkItemID, actor.UserID, in.Description).Scan(&id)
	if err != nil {
		fail(w, r, apperr.BadRequest("Unable to start timer: "+err.Error()))
		return
	}
	ok(w, r, http.StatusOK, map[string]any{"id": id, "workItemId": in.WorkItemID, "status": "running"})
}

func (s *Service) stopTimer(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	var wid, desc string
	var started time.Time
	var acc int
	err := s.pool.QueryRow(r.Context(), `
		DELETE FROM active_timers WHERE organization_id=$1 AND user_id=$2
		RETURNING work_item_id, started_at, accumulated_seconds, description
	`, actor.OrgID, actor.UserID).Scan(&wid, &started, &acc, &desc)
	if err != nil {
		fail(w, r, apperr.NotFound("No active timer found."))
		return
	}
	mins := (acc + int(time.Since(started).Seconds())) / 60
	if mins < 1 {
		mins = 1
	}
	if mins > 1440 {
		mins = 1440
	}
	var pid string
	_ = s.pool.QueryRow(r.Context(), `SELECT project_id FROM work_items WHERE id=$1 AND organization_id=$2`, wid, actor.OrgID).Scan(&pid)
	var logID string
	_ = s.pool.QueryRow(r.Context(), `
		INSERT INTO work_logs (organization_id, project_id, work_item_id, user_id, started_at, ended_at, duration_minutes, description)
		VALUES ($1,$2,$3,$4,$5,NOW(),$6,$7) RETURNING id
	`, actor.OrgID, pid, wid, actor.UserID, started, mins, desc).Scan(&logID)
	_, _ = s.pool.Exec(r.Context(), `UPDATE work_items SET time_spent_minutes = COALESCE(time_spent_minutes,0) + $3 WHERE id=$1 AND organization_id=$2`, wid, actor.OrgID, mins)
	ok(w, r, http.StatusOK, map[string]any{"workLogId": logID, "durationMinutes": mins})
}

// --- 4.16 Saved Views ---
func (s *Service) listSavedViews(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	rows, err := s.pool.Query(r.Context(), `
		SELECT id, name, description, view_type, visibility, filters, is_favorite
		FROM saved_views
		WHERE organization_id=$1 AND deleted_at IS NULL AND (owner_user_id=$2 OR visibility IN ('project','organization') OR is_shared=TRUE)
		ORDER BY is_favorite DESC, name ASC
	`, actor.OrgID, actor.UserID)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, name, desc, vt, vis string
		var cfg any
		var fav bool
		if rows.Scan(&id, &name, &desc, &vt, &vis, &cfg, &fav) == nil {
			out = append(out, map[string]any{"id": id, "name": name, "description": desc, "viewType": vt, "visibility": vis, "config": cfg, "isFavorite": fav})
		}
	}
	ok(w, r, http.StatusOK, out)
}

func (s *Service) createSavedView(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	var in struct {
		Name        string         `json:"name"`
		Description string         `json:"description"`
		ViewType    string         `json:"viewType"`
		Visibility  string         `json:"visibility"`
		Config      map[string]any `json:"config"`
	}
	if err := decodeBody(r, &in); err != nil || strings.TrimSpace(in.Name) == "" {
		fail(w, r, apperr.BadRequest("View name required."))
		return
	}
	if in.ViewType == "" {
		in.ViewType = "table"
	}
	if in.Visibility == "" {
		in.Visibility = "personal"
	}
	scope := "work_items"
	if in.ViewType == "board" {
		scope = "boards"
	}
	b, _ := json.Marshal(in.Config)
	var id string
	err := s.pool.QueryRow(r.Context(), `
		INSERT INTO saved_views (organization_id, owner_user_id, scope, name, description, view_type, visibility, filters, is_shared)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id
	`, actor.OrgID, actor.UserID, scope, strings.TrimSpace(in.Name), in.Description, in.ViewType, in.Visibility, b, in.Visibility != "personal").Scan(&id)
	if err != nil {
		fail(w, r, apperr.BadRequest("Unable to save view: "+err.Error()))
		return
	}
	ok(w, r, http.StatusCreated, map[string]any{"id": id, "name": in.Name})
}

func (s *Service) deleteSavedView(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	_, _ = s.pool.Exec(r.Context(), `UPDATE saved_views SET deleted_at=NOW() WHERE id=$1 AND organization_id=$2 AND owner_user_id=$3`, chi.URLParam(r, "id"), actor.OrgID, actor.UserID)
	ok(w, r, http.StatusOK, map[string]string{"status": "deleted"})
}

// --- 4.14 Attachments ---
func (s *Service) listAttachments(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	rows, err := s.pool.Query(r.Context(), `
		SELECT id, original_name, mime_type, size_bytes, is_local_only, version_number, created_at
		FROM attachments WHERE organization_id=$1 AND work_item_id=$2 AND deleted_at IS NULL
		ORDER BY created_at DESC
	`, actor.OrgID, chi.URLParam(r, "id"))
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, name, mime string
		var sz int64
		var local bool
		var ver int
		var cat time.Time
		if rows.Scan(&id, &name, &mime, &sz, &local, &ver, &cat) == nil {
			out = append(out, map[string]any{"id": id, "name": name, "mimeType": mime, "sizeBytes": sz, "isLocalOnly": local, "version": ver, "createdAt": cat})
		}
	}
	ok(w, r, http.StatusOK, out)
}

func (s *Service) createAttachment(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	wid := chi.URLParam(r, "id")
	var in struct {
		Name        string `json:"name"`
		MimeType    string `json:"mimeType"`
		SizeBytes   int64  `json:"sizeBytes"`
		IsLocalOnly bool   `json:"isLocalOnly"`
	}
	if err := decodeBody(r, &in); err != nil || strings.TrimSpace(in.Name) == "" {
		fail(w, r, apperr.BadRequest("Attachment name required."))
		return
	}
	// Reject executable MIME types
	low := strings.ToLower(in.MimeType)
	if strings.Contains(low, "executable") || strings.Contains(low, "x-msdownload") || strings.Contains(low, "x-sh") {
		fail(w, r, apperr.BadRequest("Executable files are blocked by security policy."))
		return
	}
	var pid string
	if err := s.pool.QueryRow(r.Context(), `SELECT project_id FROM work_items WHERE id=$1 AND organization_id=$2`, wid, actor.OrgID).Scan(&pid); err != nil {
		fail(w, r, apperr.NotFound("Work item not found."))
		return
	}
	key := "org/" + actor.OrgID + "/" + uuid.NewString()
	var id string
	err := s.pool.QueryRow(r.Context(), `
		INSERT INTO attachments (organization_id, project_id, work_item_id, uploaded_by, original_name, storage_key, mime_type, size_bytes, is_local_only)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id
	`, actor.OrgID, pid, wid, actor.UserID, in.Name, key, in.MimeType, in.SizeBytes, in.IsLocalOnly).Scan(&id)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	ok(w, r, http.StatusCreated, map[string]any{"id": id, "name": in.Name, "isLocalOnly": in.IsLocalOnly})
}

// --- 4.08 Workflow Drafts ---
func (s *Service) listWorkflowDrafts(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	rows, err := s.pool.Query(r.Context(), `
		SELECT id, name, description, status, version, graph_json, validation_errors, published_at, updated_at
		FROM workflow_drafts WHERE organization_id=$1 ORDER BY updated_at DESC
	`, actor.OrgID)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, name, desc, status string
		var ver int
		var g, ve any
		var pub *time.Time
		var upd time.Time
		if rows.Scan(&id, &name, &desc, &status, &ver, &g, &ve, &pub, &upd) == nil {
			out = append(out, map[string]any{"id": id, "name": name, "description": desc, "status": status, "version": ver, "graph": g, "validationErrors": ve, "publishedAt": pub, "updatedAt": upd})
		}
	}
	ok(w, r, http.StatusOK, out)
}

func (s *Service) saveWorkflowDraft(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	var in struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Nodes       []WorkflowNode `json:"nodes"`
		Edges       []WorkflowEdge `json:"edges"`
	}
	if err := decodeBody(r, &in); err != nil || strings.TrimSpace(in.Name) == "" {
		fail(w, r, apperr.BadRequest("Workflow name required."))
		return
	}
	verrs := ValidateWorkflowGraph(in.Nodes, in.Edges)
	gb, _ := json.Marshal(map[string]any{"nodes": in.Nodes, "edges": in.Edges})
	vb, _ := json.Marshal(verrs)
	var id string
	err := s.pool.QueryRow(r.Context(), `
		INSERT INTO workflow_drafts (organization_id, name, description, graph_json, validation_errors, updated_by)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id
	`, actor.OrgID, strings.TrimSpace(in.Name), in.Description, gb, vb, actor.UserID).Scan(&id)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	ok(w, r, http.StatusCreated, map[string]any{"id": id, "validationErrors": verrs})
}

func (s *Service) publishWorkflowDraft(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	id := chi.URLParam(r, "id")
	var raw []byte
	if err := s.pool.QueryRow(r.Context(), `SELECT graph_json FROM workflow_drafts WHERE id=$1 AND organization_id=$2`, id, actor.OrgID).Scan(&raw); err != nil {
		fail(w, r, apperr.NotFound("Workflow draft not found."))
		return
	}
	var g struct {
		Nodes []WorkflowNode `json:"nodes"`
		Edges []WorkflowEdge `json:"edges"`
	}
	_ = json.Unmarshal(raw, &g)
	if verrs := ValidateWorkflowGraph(g.Nodes, g.Edges); len(verrs) > 0 {
		fail(w, r, apperr.Conflict("WORKFLOW_INVALID", "Workflow validation failed: "+strings.Join(verrs, " "), nil))
		return
	}
	_, _ = s.pool.Exec(r.Context(), `UPDATE workflow_drafts SET status='published', published_at=NOW(), version=version+1 WHERE id=$1 AND organization_id=$2`, id, actor.OrgID)
	s.emitOutbox(r.Context(), actor.OrgID, "workflow.published", "workflow", id, map[string]any{"status": "published"})
	ok(w, r, http.StatusOK, map[string]string{"status": "published"})
}

// --- 4.17 Bulk Operations (All Supported Operations + Idempotency + Export) ---
func (s *Service) createBulkJob(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	var in struct {
		Operation      string   `json:"operation"`
		WorkItemIDs    []string `json:"workItemIds"`
		Priority       string   `json:"priority"`
		AssigneeID     string   `json:"assigneeId"`
		StatusName     string   `json:"statusName"`
		SprintID       string   `json:"sprintId"`
		MilestoneID    string   `json:"milestoneId"`
		DueDate        string   `json:"dueDate"`
		TargetProjID   string   `json:"targetProjectId"`
		LabelName      string   `json:"labelName"`
		IdempotencyKey string   `json:"idempotencyKey"`
	}
	if err := decodeBody(r, &in); err != nil || len(in.WorkItemIDs) == 0 {
		fail(w, r, apperr.BadRequest("Operation and workItemIds required."))
		return
	}
	var jobID string
	_ = s.pool.QueryRow(r.Context(), `
		INSERT INTO bulk_jobs (organization_id, actor_id, operation, idempotency_key, status, total_items)
		VALUES ($1,$2,$3,NULLIF($4,''),'running',$5)
		ON CONFLICT (organization_id, idempotency_key) DO UPDATE SET status=bulk_jobs.status
		RETURNING id
	`, actor.OrgID, actor.UserID, in.Operation, in.IdempotencyKey, len(in.WorkItemIDs)).Scan(&jobID)

	okCnt, failCnt := 0, 0
	exportRows := []map[string]any{}
	for _, wid := range in.WorkItemIDs {
		if uuid.Validate(wid) != nil {
			failCnt++
			_, _ = s.pool.Exec(r.Context(), `INSERT INTO bulk_job_items (organization_id, job_id, work_item_id, status, error_message) VALUES ($1,$2,$3,'failed','invalid UUID')`, actor.OrgID, jobID, uuid.Nil)
			continue
		}
		var err error
		var rows int64
		switch in.Operation {
		case "set_priority":
			tag, e := s.pool.Exec(r.Context(), `UPDATE work_items SET priority=$3, version=version+1, updated_at=NOW() WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, wid, actor.OrgID, in.Priority)
			err, rows = e, tag.RowsAffected()
		case "assign":
			tag, e := s.pool.Exec(r.Context(), `UPDATE work_items SET primary_owner_id=NULLIF($3,'')::uuid, version=version+1, updated_at=NOW() WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, wid, actor.OrgID, in.AssigneeID)
			err, rows = e, tag.RowsAffected()
		case "set_status":
			tag, e := s.pool.Exec(r.Context(), `UPDATE work_items SET status_id=(SELECT id FROM statuses WHERE organization_id=$2 AND lower(name)=lower($3) LIMIT 1), version=version+1, updated_at=NOW() WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, wid, actor.OrgID, in.StatusName)
			err, rows = e, tag.RowsAffected()
		case "set_due_date":
			tag, e := s.pool.Exec(r.Context(), `UPDATE work_items SET due_date=NULLIF($3,'')::date, version=version+1, updated_at=NOW() WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, wid, actor.OrgID, in.DueDate)
			err, rows = e, tag.RowsAffected()
		case "assign_sprint":
			if uuid.Validate(in.SprintID) == nil {
				tag, e := s.pool.Exec(r.Context(), `INSERT INTO sprint_items (organization_id, sprint_id, work_item_id, added_by) VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING`, actor.OrgID, in.SprintID, wid, actor.UserID)
				err, rows = e, tag.RowsAffected()
				if err == nil && rows == 0 {
					rows = 1 // already assigned
				}
			}
		case "assign_milestone":
			tag, e := s.pool.Exec(r.Context(), `UPDATE work_items SET milestone_id=NULLIF($3,'')::uuid, version=version+1, updated_at=NOW() WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, wid, actor.OrgID, in.MilestoneID)
			err, rows = e, tag.RowsAffected()
		case "move_project":
			tag, e := s.pool.Exec(r.Context(), `UPDATE work_items SET project_id=$3::uuid, version=version+1, updated_at=NOW() WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, wid, actor.OrgID, in.TargetProjID)
			err, rows = e, tag.RowsAffected()
		case "archive", "trash":
			tag, e := s.pool.Exec(r.Context(), `UPDATE work_items SET deleted_at=NOW(), deleted_by=$3 WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, wid, actor.OrgID, actor.UserID)
			err, rows = e, tag.RowsAffected()
		case "restore":
			tag, e := s.pool.Exec(r.Context(), `UPDATE work_items SET deleted_at=NULL, deleted_by=NULL, updated_at=NOW() WHERE id=$1 AND organization_id=$2`, wid, actor.OrgID)
			err, rows = e, tag.RowsAffected()
		case "add_label":
			var lid string
			_ = s.pool.QueryRow(r.Context(), `INSERT INTO labels (organization_id, name) VALUES ($1,$2) ON CONFLICT (organization_id, name) DO UPDATE SET name=EXCLUDED.name RETURNING id`, actor.OrgID, strings.TrimSpace(in.LabelName)).Scan(&lid)
			if lid != "" {
				_, err = s.pool.Exec(r.Context(), `INSERT INTO work_item_labels (organization_id, work_item_id, label_id) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, actor.OrgID, wid, lid)
				rows = 1
			}
		case "export":
			var ik, sum, pri, st string
			if e := s.pool.QueryRow(r.Context(), `SELECT wi.item_key, wi.summary, wi.priority, st.name FROM work_items wi JOIN statuses st ON st.id=wi.status_id WHERE wi.id=$1 AND wi.organization_id=$2`, wid, actor.OrgID).Scan(&ik, &sum, &pri, &st); e == nil {
				exportRows = append(exportRows, map[string]any{"key": ik, "summary": sum, "priority": pri, "status": st})
				rows = 1
			} else {
				err = e
			}
		default:
			rows = 0
		}
		if err != nil || rows == 0 {
			failCnt++
			msg := "not found or ineligible"
			if err != nil {
				msg = err.Error()
			}
			_, _ = s.pool.Exec(r.Context(), `INSERT INTO bulk_job_items (organization_id, job_id, work_item_id, status, error_message) VALUES ($1,$2,$3,'failed',$4)`, actor.OrgID, jobID, wid, msg)
			continue
		}
		okCnt++
		_, _ = s.pool.Exec(r.Context(), `INSERT INTO bulk_job_items (organization_id, job_id, work_item_id, status) VALUES ($1,$2,$3,'succeeded')`, actor.OrgID, jobID, wid)
	}
	st := "completed"
	if failCnt > 0 && okCnt > 0 {
		st = "partial"
	} else if failCnt > 0 {
		st = "failed"
	}
	_, _ = s.pool.Exec(r.Context(), `UPDATE bulk_jobs SET status=$2, succeeded_items=$3, failed_items=$4, completed_at=NOW() WHERE id=$1`, jobID, st, okCnt, failCnt)
	s.emitOutbox(r.Context(), actor.OrgID, "bulk_job.completed", "bulk_job", jobID, map[string]any{"operation": in.Operation, "succeeded": okCnt, "failed": failCnt})
	resp := map[string]any{"jobId": jobID, "status": st, "succeeded": okCnt, "failed": failCnt}
	if len(exportRows) > 0 {
		resp["exportRows"] = exportRows
	}
	ok(w, r, http.StatusOK, resp)
}

func (s *Service) getBulkJob(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	var id, op, st string
	var tot, suc, fl int
	if err := s.pool.QueryRow(r.Context(), `SELECT id, operation, status, total_items, succeeded_items, failed_items FROM bulk_jobs WHERE id=$1 AND organization_id=$2`, chi.URLParam(r, "id"), actor.OrgID).Scan(&id, &op, &st, &tot, &suc, &fl); err != nil {
		fail(w, r, apperr.NotFound("Bulk job not found."))
		return
	}
	ok(w, r, http.StatusOK, map[string]any{"id": id, "operation": op, "status": st, "total": tot, "succeeded": suc, "failed": fl})
}

// --- 4.21 Trash & Restore ---
func (s *Service) listTrash(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	rows, err := s.pool.Query(r.Context(), `
		SELECT id, entity_type, entity_id, entity_key, title, original_location, deleted_at, retention_until
		FROM trash_entries WHERE organization_id=$1 AND restored_at IS NULL
		ORDER BY deleted_at DESC
	`, actor.OrgID)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, et, eid, ekey, title, loc string
		var da, ru time.Time
		if rows.Scan(&id, &et, &eid, &ekey, &title, &loc, &da, &ru) == nil {
			out = append(out, map[string]any{"id": id, "entityType": et, "entityId": eid, "entityKey": ekey, "title": title, "originalLocation": loc, "deletedAt": da, "retentionUntil": ru})
		}
	}
	ok(w, r, http.StatusOK, out)
}

func (s *Service) trashWorkItem(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	wid := chi.URLParam(r, "id")
	var ikey, sum, pkey string
	if err := s.pool.QueryRow(r.Context(), `
		SELECT wi.item_key, wi.summary, p.key FROM work_items wi JOIN projects p ON p.id=wi.project_id
		WHERE wi.id=$1 AND wi.organization_id=$2 AND wi.deleted_at IS NULL
	`, wid, actor.OrgID).Scan(&ikey, &sum, &pkey); err != nil {
		fail(w, r, apperr.NotFound("Active work item not found."))
		return
	}
	_, _ = s.pool.Exec(r.Context(), `UPDATE work_items SET deleted_at=NOW(), deleted_by=$3 WHERE id=$1 AND organization_id=$2`, wid, actor.OrgID, actor.UserID)
	var tid string
	_ = s.pool.QueryRow(r.Context(), `
		INSERT INTO trash_entries (organization_id, entity_type, entity_id, entity_key, title, original_location, deleted_by)
		VALUES ($1,'work_item',$2,$3,$4,$5,$6) RETURNING id
	`, actor.OrgID, wid, ikey, sum, pkey, actor.UserID).Scan(&tid)
	s.emitOutbox(r.Context(), actor.OrgID, "work_item.trashed", "work_item", wid, map[string]any{"trashId": tid, "itemKey": ikey})
	ok(w, r, http.StatusOK, map[string]any{"trashId": tid, "itemKey": ikey, "status": "trashed"})
}

func (s *Service) restoreTrashItem(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	tid := chi.URLParam(r, "id")
	var et, eid, ekey string
	if err := s.pool.QueryRow(r.Context(), `
		SELECT entity_type, entity_id, entity_key FROM trash_entries
		WHERE id=$1 AND organization_id=$2 AND restored_at IS NULL
	`, tid, actor.OrgID).Scan(&et, &eid, &ekey); err != nil {
		fail(w, r, apperr.NotFound("Trash entry not found."))
		return
	}
	if et == "work_item" {
		_, _ = s.pool.Exec(r.Context(), `UPDATE work_items SET deleted_at=NULL, deleted_by=NULL, updated_at=NOW() WHERE id=$1 AND organization_id=$2`, eid, actor.OrgID)
	}
	_, _ = s.pool.Exec(r.Context(), `UPDATE trash_entries SET restored_at=NOW(), restored_by=$3 WHERE id=$1 AND organization_id=$2`, tid, actor.OrgID, actor.UserID)
	s.emitOutbox(r.Context(), actor.OrgID, "work_item.restored", "work_item", eid, map[string]any{"itemKey": ekey})
	ok(w, r, http.StatusOK, map[string]any{"entityType": et, "entityId": eid, "entityKey": ekey, "status": "restored"})
}

func ptrStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
