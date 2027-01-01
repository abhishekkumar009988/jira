package org

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/projectos/api/internal/authorization"
	"github.com/projectos/api/internal/email"
	apperr "github.com/projectos/api/internal/errors"
	"github.com/projectos/api/internal/security"
)

func (s *Service) RegisterExtraRoutes(authed chi.Router) {
	authed.Patch("/departments/{id}", s.handleUpdateDepartment)
	authed.Patch("/teams/{id}", s.handleUpdateTeam)
	authed.Post("/teams/{id}/members", s.handleAddTeamMember)
	authed.Delete("/teams/{id}/members/{userId}", s.handleRemoveTeamMember)

	authed.Get("/employees/{userId}", s.handleGetEmployee)
	authed.Patch("/employees/{userId}", s.handleUpdateEmployee)
	authed.Patch("/employees/{userId}/role", s.handleChangeMemberRole)
	authed.Post("/employees/{userId}/reassign-tasks", s.handleReassignTasks)

	authed.Post("/invitations/bulk-commit", s.handleBulkCommit)
	authed.Post("/invitations/{invitationId}/resend", s.handleResendInvitation)

	authed.Get("/rbac/field-permissions", s.handleListFieldPermissions)
	authed.Put("/rbac/field-permissions", s.handleUpsertFieldPermission)
	authed.Get("/projects/{projectId}/roles", s.handleListProjectRoles)
	authed.Put("/projects/{projectId}/roles", s.handleUpsertProjectRole)
}

func (s *Service) isLastActiveOwner(ctx context.Context, orgID, userID string) (bool, error) {
	var ownerCount int
	err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM memberships m JOIN roles r ON r.id=m.role_id
		WHERE m.organization_id=$1 AND m.status='active' AND m.deleted_at IS NULL AND r.key='owner'
	`, orgID).Scan(&ownerCount)
	if err != nil {
		return false, err
	}
	var isOwner bool
	_ = s.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM memberships m JOIN roles r ON r.id=m.role_id WHERE m.organization_id=$1 AND m.user_id=$2 AND m.status='active' AND r.key='owner')
	`, orgID, userID).Scan(&isOwner)
	return isOwner && ownerCount <= 1, nil
}

func (s *Service) ResendInvitation(ctx context.Context, actor authorization.Actor, invID string) (map[string]any, error) {
	if err := requireCap(actor, "member.invite"); err != nil {
		return nil, err
	}
	var emailAddr, roleKey, accessType string
	err := s.pool.QueryRow(ctx, `
		SELECT i.email, r.key, i.access_type
		FROM organization_invitations i JOIN roles r ON r.id=i.role_id
		WHERE i.id=$1 AND i.organization_id=$2 AND i.status='pending'
	`, invID, actor.OrgID).Scan(&emailAddr, &roleKey, &accessType)
	if err != nil {
		return nil, apperr.NotFound("Pending invitation not found.")
	}
	rawTok, tokHash, _ := security.GenerateToken(32)
	_, err = s.pool.Exec(ctx, `
		UPDATE organization_invitations SET token_hash=$2, resend_count=resend_count+1, expires_at=$3, updated_at=NOW()
		WHERE id=$1
	`, invID, tokHash, time.Now().UTC().Add(7*24*time.Hour))
	if err != nil {
		return nil, apperr.Internal(err)
	}
	var orgName string
	_ = s.pool.QueryRow(ctx, `SELECT name FROM organizations WHERE id=$1`, actor.OrgID).Scan(&orgName)
	invURL := fmt.Sprintf("%s/invitations/accept?token=%s", strings.TrimRight(s.cfg.AppURL, "/"), rawTok)
	_ = s.mailer.Send(ctx, email.Render("org_invitation", emailAddr, map[string]string{
		"orgId": actor.OrgID, "orgName": orgName, "actionUrl": invURL,
		"detail": fmt.Sprintf("Resent invitation for role %s (%s).", roleKey, accessType),
	}))
	s.audit(ctx, actor, "invitation.resent", "invitation", invID, "allowed", map[string]any{"email": emailAddr})
	return map[string]any{"id": invID, "email": emailAddr, "status": "resent"}, nil
}

