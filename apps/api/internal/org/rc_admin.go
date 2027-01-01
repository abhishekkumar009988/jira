package org

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/projectos/api/internal/authorization"
	"github.com/projectos/api/internal/email"
	apperr "github.com/projectos/api/internal/errors"
)

func (s *Service) SetNotifier(fn func()) { s.notify = fn }

func (s *Service) emitOutbox(ctx context.Context, orgID, eventType, aggType, aggID string, payload map[string]any) {
	if orgID == "" || uuid.Validate(orgID) != nil {
		return
	}
	b, _ := json.Marshal(payload)
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO outbox_events (organization_id, event_type, aggregate_type, aggregate_id, payload)
		VALUES ($1,$2,$3,$4,$5)
	`, orgID, eventType, aggType, aggID, b)
	if s.notify != nil {
		s.notify()
	}
}

func (s *Service) RegisterRCRoutes(authed chi.Router) {
	// Employee Details, Secondary Roles, Remove, Task Reassignment
	authed.Get("/employees/{userId}/details", s.handleGetEmployeeDetails)
	authed.Delete("/employees/{userId}", s.handleRemoveEmployee)
	authed.Post("/employees/{userId}/roles", s.handleAssignSecondaryRole)
	authed.Delete("/employees/{userId}/roles/{roleKey}", s.handleRemoveSecondaryRole)
	authed.Get("/employees/{userId}/assignments", s.handleGetEmployeeAssignments)
	authed.Post("/employees/{userId}/reassign-tasks/batch", s.handleBatchReassignTasks)

	// Departments complete lifecycle
	authed.Get("/departments/{id}", s.handleGetDepartmentDetail)
	authed.Post("/departments/{id}/members", s.handleAssignDeptMember)
	authed.Delete("/departments/{id}/members/{userId}", s.handleRemoveDeptMember)
	authed.Get("/departments/{id}/archive-impact", s.handleDeptArchiveImpact)
	authed.Post("/departments/{id}/archive", s.handleArchiveDepartment)
	authed.Post("/departments/{id}/restore", s.handleRestoreDepartment)

	// Teams complete lifecycle
	authed.Get("/teams/{id}", s.handleGetTeamDetail)
	authed.Post("/teams/{id}/archive", s.handleArchiveTeam)
	authed.Post("/teams/{id}/restore", s.handleRestoreTeam)

	// Field permissions catalog, bulk update & reset
	authed.Get("/rbac/field-catalog", s.handleFieldCatalog)
	authed.Post("/rbac/field-permissions/bulk", s.handleBulkFieldPermissions)
	authed.Delete("/rbac/field-permissions/{roleKey}/{resourceType}/{fieldName}", s.handleResetFieldPermission)

	// Project role delete
	authed.Delete("/projects/{projectId}/roles/{userId}", s.handleDeleteProjectRole)

	// Custom role permission matrix update
	authed.Put("/rbac/roles/{roleKey}/permissions", s.handleUpdateCustomRolePermissions)

	// Enhanced onboarding reality check
	authed.Get("/organizations/onboarding/status", s.handleOnboardingDetailed)
}

// FieldAccessMap returns explicit access_level overrides ("read_write"|"read_only"|"hidden") for caller's role in org.
func (s *Service) FieldAccessMap(ctx context.Context, actor authorization.Actor, resourceType string) map[string]string {
	out := map[string]string{}
	if actor.RoleKey == "owner" {
		return out
	}
	rows, err := s.pool.Query(ctx, `
		SELECT fp.field_name, fp.access_level
		FROM field_permissions fp
		JOIN roles r ON r.id = fp.role_id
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

func isFieldHidden(access map[string]string, field string) bool {
	return access[field] == "hidden"
}

func isFieldReadOnlyOrHidden(access map[string]string, field string) bool {
	return access[field] == "hidden" || access[field] == "read_only"
}

// --- 1. Complete Employee Details ---

func (s *Service) GetEmployeeDetails(ctx context.Context, actor authorization.Actor, targetUserID string) (map[string]any, error) {
	if err := requireCap(actor, "member.read"); err != nil {
		return nil, err
	}
	if uuid.Validate(targetUserID) != nil {
		return nil, apperr.BadRequest("Invalid employee userId.")
	}
	access := s.FieldAccessMap(ctx, actor, "employee")

	var uid, emailAddr, full, disp, mStatus, accStatus, rk, rn, title, dept, empType, tz, phone, loc, empCode string
	var deptID, mgrID, mgrName, suspReason, offNotes *string
	var mfa bool
	var joined time.Time
	var joinedOn *time.Time
	var suspAt, offAt *time.Time
	var membershipID string
	err := s.pool.QueryRow(ctx, `
		SELECT m.id, u.id, u.email, u.full_name, u.display_name, m.status, u.account_status,
		       r.key, r.name,
		       COALESCE(ep.job_title, u.job_title, ''),
		       COALESCE(d.name, u.department, ''),
		       ep.department_id::text,
		       ep.manager_user_id::text,
		       mu.display_name,
		       COALESCE(ep.employment_type,'full_time'),
		       COALESCE(ep.employee_code,''),
		       COALESCE(ep.timezone,'UTC'),
		       COALESCE(ep.phone,''),
		       COALESCE(ep.location,''),
		       u.mfa_enabled,
		       m.joined_at,
		       ep.joined_on,
		       ep.suspended_at,
		       ep.suspended_reason,
		       ep.offboarded_at,
		       ep.offboarding_notes
		FROM memberships m
		JOIN users u ON u.id=m.user_id
		JOIN roles r ON r.id=m.role_id
		LEFT JOIN employee_profiles ep ON ep.organization_id=m.organization_id AND ep.user_id=m.user_id
		LEFT JOIN departments d ON d.id=ep.department_id
		LEFT JOIN users mu ON mu.id=ep.manager_user_id
		WHERE m.organization_id=$1 AND m.user_id=$2 AND m.deleted_at IS NULL
	`, actor.OrgID, targetUserID).Scan(
		&membershipID, &uid, &emailAddr, &full, &disp, &mStatus, &accStatus,
		&rk, &rn, &title, &dept, &deptID, &mgrID, &mgrName,
		&empType, &empCode, &tz, &phone, &loc, &mfa,
		&joined, &joinedOn, &suspAt, &suspReason, &offAt, &offNotes,
	)
	if err != nil {
		return nil, apperr.NotFound("Employee not found in this organization.")
	}

	var invStatus *string
	_ = s.pool.QueryRow(ctx, `
		SELECT status FROM organization_invitations
		WHERE organization_id=$1 AND lower(email)=lower($2)
		ORDER BY created_at DESC LIMIT 1
	`, actor.OrgID, emailAddr).Scan(&invStatus)

	profile := map[string]any{
		"membershipId":   membershipID,
		"userId":         uid,
		"fullName":       full,
		"displayName":    disp,
		"status":         mStatus,
		"accountStatus":  accStatus,
		"roleKey":        rk,
		"roleName":       rn,
		"department":     dept,
		"departmentId":   deptID,
		"managerUserId":  mgrID,
		"managerName":    mgrName,
		"employmentType": empType,
		"joinedAt":       joined,
		"joinedOn":       joinedOn,
		"suspendedAt":    suspAt,
		"suspendedReason": suspReason,
		"offboardedAt":   offAt,
		"offboardingNotes": offNotes,
		"invitationStatus": invStatus,
	}
	// Privacy: expose MFA status only to self or security.read holders
	if actor.UserID == uid || actor.HasCapability("security.read") {
		profile["mfaEnabled"] = mfa
	}
	// Strictly omit hidden fields from API JSON so unauthorized browsers never receive them!
	if !isFieldHidden(access, "email") {
		profile["email"] = emailAddr
	}
	if !isFieldHidden(access, "employee_code") {
		profile["employeeCode"] = empCode
	}
	if !isFieldHidden(access, "job_title") {
		profile["jobTitle"] = title
	}
	if !isFieldHidden(access, "phone") {
		profile["phone"] = phone
	}
	if !isFieldHidden(access, "location") {
		profile["location"] = loc
	}
	if !isFieldHidden(access, "timezone") {
		profile["timezone"] = tz
	}

	// Teams
	teams := []map[string]any{}
	if tRows, err := s.pool.Query(ctx, `
		SELECT t.id, t.key, t.name, tm.team_role
		FROM team_members tm JOIN teams t ON t.id=tm.team_id
		WHERE tm.organization_id=$1 AND tm.user_id=$2 AND t.deleted_at IS NULL
		ORDER BY t.name
	`, actor.OrgID, targetUserID); err == nil {
		for tRows.Next() {
			var tid, tk, tn, tr string
			if tRows.Scan(&tid, &tk, &tn, &tr) == nil {
				teams = append(teams, map[string]any{"teamId": tid, "key": tk, "name": tn, "teamRole": tr})
			}
		}
		tRows.Close()
	}

	// Secondary roles (membership_roles) + primary
	roles := []map[string]any{{"roleKey": rk, "roleName": rn, "isPrimary": true}}
	if rRows, err := s.pool.Query(ctx, `
		SELECT r.key, r.name, mr.assigned_at
		FROM membership_roles mr JOIN roles r ON r.id=mr.role_id
		WHERE mr.organization_id=$1 AND mr.membership_id=$2
		ORDER BY r.rank DESC, r.name
	`, actor.OrgID, membershipID); err == nil {
		for rRows.Next() {
			var srk, srn string
			var at time.Time
			if rRows.Scan(&srk, &srn, &at) == nil && srk != rk {
				roles = append(roles, map[string]any{"roleKey": srk, "roleName": srn, "isPrimary": false, "assignedAt": at})
			}
		}
		rRows.Close()
	}

	// Assigned / led projects + project_roles
	projects := []map[string]any{}
	if pRows, err := s.pool.Query(ctx, `
		SELECT p.id, p.key, p.name, p.status,
		       (p.lead_id = $2) AS is_lead,
		       pr.project_role
		FROM projects p
		LEFT JOIN project_roles pr ON pr.organization_id=p.organization_id AND pr.project_id=p.id AND pr.user_id=$2
		LEFT JOIN project_members pm ON pm.organization_id=p.organization_id AND pm.project_id=p.id AND pm.user_id=$2
		WHERE p.organization_id=$1 AND p.deleted_at IS NULL
		  AND (p.lead_id=$2 OR pr.id IS NOT NULL OR pm.user_id IS NOT NULL)
		ORDER BY p.name
	`, actor.OrgID, targetUserID); err == nil {
		for pRows.Next() {
			var pid, pk, pn, pst string
			var isLead bool
			var prole *string
			if pRows.Scan(&pid, &pk, &pn, &pst, &isLead, &prole) == nil {
				projects = append(projects, map[string]any{"id": pid, "key": pk, "name": pn, "status": pst, "isLead": isLead, "projectRole": prole})
			}
		}
		pRows.Close()
	}

	// Assigned work items
	assignments, _ := s.getAssignmentsInternal(ctx, actor.OrgID, targetUserID)

	// Authorized activity history (only if caller has audit.read or member.manage)
	activity := []map[string]any{}
	if actor.HasCapability("audit.read") || actor.HasCapability("member.manage") {
		if aRows, err := s.pool.Query(ctx, `
			SELECT a.id, COALESCE(u.display_name,'System'), a.action, a.resource_type, a.outcome, a.details, a.created_at
			FROM audit_logs a LEFT JOIN users u ON u.id=a.actor_id
			WHERE a.organization_id=$1 AND (a.actor_id=$2 OR a.resource_id=$2)
			ORDER BY a.created_at DESC LIMIT 25
		`, actor.OrgID, targetUserID); err == nil {
			for aRows.Next() {
				var id, an, act, rt, out string
				var det map[string]any
				var ts time.Time
				if aRows.Scan(&id, &an, &act, &rt, &out, &det, &ts) == nil {
					activity = append(activity, map[string]any{"id": id, "actorName": an, "action": act, "resourceType": rt, "outcome": out, "details": det, "createdAt": ts})
				}
			}
			aRows.Close()
		}
	}

	return map[string]any{
		"profile":     profile,
		"fieldAccess": access,
		"teams":       teams,
		"roles":       roles,
		"projects":    projects,
		"assignments": assignments,
		"activity":    activity,
	}, nil
}

func (s *Service) UpdateEmployeeDetails(ctx context.Context, actor authorization.Actor, targetUserID string, in map[string]any) error {
	if err := requireCap(actor, "member.manage"); err != nil {
		return err
	}
	if uuid.Validate(targetUserID) != nil {
		return apperr.BadRequest("Invalid employee userId.")
	}
	access := s.FieldAccessMap(ctx, actor, "employee")
	checkRW := func(key, fieldName string) error {
		if _, present := in[key]; present && isFieldReadOnlyOrHidden(access, fieldName) {
			return apperr.Forbidden("Field permission denied: cannot modify " + fieldName + ".")
		}
		return nil
	}
	for k, fn := range map[string]string{
		"phone": "phone", "location": "location", "timezone": "timezone",
		"jobTitle": "job_title", "employeeCode": "employee_code",
	} {
		if err := checkRW(k, fn); err != nil {
			return err
		}
	}

	var deptPtr, mgrPtr, joinedPtr any
	if rawDept, ok := in["departmentId"].(string); ok && rawDept != "" {
		if uuid.Validate(rawDept) != nil {
			return apperr.BadRequest("Invalid departmentId.")
		}
		var okDept bool
		_ = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM departments WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL)`, rawDept, actor.OrgID).Scan(&okDept)
		if !okDept {
			return apperr.BadRequest("Department not found in this organization.")
		}
		deptPtr = rawDept
	}
	if rawMgr, ok := in["managerUserId"].(string); ok && rawMgr != "" {
		if rawMgr == targetUserID {
			return apperr.BadRequest("An employee cannot be their own reporting manager.")
		}
		var okMgr bool
		_ = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM memberships WHERE organization_id=$1 AND user_id=$2 AND deleted_at IS NULL AND status='active')`, actor.OrgID, rawMgr).Scan(&okMgr)
		if !okMgr {
			return apperr.BadRequest("Reporting manager must be an active member of this organization.")
		}
		mgrPtr = rawMgr
	}
	if rawJoin, ok := in["joinedOn"].(string); ok && rawJoin != "" {
		if t, err := time.Parse("2006-01-02", rawJoin); err == nil {
			joinedPtr = t
		} else {
			return apperr.BadRequest("joinedOn must use YYYY-MM-DD format.")
		}
	}
	strField := func(k string) string {
		if v, ok := in[k].(string); ok {
			return strings.TrimSpace(v)
		}
		return ""
	}
	empType := strField("employmentType")
	if empType != "" && empType != "full_time" && empType != "part_time" && empType != "contractor" && empType != "intern" && empType != "client" && empType != "guest" {
		return apperr.BadRequest("Invalid employmentType.")
	}
	if empType == "" {
		empType = "full_time"
	}

	// Ensure profile row exists, then selectively update only keys passed in body.
	_, _ = s.pool.Exec(ctx, `INSERT INTO employee_profiles (organization_id, user_id) VALUES ($1,$2) ON CONFLICT (organization_id, user_id) DO NOTHING`, actor.OrgID, targetUserID)

	if _, ok := in["jobTitle"]; ok {
		_, _ = s.pool.Exec(ctx, `UPDATE employee_profiles SET job_title=NULLIF($3,''), updated_at=NOW() WHERE organization_id=$1 AND user_id=$2`, actor.OrgID, targetUserID, strField("jobTitle"))
	}
	if _, ok := in["employeeCode"]; ok {
		_, _ = s.pool.Exec(ctx, `UPDATE employee_profiles SET employee_code=NULLIF($3,''), updated_at=NOW() WHERE organization_id=$1 AND user_id=$2`, actor.OrgID, targetUserID, strField("employeeCode"))
	}
	if _, ok := in["phone"]; ok {
		_, _ = s.pool.Exec(ctx, `UPDATE employee_profiles SET phone=NULLIF($3,''), updated_at=NOW() WHERE organization_id=$1 AND user_id=$2`, actor.OrgID, targetUserID, strField("phone"))
	}
	if _, ok := in["location"]; ok {
		_, _ = s.pool.Exec(ctx, `UPDATE employee_profiles SET location=NULLIF($3,''), updated_at=NOW() WHERE organization_id=$1 AND user_id=$2`, actor.OrgID, targetUserID, strField("location"))
	}
	if _, ok := in["timezone"]; ok {
		tz := strField("timezone")
		if tz == "" {
			tz = "UTC"
		}
		_, _ = s.pool.Exec(ctx, `UPDATE employee_profiles SET timezone=$3, updated_at=NOW() WHERE organization_id=$1 AND user_id=$2`, actor.OrgID, targetUserID, tz)
	}
	if _, ok := in["employmentType"]; ok {
		_, _ = s.pool.Exec(ctx, `UPDATE employee_profiles SET employment_type=$3, updated_at=NOW() WHERE organization_id=$1 AND user_id=$2`, actor.OrgID, targetUserID, empType)
	}
	if _, ok := in["departmentId"]; ok {
		_, _ = s.pool.Exec(ctx, `UPDATE employee_profiles SET department_id=$3, updated_at=NOW() WHERE organization_id=$1 AND user_id=$2`, actor.OrgID, targetUserID, deptPtr)
	}
	if _, ok := in["managerUserId"]; ok {
		_, _ = s.pool.Exec(ctx, `UPDATE employee_profiles SET manager_user_id=$3, updated_at=NOW() WHERE organization_id=$1 AND user_id=$2`, actor.OrgID, targetUserID, mgrPtr)
	}
	if _, ok := in["joinedOn"]; ok {
		_, _ = s.pool.Exec(ctx, `UPDATE employee_profiles SET joined_on=$3, updated_at=NOW() WHERE organization_id=$1 AND user_id=$2`, actor.OrgID, targetUserID, joinedPtr)
	}

	s.audit(ctx, actor, "employee.profile_updated", "membership", targetUserID, "allowed", map[string]any{"fieldsUpdated": len(in)})
	return nil
}

