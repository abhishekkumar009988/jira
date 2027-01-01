package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/projectos/api/internal/authorization"
	"github.com/projectos/api/internal/email"
	apperr "github.com/projectos/api/internal/errors"
	"github.com/projectos/api/internal/security"
)

// RequestEmailChange creates a pending email verification for a new email address.
// Existing email stays active until the user confirms the new address via POST /auth/verify-email.
func (s *Service) RequestEmailChange(ctx context.Context, actor authorization.Actor, newEmail, currentPassword string, r *http.Request) (map[string]any, error) {
	norm := security.NormalizeEmail(newEmail)
	if !strings.Contains(norm, "@") || len(norm) < 5 {
		return nil, apperr.Validation("Enter a valid new email address.", map[string]string{"newEmail": "Invalid email address."})
	}
	var existingHash string
	if err := s.pool.QueryRow(ctx, `SELECT password_hash FROM password_credentials WHERE user_id=$1`, actor.UserID).Scan(&existingHash); err == nil {
		if currentPassword == "" {
			return nil, apperr.Forbidden("Current password confirmation is required to change your email address.")
		}
		ok, verr := security.VerifyPassword(currentPassword, existingHash)
		if verr != nil || !ok {
			return nil, apperr.Unauthorized("Current password is incorrect.")
		}
	}
	var taken bool
	_ = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email=$1 AND id<>$2)`, norm, actor.UserID).Scan(&taken)
	if taken {
		return nil, apperr.Conflict("EMAIL_IN_USE", "That email address is already associated with an account.", nil)
	}
	// Mark old pending verifications superseded and create new verification challenge for the target email.
	_, _ = s.pool.Exec(ctx, `UPDATE email_verifications SET superseded_at=NOW() WHERE user_id=$1 AND consumed_at IS NULL AND superseded_at IS NULL`, actor.UserID)
	rawTok, tokHash, err := security.GenerateToken(32)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	code, err := security.GenerateNumericCode()
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO email_verifications (user_id, email, token_hash, code_hash, expires_at)
		VALUES ($1,$2,$3,$4,$5)
	`, actor.UserID, norm, tokHash, security.HashToken(code), time.Now().UTC().Add(24*time.Hour)); err != nil {
		return nil, apperr.Internal(err)
	}
	verifyURL := fmt.Sprintf("%s/verify-email?token=%s", strings.TrimRight(s.cfg.AppURL, "/"), rawTok)
	_ = s.mailer.Send(ctx, email.Render("verify_email", norm, map[string]string{
		"orgId":     actor.OrgID,
		"actionUrl": verifyURL,
		"code":      code,
		"detail":    "Confirm this verification link to switch your ProjectOS sign-in email to " + norm + ".",
	}))
	s.logAuthEvent(ctx, actor.UserID, actor.OrgID, "email.change_requested", "success", "password", clientIP(r), r.UserAgent(), "", map[string]any{"targetEmail": norm})
	return map[string]any{"status": "verification_sent", "pendingEmail": norm, "message": "A confirmation link and 6-digit code were sent to the new email address."}, nil
}

// BeginPasskeyLogin creates a WebAuthn assertion challenge for an email-scoped passkey login.
func (s *Service) BeginPasskeyLogin(ctx context.Context, rawEmail string) (string, any, error) {
	if s.webauthn == nil {
		return "", nil, apperr.BadRequest("WebAuthn is not configured on this server.")
	}
	norm := security.NormalizeEmail(rawEmail)
	var userID string
	if err := s.pool.QueryRow(ctx, `SELECT id FROM users WHERE email=$1 AND deleted_at IS NULL`, norm).Scan(&userID); err != nil {
		return "", nil, apperr.Unauthorized("No passkey account found for that email.")
	}
	u, err := s.loadWAUser(ctx, userID)
	if err != nil || len(u.creds) == 0 {
		return "", nil, apperr.Unauthorized("No passkey is registered for this account.")
	}
	opts, sess, err := s.webauthn.BeginLogin(u)
	if err != nil {
		return "", nil, apperr.Internal(err)
	}
	sb, _ := json.Marshal(sess)
	var chID string
	err = s.pool.QueryRow(ctx, `
		INSERT INTO webauthn_challenges (user_id, purpose, session_data_json, expires_at)
		VALUES ($1,'login',$2,$3) RETURNING id
	`, userID, sb, time.Now().UTC().Add(5*time.Minute)).Scan(&chID)
	if err != nil {
		return "", nil, apperr.Internal(err)
	}
	return chID, opts, nil
}

