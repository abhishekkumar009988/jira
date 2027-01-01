package phase4

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	apperr "github.com/projectos/api/internal/errors"
)

// RegisterExtraRoutes mounts the extended Phase 4 endpoints under the authenticated /api/v1 router.
func (s *Service) RegisterExtraRoutes(r chi.Router) {
	// 4.01 Project duplicate configuration
	r.Post("/projects/{id}/duplicate", s.duplicateProject)

	// 4.02 Template archive / duplicate (blocks modifying system templates)
	r.Post("/project-templates/{id}/archive", s.archiveTemplate)
	r.Post("/project-templates/{id}/duplicate", s.duplicateTemplate)

	// 4.06 Sprint cancel & metrics (burndown/velocity summary)
	r.Post("/sprints/{id}/cancel", s.cancelSprint)
	r.Get("/sprints/{id}/metrics", s.getSprintMetrics)

	// 4.09 Dependency graph (nodes + edges)
	r.Get("/dependencies", s.getDependencyGraph)

	// 4.10 Timeline / Calendar
	r.Get("/timeline", s.getTimeline)

	// 4.13 Comment reactions & pin/resolve
	r.Post("/comments/{id}/reactions", s.toggleCommentReaction)
	r.Patch("/comments/{id}", s.updateCommentMeta)

	// 4.15 Structured search query
	r.Get("/search/query", s.structuredSearch)

	// 4.18 Timer pause / resume
	r.Post("/timers/pause", s.pauseTimer)
	r.Post("/timers/resume", s.resumeTimer)

	// 4.19 Reminders
	r.Get("/reminders", s.listReminders)
	r.Post("/reminders", s.createReminder)
	r.Delete("/reminders/{id}", s.deleteReminder)
}

func (s *Service) duplicateProject(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	srcID := chi.URLParam(r, "id")
	var in struct {
		Key  string `json:"key"`
		Name string `json:"name"`
	}
	if err := decodeBody(r, &in); err != nil || strings.TrimSpace(in.Key) == "" || strings.TrimSpace(in.Name) == "" {
		fail(w, r, apperr.BadRequest("New unique key and name are required."))
		return
	}
	newKey := strings.ToUpper(strings.TrimSpace(in.Key))
	var wfID, cat, tpl, pri, vis string
	if err := s.pool.QueryRow(r.Context(), `
		SELECT workflow_id, category, template, priority, visibility
		FROM projects WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL
	`, srcID, actor.OrgID).Scan(&wfID, &cat, &tpl, &pri, &vis); err != nil {
		fail(w, r, apperr.NotFound("Source project not found."))
		return
	}
	// Explicitly excludes tasks, comments, audit logs, and sensitive records.
	var newID string
	err := s.pool.QueryRow(r.Context(), `
		INSERT INTO projects (organization_id, workflow_id, key, name, description, category, template, status, priority, visibility, created_by)
		VALUES ($1,$2,$3,$4,'Duplicated project configuration (tasks and history excluded).',$5,$6,'active',$7,$8,$9)
		RETURNING id
	`, actor.OrgID, wfID, newKey, strings.TrimSpace(in.Name), cat, tpl, pri, vis, actor.UserID).Scan(&newID)
	if err != nil {
		fail(w, r, apperr.Conflict("PROJECT_KEY_EXISTS", "Project key already exists or is invalid.", nil))
		return
	}
	_, _ = s.pool.Exec(r.Context(), `INSERT INTO project_counters (organization_id, project_id, last_number) VALUES ($1,$2,0)`, actor.OrgID, newID)
	s.emitOutbox(r.Context(), actor.OrgID, "project.created", "project", newID, map[string]any{"key": newKey, "name": in.Name})
	ok(w, r, http.StatusCreated, map[string]any{"id": newID, "key": newKey, "name": in.Name, "tasksExcluded": true})
}

func (s *Service) archiveTemplate(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	tid := chi.URLParam(r, "id")
	var isSys bool
	if err := s.pool.QueryRow(r.Context(), `SELECT is_system FROM project_templates WHERE id=$1 AND (organization_id IS NULL OR organization_id=$2)`, tid, actor.OrgID).Scan(&isSys); err != nil {
		fail(w, r, apperr.NotFound("Template not found."))
		return
	}
	if isSys {
		fail(w, r, apperr.Forbidden("Global system templates cannot be modified or archived."))
		return
	}
	_, _ = s.pool.Exec(r.Context(), `UPDATE project_templates SET archived_at=NOW() WHERE id=$1 AND organization_id=$2`, tid, actor.OrgID)
	ok(w, r, http.StatusOK, map[string]string{"status": "archived"})
}

