package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/projectos/api/internal/authorization"
	"github.com/projectos/api/internal/configuration"
	apperr "github.com/projectos/api/internal/errors"
	"github.com/projectos/api/internal/security"
)

const (
	SessionCookieName = "projectos_session"
	CSRFCookieName    = "projectos_csrf"
)

// Authenticate enforces server-managed session cookies with CSRF verification on mutating calls.
// In development/testing ONLY, if no session cookie is presented, it falls back to DevIdentity so
// Phase 2 dev preview and smoke tests stay functional. Staging/production strictly fail closed with 401.
func Authenticate(cfg *configuration.Config, pool *pgxpool.Pool) func(http.Handler) http.Handler {
	devFallback := DevIdentity(cfg, pool)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqID := RequestIDFromContext(r.Context())
			cookie, err := r.Cookie(SessionCookieName)
			if err != nil || strings.TrimSpace(cookie.Value) == "" {
				if cfg.IsDevOrTest() && cfg.EnableDevIdentityHeader {
					devFallback(next).ServeHTTP(w, r)
					return
				}
				apperr.WriteError(w, apperr.Unauthorized("Authentication required."), reqID)
				return
			}

			actor, statusCode, msg := ResolveSessionActor(r.Context(), pool, cookie.Value, r.Header.Get("X-CSRF-Token"), r.Method)
			if statusCode != 0 {
				apperr.WriteError(w, &apperr.AppError{HTTPStatus: statusCode, Code: httpCodeToErr(statusCode), Message: msg}, reqID)
				return
			}
			// Touch session activity asynchronously/best-effort
			_, _ = pool.Exec(r.Context(), `UPDATE authentication_sessions SET last_activity_at = NOW() WHERE id = $1`, actor.SessionID)
			next.ServeHTTP(w, r.WithContext(authorization.WithActor(r.Context(), actor)))
		})
	}
}

// RequireSession strictly requires a real DB session cookie (no dev-header fallback).
func RequireSession(pool *pgxpool.Pool, requireOrg bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqID := RequestIDFromContext(r.Context())
			cookie, err := r.Cookie(SessionCookieName)
			if err != nil || strings.TrimSpace(cookie.Value) == "" {
				apperr.WriteError(w, apperr.Unauthorized("Sign in required."), reqID)
				return
			}
			actor, statusCode, msg := ResolveSessionActor(r.Context(), pool, cookie.Value, r.Header.Get("X-CSRF-Token"), r.Method)
			if statusCode != 0 {
				apperr.WriteError(w, &apperr.AppError{HTTPStatus: statusCode, Code: httpCodeToErr(statusCode), Message: msg}, reqID)
				return
			}
			if requireOrg && actor.OrgID == "" {
				apperr.WriteError(w, apperr.Forbidden("Please select or create an active organization first."), reqID)
				return
			}
			next.ServeHTTP(w, r.WithContext(authorization.WithActor(r.Context(), actor)))
		})
	}
}

