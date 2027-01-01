package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/projectos/api/internal/authorization"
	"github.com/projectos/api/internal/cache"
	"github.com/projectos/api/internal/configuration"
	apperr "github.com/projectos/api/internal/errors"
	"github.com/projectos/api/internal/middleware"
	"github.com/projectos/api/internal/realtime"
	"github.com/projectos/api/internal/repositories"
	"github.com/projectos/api/internal/services"
)

type Handler struct {
	svc    *services.Service
	pool   *pgxpool.Pool
	cache  *cache.Cache
	hub    *realtime.Hub
	bus    *realtime.EventBus
	cfg    *configuration.Config
	logger *slog.Logger
	notify func()
}

func New(svc *services.Service, pool *pgxpool.Pool, c *cache.Cache, hub *realtime.Hub, cfg *configuration.Config, logger *slog.Logger) *Handler {
	return &Handler{svc: svc, pool: pool, cache: c, hub: hub, cfg: cfg, logger: logger}
}

func (h *Handler) SetNotifier(fn func()) { h.notify = fn }

func (h *Handler) SetEventBus(b *realtime.EventBus) { h.bus = b }

func (h *Handler) wakeOutbox() {
	if h.notify != nil {
		h.notify()
	}
}

// fieldAccessMap fetches explicit field_permissions overrides for the caller's role (owner bypasses).
func (h *Handler) fieldAccessMap(ctx context.Context, actor authorization.Actor, resourceType string) map[string]string {
	out := map[string]string{}
	if actor.RoleKey == "owner" || actor.OrgID == "" {
		return out
	}
	rows, err := h.pool.Query(ctx, `
		SELECT fp.field_name, fp.access_level
		FROM field_permissions fp JOIN roles r ON r.id=fp.role_id
		WHERE fp.organization_id=$1 AND r.key=$2 AND fp.resource_type=$3
	`, actor.OrgID, actor.RoleKey, resourceType)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var fn, al string
		if rows.Scan(&fn, &al) == nil {
			out[fn] = al
		}
	}
	return out
}

func applyWorkItemFieldPolicy(item *repositories.WorkItem, fp map[string]string) {
	if item == nil || len(fp) == 0 {
		return
	}
	if fp["description"] == "hidden" {
		item.Description = ""
	}
	if fp["priority"] == "hidden" {
		item.Priority = "hidden"
	}
	if fp["due_date"] == "hidden" {
		item.DueDate = nil
	}
	if fp["estimate"] == "hidden" {
		item.OriginalEstimateMinutes = nil
		item.RemainingEstimateMinutes = nil
		item.StoryPoints = nil
	}
}

func (h *Handler) respondErr(w http.ResponseWriter, r *http.Request, err error) {
	reqID := middleware.RequestIDFromContext(r.Context())
	if ae, ok := err.(*apperr.AppError); ok {
		if ae.HTTPStatus >= 500 && ae.Cause != nil {
			h.logger.Error("internal_error", slog.String("requestId", reqID), slog.String("error", ae.Cause.Error()))
		}
		apperr.WriteError(w, ae, reqID)
		return
	}
	h.logger.Error("unhandled_error", slog.String("requestId", reqID), slog.String("error", err.Error()))
	apperr.WriteError(w, apperr.Internal(err), reqID)
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return apperr.BadRequest("Invalid JSON request body.")
	}
	return nil
}

func actorOrFail(w http.ResponseWriter, r *http.Request) (authorization.Actor, bool) {
	a, ok := authorization.ActorFromContext(r.Context())
	if !ok {
		apperr.WriteError(w, apperr.Unauthorized("Authentication required."), middleware.RequestIDFromContext(r.Context()))
		return authorization.Actor{}, false
	}
	return a, true
}

func parseIntQuery(r *http.Request, key string, fallback int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

// --- Health Probes ---

func (h *Handler) HealthLive(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":      "ok",
		"service":     "projectos-api",
		"version":     "0.2.0",
		"environment": h.cfg.AppEnv,
		"timestamp":   time.Now().UTC(),
	})
}