func (s *Service) AssignSecondaryRole(ctx context.Context, actor authorization.Actor, targetUserID, roleKey string) error {
	if err := requireCap(actor, "member.manage"); err != nil {
		return err
	}
	if roleKey == "owner" && actor.RoleKey != "owner" {
		return apperr.Forbidden("Only an owner can assign the owner role.")
	}
	var membershipID, roleID string
	var roleRank int
	if err := s.pool.QueryRow(ctx, `SELECT id FROM memberships WHERE organization_id=$1 AND user_id=$2 AND deleted_at IS NULL`, actor.OrgID, targetUserID).Scan(&membershipID); err != nil {
		return apperr.NotFound("Member not found in this organization.")
	}
	if err := s.pool.QueryRow(ctx, `SELECT id, COALESCE(rank,50) FROM roles WHERE (organization_id=$1 OR organization_id IS NULL) AND key=$2 ORDER BY organization_id NULLS LAST LIMIT 1`, actor.OrgID, strings.TrimSpace(roleKey)).Scan(&roleID, &roleRank); err != nil {
		return apperr.BadRequest("Role not found.")
	}
	if actor.RoleKey != "owner" && actor.RoleRank > 0 && roleRank >= actor.RoleRank {
		s.audit(ctx, actor, "role.escalation_blocked", "membership", targetUserID, "denied", map[string]any{"attemptedRole": roleKey})
		return apperr.Forbidden("Privilege escalation blocked: cannot assign a role equal or higher than your own.")
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO membership_roles (organization_id, membership_id, role_id, assigned_by)
		VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING
	`, actor.OrgID, membershipID, roleID, actor.UserID)
	if err != nil {
		return apperr.Internal(err)
	}
	if s.cache != nil {
		s.cache.InvalidateMemberPermissions(ctx, actor.OrgID, targetUserID)
	}
	s.audit(ctx, actor, "member.secondary_role_assigned", "membership", targetUserID, "allowed", map[string]any{"roleKey": roleKey})
	return nil
}

func (s *Service) RemoveSecondaryRole(ctx context.Context, actor authorization.Actor, targetUserID, roleKey string) error {
	if err := requireCap(actor, "member.manage"); err != nil {
		return err
	}
	var membershipID string
	if err := s.pool.QueryRow(ctx, `SELECT id FROM memberships WHERE organization_id=$1 AND user_id=$2 AND deleted_at IS NULL`, actor.OrgID, targetUserID).Scan(&membershipID); err != nil {
		return apperr.NotFound("Member not found.")
	}
	_, _ = s.pool.Exec(ctx, `
		DELETE FROM membership_roles mr USING roles r
		WHERE mr.role_id=r.id AND mr.organization_id=$1 AND mr.membership_id=$2 AND r.key=$3
	`, actor.OrgID, membershipID, roleKey)
	if s.cache != nil {
		s.cache.InvalidateMemberPermissions(ctx, actor.OrgID, targetUserID)
	}
	s.audit(ctx, actor, "member.secondary_role_removed", "membership", targetUserID, "allowed", map[string]any{"roleKey": roleKey})
	return nil
}

// RemoveEmployee soft-deletes organization membership ONLY — preserving historical work_items/audit authorship and other org memberships.
func (s *Service) RemoveEmployee(ctx context.Context, actor authorization.Actor, targetUserID, reason string) error {
	if err := requireCap(actor, "member.manage"); err != nil {
		return err
	}
	if targetUserID == actor.UserID {
		return apperr.BadRequest("You cannot remove your own account.")
	}
	var roleKey string
	if err := s.pool.QueryRow(ctx, `SELECT r.key FROM memberships m JOIN roles r ON r.id=m.role_id WHERE m.organization_id=$1 AND m.user_id=$2 AND m.deleted_at IS NULL`, actor.OrgID, targetUserID).Scan(&roleKey); err != nil {
		return apperr.NotFound("Member not found in this organization.")
	}
	if roleKey == "owner" {
		return apperr.Forbidden("Last owner protection: transfer ownership before removing an owner.")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return apperr.Internal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, _ = tx.Exec(ctx, `UPDATE memberships SET deleted_at=NOW(), deleted_by=$3, status='offboarded', offboarded_at=NOW() WHERE organization_id=$1 AND user_id=$2`, actor.OrgID, targetUserID, actor.UserID)
	_, _ = tx.Exec(ctx, `UPDATE work_items SET primary_owner_id=NULL, updated_at=NOW() WHERE organization_id=$1 AND primary_owner_id=$2 AND deleted_at IS NULL`, actor.OrgID, targetUserID)
	_, _ = tx.Exec(ctx, `UPDATE authentication_sessions SET revoked_at=NOW(), revoked_reason='member_removed' WHERE user_id=$1 AND active_organization_id=$2 AND revoked_at IS NULL`, targetUserID, actor.OrgID)
	_, _ = tx.Exec(ctx, `DELETE FROM team_members WHERE organization_id=$1 AND user_id=$2`, actor.OrgID, targetUserID)
	if err := tx.Commit(ctx); err != nil {
		return apperr.Internal(err)
	}
	if s.hub != nil {
		s.hub.RevokeUser(actor.OrgID, targetUserID)
	}
	if s.cache != nil {
		s.cache.InvalidateMemberPermissions(ctx, actor.OrgID, targetUserID)
	}
	s.audit(ctx, actor, "member.removed", "membership", targetUserID, "allowed", map[string]any{"reason": reason})
	return nil
}

// --- 2. Complete Task Reassignment ---

func (s *Service) getAssignmentsInternal(ctx context.Context, orgID, userID string) (map[string]any, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT w.id, w.item_key, w.summary, w.priority, w.severity, w.is_blocked,
		       w.due_date, w.updated_at, w.project_id, p.key, p.name,
		       wt.key, st.name, st.category
		FROM work_items w
		JOIN projects p ON p.id=w.project_id
		JOIN work_types wt ON wt.id=w.work_type_id
		JOIN statuses st ON st.id=w.status_id
		WHERE w.organization_id=$1 AND w.primary_owner_id=$2 AND w.deleted_at IS NULL
		ORDER BY w.updated_at DESC
	`, orgID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []map[string]any{}
	total, openCnt, inProgCnt, bugsCnt, overdueCnt, blockedCnt := 0, 0, 0, 0, 0, 0
	today := time.Now().UTC().Truncate(24 * time.Hour)
	for rows.Next() {
		var id, ikey, sum, pri, sev, pid, pkey, pname, wtkey, stname, stcat string
		var blocked bool
		var due *time.Time
		var upd time.Time
		if rows.Scan(&id, &ikey, &sum, &pri, &sev, &blocked, &due, &upd, &pid, &pkey, &pname, &wtkey, &stname, &stcat) == nil {
			isDone := stcat == "done"
			isOverdue := due != nil && !isDone && due.Before(today)
			total++
			if !isDone {
				openCnt++
			}
			if stcat == "in_progress" {
				inProgCnt++
			}
			if wtkey == "bug" && !isDone {
				bugsCnt++
			}
			if isOverdue {
				overdueCnt++
			}
			if blocked && !isDone {
				blockedCnt++
			}
			items = append(items, map[string]any{
				"id": id, "key": ikey, "summary": sum, "priority": pri, "severity": sev,
				"isBlocked": blocked, "isOverdue": isOverdue, "dueDate": due, "updatedAt": upd,
				"projectId": pid, "projectKey": pkey, "projectName": pname,
				"workTypeKey": wtkey, "statusName": stname, "statusCategory": stcat,
			})
		}
	}

	ledProjects := []map[string]any{}
	if pr, err := s.pool.Query(ctx, `SELECT id, key, name, status FROM projects WHERE organization_id=$1 AND lead_id=$2 AND deleted_at IS NULL ORDER BY name`, orgID, userID); err == nil {
		for pr.Next() {
			var pid, pk, pn, pst string
			if pr.Scan(&pid, &pk, &pn, &pst) == nil {
				ledProjects = append(ledProjects, map[string]any{"id": pid, "key": pk, "name": pn, "status": pst})
			}
		}
		pr.Close()
	}

	return map[string]any{
		"summary": map[string]int{
			"total":                 total,
			"open":                  openCnt,
			"inProgress":            inProgCnt,
			"bugs":                  bugsCnt,
			"overdue":               overdueCnt,
			"blocked":               blockedCnt,
			"projectOwnershipCount": len(ledProjects),
		},
		"workItems":   items,
		"ledProjects": ledProjects,
	}, nil
}

func (s *Service) GetEmployeeAssignments(ctx context.Context, actor authorization.Actor, userID string) (map[string]any, error) {
	if err := requireCap(actor, "member.read"); err != nil {
		return nil, err
	}
	res, err := s.getAssignmentsInternal(ctx, actor.OrgID, userID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	// Eligible replacement employees in the same active organization only
	repl := []map[string]any{}
	if rows, err := s.pool.Query(ctx, `
		SELECT u.id, u.display_name, u.email, r.name
		FROM memberships m JOIN users u ON u.id=m.user_id JOIN roles r ON r.id=m.role_id
		WHERE m.organization_id=$1 AND m.deleted_at IS NULL AND m.status='active' AND m.user_id<>$2 AND r.key NOT IN ('client','guest')
		ORDER BY u.display_name
	`, actor.OrgID, userID); err == nil {
		for rows.Next() {
			var uid, dn, em, rn string
			if rows.Scan(&uid, &dn, &em, &rn) == nil {
				repl = append(repl, map[string]any{"userId": uid, "displayName": dn, "email": em, "roleName": rn})
			}
		}
		rows.Close()
	}
	res["eligibleReplacements"] = repl
	return res, nil
}

type BatchReassignItem struct {
	WorkItemID        string  `json:"workItemId"`
	ToUserID          *string `json:"toUserId"`
	ExpectedUpdatedAt *string `json:"expectedUpdatedAt"`
}

type ProjectLeadTransfer struct {
	ProjectID string  `json:"projectId"`
	ToUserID  *string `json:"toUserId"`
}

func (s *Service) BatchReassignTasks(ctx context.Context, actor authorization.Actor, fromUserID string, items []BatchReassignItem, transfers []ProjectLeadTransfer) (map[string]any, error) {
	if err := requireCap(actor, "work_item.write"); err != nil {
		return nil, err
	}
	if len(items) == 0 && len(transfers) == 0 {
		return nil, apperr.BadRequest("Select at least one work item or project ownership transfer.")
	}

	// Validate every replacement user belongs actively to THIS organization (no cross-org reassignment!).
	targetSet := map[string]bool{}
	for _, it := range items {
		if it.ToUserID != nil && *it.ToUserID != "" {
			if uuid.Validate(*it.ToUserID) != nil {
				return nil, apperr.BadRequest("Invalid replacement userId.")
			}
			targetSet[*it.ToUserID] = true
		}
	}
	for _, tr := range transfers {
		if tr.ToUserID != nil && *tr.ToUserID != "" {
			if uuid.Validate(*tr.ToUserID) != nil {
				return nil, apperr.BadRequest("Invalid project lead userId.")
			}
			targetSet[*tr.ToUserID] = true
		}
	}
	for uid := range targetSet {
		var okMember bool
		_ = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM memberships m JOIN roles r ON r.id=m.role_id WHERE m.organization_id=$1 AND m.user_id=$2 AND m.status='active' AND m.deleted_at IS NULL AND r.key NOT IN ('client','guest'))`, actor.OrgID, uid).Scan(&okMember)
		if !okMember {
			return nil, apperr.Forbidden("Replacement employee must be an active internal member of this organization.")
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	reassigned := 0
	unassigned := 0
	notifiedUsers := map[string]int{}
	for _, it := range items {
		if uuid.Validate(it.WorkItemID) != nil {
			return nil, apperr.BadRequest("Invalid workItemId.")
		}
		var itemKey string
		var curUpdated time.Time
		if err := tx.QueryRow(ctx, `SELECT item_key, updated_at FROM work_items WHERE id=$1 AND organization_id=$2 AND primary_owner_id=$3 AND deleted_at IS NULL FOR UPDATE`, it.WorkItemID, actor.OrgID, fromUserID).Scan(&itemKey, &curUpdated); err != nil {
			return nil, apperr.Conflict("CONCURRENT_MODIFICATION", "One or more selected items were already reassigned or modified.", nil)
		}
		if it.ExpectedUpdatedAt != nil && *it.ExpectedUpdatedAt != "" {
			if expT, perr := time.Parse(time.RFC3339Nano, *it.ExpectedUpdatedAt); perr == nil {
				if curUpdated.Sub(expT).Abs() > time.Second {
					return nil, apperr.Conflict("CONCURRENT_MODIFICATION", fmt.Sprintf("%s was updated concurrently; refresh and retry.", itemKey), nil)
				}
			}
		}
		var toPtr any
		if it.ToUserID != nil && *it.ToUserID != "" {
			toPtr = *it.ToUserID
			notifiedUsers[*it.ToUserID]++
			reassigned++
		} else {
			unassigned++
		}
		// Never touch reporter_id — historical authorship stays permanently preserved!
		if _, err := tx.Exec(ctx, `UPDATE work_items SET primary_owner_id=$3, version=version+1, updated_at=NOW() WHERE id=$1 AND organization_id=$2`, it.WorkItemID, actor.OrgID, toPtr); err != nil {
			return nil, apperr.Internal(err)
		}
		summary := fmt.Sprintf("Reassigned %s from previous owner", itemKey)
		if toPtr == nil {
			summary = fmt.Sprintf("Unassigned %s during member transition", itemKey)
		}
		_, _ = tx.Exec(ctx, `INSERT INTO activity_logs (organization_id, entity_type, entity_id, entity_key, action, actor_id, summary) VALUES ($1,'work_item',$2,$3,'work_item.reassigned',$4,$5)`, actor.OrgID, it.WorkItemID, itemKey, actor.UserID, summary)
	}

	transferredProjects := 0
	for _, tr := range transfers {
		var toPtr any
		if tr.ToUserID != nil && *tr.ToUserID != "" {
			toPtr = *tr.ToUserID
		}
		tag, err := tx.Exec(ctx, `UPDATE projects SET lead_id=$3, version=version+1, updated_at=NOW() WHERE id=$1 AND organization_id=$2 AND lead_id=$4 AND deleted_at IS NULL`, tr.ProjectID, actor.OrgID, toPtr, fromUserID)
		if err != nil {
			return nil, apperr.Internal(err)
		}
		if tag.RowsAffected() > 0 {
			transferredProjects++
		}
	}

	for uid, cnt := range notifiedUsers {
		_, _ = tx.Exec(ctx, `
			INSERT INTO notifications (organization_id, recipient_id, kind, title, body)
			VALUES ($1,$2,'task_reassigned',$3,$4)
		`, actor.OrgID, uid, fmt.Sprintf("%d work item(s) reassigned to you", cnt), "An administrator reassigned open work items to your queue.")
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}
	s.audit(ctx, actor, "member.tasks_batch_reassigned", "membership", fromUserID, "allowed", map[string]any{"reassigned": reassigned, "unassigned": unassigned, "projectsTransferred": transferredProjects})
	s.emitOutbox(ctx, actor.OrgID, "work_item.batch_reassigned", "membership", fromUserID, map[string]any{"reassigned": reassigned, "unassigned": unassigned})
	return map[string]any{"reassignedCount": reassigned, "unassignedCount": unassigned, "projectsTransferred": transferredProjects}, nil
}

// --- 3. Complete Department Management ---

func (s *Service) GetDepartmentDetail(ctx context.Context, actor authorization.Actor, id string) (map[string]any, error) {
	if err := requireCap(actor, "department.read"); err != nil {
		return nil, err
	}
	var did, name, code, mgrName string
	var desc, mgrID *string
	var delAt *time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT d.id, d.name, d.code, d.description, d.manager_user_id::text, COALESCE(u.display_name,''), d.deleted_at
		FROM departments d LEFT JOIN users u ON u.id=d.manager_user_id
		WHERE d.id=$1 AND d.organization_id=$2
	`, id, actor.OrgID).Scan(&did, &name, &code, &desc, &mgrID, &mgrName, &delAt)
	if err != nil {
		return nil, apperr.NotFound("Department not found.")
	}
	members := []map[string]any{}
	if rows, err := s.pool.Query(ctx, `
		SELECT u.id, u.display_name, u.email, COALESCE(ep.job_title,''), m.status
		FROM employee_profiles ep
		JOIN users u ON u.id=ep.user_id
		JOIN memberships m ON m.organization_id=ep.organization_id AND m.user_id=ep.user_id AND m.deleted_at IS NULL
		WHERE ep.organization_id=$1 AND ep.department_id=$2
		ORDER BY u.display_name
	`, actor.OrgID, id); err == nil {
		for rows.Next() {
			var uid, dn, em, jt, st string
			if rows.Scan(&uid, &dn, &em, &jt, &st) == nil {
				members = append(members, map[string]any{"userId": uid, "displayName": dn, "email": em, "jobTitle": jt, "status": st})
			}
		}
		rows.Close()
	}
	return map[string]any{
		"id": did, "name": name, "code": code, "description": desc,
		"managerUserId": mgrID, "managerName": mgrName, "isArchived": delAt != nil,
		"deletedAt": delAt, "memberCount": len(members), "members": members,
	}, nil
}

func (s *Service) AssignDeptMember(ctx context.Context, actor authorization.Actor, deptID, userID string) error {
	if err := requireCap(actor, "department.manage"); err != nil {
		return err
	}
	var ok bool
	_ = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM departments WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL)`, deptID, actor.OrgID).Scan(&ok)
	if !ok {
		return apperr.NotFound("Active department not found.")
	}
	var memOk bool
	_ = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM memberships WHERE organization_id=$1 AND user_id=$2 AND deleted_at IS NULL)`, actor.OrgID, userID).Scan(&memOk)
	if !memOk {
		return apperr.BadRequest("Employee must belong to this organization.")
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO employee_profiles (organization_id, user_id, department_id)
		VALUES ($1,$2,$3) ON CONFLICT (organization_id, user_id) DO UPDATE SET department_id=EXCLUDED.department_id, updated_at=NOW()
	`, actor.OrgID, userID, deptID)
	if err != nil {
		return apperr.Internal(err)
	}
	s.audit(ctx, actor, "department.member_assigned", "department", deptID, "allowed", map[string]any{"userId": userID})
	return nil
}

func (s *Service) RemoveDeptMember(ctx context.Context, actor authorization.Actor, deptID, userID string) error {
	if err := requireCap(actor, "department.manage"); err != nil {
		return err
	}
	_, _ = s.pool.Exec(ctx, `UPDATE employee_profiles SET department_id=NULL, updated_at=NOW() WHERE organization_id=$1 AND department_id=$2 AND user_id=$3`, actor.OrgID, deptID, userID)
	s.audit(ctx, actor, "department.member_removed", "department", deptID, "allowed", map[string]any{"userId": userID})
	return nil
}

func (s *Service) DeptArchiveImpact(ctx context.Context, actor authorization.Actor, deptID string) (map[string]any, error) {
	if err := requireCap(actor, "department.read"); err != nil {
		return nil, err
	}
	det, err := s.GetDepartmentDetail(ctx, actor, deptID)
	if err != nil {
		return nil, err
	}
	alts := []map[string]any{}
	if rows, err := s.pool.Query(ctx, `SELECT id, name, code FROM departments WHERE organization_id=$1 AND id<>$2 AND deleted_at IS NULL ORDER BY name`, actor.OrgID, deptID); err == nil {
		for rows.Next() {
			var aid, an, ac string
			if rows.Scan(&aid, &an, &ac) == nil {
				alts = append(alts, map[string]any{"id": aid, "name": an, "code": ac})
			}
		}
		rows.Close()
	}
	return map[string]any{"affectedEmployees": det["members"], "affectedCount": det["memberCount"], "alternativeDepartments": alts}, nil
}

func (s *Service) ArchiveDepartment(ctx context.Context, actor authorization.Actor, deptID, reassignToID string) error {
	if err := requireCap(actor, "department.manage"); err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return apperr.Internal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if reassignToID != "" {
		if reassignToID == deptID || uuid.Validate(reassignToID) != nil {
			return apperr.BadRequest("Invalid reassignment department.")
		}
		var ok bool
		_ = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM departments WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL)`, reassignToID, actor.OrgID).Scan(&ok)
		if !ok {
			return apperr.BadRequest("Reassignment department not found or archived.")
		}
		_, _ = tx.Exec(ctx, `UPDATE employee_profiles SET department_id=$3, updated_at=NOW() WHERE organization_id=$1 AND department_id=$2`, actor.OrgID, deptID, reassignToID)
		_, _ = tx.Exec(ctx, `UPDATE teams SET department_id=$3, updated_at=NOW() WHERE organization_id=$1 AND department_id=$2`, actor.OrgID, deptID, reassignToID)
	} else {
		_, _ = tx.Exec(ctx, `UPDATE employee_profiles SET department_id=NULL, updated_at=NOW() WHERE organization_id=$1 AND department_id=$2`, actor.OrgID, deptID)
		_, _ = tx.Exec(ctx, `UPDATE teams SET department_id=NULL, updated_at=NOW() WHERE organization_id=$1 AND department_id=$2`, actor.OrgID, deptID)
	}
	tag, err := tx.Exec(ctx, `UPDATE departments SET deleted_at=NOW(), deleted_by=$3, updated_at=NOW() WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, deptID, actor.OrgID, actor.UserID)
	if err != nil || tag.RowsAffected() == 0 {
		return apperr.NotFound("Active department not found.")
	}
	if err := tx.Commit(ctx); err != nil {
		return apperr.Internal(err)
	}
	s.audit(ctx, actor, "department.archived", "department", deptID, "allowed", map[string]any{"reassignToDepartmentId": reassignToID})
	return nil
}

func (s *Service) RestoreDepartment(ctx context.Context, actor authorization.Actor, deptID string) error {
	if err := requireCap(actor, "department.manage"); err != nil {
		return err
	}
	tag, err := s.pool.Exec(ctx, `UPDATE departments SET deleted_at=NULL, deleted_by=NULL, updated_at=NOW() WHERE id=$1 AND organization_id=$2 AND deleted_at IS NOT NULL`, deptID, actor.OrgID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return apperr.Conflict("DEPARTMENT_NAME_DUPLICATE", "An active department with this name already exists.", nil)
		}
		return apperr.Internal(err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("Archived department not found.")
	}
	s.audit(ctx, actor, "department.restored", "department", deptID, "allowed", nil)
	return nil
}

// --- 4. Complete Team Management ---

func (s *Service) GetTeamDetail(ctx context.Context, actor authorization.Actor, id string) (map[string]any, error) {
	if err := requireCap(actor, "team.read"); err != nil {
		return nil, err
	}
	var tid, key, name, leadName, deptName string
	var desc, leadID, deptID *string
	var delAt *time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT t.id, t.key, t.name, t.description, t.lead_user_id::text, COALESCE(u.display_name,''),
		       t.department_id::text, COALESCE(d.name,''), t.deleted_at
		FROM teams t
		LEFT JOIN users u ON u.id=t.lead_user_id
		LEFT JOIN departments d ON d.id=t.department_id
		WHERE t.id=$1 AND t.organization_id=$2
	`, id, actor.OrgID).Scan(&tid, &key, &name, &desc, &leadID, &leadName, &deptID, &deptName, &delAt)
	if err != nil {
		return nil, apperr.NotFound("Team not found.")
	}
	members := []map[string]any{}
	if rows, err := s.pool.Query(ctx, `
		SELECT u.id, u.display_name, u.email, tm.team_role, m.status
		FROM team_members tm
		JOIN users u ON u.id=tm.user_id
		JOIN memberships m ON m.organization_id=tm.organization_id AND m.user_id=tm.user_id AND m.deleted_at IS NULL
		WHERE tm.organization_id=$1 AND tm.team_id=$2
		ORDER BY tm.team_role DESC, u.display_name
	`, actor.OrgID, id); err == nil {
		for rows.Next() {
			var uid, dn, em, tr, st string
			if rows.Scan(&uid, &dn, &em, &tr, &st) == nil {
				members = append(members, map[string]any{"userId": uid, "displayName": dn, "email": em, "teamRole": tr, "status": st})
			}
		}
		rows.Close()
	}
	return map[string]any{
		"id": tid, "key": key, "name": name, "description": desc,
		"leadUserId": leadID, "leadName": leadName, "departmentId": deptID, "departmentName": deptName,
		"isArchived": delAt != nil, "deletedAt": delAt, "memberCount": len(members), "members": members,
	}, nil
}