// FinishPasskeyLogin validates the WebAuthn assertion response and issues a verified session cookie.
func (s *Service) FinishPasskeyLogin(ctx context.Context, challengeID string, rememberMe bool, w http.ResponseWriter, r *http.Request) (*LoginResult, error) {
	if s.webauthn == nil {
		return nil, apperr.BadRequest("WebAuthn is not configured on this server.")
	}
	var userID string
	var sessBytes []byte
	var expiresAt time.Time
	var consumedAt *time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT user_id::text, session_data_json, expires_at, consumed_at
		FROM webauthn_challenges WHERE id=$1 AND purpose='login'
	`, challengeID).Scan(&userID, &sessBytes, &expiresAt, &consumedAt)
	if err != nil || consumedAt != nil || time.Now().UTC().After(expiresAt) {
		return nil, apperr.Unauthorized("Passkey login challenge expired or invalid.")
	}
	var sess webauthn.SessionData
	if err := json.Unmarshal(sessBytes, &sess); err != nil {
		return nil, apperr.Internal(err)
	}
	u, err := s.loadWAUser(ctx, userID)
	if err != nil {
		return nil, apperr.Unauthorized("User not found.")
	}
	cred, err := s.webauthn.FinishLogin(u, sess, r)
	if err != nil {
		s.logAuthEvent(ctx, userID, "", "passkey.login_failed", "failure", "passkey", clientIP(r), r.UserAgent(), "", nil)
		return nil, apperr.Unauthorized("Passkey verification failed: " + err.Error())
	}
	cid := base64.RawURLEncoding.EncodeToString(cred.ID)
	_, _ = s.pool.Exec(ctx, `UPDATE webauthn_challenges SET consumed_at=NOW() WHERE id=$1`, challengeID)
	_, _ = s.pool.Exec(ctx, `UPDATE webauthn_credentials SET sign_count=$2, last_used_at=NOW() WHERE credential_id=$1`, cid, cred.Authenticator.SignCount)

	var status string
	_ = s.pool.QueryRow(ctx, `SELECT account_status FROM users WHERE id=$1`, userID).Scan(&status)
	if status == "suspended" || status == "deactivated" {
		return nil, &apperr.AppError{HTTPStatus: http.StatusForbidden, Code: "ACCOUNT_SUSPENDED", Message: "Your account is currently suspended."}
	}

	_, rawSess, rawCSRF, maxAge, err := s.createSession(ctx, userID, "", "passkey", true, rememberMe, r)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	s.setSessionCookies(w, rawSess, rawCSRF, maxAge)
	var activeOrg string
	_ = s.pool.QueryRow(ctx, `SELECT active_organization_id::text FROM authentication_sessions WHERE token_hash=$1`, security.HashToken(rawSess)).Scan(&activeOrg)
	return &LoginResult{UserID: userID, ActiveOrgID: activeOrg, CSRFToken: rawCSRF, EmailVerified: true}, nil
}

// ListPasskeys returns registered passkey metadata (never exposing raw keys unnecessarily).
func (s *Service) ListPasskeys(ctx context.Context, userID string) ([]map[string]any, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, friendly_name, last_used_at, created_at FROM webauthn_credentials WHERE user_id=$1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, name string
		var lu *time.Time
		var ca time.Time
		if rows.Scan(&id, &name, &lu, &ca) == nil {
			out = append(out, map[string]any{"id": id, "friendlyName": name, "lastUsedAt": lu, "createdAt": ca})
		}
	}
	return out, nil
}