func (h *Handler) HealthReady(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	dbStart := time.Now()
	dbErr := h.pool.Ping(ctx)
	dbStatus := "ok"
	dbMsg := ""
	overall := "ok"
	httpCode := http.StatusOK
	if dbErr != nil {
		dbStatus = "unavailable"
		dbMsg = "Database unreachable"
		overall = "unavailable"
		httpCode = http.StatusServiceUnavailable
	}

	redisStatus := "disabled"
	if h.cache.Enabled() {
		if err := h.cache.Ping(ctx); err != nil {
			redisStatus = "degraded"
			if overall == "ok" {
				overall = "degraded"
			}
		} else {
			redisStatus = "ok"
		}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(httpCode)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":      overall,
		"service":     "projectos-api",
		"version":     "0.2.0",
		"environment": h.cfg.AppEnv,
		"checks": map[string]any{
			"postgres": map[string]any{
				"status":    dbStatus,
				"latencyMs": float64(time.Since(dbStart).Microseconds()) / 1000.0,
				"message":   dbMsg,
			},
			"redis": map[string]any{"status": redisStatus},
			"realtimeBus": func() map[string]any {
				if h.bus != nil {
					return h.bus.Diagnostics()
				}
				return map[string]any{"status": "local"}
			}(),
			"ai": map[string]any{"status": h.cfg.AIProvider},
		},
		"timestamp": time.Now().UTC(),
	})
}