func (s *Service) duplicateTemplate(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	tid := chi.URLParam(r, "id")
	var name, desc, cat, method, icon, color string
	var cfg []byte
	if err := s.pool.QueryRow(r.Context(), `
		SELECT name, description, category, method, icon, color, config
		FROM project_templates WHERE id=$1 AND (organization_id IS NULL OR organization_id=$2)
	`, tid, actor.OrgID).Scan(&name, &desc, &cat, &method, &icon, &color, &cfg); err != nil {
		fail(w, r, apperr.NotFound("Template not found."))
		return
	}
	newKey := fmt.Sprintf("custom_%s", strings.ReplaceAll(uuid.NewString()[:8], "-", ""))
	var newID string
	err := s.pool.QueryRow(r.Context(), `
		INSERT INTO project_templates (organization_id, key, name, description, category, method, icon, color, is_system, config, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,FALSE,$9,$10) RETURNING id
	`, actor.OrgID, newKey, name+" (Copy)", desc, cat, method, icon, color, cfg, actor.UserID).Scan(&newID)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	ok(w, r, http.StatusCreated, map[string]any{"id": newID, "key": newKey, "name": name + " (Copy)"})
}

func (s *Service) cancelSprint(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	tag, err := s.pool.Exec(r.Context(), `
		UPDATE sprints SET status='cancelled', version=version+1, updated_at=NOW()
		WHERE id=$1 AND organization_id=$2 AND status IN ('planned','active')
	`, chi.URLParam(r, "id"), actor.OrgID)
	if err != nil || tag.RowsAffected() == 0 {
		fail(w, r, apperr.BadRequest("Only planned or active sprints can be cancelled."))
		return
	}
	ok(w, r, http.StatusOK, map[string]string{"status": "cancelled"})
}

func (s *Service) getSprintMetrics(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	sid := chi.URLParam(r, "id")
	var totalItems, doneItems int
	var totalPts, donePts float64
	_ = s.pool.QueryRow(r.Context(), `
		SELECT count(*),
		       count(*) FILTER (WHERE st.category='done'),
		       COALESCE(SUM(COALESCE(wi.story_points,0)),0),
		       COALESCE(SUM(COALESCE(wi.story_points,0)) FILTER (WHERE st.category='done'),0)
		FROM sprint_items si
		JOIN work_items wi ON wi.id=si.work_item_id AND wi.deleted_at IS NULL
		JOIN statuses st ON st.id=wi.status_id
		WHERE si.organization_id=$1 AND si.sprint_id=$2
	`, actor.OrgID, sid).Scan(&totalItems, &doneItems, &totalPts, &donePts)
	ok(w, r, http.StatusOK, map[string]any{
		"sprintId":        sid,
		"totalItems":      totalItems,
		"completedItems":  doneItems,
		"plannedPoints":   totalPts,
		"completedPoints": donePts,
		"remainingPoints": totalPts - donePts,
	})
}

func (s *Service) getDependencyGraph(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	pid := r.URL.Query().Get("projectId")
	rows, err := s.pool.Query(r.Context(), `
		SELECT l.id, l.source_work_item_id, s.item_key, s.summary, l.target_work_item_id, t.item_key, t.summary, l.link_type
		FROM work_item_links l
		JOIN work_items s ON s.id=l.source_work_item_id
		JOIN work_items t ON t.id=l.target_work_item_id
		WHERE l.organization_id=$1 AND ($2='' OR s.project_id::text=$2 OR t.project_id::text=$2)
		ORDER BY l.created_at DESC
		LIMIT 200
	`, actor.OrgID, pid)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer rows.Close()
	nodesMap := map[string]map[string]any{}
	edges := []map[string]any{}
	for rows.Next() {
		var lid, sid, sk, ss, tid, tk, ts, lt string
		if rows.Scan(&lid, &sid, &sk, &ss, &tid, &tk, &ts, &lt) == nil {
			nodesMap[sid] = map[string]any{"id": sid, "key": sk, "summary": ss}
			nodesMap[tid] = map[string]any{"id": tid, "key": tk, "summary": ts}
			edges = append(edges, map[string]any{"id": lid, "source": sid, "target": tid, "label": lt})
		}
	}
	nodes := make([]map[string]any, 0, len(nodesMap))
	for _, v := range nodesMap {
		nodes = append(nodes, v)
	}
	ok(w, r, http.StatusOK, map[string]any{"nodes": nodes, "edges": edges})
}