func (s *Service) CommitBulkCSV(ctx context.Context, actor authorization.Actor, csvContent string) (map[string]any, error) {
	preview, err := s.PreviewBulkCSV(ctx, actor, csvContent)
	if err != nil {
		return nil, err
	}
	validRows, _ := preview["valid"].([]map[string]any)
	created := 0
	skipped := 0
	errs := []map[string]any{}
	for _, row := range validRows {
		_, ierr := s.CreateInvitation(ctx, actor, InviteInput{
			Email:      row["email"].(string),
			FullName:   row["fullName"].(string),
			RoleKey:    row["roleKey"].(string),
			AccessType: "employee",
		})
		if ierr != nil {
			skipped++
			errs = append(errs, map[string]any{"email": row["email"], "reason": ierr.Error()})
		} else {
			created++
		}
	}
	s.audit(ctx, actor, "invitation.bulk_committed", "invitation", "", "allowed", map[string]any{"created": created, "skipped": skipped})
	return map[string]any{"createdCount": created, "skippedCount": skipped, "invalidCount": preview["invalidCount"], "errors": errs}, nil
}

func (s *Service) UpdateDepartment(ctx context.Context, actor authorization.Actor, id, name, desc string) error {
	if err := requireCap(actor, "department.manage"); err != nil {
		return err
	}
	tag, err := s.pool.Exec(ctx, `UPDATE departments SET name=COALESCE(NULLIF($3,''),name), description=NULLIF($4,''), updated_at=NOW() WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, id, actor.OrgID, strings.TrimSpace(name), strings.TrimSpace(desc))
	if err != nil || tag.RowsAffected() == 0 {
		return apperr.NotFound("Department not found.")
	}
	s.audit(ctx, actor, "department.updated", "department", id, "allowed", map[string]any{"name": name})
	return nil
}

func (s *Service) UpdateTeam(ctx context.Context, actor authorization.Actor, id, name, desc string) error {
	if err := requireCap(actor, "team.manage"); err != nil {
		return err
	}
	tag, err := s.pool.Exec(ctx, `UPDATE teams SET name=COALESCE(NULLIF($3,''),name), description=NULLIF($4,''), updated_at=NOW() WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, id, actor.OrgID, strings.TrimSpace(name), strings.TrimSpace(desc))
	if err != nil || tag.RowsAffected() == 0 {
		return apperr.NotFound("Team not found.")
	}
	s.audit(ctx, actor, "team.updated", "team", id, "allowed", map[string]any{"name": name})
	return nil
}

func (s *Service) AddTeamMember(ctx context.Context, actor authorization.Actor, teamID, userID, teamRole string) error {
	if err := requireCap(actor, "team.manage"); err != nil {
		return err
	}
	if teamRole != "lead" {
		teamRole = "member"
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO team_members (organization_id, team_id, user_id, team_role)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (team_id, user_id) DO UPDATE SET team_role=EXCLUDED.team_role
	`, actor.OrgID, teamID, userID, teamRole)
	if err != nil {
		return apperr.BadRequest("Unable to add member to team (verify active org membership).")
	}
	s.audit(ctx, actor, "team.member_added", "team", teamID, "allowed", map[string]any{"userId": userID, "teamRole": teamRole})
	return nil
}

func (s *Service) RemoveTeamMember(ctx context.Context, actor authorization.Actor, teamID, userID string) error {
	if err := requireCap(actor, "team.manage"); err != nil {
		return err
	}
	_, _ = s.pool.Exec(ctx, `DELETE FROM team_members WHERE organization_id=$1 AND team_id=$2 AND user_id=$3`, actor.OrgID, teamID, userID)
	s.audit(ctx, actor, "team.member_removed", "team", teamID, "allowed", map[string]any{"userId": userID})
	return nil
}

func (s *Service) GetEmployee(ctx context.Context, actor authorization.Actor, targetUserID string) (map[string]any, error) {
	if err := requireCap(actor, "member.read"); err != nil {
		return nil, err
	}
	var uid, emailAddr, full, disp, status, rk, rn, title, dept, empType, tz, phone, loc string
	var deptID *string
	var mfa bool
	var joined time.Time
	var openTasks int
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, u.email, u.full_name, u.display_name, m.status, r.key, r.name,
		       COALESCE(ep.job_title, u.job_title, ''), COALESCE(d.name, u.department, ''), ep.department_id::text,
		       COALESCE(ep.employment_type,'full_time'), COALESCE(ep.timezone,'UTC'), COALESCE(ep.phone,''), COALESCE(ep.location,''),
		       u.mfa_enabled, m.joined_at,
		       (SELECT count(*) FROM work_items w WHERE w.organization_id=m.organization_id AND w.primary_owner_id=m.user_id AND w.deleted_at IS NULL)
		FROM memberships m
		JOIN users u ON u.id=m.user_id
		JOIN roles r ON r.id=m.role_id
		LEFT JOIN employee_profiles ep ON ep.organization_id=m.organization_id AND ep.user_id=m.user_id
		LEFT JOIN departments d ON d.id=ep.department_id
		WHERE m.organization_id=$1 AND m.user_id=$2 AND m.deleted_at IS NULL
	`, actor.OrgID, targetUserID).Scan(&uid, &emailAddr, &full, &disp, &status, &rk, &rn, &title, &dept, &deptID, &empType, &tz, &phone, &loc, &mfa, &joined, &openTasks)
	if err != nil {
		return nil, apperr.NotFound("Employee not found in this organization.")
	}
	return map[string]any{
		"userId": uid, "email": emailAddr, "fullName": full, "displayName": disp,
		"status": status, "roleKey": rk, "roleName": rn, "jobTitle": title,
		"department": dept, "departmentId": deptID, "employmentType": empType,
		"timezone": tz, "phone": phone, "location": loc, "mfaEnabled": mfa,
		"joinedAt": joined, "openTaskCount": openTasks,
	}, nil
}

