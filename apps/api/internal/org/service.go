package org

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/projectos/api/internal/authorization"
	"github.com/projectos/api/internal/cache"
	"github.com/projectos/api/internal/configuration"
	"github.com/projectos/api/internal/email"
	apperr "github.com/projectos/api/internal/errors"
	"github.com/projectos/api/internal/realtime"
	"github.com/projectos/api/internal/security"
)

var slugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,62}[a-z0-9]$`)

// Service implements Phase 3 organization management, onboarding, departments, teams,
// employee directory, invitations, CSV bulk preview, RBAC, field/project perms,
// client/guest expiration, suspension/offboarding, ownership transfer, and audit logs.
type Service struct {
	pool   *pgxpool.Pool
	cfg    *configuration.Config
	cache  *cache.Cache
	hub    *realtime.Hub
	mailer email.Sender
	logger *slog.Logger
	notify func()
}

func NewService(pool *pgxpool.Pool, cfg *configuration.Config, c *cache.Cache, hub *realtime.Hub, mailer email.Sender, logger *slog.Logger) *Service {
	return &Service{pool: pool, cfg: cfg, cache: c, hub: hub, mailer: mailer, logger: logger}
}

func (s *Service) audit(ctx context.Context, actor authorization.Actor, action, resourceType, resourceID, outcome string, details map[string]any) {
	if actor.OrgID == "" || uuid.Validate(actor.OrgID) != nil {
		return
	}
	var aid, rid any
	if actor.UserID != "" && uuid.Validate(actor.UserID) == nil {
		aid = actor.UserID
	}
	if resourceID != "" && uuid.Validate(resourceID) == nil {
		rid = resourceID
	}
	if details == nil {
		details = map[string]any{}
	}
	b, _ := json.Marshal(details)
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO audit_logs (organization_id, actor_id, action, resource_type, resource_id, outcome, details)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`, actor.OrgID, aid, action, resourceType, rid, outcome, b)
}

func requireCap(actor authorization.Actor, capKey string) error {
	if !actor.HasCapability(capKey) {
		return apperr.Forbidden("You do not have permission for this action (" + capKey + ").")
	}
	return nil
}

// --- Organization Creation, Switching, Settings & Onboarding ---

type CreateOrgInput struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Industry    string `json:"industry"`
	CompanySize string `json:"companySize"`
	WebsiteURL  string `json:"websiteUrl"`
	Timezone    string `json:"timezone"`
}

