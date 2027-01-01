package org

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/projectos/api/internal/authorization"
	apperr "github.com/projectos/api/internal/errors"
	"github.com/projectos/api/internal/middleware"
)

func decode(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return apperr.BadRequest("Invalid JSON request body.")
	}
	return nil
}

func writeErr(w http.ResponseWriter, r *http.Request, err error) {
	reqID := middleware.RequestIDFromContext(r.Context())
	if ae, ok := err.(*apperr.AppError); ok {
		apperr.WriteError(w, ae, reqID)
		return
	}
	apperr.WriteError(w, apperr.Internal(err), reqID)
}

func writeOK(w http.ResponseWriter, r *http.Request, status int, data any) {
	apperr.WriteJSON(w, status, data, apperr.Meta{RequestID: middleware.RequestIDFromContext(r.Context())})
}

func (s *Service) RegisterRoutes(authed chi.Router) {
	authed.Post("/organizations", s.handleCreateOrg)
	authed.Post("/organizations/switch", s.handleSwitchOrg)
	authed.Get("/organizations/settings", s.handleGetSettings)
	authed.Patch("/organizations/settings", s.handleUpdateSettings)
	authed.Get("/organizations/onboarding", s.handleGetOnboarding)
	authed.Patch("/organizations/onboarding", s.handleUpdateOnboarding)

	authed.Get("/departments", s.handleListDepartments)
	authed.Post("/departments", s.handleCreateDepartment)
	authed.Get("/teams", s.handleListTeams)
	authed.Post("/teams", s.handleCreateTeam)

	authed.Get("/employees", s.handleListEmployees)
	authed.Post("/employees/{userId}/lifecycle", s.handleMemberLifecycle)

	authed.Get("/invitations", s.handleListInvitations)
	authed.Post("/invitations", s.handleCreateInvitation)
	authed.Post("/invitations/bulk-preview", s.handleBulkPreview)
	authed.Post("/invitations/accept", s.handleAcceptInvitation)
	authed.Delete("/invitations/{invitationId}", s.handleRevokeInvitation)

	authed.Get("/rbac/roles", s.handleListRoles)
	authed.Post("/rbac/roles", s.handleCreateCustomRole)
	authed.Get("/rbac/permissions", s.handleListPermissions)

	authed.Post("/ownership-transfer", s.handleInitiateTransfer)
	authed.Post("/ownership-transfer/accept", s.handleAcceptTransfer)

	authed.Get("/audit-logs", s.handleAuditLogs)
	authed.Get("/dev/mail-capture", s.handleDevMail)
}

func (s *Service) handleCreateOrg(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in CreateOrgInput
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.CreateOrganization(r.Context(), actor, in)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusCreated, res)
}

func (s *Service) handleSwitchOrg(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		OrganizationID string `json:"organizationId"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.SwitchOrganization(r.Context(), actor, in.OrganizationID)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.GetOrgSettings(r.Context(), actor)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in map[string]any
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.UpdateOrgSettings(r.Context(), actor, in)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleGetOnboarding(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.GetOnboarding(r.Context(), actor)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleUpdateOnboarding(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		Step string `json:"step"`
		Done bool   `json:"done"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.UpdateOnboardingStep(r.Context(), actor, in.Step, in.Done)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleListDepartments(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.ListDepartmentsFiltered(r.Context(), actor, r.URL.Query().Get("includeArchived") == "true")
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleCreateDepartment(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		Name        string `json:"name"`
		Code        string `json:"code"`
		Description string `json:"description"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.CreateDepartment(r.Context(), actor, in.Name, in.Code, in.Description)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusCreated, res)
}

func (s *Service) handleListTeams(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	q := r.URL.Query()
	res, err := s.ListTeamsFiltered(r.Context(), actor, q.Get("includeArchived") == "true", q.Get("q"), q.Get("departmentId"), q.Get("sort"))
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleCreateTeam(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		Key         string `json:"key"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.CreateTeam(r.Context(), actor, in.Key, in.Name, in.Description)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusCreated, res)
}

func (s *Service) handleListEmployees(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.ListEmployees(r.Context(), actor, r.URL.Query().Get("q"), r.URL.Query().Get("status"))
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleMemberLifecycle(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		Action string `json:"action"`
		Reason string `json:"reason"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	if err := s.SuspendOrOffboard(r.Context(), actor, chi.URLParam(r, "userId"), in.Action, in.Reason); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "updated", "action": in.Action})
}

func (s *Service) handleListInvitations(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.ListInvitations(r.Context(), actor)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleCreateInvitation(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in InviteInput
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.CreateInvitation(r.Context(), actor, in)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusCreated, res)
}

func (s *Service) handleBulkPreview(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		CSV string `json:"csv"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.PreviewBulkCSV(r.Context(), actor, in.CSV)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleAcceptInvitation(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		Token string `json:"token"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.AcceptInvitation(r.Context(), actor, in.Token)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleRevokeInvitation(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	if err := s.RevokeInvitation(r.Context(), actor, chi.URLParam(r, "invitationId")); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "revoked"})
}

func (s *Service) handleListRoles(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.ListRoles(r.Context(), actor)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleCreateCustomRole(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		Key         string   `json:"key"`
		Name        string   `json:"name"`
		Description string   `json:"description"`
		Permissions []string `json:"permissions"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.CreateCustomRole(r.Context(), actor, in.Key, in.Name, in.Description, in.Permissions)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusCreated, res)
}

func (s *Service) handleListPermissions(w http.ResponseWriter, r *http.Request) {
	res, err := s.ListPermissions(r.Context())
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleInitiateTransfer(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		ToUserID string `json:"toUserId"`
		Reason   string `json:"reason"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.InitiateOwnershipTransfer(r.Context(), actor, in.ToUserID, in.Reason)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusCreated, res)
}

func (s *Service) handleAcceptTransfer(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		Token string `json:"token"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	if err := s.AcceptOwnershipTransfer(r.Context(), actor, in.Token); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "transferred"})
}

func (s *Service) handleAuditLogs(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.ListAuditLogs(r.Context(), actor, 50)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleDevMail(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.ListCapturedEmails(r.Context(), actor)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}