func (s *Service) UpdateEmployeeProfile(ctx context.Context, actor authorization.Actor, targetUserID, jobTitle, deptID, phone, location, tz string) error {
	if err := requireCap(actor, "member.manage"); err != nil {
		return err
	}
	var dPtr any
	if deptID != "" && uuid.Validate(deptID) == nil {
		dPtr = deptID
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO employee_profiles (organization_id, user_id, job_title, department_id, phone, location, timezone)
		VALUES ($1,$2,NULLIF($3,''),$4,NULLIF($5,''),NULLIF($6,''),COALESCE(NULLIF($7,''),'UTC'))
		ON CONFLICT (organization_id, user_id) DO UPDATE SET
			job_title=EXCLUDED.job_title, department_id=EXCLUDED.department_id,
			phone=EXCLUDED.phone, location=EXCLUDED.location, timezone=EXCLUDED.timezone, updated_at=NOW()
	`, actor.OrgID, targetUserID, strings.TrimSpace(jobTitle), dPtr, strings.TrimSpace(phone), strings.TrimSpace(location), strings.TrimSpace(tz))
	if err != nil {
		return apperr.BadRequest("Unable to update employee profile.")
	}
	s.audit(ctx, actor, "employee.profile_updated", "membership", targetUserID, "allowed", map[string]any{"jobTitle": jobTitle})
	return nil
}

// ChangeMemberRole enforces anti-escalation AND last-owner protection, invalidates caches, and notifies the user.
func (s *Service) ChangeMemberRole(ctx context.Context, actor authorization.Actor, targetUserID, newRoleKey string) error {
	if err := requireCap(actor, "member.manage"); err != nil {
		return err
	}
	newRoleKey = strings.TrimSpace(newRoleKey)
	if newRoleKey == "owner" && actor.RoleKey != "owner" {
		return apperr.Forbidden("Only an owner can assign the owner role.")
	}
	if newRoleKey != "owner" {
		last, err := s.isLastActiveOwner(ctx, actor.OrgID, targetUserID)
		if err == nil && last {
			return apperr.Forbidden("Last owner protection: transfer ownership before changing the last owner's role.")
		}
	}
	var newRoleID string
	var newRank int
	if err := s.pool.QueryRow(ctx, `SELECT id, COALESCE(rank,50) FROM roles WHERE (organization_id=$1 OR organization_id IS NULL) AND key=$2 ORDER BY organization_id NULLS LAST LIMIT 1`, actor.OrgID, newRoleKey).Scan(&newRoleID, &newRank); err != nil {
		return apperr.BadRequest("Target role not found.")
	}
	if actor.RoleKey != "owner" && actor.RoleRank > 0 && newRank >= actor.RoleRank {
		s.audit(ctx, actor, "role.escalation_blocked", "membership", targetUserID, "denied", map[string]any{"attemptedRole": newRoleKey})
		return apperr.Forbidden("Privilege escalation blocked: cannot assign a role equal or higher than your own.")
	}
	tag, err := s.pool.Exec(ctx, `UPDATE memberships SET role_id=$3, updated_at=NOW() WHERE organization_id=$1 AND user_id=$2 AND deleted_at IS NULL`, actor.OrgID, targetUserID, newRoleID)
	if err != nil || tag.RowsAffected() == 0 {
		return apperr.NotFound("Member not found in this organization.")
	}
	if s.cache != nil {
		s.cache.InvalidateMemberPermissions(ctx, actor.OrgID, targetUserID)
	}
	if s.hub != nil {
		// Force reconnect so WS role filtering picks up the updated role immediately
		s.hub.RevokeUser(actor.OrgID, targetUserID)
	}
	var targetEmail string
	if s.pool.QueryRow(ctx, `SELECT email FROM users WHERE id=$1`, targetUserID).Scan(&targetEmail) == nil {
		_ = s.mailer.Send(ctx, email.Render("role_changed", targetEmail, map[string]string{
			"orgId": actor.OrgID, "detail": "New role: " + newRoleKey,
		}))
	}
	s.audit(ctx, actor, "member.role_changed", "membership", targetUserID, "allowed", map[string]any{"newRoleKey": newRoleKey})
	return nil
}

func (s *Service) ReassignMemberTasks(ctx context.Context, actor authorization.Actor, fromUserID, toUserID string) (int64, error) {
	if err := requireCap(actor, "work_item.write"); err != nil {
		return 0, err
	}
	var toPtr any
	if toUserID != "" && uuid.Validate(toUserID) == nil {
		toPtr = toUserID
	}
	tag, err := s.pool.Exec(ctx, `UPDATE work_items SET primary_owner_id=$3, updated_at=NOW() WHERE organization_id=$1 AND primary_owner_id=$2 AND deleted_at IS NULL`, actor.OrgID, fromUserID, toPtr)
	if err != nil {
		return 0, apperr.Internal(err)
	}
	s.audit(ctx, actor, "member.tasks_reassigned", "membership", fromUserID, "allowed", map[string]any{"toUserId": toUserID, "count": tag.RowsAffected()})
	return tag.RowsAffected(), nil
}

func (s *Service) ListFieldPermissions(ctx context.Context, actor authorization.Actor) ([]map[string]any, error) {
	if err := requireCap(actor, "role.read"); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT fp.id, r.key, r.name, fp.resource_type, fp.field_name, fp.access_level
		FROM field_permissions fp JOIN roles r ON r.id=fp.role_id
		WHERE fp.organization_id=$1 ORDER BY r.rank DESC, fp.resource_type, fp.field_name
	`, actor.OrgID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, rk, rn, rt, fn, al string
		if rows.Scan(&id, &rk, &rn, &rt, &fn, &al) == nil {
			out = append(out, map[string]any{"id": id, "roleKey": rk, "roleName": rn, "resourceType": rt, "fieldName": fn, "accessLevel": al})
		}
	}
	return out, nil
}