func (s *Service) CreateOrganization(ctx context.Context, actor authorization.Actor, in CreateOrgInput) (map[string]any, error) {
	name := strings.TrimSpace(in.Name)
	slug := strings.ToLower(strings.TrimSpace(in.Slug))
	if slug == "" {
		slug = strings.ToLower(regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(name, "-"))
		slug = strings.Trim(slug, "-")
	}
	if len(name) < 2 || len(name) > 160 {
		return nil, apperr.Validation("Organization name must be 2–160 characters.", map[string]string{"name": "Required (2–160 chars)."})
	}
	if !slugRe.MatchString(slug) {
		return nil, apperr.Validation("Slug must be 3–64 lowercase alphanumeric characters or hyphens.", map[string]string{"slug": "Invalid slug format."})
	}
	tz := strings.TrimSpace(in.Timezone)
	if tz == "" {
		tz = "UTC"
	}

	var ownerRoleID string
	if err := s.pool.QueryRow(ctx, `SELECT id FROM roles WHERE organization_id IS NULL AND key='owner'`).Scan(&ownerRoleID); err != nil {
		return nil, apperr.Internal(err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var orgID string
	err = tx.QueryRow(ctx, `
		INSERT INTO organizations (name, slug, description, owner_user_id, industry, company_size, website_url, status)
		VALUES ($1,$2,NULLIF($3,''),$4,NULLIF($5,''),NULLIF($6,''),NULLIF($7,''),'active')
		RETURNING id
	`, name, slug, strings.TrimSpace(in.Description), actor.UserID, strings.TrimSpace(in.Industry), strings.TrimSpace(in.CompanySize), strings.TrimSpace(in.WebsiteURL)).Scan(&orgID)
	if err != nil {
		return nil, apperr.Conflict("ORG_SLUG_EXISTS", "An organization with this slug already exists.", nil)
	}
	_, _ = tx.Exec(ctx, `INSERT INTO organization_settings (organization_id, default_timezone, updated_by) VALUES ($1,$2,$3)`, orgID, tz, actor.UserID)
	_, _ = tx.Exec(ctx, `INSERT INTO organization_security_policies (organization_id, updated_by) VALUES ($1,$2)`, orgID, actor.UserID)
	_, _ = tx.Exec(ctx, `INSERT INTO onboarding_progress (organization_id, step_profile) VALUES ($1, TRUE)`, orgID)
	_, _ = tx.Exec(ctx, `INSERT INTO memberships (organization_id, user_id, role_id, status) VALUES ($1,$2,$3,'active')`, orgID, actor.UserID, ownerRoleID)
	_, _ = tx.Exec(ctx, `INSERT INTO employee_profiles (organization_id, user_id, job_title, timezone) VALUES ($1,$2,'Owner',$3)`, orgID, actor.UserID, tz)

	// Switch active session into newly created org immediately if real session exists
	if actor.SessionID != "" {
		_, _ = tx.Exec(ctx, `UPDATE authentication_sessions SET active_organization_id=$2 WHERE id=$1`, actor.SessionID, orgID)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}
	actor.OrgID = orgID
	s.audit(ctx, actor, "org.created", "organization", orgID, "allowed", map[string]any{"name": name, "slug": slug})
	return map[string]any{"id": orgID, "name": name, "slug": slug, "roleKey": "owner"}, nil
}

func (s *Service) SwitchOrganization(ctx context.Context, actor authorization.Actor, targetOrgID string) (map[string]any, error) {
	if uuid.Validate(targetOrgID) != nil {
		return nil, apperr.BadRequest("Invalid organization ID.")
	}
	var mStatus, roleKey, roleName, orgName string
	err := s.pool.QueryRow(ctx, `
		SELECT m.status, r.key, r.name, o.name
		FROM memberships m
		INNER JOIN roles r ON r.id = m.role_id
		INNER JOIN organizations o ON o.id = m.organization_id
		WHERE m.organization_id=$1 AND m.user_id=$2 AND m.deleted_at IS NULL AND o.deleted_at IS NULL
	`, targetOrgID, actor.UserID).Scan(&mStatus, &roleKey, &roleName, &orgName)
	if err != nil || mStatus != "active" {
		return nil, apperr.Forbidden("You do not have an active membership in this organization.")
	}
	if actor.SessionID != "" {
		_, err = s.pool.Exec(ctx, `UPDATE authentication_sessions SET active_organization_id=$2 WHERE id=$1`, actor.SessionID, targetOrgID)
		if err != nil {
			return nil, apperr.Internal(err)
		}
	}
	if s.cache != nil {
		s.cache.InvalidateMemberPermissions(ctx, targetOrgID, actor.UserID)
	}
	return map[string]any{"activeOrgId": targetOrgID, "organizationName": orgName, "roleKey": roleKey, "roleName": roleName}, nil
}

func (s *Service) GetOrgSettings(ctx context.Context, actor authorization.Actor) (map[string]any, error) {
	if err := requireCap(actor, "org.read"); err != nil {
		return nil, err
	}
	var name, slug, status string
	var desc, logo, website, industry, size *string
	err := s.pool.QueryRow(ctx, `
		SELECT name, slug, status, description, logo_url, website_url, industry, company_size
		FROM organizations WHERE id=$1
	`, actor.OrgID).Scan(&name, &slug, &status, &desc, &logo, &website, &industry, &size)
	if err != nil {
		return nil, apperr.NotFound("Organization not found.")
	}
	var tz, lang, mfaPolicy string
	var graceDays, pwMin, sessMaxH, sessIdleM int
	var allowedDomains, allowedProviders []string
	var domainSuggest, freshAuth bool
	_ = s.pool.QueryRow(ctx, `
		SELECT default_timezone, default_language, allowed_email_domains, domain_suggestion_enabled
		FROM organization_settings WHERE organization_id=$1
	`, actor.OrgID).Scan(&tz, &lang, &allowedDomains, &domainSuggest)
	_ = s.pool.QueryRow(ctx, `
		SELECT mfa_policy, mfa_grace_days, allowed_auth_providers, password_min_length, session_max_hours, session_idle_minutes, require_fresh_auth_for_sensitive
		FROM organization_security_policies WHERE organization_id=$1
	`, actor.OrgID).Scan(&mfaPolicy, &graceDays, &allowedProviders, &pwMin, &sessMaxH, &sessIdleM, &freshAuth)

	return map[string]any{
		"id": actor.OrgID, "name": name, "slug": slug, "status": status, "description": desc,
		"logoUrl": logo, "websiteUrl": website, "industry": industry, "companySize": size,
		"defaultTimezone": tz, "defaultLanguage": lang, "allowedEmailDomains": allowedDomains,
		"domainSuggestionEnabled": domainSuggest,
		"securityPolicy": map[string]any{
			"mfaPolicy": mfaPolicy, "mfaGraceDays": graceDays, "allowedAuthProviders": allowedProviders,
			"passwordMinLength": pwMin, "sessionMaxHours": sessMaxH, "sessionIdleMinutes": sessIdleM,
			"requireFreshAuthForSensitive": freshAuth,
		},
	}, nil
}

func (s *Service) UpdateOrgSettings(ctx context.Context, actor authorization.Actor, in map[string]any) (map[string]any, error) {
	if err := requireCap(actor, "org.manage"); err != nil {
		return nil, err
	}
	if name, ok := in["name"].(string); ok && len(strings.TrimSpace(name)) >= 2 {
		_, _ = s.pool.Exec(ctx, `UPDATE organizations SET name=$2 WHERE id=$1`, actor.OrgID, strings.TrimSpace(name))
	}
	if desc, ok := in["description"].(string); ok {
		_, _ = s.pool.Exec(ctx, `UPDATE organizations SET description=NULLIF($2,'') WHERE id=$1`, actor.OrgID, strings.TrimSpace(desc))
	}
	if logo, ok := in["logoUrl"].(string); ok {
		trimmed := strings.TrimSpace(logo)
		if trimmed == "" || strings.HasPrefix(trimmed, "https://") || strings.HasPrefix(trimmed, "data:image/png;base64,") || strings.HasPrefix(trimmed, "data:image/webp;base64,") {
			_, _ = s.pool.Exec(ctx, `UPDATE organizations SET logo_url=NULLIF($2,'') WHERE id=$1`, actor.OrgID, trimmed)
		}
	}
	if tz, ok := in["defaultTimezone"].(string); ok && tz != "" {
		_, _ = s.pool.Exec(ctx, `INSERT INTO organization_settings (organization_id, default_timezone, updated_by) VALUES ($1,$2,$3) ON CONFLICT (organization_id) DO UPDATE SET default_timezone=EXCLUDED.default_timezone, updated_by=EXCLUDED.updated_by`, actor.OrgID, tz, actor.UserID)
	}
	if lang, ok := in["defaultLanguage"].(string); ok && lang != "" {
		_, _ = s.pool.Exec(ctx, `UPDATE organization_settings SET default_language=$2, updated_by=$3 WHERE organization_id=$1`, actor.OrgID, lang, actor.UserID)
	}
	if pol, ok := in["securityPolicy"].(map[string]any); ok {
		if err := requireCap(actor, "security.manage"); err != nil {
			return nil, err
		}
		if mp, ok := pol["mfaPolicy"].(string); ok && (mp == "optional" || mp == "admins" || mp == "all") {
			_, _ = s.pool.Exec(ctx, `INSERT INTO organization_security_policies (organization_id, mfa_policy, updated_by) VALUES ($1,$2,$3) ON CONFLICT (organization_id) DO UPDATE SET mfa_policy=EXCLUDED.mfa_policy, updated_by=EXCLUDED.updated_by`, actor.OrgID, mp, actor.UserID)
		}
		if s.cache != nil {
			s.cache.InvalidateOrgPolicies(ctx, actor.OrgID)
		}
	}
	s.audit(ctx, actor, "org.settings_updated", "organization", actor.OrgID, "allowed", in)
	return s.GetOrgSettings(ctx, actor)
}

func (s *Service) GetOnboarding(ctx context.Context, actor authorization.Actor) (map[string]any, error) {
	var p1, p2, p3, p4, p5, p6, p7, p8 bool
	err := s.pool.QueryRow(ctx, `
		SELECT step_profile, step_security_policy, step_departments, step_teams, step_roles_reviewed, step_invite_members, step_first_project, step_complete
		FROM onboarding_progress WHERE organization_id=$1
	`, actor.OrgID).Scan(&p1, &p2, &p3, &p4, &p5, &p6, &p7, &p8)
	if err != nil {
		return map[string]any{"stepProfile": true, "stepComplete": false}, nil
	}
	return map[string]any{
		"stepProfile": p1, "stepSecurityPolicy": p2, "stepDepartments": p3, "stepTeams": p4,
		"stepRolesReviewed": p5, "stepInviteMembers": p6, "stepFirstProject": p7, "stepComplete": p8,
	}, nil
}

func (s *Service) UpdateOnboardingStep(ctx context.Context, actor authorization.Actor, step string, done bool) (map[string]any, error) {
	colMap := map[string]string{
		"profile": "step_profile", "security_policy": "step_security_policy",
		"departments": "step_departments", "teams": "step_teams",
		"roles": "step_roles_reviewed", "invite": "step_invite_members",
		"project": "step_first_project", "complete": "step_complete",
	}
	col, ok := colMap[step]
	if !ok {
		return nil, apperr.BadRequest("Invalid onboarding step.")
	}
	q := fmt.Sprintf(`INSERT INTO onboarding_progress (organization_id, %s, completed_at) VALUES ($1,$2, CASE WHEN '%s'='step_complete' AND $2 THEN NOW() ELSE NULL END) ON CONFLICT (organization_id) DO UPDATE SET %s=EXCLUDED.%s, completed_at=CASE WHEN '%s'='step_complete' THEN CASE WHEN $2 THEN COALESCE(onboarding_progress.completed_at, NOW()) ELSE NULL END ELSE onboarding_progress.completed_at END, updated_at=NOW()`, col, col, col, col, col)
	_, _ = s.pool.Exec(ctx, q, actor.OrgID, done)
	return s.GetOnboarding(ctx, actor)
}

// --- Departments & Teams ---

func (s *Service) ListDepartments(ctx context.Context, actor authorization.Actor) ([]map[string]any, error) {
	return s.ListDepartmentsFiltered(ctx, actor, false)
}

func (s *Service) ListDepartmentsFiltered(ctx context.Context, actor authorization.Actor, includeArchived bool) ([]map[string]any, error) {
	if err := requireCap(actor, "department.read"); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT d.id, d.name, d.code, d.description, d.parent_department_id::text, d.manager_user_id::text, COALESCE(u.display_name,''),
		       d.deleted_at,
		       (SELECT count(*) FROM employee_profiles ep JOIN memberships m ON m.organization_id=ep.organization_id AND m.user_id=ep.user_id AND m.deleted_at IS NULL WHERE ep.organization_id=d.organization_id AND ep.department_id=d.id)
		FROM departments d LEFT JOIN users u ON u.id=d.manager_user_id
		WHERE d.organization_id=$1 AND ($2 OR d.deleted_at IS NULL)
		ORDER BY d.deleted_at IS NOT NULL, d.name ASC
	`, actor.OrgID, includeArchived)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, name, code, mgrName string
		var desc, pid, mid *string
		var delAt *time.Time
		var members int
		if rows.Scan(&id, &name, &code, &desc, &pid, &mid, &mgrName, &delAt, &members) == nil {
			out = append(out, map[string]any{"id": id, "name": name, "code": code, "description": desc, "parentDepartmentId": pid, "managerUserId": mid, "managerName": mgrName, "memberCount": members, "isArchived": delAt != nil, "deletedAt": delAt})
		}
	}
	return out, nil
}

func (s *Service) CreateDepartment(ctx context.Context, actor authorization.Actor, name, code, desc string) (map[string]any, error) {
	if err := requireCap(actor, "department.manage"); err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	code = strings.ToUpper(strings.TrimSpace(code))
	if len(name) < 2 || len(code) < 2 {
		return nil, apperr.Validation("Department name and code (min 2 chars) are required.", nil)
	}
	var id string
	err := s.pool.QueryRow(ctx, `INSERT INTO departments (organization_id, name, code, description) VALUES ($1,$2,$3,NULLIF($4,'')) RETURNING id`, actor.OrgID, name, code, strings.TrimSpace(desc)).Scan(&id)
	if err != nil {
		return nil, apperr.Conflict("DEPARTMENT_EXISTS", "Department code already exists in this organization.", nil)
	}
	s.audit(ctx, actor, "department.created", "department", id, "allowed", map[string]any{"name": name, "code": code})
	return map[string]any{"id": id, "name": name, "code": code, "description": desc}, nil
}

func (s *Service) ListTeams(ctx context.Context, actor authorization.Actor) ([]map[string]any, error) {
	return s.ListTeamsFiltered(ctx, actor, false, "", "", "name")
}

func (s *Service) ListTeamsFiltered(ctx context.Context, actor authorization.Actor, includeArchived bool, q, deptID, sort string) ([]map[string]any, error) {
	if err := requireCap(actor, "team.read"); err != nil {
		return nil, err
	}
	orderBy := "t.name ASC"
	switch sort {
	case "key":
		orderBy = "t.key ASC"
	case "members":
		orderBy = "member_count DESC, t.name ASC"
	case "recent":
		orderBy = "t.updated_at DESC"
	}
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`
		SELECT t.id, t.key, t.name, t.description, t.lead_user_id::text, COALESCE(u.display_name,''),
		       t.department_id::text, COALESCE(d.name,''), t.deleted_at,
		       (SELECT count(*) FROM team_members tm WHERE tm.team_id=t.id) AS member_count
		FROM teams t
		LEFT JOIN users u ON u.id=t.lead_user_id
		LEFT JOIN departments d ON d.id=t.department_id
		WHERE t.organization_id=$1
		  AND ($2 OR t.deleted_at IS NULL)
		  AND ($3 = '' OR t.name ILIKE '%%'||$3||'%%' OR t.key ILIKE '%%'||$3||'%%')
		  AND ($4 = '' OR t.department_id::text = $4)
		ORDER BY t.deleted_at IS NOT NULL, %s
	`, orderBy), actor.OrgID, includeArchived, strings.TrimSpace(q), strings.TrimSpace(deptID))
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, key, name, lead, deptName string
		var desc, leadID, dID *string
		var delAt *time.Time
		var members int
		if rows.Scan(&id, &key, &name, &desc, &leadID, &lead, &dID, &deptName, &delAt, &members) == nil {
			out = append(out, map[string]any{"id": id, "key": key, "name": name, "description": desc, "leadUserId": leadID, "leadName": lead, "departmentId": dID, "departmentName": deptName, "memberCount": members, "isArchived": delAt != nil, "deletedAt": delAt})
		}
	}
	return out, nil
}

func (s *Service) CreateTeam(ctx context.Context, actor authorization.Actor, key, name, desc string) (map[string]any, error) {
	if err := requireCap(actor, "team.manage"); err != nil {
		return nil, err
	}
	key = strings.ToUpper(strings.TrimSpace(key))
	name = strings.TrimSpace(name)
	if len(key) < 2 || len(name) < 2 {
		return nil, apperr.Validation("Team key and name are required.", nil)
	}
	var id string
	err := s.pool.QueryRow(ctx, `INSERT INTO teams (organization_id, key, name, description) VALUES ($1,$2,$3,NULLIF($4,'')) RETURNING id`, actor.OrgID, key, name, strings.TrimSpace(desc)).Scan(&id)
	if err != nil {
		return nil, apperr.Conflict("TEAM_EXISTS", "Team key already exists.", nil)
	}
	s.audit(ctx, actor, "team.created", "team", id, "allowed", map[string]any{"key": key, "name": name})
	return map[string]any{"id": id, "key": key, "name": name, "description": desc}, nil
}

// --- Employee Directory, Suspend, Offboard ---

func (s *Service) ListEmployees(ctx context.Context, actor authorization.Actor, search, statusFilter string) ([]map[string]any, error) {
	if err := requireCap(actor, "member.read"); err != nil {
		return nil, err
	}
	access := s.FieldAccessMap(ctx, actor, "employee")
	rows, err := s.pool.Query(ctx, `
		SELECT u.id, u.email, u.full_name, u.display_name, m.status, r.key, r.name,
		       COALESCE(ep.job_title, u.job_title, ''), COALESCE(d.name, u.department, ''), ep.department_id::text,
		       COALESCE(ep.employee_code, ''), COALESCE(ep.employment_type, 'full_time'), COALESCE(ep.phone,''), COALESCE(ep.location,''),
		       u.mfa_enabled, m.joined_at, ep.suspended_at, ep.offboarded_at
		FROM memberships m
		INNER JOIN users u ON u.id=m.user_id
		INNER JOIN roles r ON r.id=m.role_id
		LEFT JOIN employee_profiles ep ON ep.organization_id=m.organization_id AND ep.user_id=m.user_id
		LEFT JOIN departments d ON d.id=ep.department_id
		WHERE m.organization_id=$1 AND m.deleted_at IS NULL
		  AND ($2 = '' OR m.status = $2)
		  AND ($3 = '' OR u.full_name ILIKE '%'||$3||'%' OR u.email ILIKE '%'||$3||'%')
		ORDER BY u.full_name ASC
	`, actor.OrgID, strings.TrimSpace(statusFilter), strings.TrimSpace(search))
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var uid, emailAddr, full, disp, status, rk, rn, title, dept, empCode, empType, phone, loc string
		var deptID *string
		var mfa bool
		var joined time.Time
		var susp, off *time.Time
		if rows.Scan(&uid, &emailAddr, &full, &disp, &status, &rk, &rn, &title, &dept, &deptID, &empCode, &empType, &phone, &loc, &mfa, &joined, &susp, &off) == nil {
			row := map[string]any{
				"userId": uid, "fullName": full, "displayName": disp,
				"status": status, "roleKey": rk, "roleName": rn,
				"department": dept, "departmentId": deptID, "employmentType": empType,
				"joinedAt": joined, "suspendedAt": susp, "offboardedAt": off,
			}
			if actor.UserID == uid || actor.HasCapability("security.read") {
				row["mfaEnabled"] = mfa
			}
			if !isFieldHidden(access, "email") {
				row["email"] = emailAddr
			}
			if !isFieldHidden(access, "job_title") {
				row["jobTitle"] = title
			}
			if !isFieldHidden(access, "employee_code") {
				row["employeeCode"] = empCode
			}
			if !isFieldHidden(access, "phone") {
				row["phone"] = phone
			}
			if !isFieldHidden(access, "location") {
				row["location"] = loc
			}
			out = append(out, row)
		}
	}
	return out, nil
}

func (s *Service) SuspendOrOffboard(ctx context.Context, actor authorization.Actor, targetUserID, action, reason string) error {
	if err := requireCap(actor, "member.manage"); err != nil {
		return err
	}
	if targetUserID == actor.UserID {
		return apperr.BadRequest("You cannot suspend or offboard your own account.")
	}
	var targetRoleKey string
	if err := s.pool.QueryRow(ctx, `SELECT r.key FROM memberships m JOIN roles r ON r.id=m.role_id WHERE m.organization_id=$1 AND m.user_id=$2`, actor.OrgID, targetUserID).Scan(&targetRoleKey); err != nil {
		return apperr.NotFound("Member not found in this organization.")
	}
	if targetRoleKey == "owner" {
		if last, _ := s.isLastActiveOwner(ctx, actor.OrgID, targetUserID); last {
			return apperr.Forbidden("Last owner protection: cannot suspend or offboard the last organization owner. Transfer ownership first.")
		}
		return apperr.Forbidden("Cannot suspend or offboard the organization owner. Transfer ownership first.")
	}

	newStatus := "suspended"
	tpl := "account_suspended"
	switch action {
	case "suspend":
		newStatus = "suspended"
		_, _ = s.pool.Exec(ctx, `UPDATE employee_profiles SET suspended_at=NOW(), suspended_reason=$3 WHERE organization_id=$1 AND user_id=$2`, actor.OrgID, targetUserID, reason)
	case "reactivate":
		newStatus = "active"
		tpl = "account_reactivated"
		_, _ = s.pool.Exec(ctx, `UPDATE employee_profiles SET suspended_at=NULL, suspended_reason=NULL WHERE organization_id=$1 AND user_id=$2`, actor.OrgID, targetUserID)
	case "offboard":
		newStatus = "offboarded"
		_, _ = s.pool.Exec(ctx, `UPDATE employee_profiles SET offboarded_at=NOW(), offboarding_notes=$3 WHERE organization_id=$1 AND user_id=$2`, actor.OrgID, targetUserID, reason)
		// Clear open assignments cleanly so inactive employees never silently own open tasks (Jira JRACLOUD-68626 fix!)
		_, _ = s.pool.Exec(ctx, `UPDATE work_items SET primary_owner_id=NULL, updated_at=NOW() WHERE organization_id=$1 AND primary_owner_id=$2 AND deleted_at IS NULL`, actor.OrgID, targetUserID)
	default:
		return apperr.BadRequest("Unsupported lifecycle action.")
	}
	_, _ = s.pool.Exec(ctx, `UPDATE memberships SET status=$3, offboarded_at=CASE WHEN $3='offboarded' THEN NOW() ELSE offboarded_at END WHERE organization_id=$1 AND user_id=$2`, actor.OrgID, targetUserID, newStatus)
	if action == "suspend" || action == "offboard" {
		_, _ = s.pool.Exec(ctx, `UPDATE authentication_sessions SET revoked_at=NOW(), revoked_reason=$3 WHERE user_id=$1 AND active_organization_id=$2 AND revoked_at IS NULL`, targetUserID, actor.OrgID, "member_"+action)
		if s.hub != nil {
			s.hub.RevokeUser(actor.OrgID, targetUserID)
		}
		if s.cache != nil {
			s.cache.InvalidateMemberPermissions(ctx, actor.OrgID, targetUserID)
		}
	}
	var targetEmail string
	if s.pool.QueryRow(ctx, `SELECT email FROM users WHERE id=$1`, targetUserID).Scan(&targetEmail) == nil {
		_ = s.mailer.Send(ctx, email.Render(tpl, targetEmail, map[string]string{"orgId": actor.OrgID, "detail": reason}))
	}
	s.audit(ctx, actor, "member."+action, "membership", targetUserID, "allowed", map[string]any{"reason": reason, "newStatus": newStatus})
	return nil
}

// --- Invitations & CSV Bulk Preview ---

type InviteInput struct {
	Email           string `json:"email"`
	FullName        string `json:"fullName"`
	RoleKey         string `json:"roleKey"`
	AccessType      string `json:"accessType"`
	ExpiresInDays   int    `json:"expiresInDays"`
	AccessDays      int    `json:"accessDays"`
	Note            string `json:"note"`
}

func (s *Service) CreateInvitation(ctx context.Context, actor authorization.Actor, in InviteInput) (map[string]any, error) {
	if err := requireCap(actor, "member.invite"); err != nil {
		return nil, err
	}
	norm := security.NormalizeEmail(in.Email)
	if !strings.Contains(norm, "@") {
		return nil, apperr.Validation("Valid email address is required.", map[string]string{"email": "Invalid email."})
	}
	rk := strings.TrimSpace(in.RoleKey)
	if rk == "" {
		rk = "developer"
	}
	if rk == "owner" && actor.RoleKey != "owner" {
		return nil, apperr.Forbidden("Only an owner can invite another owner role.")
	}
	var roleID string
	var roleRank int
	err := s.pool.QueryRow(ctx, `SELECT id, COALESCE(rank,50) FROM roles WHERE (organization_id=$1 OR organization_id IS NULL) AND key=$2 ORDER BY organization_id NULLS LAST LIMIT 1`, actor.OrgID, rk).Scan(&roleID, &roleRank)
	if err != nil {
		return nil, apperr.BadRequest("Role not found.")
	}
	// Anti-escalation: caller cannot invite someone with a higher role rank than their own
	if actor.RoleKey != "owner" && actor.RoleRank > 0 && roleRank >= actor.RoleRank {
		return nil, apperr.Forbidden("Cannot invite a user with equal or higher role privilege than your own.")
	}
	// Duplicate pending invitation guard
	var dupExists bool
	_ = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM organization_invitations WHERE organization_id=$1 AND email=$2 AND status='pending' AND expires_at > NOW())`, actor.OrgID, norm).Scan(&dupExists)
	if dupExists {
		return nil, apperr.Conflict("INVITE_DUPLICATE", "A pending invitation already exists for this email in this organization.", nil)
	}
	expDays := in.ExpiresInDays
	if expDays <= 0 || expDays > 30 {
		expDays = 7
	}
	accessType := in.AccessType
	if accessType != "client" && accessType != "guest" {
		accessType = "employee"
	}
	var accessExp *time.Time
	if in.AccessDays > 0 {
		t := time.Now().UTC().Add(time.Duration(in.AccessDays) * 24 * time.Hour)
		accessExp = &t
	}
	rawTok, tokHash, _ := security.GenerateToken(32)
	var invID string
	err = s.pool.QueryRow(ctx, `
		INSERT INTO organization_invitations (organization_id, email, full_name, role_id, access_type, access_expires_at, token_hash, invited_by, expires_at, note)
		VALUES ($1,$2,NULLIF($3,''),$4,$5,$6,$7,$8,$9,NULLIF($10,'')) RETURNING id
	`, actor.OrgID, norm, strings.TrimSpace(in.FullName), roleID, accessType, accessExp, tokHash, actor.UserID, time.Now().UTC().Add(time.Duration(expDays)*24*time.Hour), in.Note).Scan(&invID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	var orgName string
	_ = s.pool.QueryRow(ctx, `SELECT name FROM organizations WHERE id=$1`, actor.OrgID).Scan(&orgName)
	invURL := fmt.Sprintf("%s/invitations/accept?token=%s", strings.TrimRight(s.cfg.AppURL, "/"), rawTok)
	_ = s.mailer.Send(ctx, email.Render("org_invitation", norm, map[string]string{
		"orgId": actor.OrgID, "orgName": orgName, "actionUrl": invURL,
		"detail": fmt.Sprintf("Role: %s (%s). Expires in %d days.", rk, accessType, expDays),
	}))
	s.audit(ctx, actor, "invitation.created", "invitation", invID, "allowed", map[string]any{"email": norm, "roleKey": rk, "accessType": accessType})
	return map[string]any{"id": invID, "email": norm, "roleKey": rk, "accessType": accessType, "status": "pending"}, nil
}

func (s *Service) PreviewBulkCSV(ctx context.Context, actor authorization.Actor, csvContent string) (map[string]any, error) {
	if err := requireCap(actor, "member.invite"); err != nil {
		return nil, err
	}
	rd := csv.NewReader(bytes.NewBufferString(csvContent))
	records, err := rd.ReadAll()
	if err != nil {
		return nil, apperr.BadRequest("Invalid CSV format.")
	}
	if len(records) > 201 {
		return nil, apperr.BadRequest("CSV bulk invite preview supports up to 200 rows at once.")
	}
	valid := []map[string]any{}
	invalid := []map[string]any{}
	seen := map[string]bool{}
	for idx, row := range records {
		if idx == 0 && len(row) > 0 && strings.Contains(strings.ToLower(row[0]), "email") {
			continue
		}
		if len(row) == 0 {
			continue
		}
		em := security.NormalizeEmail(row[0])
		name := ""
		rk := "developer"
		if len(row) > 1 {
			name = strings.TrimSpace(row[1])
		}
		if len(row) > 2 && strings.TrimSpace(row[2]) != "" {
			rk = strings.ToLower(strings.TrimSpace(row[2]))
		}
		if !strings.Contains(em, "@") {
			invalid = append(invalid, map[string]any{"row": idx + 1, "email": em, "reason": "Invalid email syntax"})
			continue
		}
		if seen[em] {
			invalid = append(invalid, map[string]any{"row": idx + 1, "email": em, "reason": "Duplicate email in CSV"})
			continue
		}
		seen[em] = true
		var roleExists bool
		_ = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM roles WHERE (organization_id=$1 OR organization_id IS NULL) AND key=$2)`, actor.OrgID, rk).Scan(&roleExists)
		if !roleExists || rk == "owner" {
			invalid = append(invalid, map[string]any{"row": idx + 1, "email": em, "reason": "Disallowed or unknown role: " + rk})
			continue
		}
		valid = append(valid, map[string]any{"row": idx + 1, "email": em, "fullName": name, "roleKey": rk})
	}
	return map[string]any{"validCount": len(valid), "invalidCount": len(invalid), "valid": valid, "invalid": invalid}, nil
}

func (s *Service) ListInvitations(ctx context.Context, actor authorization.Actor) ([]map[string]any, error) {
	if err := requireCap(actor, "member.invite"); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT i.id, i.email, COALESCE(i.full_name,''), r.key, i.access_type, i.status, i.expires_at, i.created_at
		FROM organization_invitations i INNER JOIN roles r ON r.id=i.role_id
		WHERE i.organization_id=$1 ORDER BY i.created_at DESC
	`, actor.OrgID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, em, fn, rk, at, st string
		var exp, ca time.Time
		if rows.Scan(&id, &em, &fn, &rk, &at, &st, &exp, &ca) == nil {
			out = append(out, map[string]any{"id": id, "email": em, "fullName": fn, "roleKey": rk, "accessType": at, "status": st, "expiresAt": exp, "createdAt": ca})
		}
	}
	return out, nil
}

func (s *Service) RevokeInvitation(ctx context.Context, actor authorization.Actor, invID string) error {
	if err := requireCap(actor, "member.invite"); err != nil {
		return err
	}
	tag, err := s.pool.Exec(ctx, `UPDATE organization_invitations SET status='revoked', revoked_at=NOW() WHERE id=$1 AND organization_id=$2 AND status='pending'`, invID, actor.OrgID)
	if err != nil || tag.RowsAffected() == 0 {
		return apperr.NotFound("Pending invitation not found.")
	}
	s.audit(ctx, actor, "invitation.revoked", "invitation", invID, "allowed", nil)
	return nil
}

func (s *Service) AcceptInvitation(ctx context.Context, actor authorization.Actor, rawToken string) (map[string]any, error) {
	tokHash := security.HashToken(strings.TrimSpace(rawToken))
	var invID, orgID, invEmail, roleID, accessType, status string
	var accessExp *time.Time
	var exp time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT id, organization_id, email, role_id, access_type, access_expires_at, status, expires_at
		FROM organization_invitations WHERE token_hash=$1
	`, tokHash).Scan(&invID, &orgID, &invEmail, &roleID, &accessType, &accessExp, &status, &exp)
	if err != nil {
		return nil, apperr.NotFound("Invitation not found.")
	}
	if status == "revoked" {
		return nil, &apperr.AppError{HTTPStatus: http.StatusGone, Code: "INVITATION_REVOKED", Message: "This invitation has been revoked."}
	}
	if status != "pending" || time.Now().UTC().After(exp) {
		return nil, &apperr.AppError{HTTPStatus: http.StatusGone, Code: "INVITATION_EXPIRED", Message: "This invitation has expired or was already used."}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, _ = tx.Exec(ctx, `INSERT INTO memberships (organization_id, user_id, role_id, status) VALUES ($1,$2,$3,'active') ON CONFLICT (organization_id, user_id) DO UPDATE SET status='active', role_id=EXCLUDED.role_id`, orgID, actor.UserID, roleID)
	_, _ = tx.Exec(ctx, `INSERT INTO employee_profiles (organization_id, user_id, employment_type) VALUES ($1,$2,$3) ON CONFLICT (organization_id, user_id) DO NOTHING`, orgID, actor.UserID, func() string {
		if accessType == "client" || accessType == "guest" {
			return accessType
		}
		return "full_time"
	}())
	if accessType == "guest" {
		gx := time.Now().UTC().Add(14 * 24 * time.Hour)
		if accessExp != nil {
			gx = *accessExp
		}
		_, _ = tx.Exec(ctx, `INSERT INTO guest_access (organization_id, user_id, granted_by, expires_at) VALUES ($1,$2,$3,$4) ON CONFLICT (organization_id, user_id) DO UPDATE SET expires_at=EXCLUDED.expires_at, revoked_at=NULL`, orgID, actor.UserID, actor.UserID, gx)
	}
	if accessType == "client" {
		_, _ = tx.Exec(ctx, `INSERT INTO client_memberships (organization_id, user_id, expires_at) VALUES ($1,$2,$3) ON CONFLICT (organization_id, user_id) DO UPDATE SET expires_at=EXCLUDED.expires_at, revoked_at=NULL`, orgID, actor.UserID, accessExp)
	}
	_, _ = tx.Exec(ctx, `UPDATE organization_invitations SET status='accepted', accepted_by=$2, accepted_at=NOW() WHERE id=$1`, invID, actor.UserID)
	if actor.SessionID != "" {
		_, _ = tx.Exec(ctx, `UPDATE authentication_sessions SET active_organization_id=$2 WHERE id=$1`, actor.SessionID, orgID)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}
	actor.OrgID = orgID
	s.audit(ctx, actor, "invitation.accepted", "invitation", invID, "allowed", map[string]any{"email": invEmail, "accessType": accessType})
	return map[string]any{"status": "accepted", "organizationId": orgID, "accessType": accessType}, nil
}

// --- RBAC Roles, Custom Roles (Anti-Escalation), Field Permissions ---

func (s *Service) ListRoles(ctx context.Context, actor authorization.Actor) ([]map[string]any, error) {
	if err := requireCap(actor, "role.read"); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT r.id, r.key, r.name, COALESCE(r.description,''), r.is_system, COALESCE(r.is_custom,FALSE), COALESCE(r.rank,50),
		       COALESCE((SELECT array_agg(p.key ORDER BY p.key) FROM role_permissions rp JOIN permissions p ON p.id=rp.permission_id WHERE rp.role_id=r.id), '{}'::text[])
		FROM roles r
		WHERE r.organization_id IS NULL OR r.organization_id=$1
		ORDER BY COALESCE(r.rank,50) DESC, r.name ASC
	`, actor.OrgID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, key, name, desc string
		var isSys, isCustom bool
		var rank int
		var perms []string
		if rows.Scan(&id, &key, &name, &desc, &isSys, &isCustom, &rank, &perms) == nil {
			out = append(out, map[string]any{
				"id": id, "key": key, "name": name, "description": desc,
				"isSystem": isSys, "isCustom": isCustom, "rank": rank, "permissions": perms,
			})
		}
	}
	return out, nil
}