func (s *Service) ArchiveTeam(ctx context.Context, actor authorization.Actor, teamID string) error {
	if err := requireCap(actor, "team.manage"); err != nil {
		return err
	}
	tag, err := s.pool.Exec(ctx, `UPDATE teams SET deleted_at=NOW(), deleted_by=$3, updated_at=NOW() WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, teamID, actor.OrgID, actor.UserID)
	if err != nil || tag.RowsAffected() == 0 {
		return apperr.NotFound("Active team not found.")
	}
	s.audit(ctx, actor, "team.archived", "team", teamID, "allowed", nil)
	return nil
}

func (s *Service) RestoreTeam(ctx context.Context, actor authorization.Actor, teamID string) error {
	if err := requireCap(actor, "team.manage"); err != nil {
		return err
	}
	tag, err := s.pool.Exec(ctx, `UPDATE teams SET deleted_at=NULL, deleted_by=NULL, updated_at=NOW() WHERE id=$1 AND organization_id=$2 AND deleted_at IS NOT NULL`, teamID, actor.OrgID)
	if err != nil || tag.RowsAffected() == 0 {
		return apperr.NotFound("Archived team not found.")
	}
	s.audit(ctx, actor, "team.restored", "team", teamID, "allowed", nil)
	return nil
}

// --- 5. Field Permissions Catalog, Bulk Update & Reset ---

func FieldCatalog() []map[string]any {
	return []map[string]any{
		{"resourceType": "employee", "fieldName": "phone", "label": "Employee Phone", "category": "Employee Contact", "supported": true, "sensitive": true, "allowedLevels": []string{"read_write", "read_only", "hidden"}},
		{"resourceType": "employee", "fieldName": "email", "label": "Employee Email", "category": "Employee Contact", "supported": true, "sensitive": true, "allowedLevels": []string{"read_write", "read_only", "hidden"}},
		{"resourceType": "employee", "fieldName": "location", "label": "Work Location", "category": "Employee Contact", "supported": true, "sensitive": false, "allowedLevels": []string{"read_write", "read_only", "hidden"}},
		{"resourceType": "employee", "fieldName": "employee_code", "label": "Employee ID Code", "category": "Employee Profile", "supported": true, "sensitive": false, "allowedLevels": []string{"read_write", "read_only", "hidden"}},
		{"resourceType": "employee", "fieldName": "job_title", "label": "Designation / Job Title", "category": "Employee Profile", "supported": true, "sensitive": false, "allowedLevels": []string{"read_write", "read_only", "hidden"}},
		{"resourceType": "employee", "fieldName": "timezone", "label": "Time Zone", "category": "Employee Profile", "supported": true, "sensitive": false, "allowedLevels": []string{"read_write", "read_only", "hidden"}},
		{"resourceType": "work_item", "fieldName": "description", "label": "Task Description", "category": "Work Items", "supported": true, "sensitive": false, "allowedLevels": []string{"read_write", "read_only", "hidden"}},
		{"resourceType": "work_item", "fieldName": "priority", "label": "Task Priority", "category": "Work Items", "supported": true, "sensitive": false, "allowedLevels": []string{"read_write", "read_only", "hidden"}},
		{"resourceType": "work_item", "fieldName": "due_date", "label": "Due Date", "category": "Work Items", "supported": true, "sensitive": false, "allowedLevels": []string{"read_write", "read_only", "hidden"}},
		{"resourceType": "work_item", "fieldName": "estimate", "label": "Effort Estimates", "category": "Work Items", "supported": true, "sensitive": false, "allowedLevels": []string{"read_write", "read_only", "hidden"}},
		{"resourceType": "comment", "fieldName": "internal_body", "label": "Internal Employee Comments", "category": "Collaboration", "supported": true, "sensitive": true, "allowedLevels": []string{"read_write", "read_only", "hidden"}},
		{"resourceType": "project", "fieldName": "client_name", "label": "Client Name", "category": "Projects", "supported": true, "sensitive": true, "allowedLevels": []string{"read_write", "read_only", "hidden"}},
		// Future-phase financial fields are explicitly marked unsupported so UI never fakes enforcement!
		{"resourceType": "finance", "fieldName": "salary", "label": "Salary Information", "category": "Planned (Phase 10)", "supported": false, "sensitive": true, "deferredPhase": "Phase 10"},
		{"resourceType": "finance", "fieldName": "billing_rate", "label": "Billing Rates & Internal Costs", "category": "Planned (Phase 10)", "supported": false, "sensitive": true, "deferredPhase": "Phase 10"},
	}
}

func (s *Service) ResetFieldPermission(ctx context.Context, actor authorization.Actor, roleKey, resourceType, fieldName string) error {
	if err := requireCap(actor, "field.manage"); err != nil {
		return err
	}
	_, _ = s.pool.Exec(ctx, `
		DELETE FROM field_permissions fp USING roles r
		WHERE fp.role_id=r.id AND fp.organization_id=$1 AND r.key=$2 AND fp.resource_type=$3 AND fp.field_name=$4
	`, actor.OrgID, roleKey, resourceType, fieldName)
	if s.cache != nil {
		s.cache.InvalidateOrgPolicies(ctx, actor.OrgID)
	}
	s.audit(ctx, actor, "field_permission.reset", "field_permission", "", "allowed", map[string]any{"roleKey": roleKey, "resourceType": resourceType, "fieldName": fieldName})
	return nil
}

// --- 6. Project Role Removal ---

func (s *Service) DeleteProjectRole(ctx context.Context, actor authorization.Actor, projectID, userID string) error {
	if err := requireCap(actor, "project.members.manage"); err != nil {
		return err
	}
	_, _ = s.pool.Exec(ctx, `DELETE FROM project_roles WHERE organization_id=$1 AND project_id=$2 AND user_id=$3`, actor.OrgID, projectID, userID)
	s.audit(ctx, actor, "project_role.removed", "project", projectID, "allowed", map[string]any{"userId": userID})
	return nil
}

// --- 7. Custom Role Permissions Matrix Update ---

func (s *Service) UpdateCustomRolePermissions(ctx context.Context, actor authorization.Actor, roleKey string, permKeys []string) error {
	if err := requireCap(actor, "role.manage"); err != nil {
		return err
	}
	var roleID string
	var isCustom bool
	if err := s.pool.QueryRow(ctx, `SELECT id, COALESCE(is_custom,FALSE) FROM roles WHERE organization_id=$1 AND key=$2`, actor.OrgID, roleKey).Scan(&roleID, &isCustom); err != nil || !isCustom {
		return apperr.Forbidden("System role templates are immutable. Create a custom role to customize permissions.")
	}
	for _, pk := range permKeys {
		if !actor.HasCapability(pk) {
			s.audit(ctx, actor, "role.escalation_blocked", "role", roleID, "denied", map[string]any{"attemptedPermission": pk})
			return apperr.Forbidden("Privilege escalation blocked: cannot grant permission " + pk + " because you do not hold it.")
		}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return apperr.Internal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, _ = tx.Exec(ctx, `DELETE FROM role_permissions WHERE role_id=$1`, roleID)
	for _, pk := range permKeys {
		_, _ = tx.Exec(ctx, `INSERT INTO role_permissions (role_id, permission_id) SELECT $1, id FROM permissions WHERE key=$2 ON CONFLICT DO NOTHING`, roleID, pk)
	}
	if err := tx.Commit(ctx); err != nil {
		return apperr.Internal(err)
	}
	if s.cache != nil {
		s.cache.InvalidateOrgPolicies(ctx, actor.OrgID)
	}
	s.audit(ctx, actor, "role.permissions_updated", "role", roleID, "allowed", map[string]any{"roleKey": roleKey, "count": len(permKeys)})
	return nil
}

// --- HTTP Handlers ---

func (s *Service) handleGetEmployeeDetails(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.GetEmployeeDetails(r.Context(), actor, chi.URLParam(r, "userId"))
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleRemoveEmployee(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		Reason string `json:"reason"`
	}
	_ = decode(r, &in)
	if err := s.RemoveEmployee(r.Context(), actor, chi.URLParam(r, "userId"), in.Reason); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "removed"})
}

func (s *Service) handleAssignSecondaryRole(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		RoleKey string `json:"roleKey"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	if err := s.AssignSecondaryRole(r.Context(), actor, chi.URLParam(r, "userId"), in.RoleKey); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "assigned"})
}