func (s *Service) UpsertFieldPermission(ctx context.Context, actor authorization.Actor, roleKey, resourceType, fieldName, accessLevel string) error {
	if err := requireCap(actor, "field.manage"); err != nil {
		return err
	}
	if accessLevel != "read_write" && accessLevel != "read_only" && accessLevel != "hidden" {
		return apperr.BadRequest("accessLevel must be read_write, read_only, or hidden.")
	}
	var roleID string
	if err := s.pool.QueryRow(ctx, `SELECT id FROM roles WHERE (organization_id=$1 OR organization_id IS NULL) AND key=$2 ORDER BY organization_id NULLS LAST LIMIT 1`, actor.OrgID, roleKey).Scan(&roleID); err != nil {
		return apperr.BadRequest("Role not found.")
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO field_permissions (organization_id, role_id, resource_type, field_name, access_level)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (organization_id, role_id, resource_type, field_name) DO UPDATE SET access_level=EXCLUDED.access_level, updated_at=NOW()
	`, actor.OrgID, roleID, resourceType, fieldName, accessLevel)
	if err != nil {
		return apperr.BadRequest("Invalid field permission configuration.")
	}
	s.audit(ctx, actor, "field_permission.updated", "field_permission", roleID, "allowed", map[string]any{"roleKey": roleKey, "resourceType": resourceType, "fieldName": fieldName, "accessLevel": accessLevel})
	return nil
}

func (s *Service) ListProjectRoles(ctx context.Context, actor authorization.Actor, projectID string) ([]map[string]any, error) {
	if err := requireCap(actor, "project.read"); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT pr.user_id, u.display_name, u.email, pr.project_role, pr.expires_at, r.key, r.name,
		       COALESCE((SELECT array_agg(prp.permission_key ORDER BY prp.permission_key) FROM project_role_permissions prp WHERE prp.project_role=pr.project_role), '{}'::text[])
		FROM project_roles pr
		JOIN users u ON u.id=pr.user_id
		LEFT JOIN memberships m ON m.organization_id=pr.organization_id AND m.user_id=pr.user_id AND m.deleted_at IS NULL
		LEFT JOIN roles r ON r.id=m.role_id
		WHERE pr.organization_id=$1 AND pr.project_id=$2 ORDER BY u.display_name
	`, actor.OrgID, projectID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var uid, name, em, pr string
		var orgRK, orgRN *string
		var exp *time.Time
		var eff []string
		if rows.Scan(&uid, &name, &em, &pr, &exp, &orgRK, &orgRN, &eff) == nil {
			out = append(out, map[string]any{"userId": uid, "displayName": name, "email": em, "projectRole": pr, "expiresAt": exp, "orgRoleKey": orgRK, "orgRoleName": orgRN, "effectivePermissions": eff})
		}
	}
	return out, nil
}