func (s *Service) getTimeline(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	pid := r.URL.Query().Get("projectId")
	rows, err := s.pool.Query(r.Context(), `
		SELECT wi.id, wi.item_key, wi.summary, wi.project_id, p.key, wi.start_date, wi.due_date,
		       wi.progress_pct, wi.is_blocked, st.name, st.category, wi.parent_id
		FROM work_items wi
		JOIN projects p ON p.id=wi.project_id
		JOIN statuses st ON st.id=wi.status_id
		WHERE wi.organization_id=$1 AND wi.deleted_at IS NULL AND ($2='' OR wi.project_id::text=$2)
		ORDER BY COALESCE(wi.start_date, wi.due_date, CURRENT_DATE) ASC, wi.item_key ASC
		LIMIT 200
	`, actor.OrgID, pid)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer rows.Close()
	today := time.Now().UTC().Truncate(24 * time.Hour)
	items := []map[string]any{}
	for rows.Next() {
		var id, ik, sum, projID, pkey, stName, stCat string
		var sd, dd *time.Time
		var pct float64
		var blocked bool
		var parentID *string
		if rows.Scan(&id, &ik, &sum, &projID, &pkey, &sd, &dd, &pct, &blocked, &stName, &stCat, &parentID) == nil {
			overdue := dd != nil && stCat != "done" && dd.Before(today)
			items = append(items, map[string]any{
				"id": id, "key": ik, "summary": sum, "projectId": projID, "projectKey": pkey,
				"startDate": sd, "dueDate": dd, "progressPct": pct, "isBlocked": blocked,
				"isOverdue": overdue, "status": stName, "statusCategory": stCat, "parentId": parentID,
			})
		}
	}
	ok(w, r, http.StatusOK, map[string]any{"items": items, "today": today.Format("2006-01-02")})
}

func (s *Service) toggleCommentReaction(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	cid := chi.URLParam(r, "id")
	var in struct {
		Emoji string `json:"emoji"`
	}
	if err := decodeBody(r, &in); err != nil || strings.TrimSpace(in.Emoji) == "" {
		fail(w, r, apperr.BadRequest("Emoji required."))
		return
	}
	tag, _ := s.pool.Exec(r.Context(), `DELETE FROM comment_reactions WHERE comment_id=$1 AND user_id=$2 AND emoji=$3 AND organization_id=$4`, cid, actor.UserID, in.Emoji, actor.OrgID)
	if tag.RowsAffected() > 0 {
		ok(w, r, http.StatusOK, map[string]any{"active": false, "emoji": in.Emoji})
		return
	}
	_, err := s.pool.Exec(r.Context(), `INSERT INTO comment_reactions (organization_id, comment_id, user_id, emoji) VALUES ($1,$2,$3,$4)`, actor.OrgID, cid, actor.UserID, in.Emoji)
	if err != nil {
		fail(w, r, apperr.BadRequest("Unable to react to comment."))
		return
	}
	ok(w, r, http.StatusOK, map[string]any{"active": true, "emoji": in.Emoji})
}

func (s *Service) updateCommentMeta(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	cid := chi.URLParam(r, "id")
	var in struct {
		IsPinned   *bool   `json:"isPinned"`
		IsResolved *bool   `json:"isResolved"`
		Body       *string `json:"body"`
	}
	if err := decodeBody(r, &in); err != nil {
		fail(w, r, apperr.BadRequest("Invalid payload."))
		return
	}
	if in.IsPinned != nil {
		_, _ = s.pool.Exec(r.Context(), `UPDATE comments SET is_pinned=$3 WHERE id=$1 AND organization_id=$2`, cid, actor.OrgID, *in.IsPinned)
	}
	if in.IsResolved != nil {
		_, _ = s.pool.Exec(r.Context(), `UPDATE comments SET is_resolved=$3 WHERE id=$1 AND organization_id=$2`, cid, actor.OrgID, *in.IsResolved)
	}
	if in.Body != nil && strings.TrimSpace(*in.Body) != "" {
		_, _ = s.pool.Exec(r.Context(), `UPDATE comments SET body=$4, edited_at=NOW() WHERE id=$1 AND organization_id=$2 AND author_id=$3`, cid, actor.OrgID, actor.UserID, strings.TrimSpace(*in.Body))
	}
	ok(w, r, http.StatusOK, map[string]string{"status": "updated"})
}