func (s *Service) handleRemoveSecondaryRole(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	if err := s.RemoveSecondaryRole(r.Context(), actor, chi.URLParam(r, "userId"), chi.URLParam(r, "roleKey")); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "removed"})
}

func (s *Service) handleGetEmployeeAssignments(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.GetEmployeeAssignments(r.Context(), actor, chi.URLParam(r, "userId"))
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleBatchReassignTasks(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		Items                []BatchReassignItem   `json:"items"`
		ProjectLeadTransfers []ProjectLeadTransfer `json:"projectLeadTransfers"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.BatchReassignTasks(r.Context(), actor, chi.URLParam(r, "userId"), in.Items, in.ProjectLeadTransfers)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleGetDepartmentDetail(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.GetDepartmentDetail(r.Context(), actor, chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleAssignDeptMember(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		UserID string `json:"userId"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	if err := s.AssignDeptMember(r.Context(), actor, chi.URLParam(r, "id"), in.UserID); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "assigned"})
}

func (s *Service) handleRemoveDeptMember(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	if err := s.RemoveDeptMember(r.Context(), actor, chi.URLParam(r, "id"), chi.URLParam(r, "userId")); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "removed"})
}

func (s *Service) handleDeptArchiveImpact(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.DeptArchiveImpact(r.Context(), actor, chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleArchiveDepartment(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		ReassignToDepartmentID string `json:"reassignToDepartmentId"`
	}
	_ = decode(r, &in)
	if err := s.ArchiveDepartment(r.Context(), actor, chi.URLParam(r, "id"), in.ReassignToDepartmentID); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "archived"})
}