func (s *Service) UpsertProjectRole(ctx context.Context, actor authorization.Actor, projectID, userID, projectRole string) error {
	if err := requireCap(actor, "project.members.manage"); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO project_roles (organization_id, project_id, user_id, project_role, granted_by)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (organization_id, project_id, user_id) DO UPDATE SET project_role=EXCLUDED.project_role, granted_by=EXCLUDED.granted_by
	`, actor.OrgID, projectID, userID, projectRole, actor.UserID)
	if err != nil {
		return apperr.BadRequest("Invalid project role assignment.")
	}
	s.audit(ctx, actor, "project_role.assigned", "project", projectID, "allowed", map[string]any{"userId": userID, "projectRole": projectRole})
	return nil
}

// --- Extra HTTP Handlers ---

func (s *Service) handleUpdateDepartment(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		Name          string `json:"name"`
		Description   string `json:"description"`
		ManagerUserID string `json:"managerUserId"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	id := chi.URLParam(r, "id")
	if err := requireCap(actor, "department.manage"); err != nil {
		writeErr(w, r, err)
		return
	}
	var mgrPtr any
	if strings.TrimSpace(in.ManagerUserID) != "" {
		if uuid.Validate(in.ManagerUserID) != nil {
			writeErr(w, r, apperr.BadRequest("Invalid managerUserId."))
			return
		}
		var ok bool
		_ = s.pool.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM memberships WHERE organization_id=$1 AND user_id=$2 AND deleted_at IS NULL AND status='active')`, actor.OrgID, in.ManagerUserID).Scan(&ok)
		if !ok {
			writeErr(w, r, apperr.BadRequest("Department manager must be an active organization member."))
			return
		}
		mgrPtr = in.ManagerUserID
	}
	tag, err := s.pool.Exec(r.Context(), `UPDATE departments SET name=COALESCE(NULLIF($3,''),name), description=NULLIF($4,''), manager_user_id=$5, updated_at=NOW() WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, id, actor.OrgID, strings.TrimSpace(in.Name), strings.TrimSpace(in.Description), mgrPtr)
	if err != nil {
		writeErr(w, r, apperr.Conflict("DEPARTMENT_EXISTS", "Another active department already uses this name.", nil))
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, r, apperr.NotFound("Department not found."))
		return
	}
	s.audit(r.Context(), actor, "department.updated", "department", id, "allowed", map[string]any{"name": in.Name})
	writeOK(w, r, http.StatusOK, map[string]string{"status": "updated"})
}