func (s *Service) structuredSearch(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	rawQ := r.URL.Query().Get("q")
	conds, err := ParseStructuredQuery(rawQ)
	if err != nil {
		fail(w, r, apperr.BadRequest("Invalid query syntax: "+err.Error()))
		return
	}
	whereExtra, extraArgs, err := BuildParameterizedWhere(conds, actor.UserID, 2)
	if err != nil {
		fail(w, r, apperr.BadRequest(err.Error()))
		return
	}
	sql := `
		SELECT wi.id, wi.item_key, wi.summary, p.key, st.name, wi.priority, wi.severity, wt.key, wi.due_date
		FROM work_items wi
		JOIN projects p ON p.id=wi.project_id
		JOIN statuses st ON st.id=wi.status_id
		JOIN work_types wt ON wt.id=wi.work_type_id
		WHERE wi.organization_id=$1 AND wi.deleted_at IS NULL
	`
	if len(whereExtra) > 0 {
		sql += " AND " + strings.Join(whereExtra, " AND ")
	}
	sql += " ORDER BY wi.updated_at DESC LIMIT 100"
	args := append([]any{actor.OrgID}, extraArgs...)
	rows, err := s.pool.Query(r.Context(), sql, args...)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, ik, sum, pk, stn, pri, sev, wtk string
		var dd *time.Time
		if rows.Scan(&id, &ik, &sum, &pk, &stn, &pri, &sev, &wtk, &dd) == nil {
			out = append(out, map[string]any{"id": id, "key": ik, "summary": sum, "projectKey": pk, "status": stn, "priority": pri, "severity": sev, "workType": wtk, "dueDate": dd})
		}
	}
	ok(w, r, http.StatusOK, map[string]any{"query": rawQ, "conditions": conds, "results": out})
}

func (s *Service) pauseTimer(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	tag, err := s.pool.Exec(r.Context(), `
		UPDATE active_timers
		SET accumulated_seconds = accumulated_seconds + GREATEST(0, EXTRACT(EPOCH FROM (NOW() - started_at))::int),
		    paused_at = NOW()
		WHERE organization_id=$1 AND user_id=$2 AND paused_at IS NULL
	`, actor.OrgID, actor.UserID)
	if err != nil || tag.RowsAffected() == 0 {
		fail(w, r, apperr.BadRequest("No running timer to pause."))
		return
	}
	ok(w, r, http.StatusOK, map[string]string{"status": "paused"})
}

func (s *Service) resumeTimer(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	tag, err := s.pool.Exec(r.Context(), `
		UPDATE active_timers SET started_at = NOW(), paused_at = NULL
		WHERE organization_id=$1 AND user_id=$2 AND paused_at IS NOT NULL
	`, actor.OrgID, actor.UserID)
	if err != nil || tag.RowsAffected() == 0 {
		fail(w, r, apperr.BadRequest("No paused timer to resume."))
		return
	}
	ok(w, r, http.StatusOK, map[string]string{"status": "running"})
}

func (s *Service) listReminders(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	rows, err := s.pool.Query(r.Context(), `
		SELECT r.id, r.work_item_id, wi.item_key, r.remind_at, r.label, r.status
		FROM reminders r JOIN work_items wi ON wi.id=r.work_item_id
		WHERE r.organization_id=$1 AND r.user_id=$2 AND r.status='scheduled'
		ORDER BY r.remind_at ASC
	`, actor.OrgID, actor.UserID)
	if err != nil {
		fail(w, r, apperr.Internal(err))
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, wid, wkey, lbl, st string
		var at time.Time
		if rows.Scan(&id, &wid, &wkey, &at, &lbl, &st) == nil {
			out = append(out, map[string]any{"id": id, "workItemId": wid, "itemKey": wkey, "remindAt": at, "label": lbl, "status": st})
		}
	}
	ok(w, r, http.StatusOK, out)
}

func (s *Service) createReminder(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	var in struct {
		WorkItemID string `json:"workItemId"`
		RemindAt   string `json:"remindAt"`
		Label      string `json:"label"`
	}
	if err := decodeBody(r, &in); err != nil || uuid.Validate(in.WorkItemID) != nil || in.RemindAt == "" {
		fail(w, r, apperr.BadRequest("workItemId and remindAt ISO timestamp required."))
		return
	}
	var id string
	err := s.pool.QueryRow(r.Context(), `
		INSERT INTO reminders (organization_id, work_item_id, user_id, remind_at, label)
		VALUES ($1,$2,$3,$4::timestamptz,COALESCE(NULLIF($5,''),'Upcoming deadline')) RETURNING id
	`, actor.OrgID, in.WorkItemID, actor.UserID, in.RemindAt, in.Label).Scan(&id)
	if err != nil {
		fail(w, r, apperr.BadRequest("Invalid reminder timestamp or item."))
		return
	}
	ok(w, r, http.StatusCreated, map[string]any{"id": id, "status": "scheduled"})
}

func (s *Service) deleteReminder(w http.ResponseWriter, r *http.Request) {
	actor, pass := actorOf(w, r)
	if !pass {
		return
	}
	_, _ = s.pool.Exec(r.Context(), `UPDATE reminders SET status='cancelled' WHERE id=$1 AND organization_id=$2 AND user_id=$3`, chi.URLParam(r, "id"), actor.OrgID, actor.UserID)
	ok(w, r, http.StatusOK, map[string]string{"status": "cancelled"})
}