func (s *Service) handleRestoreDepartment(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	if err := s.RestoreDepartment(r.Context(), actor, chi.URLParam(r, "id")); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "restored"})
}

func (s *Service) handleGetTeamDetail(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.GetTeamDetail(r.Context(), actor, chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleArchiveTeam(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	if err := s.ArchiveTeam(r.Context(), actor, chi.URLParam(r, "id")); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "archived"})
}

func (s *Service) handleRestoreTeam(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	if err := s.RestoreTeam(r.Context(), actor, chi.URLParam(r, "id")); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "restored"})
}

func (s *Service) handleFieldCatalog(w http.ResponseWriter, r *http.Request) {
	writeOK(w, r, http.StatusOK, FieldCatalog())
}

func (s *Service) handleBulkFieldPermissions(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		Updates []struct {
			RoleKey      string `json:"roleKey"`
			ResourceType string `json:"resourceType"`
			FieldName    string `json:"fieldName"`
			AccessLevel  string `json:"accessLevel"`
		} `json:"updates"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	saved := 0
	for _, u := range in.Updates {
		if u.AccessLevel == "inherited" || u.AccessLevel == "" {
			if err := s.ResetFieldPermission(r.Context(), actor, u.RoleKey, u.ResourceType, u.FieldName); err != nil {
				writeErr(w, r, err)
				return
			}
		} else {
			if err := s.UpsertFieldPermission(r.Context(), actor, u.RoleKey, u.ResourceType, u.FieldName, u.AccessLevel); err != nil {
				writeErr(w, r, err)
				return
			}
		}
		saved++
	}
	if s.cache != nil {
		s.cache.InvalidateOrgPolicies(r.Context(), actor.OrgID)
	}
	writeOK(w, r, http.StatusOK, map[string]any{"savedCount": saved})
}

func (s *Service) handleResetFieldPermission(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	if err := s.ResetFieldPermission(r.Context(), actor, chi.URLParam(r, "roleKey"), chi.URLParam(r, "resourceType"), chi.URLParam(r, "fieldName")); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "reset"})
}

func (s *Service) handleDeleteProjectRole(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	if err := s.DeleteProjectRole(r.Context(), actor, chi.URLParam(r, "projectId"), chi.URLParam(r, "userId")); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "removed"})
}

func (s *Service) handleUpdateCustomRolePermissions(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		Permissions []string `json:"permissions"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	if err := s.UpdateCustomRolePermissions(r.Context(), actor, chi.URLParam(r, "roleKey"), in.Permissions); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "updated"})
}