func (s *Service) handleUpdateTeam(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		Name         string `json:"name"`
		Description  string `json:"description"`
		LeadUserID   string `json:"leadUserId"`
		DepartmentID string `json:"departmentId"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	id := chi.URLParam(r, "id")
	if err := requireCap(actor, "team.manage"); err != nil {
		writeErr(w, r, err)
		return
	}
	var leadPtr, deptPtr any
	if strings.TrimSpace(in.LeadUserID) != "" {
		var ok bool
		_ = s.pool.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM memberships WHERE organization_id=$1 AND user_id=$2 AND deleted_at IS NULL AND status='active')`, actor.OrgID, in.LeadUserID).Scan(&ok)
		if !ok {
			writeErr(w, r, apperr.BadRequest("Team lead must be an active organization member."))
			return
		}
		leadPtr = in.LeadUserID
	}
	if strings.TrimSpace(in.DepartmentID) != "" {
		var ok bool
		_ = s.pool.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM departments WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL)`, in.DepartmentID, actor.OrgID).Scan(&ok)
		if !ok {
			writeErr(w, r, apperr.BadRequest("Department not found in this organization."))
			return
		}
		deptPtr = in.DepartmentID
	}
	tag, err := s.pool.Exec(r.Context(), `UPDATE teams SET name=COALESCE(NULLIF($3,''),name), description=NULLIF($4,''), lead_user_id=$5, department_id=$6, updated_at=NOW() WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, id, actor.OrgID, strings.TrimSpace(in.Name), strings.TrimSpace(in.Description), leadPtr, deptPtr)
	if err != nil || tag.RowsAffected() == 0 {
		writeErr(w, r, apperr.NotFound("Team not found."))
		return
	}
	s.audit(r.Context(), actor, "team.updated", "team", id, "allowed", map[string]any{"name": in.Name})
	writeOK(w, r, http.StatusOK, map[string]string{"status": "updated"})
}

func (s *Service) handleAddTeamMember(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		UserID   string `json:"userId"`
		TeamRole string `json:"teamRole"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	if err := s.AddTeamMember(r.Context(), actor, chi.URLParam(r, "id"), in.UserID, in.TeamRole); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "added"})
}

func (s *Service) handleRemoveTeamMember(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	if err := s.RemoveTeamMember(r.Context(), actor, chi.URLParam(r, "id"), chi.URLParam(r, "userId")); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "removed"})
}

func (s *Service) handleGetEmployee(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.GetEmployee(r.Context(), actor, chi.URLParam(r, "userId"))
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleUpdateEmployee(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in map[string]any
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	if err := s.UpdateEmployeeDetails(r.Context(), actor, chi.URLParam(r, "userId"), in); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "updated"})
}

func (s *Service) handleChangeMemberRole(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		RoleKey string `json:"roleKey"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	if err := s.ChangeMemberRole(r.Context(), actor, chi.URLParam(r, "userId"), in.RoleKey); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "role_updated"})
}

func (s *Service) handleReassignTasks(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		ToUserID string `json:"toUserId"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	n, err := s.ReassignMemberTasks(r.Context(), actor, chi.URLParam(r, "userId"), in.ToUserID)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]any{"reassignedCount": n})
}

func (s *Service) handleBulkCommit(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		CSV string `json:"csv"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.CommitBulkCSV(r.Context(), actor, in.CSV)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusCreated, res)
}

func (s *Service) handleResendInvitation(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.ResendInvitation(r.Context(), actor, chi.URLParam(r, "invitationId"))
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleListFieldPermissions(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.ListFieldPermissions(r.Context(), actor)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleUpsertFieldPermission(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		RoleKey      string `json:"roleKey"`
		ResourceType string `json:"resourceType"`
		FieldName    string `json:"fieldName"`
		AccessLevel  string `json:"accessLevel"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	if err := s.UpsertFieldPermission(r.Context(), actor, in.RoleKey, in.ResourceType, in.FieldName, in.AccessLevel); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "saved"})
}

func (s *Service) handleListProjectRoles(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.ListProjectRoles(r.Context(), actor, chi.URLParam(r, "projectId"))
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleUpsertProjectRole(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		UserID      string `json:"userId"`
		ProjectRole string `json:"projectRole"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	if err := s.UpsertProjectRole(r.Context(), actor, chi.URLParam(r, "projectId"), in.UserID, in.ProjectRole); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "saved"})
}