func (s *Service) ListPermissions(ctx context.Context) ([]map[string]any, error) {
	rows, err := s.pool.Query(ctx, `SELECT key, module, description FROM permissions ORDER BY module, key`)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var k, m, d string
		if rows.Scan(&k, &m, &d) == nil {
			out = append(out, map[string]any{"key": k, "module": m, "description": d})
		}
	}
	return out, nil
}

func (s *Service) CreateCustomRole(ctx context.Context, actor authorization.Actor, key, name, desc string, permKeys []string) (map[string]any, error) {
	if err := requireCap(actor, "role.manage"); err != nil {
		return nil, err
	}
	key = strings.ToLower(strings.TrimSpace(key))
	name = strings.TrimSpace(name)
	if len(key) < 2 || len(name) < 2 {
		return nil, apperr.Validation("Role key and name are required.", nil)
	}
	// Anti-escalation: caller may only grant permissions they themselves possess!
	for _, pk := range permKeys {
		if !actor.HasCapability(pk) {
			s.audit(ctx, actor, "role.escalation_blocked", "role", "", "denied", map[string]any{"attemptedPermission": pk})
			return nil, apperr.Forbidden("Privilege escalation blocked: you cannot grant permission " + pk + " because you do not hold it.")
		}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	rank := 300
	if actor.RoleRank > 100 && rank >= actor.RoleRank {
		rank = actor.RoleRank - 10
	}
	var roleID string
	err = tx.QueryRow(ctx, `
		INSERT INTO roles (organization_id, key, name, description, is_system, is_custom, rank)
		VALUES ($1,$2,$3,NULLIF($4,''),FALSE,TRUE,$5) RETURNING id
	`, actor.OrgID, key, name, strings.TrimSpace(desc), rank).Scan(&roleID)
	if err != nil {
		return nil, apperr.Conflict("ROLE_EXISTS", "A role with this key already exists.", nil)
	}
	for _, pk := range permKeys {
		_, _ = tx.Exec(ctx, `INSERT INTO role_permissions (role_id, permission_id) SELECT $1, id FROM permissions WHERE key=$2 ON CONFLICT DO NOTHING`, roleID, pk)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}
	s.audit(ctx, actor, "role.custom_created", "role", roleID, "allowed", map[string]any{"key": key, "permissions": permKeys})
	return map[string]any{"id": roleID, "key": key, "name": name, "permissions": permKeys, "isCustom": true}, nil
}

// --- Ownership Transfer ---

func (s *Service) InitiateOwnershipTransfer(ctx context.Context, actor authorization.Actor, toUserID, reason string) (map[string]any, error) {
	if actor.RoleKey != "owner" {
		return nil, apperr.Forbidden("Only the current organization owner can initiate ownership transfer.")
	}
	if toUserID == actor.UserID {
		return nil, apperr.BadRequest("Select a different organization member.")
	}
	var targetEmail string
	if err := s.pool.QueryRow(ctx, `SELECT u.email FROM memberships m JOIN users u ON u.id=m.user_id WHERE m.organization_id=$1 AND m.user_id=$2 AND m.status='active'`, actor.OrgID, toUserID).Scan(&targetEmail); err != nil {
		return nil, apperr.NotFound("Target active member not found.")
	}
	rawTok, tokHash, _ := security.GenerateToken(32)
	var reqID string
	err := s.pool.QueryRow(ctx, `
		INSERT INTO ownership_transfer_requests (organization_id, from_user_id, to_user_id, token_hash, reason, expires_at)
		VALUES ($1,$2,$3,$4,NULLIF($5,''),$6) RETURNING id
	`, actor.OrgID, actor.UserID, toUserID, tokHash, reason, time.Now().UTC().Add(48*time.Hour)).Scan(&reqID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	_ = s.mailer.Send(ctx, email.Render("ownership_transfer_request", targetEmail, map[string]string{
		"orgId": actor.OrgID, "detail": reason,
		"actionUrl": fmt.Sprintf("%s/admin/ownership-transfer?token=%s", strings.TrimRight(s.cfg.AppURL, "/"), rawTok),
	}))
	s.audit(ctx, actor, "ownership.transfer_initiated", "organization", actor.OrgID, "allowed", map[string]any{"toUserId": toUserID, "reason": reason})
	return map[string]any{"id": reqID, "toUserId": toUserID, "status": "pending", "confirmToken": rawTok}, nil
}

func (s *Service) AcceptOwnershipTransfer(ctx context.Context, actor authorization.Actor, rawToken string) error {
	var reqID, orgID, fromUID, toUID string
	var status string
	var exp time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT id, organization_id, from_user_id, to_user_id, status, expires_at
		FROM ownership_transfer_requests WHERE token_hash=$1
	`, security.HashToken(strings.TrimSpace(rawToken))).Scan(&reqID, &orgID, &fromUID, &toUID, &status, &exp)
	if err != nil || status != "pending" || time.Now().UTC().After(exp) {
		return apperr.BadRequest("Ownership transfer request is invalid or expired.")
	}
	if toUID != actor.UserID {
		return apperr.Forbidden("Only the designated recipient can accept this transfer.")
	}
	var ownerRoleID, adminRoleID string
	_ = s.pool.QueryRow(ctx, `SELECT id FROM roles WHERE organization_id IS NULL AND key='owner'`).Scan(&ownerRoleID)
	_ = s.pool.QueryRow(ctx, `SELECT id FROM roles WHERE organization_id IS NULL AND key='admin'`).Scan(&adminRoleID)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return apperr.Internal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, _ = tx.Exec(ctx, `UPDATE memberships SET role_id=$3 WHERE organization_id=$1 AND user_id=$2`, orgID, toUID, ownerRoleID)
	_, _ = tx.Exec(ctx, `UPDATE memberships SET role_id=$3 WHERE organization_id=$1 AND user_id=$2`, orgID, fromUID, adminRoleID)
	_, _ = tx.Exec(ctx, `UPDATE organizations SET owner_user_id=$2 WHERE id=$1`, orgID, toUID)
	_, _ = tx.Exec(ctx, `UPDATE ownership_transfer_requests SET status='accepted', accepted_at=NOW() WHERE id=$1`, reqID)
	if err := tx.Commit(ctx); err != nil {
		return apperr.Internal(err)
	}
	if s.cache != nil {
		s.cache.InvalidateMemberPermissions(ctx, orgID, fromUID)
		s.cache.InvalidateMemberPermissions(ctx, orgID, toUID)
	}
	actor.OrgID = orgID
	s.audit(ctx, actor, "ownership.transfer_completed", "organization", orgID, "allowed", map[string]any{"fromUserId": fromUID, "toUserId": toUID})
	return nil
}

// --- Audit Logs & Dev Local Mail Capture Viewer ---

func (s *Service) ListAuditLogs(ctx context.Context, actor authorization.Actor, limit int) ([]map[string]any, error) {
	if err := requireCap(actor, "audit.read"); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT a.id, COALESCE(u.display_name,'System'), a.action, a.resource_type, a.resource_id::text, a.outcome, a.details, a.created_at
		FROM audit_logs a LEFT JOIN users u ON u.id=a.actor_id
		WHERE a.organization_id=$1 ORDER BY a.created_at DESC LIMIT $2
	`, actor.OrgID, limit)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, actorName, action, rType, outcome string
		var rID *string
		var details map[string]any
		var ts time.Time
		if rows.Scan(&id, &actorName, &action, &rType, &rID, &outcome, &details, &ts) == nil {
			out = append(out, map[string]any{"id": id, "actorName": actorName, "action": action, "resourceType": rType, "resourceId": rID, "outcome": outcome, "details": details, "createdAt": ts})
		}
	}
	return out, nil
}

func (s *Service) ListCapturedEmails(ctx context.Context, actor authorization.Actor) ([]map[string]any, error) {
	if !s.cfg.IsDevOrTest() {
		return nil, apperr.Forbidden("Local mail capture viewer is only available in development/testing environments.")
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, recipient_email, template_key, subject, status, action_url, text_body, created_at
		FROM email_delivery_events
		ORDER BY created_at DESC LIMIT 50
	`)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, to, tpl, subj, status string
		var actionURL, txt *string
		var ts time.Time
		if rows.Scan(&id, &to, &tpl, &subj, &status, &actionURL, &txt, &ts) == nil {
			out = append(out, map[string]any{"id": id, "recipient": to, "templateKey": tpl, "subject": subj, "status": status, "actionUrl": actionURL, "textBody": txt, "createdAt": ts})
		}
	}
	return out, nil
}