func (s *Service) handleOnboardingDetailed(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	base, err := s.GetOnboarding(r.Context(), actor)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	var deptCnt, teamCnt, empCnt, invCnt, projCnt, roleCnt int
	var mfaPolicy string
	var completedAt *time.Time
	_ = s.pool.QueryRow(ctxVal(r), `SELECT count(*) FROM departments WHERE organization_id=$1 AND deleted_at IS NULL`, actor.OrgID).Scan(&deptCnt)
	_ = s.pool.QueryRow(ctxVal(r), `SELECT count(*) FROM teams WHERE organization_id=$1 AND deleted_at IS NULL`, actor.OrgID).Scan(&teamCnt)
	_ = s.pool.QueryRow(ctxVal(r), `SELECT count(*) FROM memberships WHERE organization_id=$1 AND deleted_at IS NULL`, actor.OrgID).Scan(&empCnt)
	_ = s.pool.QueryRow(ctxVal(r), `SELECT count(*) FROM organization_invitations WHERE organization_id=$1`, actor.OrgID).Scan(&invCnt)
	_ = s.pool.QueryRow(ctxVal(r), `SELECT count(*) FROM projects WHERE organization_id=$1 AND deleted_at IS NULL`, actor.OrgID).Scan(&projCnt)
	_ = s.pool.QueryRow(ctxVal(r), `SELECT count(*) FROM roles WHERE organization_id IS NULL OR organization_id=$1`, actor.OrgID).Scan(&roleCnt)
	_ = s.pool.QueryRow(ctxVal(r), `SELECT COALESCE(mfa_policy,'optional') FROM organization_security_policies WHERE organization_id=$1`, actor.OrgID).Scan(&mfaPolicy)
	_ = s.pool.QueryRow(ctxVal(r), `SELECT completed_at FROM onboarding_progress WHERE organization_id=$1`, actor.OrgID).Scan(&completedAt)
	base["completedAt"] = completedAt
	base["actualCounts"] = map[string]any{
		"departments": deptCnt, "teams": teamCnt, "members": empCnt,
		"invitations": invCnt, "projects": projCnt, "roles": roleCnt, "mfaPolicy": mfaPolicy,
	}
	// Ensure no unused import warnings if email is used later
	_ = email.Templates
	writeOK(w, r, http.StatusOK, base)
}

func ctxVal(r *http.Request) context.Context { return r.Context() }