// ResolveSessionActor validates a raw session token against PostgreSQL, checks revocation/expiry/suspension,
// enforces CSRF token on mutating verbs, checks client/guest expiration, and loads DB-backed permissions.
func ResolveSessionActor(ctx context.Context, pool *pgxpool.Pool, rawToken, csrfHeader, method string) (authorization.Actor, int, string) {
	tokenHash := security.HashToken(strings.TrimSpace(rawToken))
	var (
		sessionID, userID, authMethod, csrfHash, accountStatus string
		activeOrgID                                            *string
		mfaVerifiedAt, revokedAt                               *time.Time
		freshAuthAt, expiresAt, idleExpiresAt                  time.Time
	)
	err := pool.QueryRow(ctx, `
		SELECT s.id, s.user_id, s.active_organization_id::text, s.auth_method, s.csrf_token_hash,
		       s.mfa_verified_at, s.fresh_auth_at, s.expires_at, s.idle_expires_at, s.revoked_at,
		       u.account_status
		FROM authentication_sessions s
		INNER JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND u.deleted_at IS NULL
	`, tokenHash).Scan(&sessionID, &userID, &activeOrgID, &authMethod, &csrfHash, &mfaVerifiedAt, &freshAuthAt, &expiresAt, &idleExpiresAt, &revokedAt, &accountStatus)
	if err != nil {
		return authorization.Actor{}, http.StatusUnauthorized, "Session not found or invalid."
	}
	now := time.Now().UTC()
	if revokedAt != nil || now.After(expiresAt) || now.After(idleExpiresAt) {
		return authorization.Actor{}, http.StatusUnauthorized, "Your session has expired. Please sign in again."
	}
	if accountStatus == "suspended" || accountStatus == "deactivated" {
		return authorization.Actor{}, http.StatusForbidden, "Your account is suspended."
	}

	// CSRF enforcement for all mutating HTTP verbs
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		if csrfHeader == "" || !security.ConstantTimeEqualHex(security.HashToken(csrfHeader), csrfHash) {
			return authorization.Actor{}, http.StatusForbidden, "Invalid or missing CSRF token."
		}
	}

	actor := authorization.Actor{
		UserID:        userID,
		SessionID:     sessionID,
		AuthMethod:    authMethod,
		MFAVerified:   mfaVerifiedAt != nil,
		FreshAuthAt:   freshAuthAt,
		CSRFTokenHash: csrfHash,
		DevMode:       false,
	}

	if activeOrgID != nil && *activeOrgID != "" && uuid.Validate(*activeOrgID) == nil {
		var membershipID, roleKey, roleName, mStatus string
		var roleRank int
		var roleID string
		err := pool.QueryRow(ctx, `
			SELECT m.id, m.status, r.id, r.key, r.name, COALESCE(r.rank, 50)
			FROM memberships m
			INNER JOIN roles r ON r.id = m.role_id
			WHERE m.organization_id = $1 AND m.user_id = $2 AND m.deleted_at IS NULL
		`, *activeOrgID, userID).Scan(&membershipID, &mStatus, &roleID, &roleKey, &roleName, &roleRank)
		if err == nil && mStatus == "active" {
			// Enforce guest/client expiration automatically
			if roleKey == "guest" {
				var valid bool
				_ = pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM guest_access WHERE organization_id=$1 AND user_id=$2 AND revoked_at IS NULL AND expires_at > NOW())`, *activeOrgID, userID).Scan(&valid)
				if !valid {
					return authorization.Actor{}, http.StatusForbidden, "Your guest access has expired or been revoked."
				}
			}
			if roleKey == "client" {
				var expired bool
				_ = pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM client_memberships WHERE organization_id=$1 AND user_id=$2 AND (revoked_at IS NOT NULL OR (expires_at IS NOT NULL AND expires_at <= NOW())))`, *activeOrgID, userID).Scan(&expired)
				if expired {
					return authorization.Actor{}, http.StatusForbidden, "Your client access has expired or been revoked."
				}
			}

			// Hydrate DB-backed role permissions (including multi-role membership_roles)
			caps := loadEffectivePermissions(ctx, pool, *activeOrgID, membershipID, roleID, roleKey)
			actor.OrgID = *activeOrgID
			actor.MembershipID = membershipID
			actor.RoleKey = roleKey
			actor.RoleName = roleName
			actor.RoleRank = roleRank
			actor.Capabilities = caps
		}
	}
	return actor, 0, ""
}

func loadEffectivePermissions(ctx context.Context, pool *pgxpool.Pool, orgID, membershipID, primaryRoleID, primaryRoleKey string) []string {
	if primaryRoleKey == "owner" {
		return []string{"*"}
	}
	rows, err := pool.Query(ctx, `
		SELECT DISTINCT p.key
		FROM permissions p
		INNER JOIN role_permissions rp ON rp.permission_id = p.id
		WHERE rp.role_id = $1
		   OR rp.role_id IN (SELECT role_id FROM membership_roles WHERE organization_id = $2 AND membership_id = $3)
	`, primaryRoleID, orgID, membershipID)
	if err != nil {
		return authorization.CapabilitiesForRole(primaryRoleKey)
	}
	defer rows.Close()
	var list []string
	for rows.Next() {
		var k string
		if rows.Scan(&k) == nil {
			list = append(list, k)
		}
	}
	if len(list) == 0 {
		return authorization.CapabilitiesForRole(primaryRoleKey)
	}
	return list
}

func httpCodeToErr(code int) string {
	switch code {
	case http.StatusUnauthorized:
		return "UNAUTHORIZED"
	case http.StatusForbidden:
		return "FORBIDDEN"
	default:
		return "ERROR"
	}
}
