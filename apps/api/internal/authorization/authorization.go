package authorization

import (
	"context"
	"time"
)

type contextKey string

const (
	actorKey contextKey = "projectos_actor"
)

// Actor represents the tenant-scoped caller identity for a request.
// Hydrated from verified server-managed sessions (Phase 3) or fail-closed dev headers strictly in dev/test.
type Actor struct {
	UserID       string
	OrgID        string
	MembershipID string
	SessionID    string
	RoleKey      string
	RoleName     string
	RoleRank     int
	AuthMethod   string
	MFAVerified  bool
	FreshAuthAt  time.Time
	CSRFTokenHash string
	Capabilities []string
	DevMode      bool
}

func WithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorKey, actor)
}

func ActorFromContext(ctx context.Context) (Actor, bool) {
	a, ok := ctx.Value(actorKey).(Actor)
	return a, ok
}

func (a Actor) HasCapability(capKey string) bool {
	for _, c := range a.Capabilities {
		if c == "*" || c == capKey {
			return true
		}
	}
	return false
}

// IsExternalRestricted returns true for client/guest actors who must receive strictly projected DTOs.
func (a Actor) IsExternalRestricted() bool {
	return a.RoleKey == "client" || a.RoleKey == "guest"
}

// IsFreshAuth returns true if the user recently completed interactive authentication (within window).
func (a Actor) IsFreshAuth(maxAge time.Duration) bool {
	if a.DevMode {
		return false
	}
	return !a.FreshAuthAt.IsZero() && time.Since(a.FreshAuthAt) <= maxAge
}

// CapabilitiesForRole maps role keys to default capabilities (used for dev fallback and initial hydration).
func CapabilitiesForRole(roleKey string) []string {
	switch roleKey {
	case "owner":
		return []string{"*"}
	case "admin":
		return []string{
			"org.read", "org.manage", "security.read", "security.manage", "audit.read",
			"member.read", "member.invite", "member.manage", "department.read", "department.manage",
			"team.read", "team.manage", "role.read", "role.manage", "field.manage",
			"project.read", "project.write", "project.members.manage", "work_item.read", "work_item.write",
			"comment.internal.read", "comment.internal.write", "comment.external.write",
			"board.read", "board.write", "dashboard.read", "search.read", "reports.read",
			"engineering.read", "quality.read", "support.read", "hr.read", "hr.manage",
			"finance.read", "finance.manage",
		}
	case "org_security_admin":
		return []string{"org.read", "security.read", "security.manage", "audit.read", "member.read", "role.read", "field.manage", "dashboard.read", "search.read"}
	case "project_manager", "product_manager", "pmo_director":
		return []string{
			"org.read", "dashboard.read", "project.read", "project.write", "project.members.manage",
			"work_item.read", "work_item.write", "comment.internal.read", "comment.internal.write", "comment.external.write",
			"board.read", "board.write", "search.read", "reports.read", "member.read", "team.read", "department.read",
		}
	case "hr_manager":
		return []string{"org.read", "member.read", "member.invite", "member.manage", "department.read", "department.manage", "team.read", "team.manage", "hr.read", "hr.manage", "dashboard.read", "search.read"}
	case "finance_manager", "billing_admin":
		return []string{"org.read", "project.read", "work_item.read", "finance.read", "finance.manage", "reports.read", "dashboard.read", "search.read"}
	case "team_lead", "senior_developer", "developer", "qa_engineer", "devops_engineer", "scrum_master", "business_analyst", "cto", "executive":
		return []string{
			"org.read", "dashboard.read", "project.read", "work_item.read", "work_item.write",
			"comment.internal.read", "comment.internal.write", "board.read", "board.write",
			"search.read", "engineering.read", "quality.read", "team.read", "department.read",
		}
	case "support_agent":
		return []string{"org.read", "dashboard.read", "project.read", "work_item.read", "work_item.write", "comment.internal.read", "comment.internal.write", "comment.external.write", "support.read", "search.read"}
	case "client":
		return []string{"client_portal.read", "project.read_public", "comment.external.write"}
	case "guest":
		return []string{"guest.access", "project.read_public"}
	default:
		return []string{"project.read", "work_item.read"}
	}
}