// --- Workspace ---

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetMe(r.Context(), actor)
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) ListOrganizations(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.ListOrganizations(r.Context(), actor)
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) GetOrganization(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetOrganization(r.Context(), actor, chi.URLParam(r, "organizationId"))
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) ListOrganizationMembers(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.ListOrganizationMembers(r.Context(), actor, chi.URLParam(r, "organizationId"))
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) ListWorkTypes(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.ListWorkTypes(r.Context(), actor)
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) ListStatuses(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.ListStatuses(r.Context(), actor, r.URL.Query().Get("workflowId"))
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

// --- Projects ---

func (h *Handler) ListProjects(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	page := parseIntQuery(r, "page", 1)
	pageSize := parseIntQuery(r, "pageSize", 25)
	includeArchived := q.Get("includeArchived") == "true"

	items, total, err := h.svc.ListProjects(r.Context(), actor, q.Get("status"), q.Get("search"), includeArchived, q.Get("sortBy"), q.Get("sortDir"), page, pageSize)
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	pfp := h.fieldAccessMap(r.Context(), actor, "project")
	if pfp["client_name"] == "hidden" {
		for i := range items {
			items[i].ClientName = nil
		}
	}
	hasMore := page*pageSize < total
	apperr.WriteJSON(w, http.StatusOK, items, apperr.Meta{
		RequestID: middleware.RequestIDFromContext(r.Context()),
		Page:      &page,
		PageSize:  &pageSize,
		Total:     &total,
		HasMore:   &hasMore,
	})
}

func (h *Handler) GetProject(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetProject(r.Context(), actor, chi.URLParam(r, "id"))
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	if h.fieldAccessMap(r.Context(), actor, "project")["client_name"] == "hidden" {
		res.ClientName = nil
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) CreateProject(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	var body struct {
		Key         string  `json:"key"`
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Category    string  `json:"category"`
		Template    string  `json:"template"`
		Status      string  `json:"status"`
		Priority    string  `json:"priority"`
		Visibility  string  `json:"visibility"`
		LeadID      *string `json:"leadId"`
		ClientName  *string `json:"clientName"`
		StartDate   *string `json:"startDate"`
		TargetDate  *string `json:"targetDate"`
	}
	if err := decodeJSON(r, &body); err != nil {
		h.respondErr(w, r, err)
		return
	}
	res, err := h.svc.CreateProject(r.Context(), actor, repositories.CreateProjectParams{
		Key: body.Key, Name: body.Name, Description: body.Description, Category: body.Category,
		Template: body.Template, Status: body.Status, Priority: body.Priority, Visibility: body.Visibility,
		LeadID: body.LeadID, ClientName: body.ClientName, StartDate: body.StartDate, TargetDate: body.TargetDate,
	})
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusCreated, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	var body struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
		Category    *string `json:"category"`
		Status      *string `json:"status"`
		Priority    *string `json:"priority"`
		Visibility  *string `json:"visibility"`
		LeadID      *string `json:"leadId"`
		ClientName  *string `json:"clientName"`
		StartDate   *string `json:"startDate"`
		TargetDate  *string `json:"targetDate"`
		Version     int     `json:"version"`
	}
	if err := decodeJSON(r, &body); err != nil {
		h.respondErr(w, r, err)
		return
	}
	res, err := h.svc.UpdateProject(r.Context(), actor, repositories.UpdateProjectParams{
		ProjectID: chi.URLParam(r, "id"), Name: body.Name, Description: body.Description,
		Category: body.Category, Status: body.Status, Priority: body.Priority, Visibility: body.Visibility,
		LeadID: body.LeadID, ClientName: body.ClientName, StartDate: body.StartDate, TargetDate: body.TargetDate,
		Version: body.Version,
	})
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) ArchiveProject(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	var body struct {
		Version int `json:"version"`
	}
	if err := decodeJSON(r, &body); err != nil {
		h.respondErr(w, r, err)
		return
	}
	res, err := h.svc.ArchiveProject(r.Context(), actor, chi.URLParam(r, "id"), body.Version)
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) RestoreProject(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	var body struct {
		Version int `json:"version"`
	}
	if err := decodeJSON(r, &body); err != nil {
		h.respondErr(w, r, err)
		return
	}
	res, err := h.svc.RestoreProject(r.Context(), actor, chi.URLParam(r, "id"), body.Version)
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) OutboxStatus(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetOutboxStatus(r.Context(), actor)
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

// --- Work Items ---

func (h *Handler) ListWorkItems(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	var blocked *bool
	if v := q.Get("isBlocked"); v == "true" || v == "false" {
		b := v == "true"
		blocked = &b
	}
	page := parseIntQuery(r, "page", 1)
	pageSize := parseIntQuery(r, "pageSize", 50)
	items, total, err := h.svc.ListWorkItems(r.Context(), actor, repositories.WorkItemFilter{
		ProjectID:  q.Get("projectId"),
		StatusID:   q.Get("statusId"),
		Priority:   q.Get("priority"),
		AssignedTo: q.Get("assignedTo"),
		IsBlocked:  blocked,
		Search:     q.Get("search"),
		SortBy:     q.Get("sortBy"),
		SortDir:    q.Get("sortDir"),
		Page:       page,
		PageSize:   pageSize,
	})
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	fp := h.fieldAccessMap(r.Context(), actor, "work_item")
	for i := range items {
		applyWorkItemFieldPolicy(&items[i], fp)
	}
	hasMore := page*pageSize < total
	apperr.WriteJSON(w, http.StatusOK, items, apperr.Meta{
		RequestID: middleware.RequestIDFromContext(r.Context()),
		Page:      &page,
		PageSize:  &pageSize,
		Total:     &total,
		HasMore:   &hasMore,
	})
}

func (h *Handler) GetWorkItem(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetWorkItem(r.Context(), actor, chi.URLParam(r, "id"))
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	applyWorkItemFieldPolicy(res, h.fieldAccessMap(r.Context(), actor, "work_item"))
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) CreateWorkItem(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	var body struct {
		ProjectID               string   `json:"projectId"`
		WorkTypeKey             string   `json:"workTypeKey"`
		Summary                 string   `json:"summary"`
		Description             string   `json:"description"`
		AcceptanceCriteria      string   `json:"acceptanceCriteria"`
		Priority                string   `json:"priority"`
		Severity                string   `json:"severity"`
		IsBlocked               bool     `json:"isBlocked"`
		BlockedReason           *string  `json:"blockedReason"`
		ParentID                *string  `json:"parentId"`
		PrimaryOwnerID          *string  `json:"primaryOwnerId"`
		ReviewerID              *string  `json:"reviewerId"`
		QAOwnerID               *string  `json:"qaOwnerId"`
		Component               *string  `json:"component"`
		SprintName              *string  `json:"sprintName"`
		ReleaseVersion          *string  `json:"releaseVersion"`
		StartDate               *string  `json:"startDate"`
		DueDate                 *string  `json:"dueDate"`
		StoryPoints             *float64 `json:"storyPoints"`
		OriginalEstimateMinutes *int     `json:"originalEstimateMinutes"`
		Labels                  []string `json:"labels"`
	}
	if err := decodeJSON(r, &body); err != nil {
		h.respondErr(w, r, err)
		return
	}
	res, err := h.svc.CreateWorkItem(r.Context(), actor, repositories.CreateWorkItemParams{
		ProjectID: body.ProjectID, WorkTypeKey: body.WorkTypeKey, Summary: body.Summary,
		Description: body.Description, AcceptanceCriteria: body.AcceptanceCriteria,
		Priority: body.Priority, Severity: body.Severity, IsBlocked: body.IsBlocked,
		BlockedReason: body.BlockedReason, ParentID: body.ParentID, PrimaryOwnerID: body.PrimaryOwnerID,
		ReviewerID: body.ReviewerID, QAOwnerID: body.QAOwnerID, Component: body.Component,
		SprintName: body.SprintName, ReleaseVersion: body.ReleaseVersion, StartDate: body.StartDate,
		DueDate: body.DueDate, StoryPoints: body.StoryPoints, OriginalEstimateMinutes: body.OriginalEstimateMinutes,
		Labels: body.Labels,
	})
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	h.wakeOutbox()
	apperr.WriteJSON(w, http.StatusCreated, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) UpdateWorkItem(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	var body struct {
		Summary                  *string  `json:"summary"`
		Description              *string  `json:"description"`
		AcceptanceCriteria       *string  `json:"acceptanceCriteria"`
		Priority                 *string  `json:"priority"`
		Severity                 *string  `json:"severity"`
		IsBlocked                *bool    `json:"isBlocked"`
		BlockedReason            *string  `json:"blockedReason"`
		ParentID                 *string  `json:"parentId"`
		PrimaryOwnerID           *string  `json:"primaryOwnerId"`
		ReviewerID               *string  `json:"reviewerId"`
		QAOwnerID                *string  `json:"qaOwnerId"`
		Component                *string  `json:"component"`
		SprintName               *string  `json:"sprintName"`
		ReleaseVersion           *string  `json:"releaseVersion"`
		StartDate                *string  `json:"startDate"`
		DueDate                  *string  `json:"dueDate"`
		StoryPoints              *float64 `json:"storyPoints"`
		OriginalEstimateMinutes  *int     `json:"originalEstimateMinutes"`
		RemainingEstimateMinutes *int     `json:"remainingEstimateMinutes"`
		TimeSpentMinutes         *int     `json:"timeSpentMinutes"`
		Version                  int      `json:"version"`
	}
	if err := decodeJSON(r, &body); err != nil {
		h.respondErr(w, r, err)
		return
	}
	res, err := h.svc.UpdateWorkItem(r.Context(), actor, repositories.UpdateWorkItemParams{
		WorkItemID: chi.URLParam(r, "id"), Summary: body.Summary, Description: body.Description,
		AcceptanceCriteria: body.AcceptanceCriteria, Priority: body.Priority, Severity: body.Severity,
		IsBlocked: body.IsBlocked, BlockedReason: body.BlockedReason, ParentID: body.ParentID,
		PrimaryOwnerID: body.PrimaryOwnerID, ReviewerID: body.ReviewerID, QAOwnerID: body.QAOwnerID,
		Component: body.Component, SprintName: body.SprintName, ReleaseVersion: body.ReleaseVersion,
		StartDate: body.StartDate, DueDate: body.DueDate, StoryPoints: body.StoryPoints,
		OriginalEstimateMinutes: body.OriginalEstimateMinutes, RemainingEstimateMinutes: body.RemainingEstimateMinutes,
		TimeSpentMinutes: body.TimeSpentMinutes, Version: body.Version,
	})
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	h.wakeOutbox()
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) GetWorkItemHistory(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetWorkItemHistory(r.Context(), actor, chi.URLParam(r, "id"))
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) GetAvailableTransitions(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetAvailableTransitions(r.Context(), actor, chi.URLParam(r, "id"))
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) TransitionWorkItem(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	var body struct {
		ToStatusID string `json:"toStatusId"`
		Comment    string `json:"comment"`
		Version    int    `json:"version"`
	}
	if err := decodeJSON(r, &body); err != nil {
		h.respondErr(w, r, err)
		return
	}
	res, err := h.svc.TransitionWorkItem(r.Context(), actor, chi.URLParam(r, "id"), body.ToStatusID, body.Comment, body.Version)
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	h.wakeOutbox()
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

// --- Comments ---

func (h *Handler) ListComments(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.ListComments(r.Context(), actor, chi.URLParam(r, "id"))
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	// Strict Phase 3 server-side client/guest & field_permissions DTO projection: never expose internal comments!
	cfp := h.fieldAccessMap(r.Context(), actor, "comment")
	if actor.IsExternalRestricted() || cfp["internal_body"] == "hidden" {
		filtered := make([]repositories.Comment, 0, len(res))
		for _, c := range res {
			if !c.IsInternal {
				filtered = append(filtered, c)
			}
		}
		res = filtered
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) CreateComment(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	var body struct {
		Body       string `json:"body"`
		IsInternal *bool  `json:"isInternal"`
	}
	if err := decodeJSON(r, &body); err != nil {
		h.respondErr(w, r, err)
		return
	}
	internal := true
	if body.IsInternal != nil {
		internal = *body.IsInternal
	}
	// Clients/guests may only create external comments (never internal discussions).
	if actor.IsExternalRestricted() {
		internal = false
	}
	if internal {
		cfp := h.fieldAccessMap(r.Context(), actor, "comment")
		if cfp["internal_body"] == "hidden" || cfp["internal_body"] == "read_only" {
			h.respondErr(w, r, apperr.Forbidden("Field permission denied: internal comments are restricted for your role."))
			return
		}
	}
	res, err := h.svc.CreateComment(r.Context(), actor, chi.URLParam(r, "id"), body.Body, internal)
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	h.wakeOutbox()
	apperr.WriteJSON(w, http.StatusCreated, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

// --- Boards ---

func (h *Handler) ListBoards(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.ListBoards(r.Context(), actor, r.URL.Query().Get("projectId"))
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) GetBoard(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetBoard(r.Context(), actor, chi.URLParam(r, "id"))
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) GetBoardItems(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetBoardItems(r.Context(), actor, chi.URLParam(r, "id"))
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) MoveBoardItem(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	var body struct {
		WorkItemID     string  `json:"workItemId"`
		TargetColumnID string  `json:"targetColumnId"`
		TargetPosition float64 `json:"targetPosition"`
		Version        int     `json:"version"`
	}
	if err := decodeJSON(r, &body); err != nil {
		h.respondErr(w, r, err)
		return
	}
	res, err := h.svc.MoveBoardItem(r.Context(), actor, chi.URLParam(r, "id"), body.WorkItemID, body.TargetColumnID, body.TargetPosition, body.Version)
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	h.wakeOutbox()
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

// --- Dashboards ---

func (h *Handler) DashboardSummary(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, cached, err := h.svc.GetDashboardSummary(r.Context(), actor)
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{
		RequestID: middleware.RequestIDFromContext(r.Context()),
		Cached:    &cached,
	})
}

func (h *Handler) DashboardActivity(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetDashboardActivity(r.Context(), actor, parseIntQuery(r, "limit", 20))
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) DashboardProjectProgress(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetProjectProgress(r.Context(), actor)
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

// --- Search ---

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.Search(r.Context(), actor, r.URL.Query().Get("q"))
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	if h.fieldAccessMap(r.Context(), actor, "employee")["email"] == "hidden" {
		for i := range res.Users {
			res.Users[i].Email = ""
		}
	}
	if h.fieldAccessMap(r.Context(), actor, "work_item")["priority"] == "hidden" {
		for i := range res.WorkItems {
			res.WorkItems[i].Priority = "hidden"
		}
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

// --- Notifications ---

func (h *Handler) ListNotifications(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.ListNotifications(r.Context(), actor, r.URL.Query().Get("unreadOnly") == "true")
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) MarkNotificationRead(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.MarkNotificationRead(r.Context(), actor, chi.URLParam(r, "id"))
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

// --- Preferences ---

func (h *Handler) GetPreferences(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetPreferences(r.Context(), actor)
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (h *Handler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	var body struct {
		Theme            *string   `json:"theme"`
		ReducedMotion    *string   `json:"reducedMotion"`
		SidebarCollapsed *bool     `json:"sidebarCollapsed"`
		PinnedRoutes     *[]string `json:"pinnedRoutes"`
		Locale           *string   `json:"locale"`
		Density          *string   `json:"density"`
	}
	if err := decodeJSON(r, &body); err != nil {
		h.respondErr(w, r, err)
		return
	}
	res, err := h.svc.UpdatePreferences(r.Context(), actor, func(cur *repositories.UserPreferences) {
		if body.Theme != nil && (*body.Theme == "light" || *body.Theme == "dark" || *body.Theme == "system") {
			cur.Theme = *body.Theme
		}
		if body.ReducedMotion != nil && (*body.ReducedMotion == "no-preference" || *body.ReducedMotion == "reduce") {
			cur.ReducedMotion = *body.ReducedMotion
		}
		if body.SidebarCollapsed != nil {
			cur.SidebarCollapsed = *body.SidebarCollapsed
		}
		if body.PinnedRoutes != nil {
			cur.PinnedRoutes = *body.PinnedRoutes
		}
		if body.Locale != nil && (*body.Locale == "en" || *body.Locale == "hi" || *body.Locale == "pa") {
			cur.Locale = *body.Locale
		}
		if body.Density != nil && (*body.Density == "comfortable" || *body.Density == "compact") {
			cur.Density = *body.Density
		}
	})
	if err != nil {
		h.respondErr(w, r, err)
		return
	}
	apperr.WriteJSON(w, http.StatusOK, res, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

// --- Real-time WebSocket ---

func (h *Handler) RealtimeWS(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorOrFail(w, r)
	if !ok {
		return
	}
	patterns := make([]string, 0, len(h.cfg.AllowedOrigins))
	for _, raw := range h.cfg.AllowedOrigins {
		if u, err := url.Parse(strings.TrimSpace(raw)); err == nil && u.Host != "" {
			patterns = append(patterns, u.Host)
		} else if trimmed := strings.TrimSpace(raw); trimmed != "" {
			patterns = append(patterns, trimmed)
		}
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: patterns,
	})
	if err != nil {
		h.logger.Warn("websocket accept failed", slog.String("error", err.Error()))
		return
	}
	h.hub.ServeAuthConn(r.Context(), actor.OrgID, actor.UserID, actor.SessionID, actor.RoleKey, conn)
}
