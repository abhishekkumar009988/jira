package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"github.com/projectos/api/internal/authorization"
	"github.com/projectos/api/internal/email"
	apperr "github.com/projectos/api/internal/errors"
	"github.com/projectos/api/internal/security"
)

// --- Password Change ---

func (s *Service) ChangePassword(ctx context.Context, actor authorization.Actor, currentPass, newPass, confirmPass string, r *http.Request) error {
	if newPass != confirmPass {
		return apperr.Validation("Passwords do not match.", map[string]string{"confirmPassword": "Passwords must match."})
	}
	if err := security.ValidatePassword(newPass, security.MinPasswordLen); err != nil {
		return apperr.Validation(err.Error(), map[string]string{"newPassword": err.Error()})
	}
	var existingHash string
	err := s.pool.QueryRow(ctx, `SELECT password_hash FROM password_credentials WHERE user_id=$1`, actor.UserID).Scan(&existingHash)
	if err == nil {
		ok, verr := security.VerifyPassword(currentPass, existingHash)
		if verr != nil || !ok {
			return apperr.Unauthorized("Current password is incorrect.")
		}
	}
	newHash, err := security.HashPassword(newPass)
	if err != nil {
		return apperr.Internal(err)
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO password_credentials (user_id, password_hash, algorithm, password_changed_at)
		VALUES ($1,$2,'argon2id',NOW())
		ON CONFLICT (user_id) DO UPDATE SET password_hash=EXCLUDED.password_hash, password_changed_at=NOW(), version=password_credentials.version+1
	`, actor.UserID, newHash)
	if err != nil {
		return apperr.Internal(err)
	}
	// Revoke all other sessions
	_, _ = s.pool.Exec(ctx, `UPDATE authentication_sessions SET revoked_at=NOW(), revoked_reason='password_changed' WHERE user_id=$1 AND id<>$2 AND revoked_at IS NULL`, actor.UserID, actor.SessionID)
	_, _ = s.pool.Exec(ctx, `UPDATE authentication_sessions SET fresh_auth_at=NOW() WHERE id=$1`, actor.SessionID)
	var uEmail string
	if s.pool.QueryRow(ctx, `SELECT email FROM users WHERE id=$1`, actor.UserID).Scan(&uEmail) == nil {
		_ = s.mailer.Send(ctx, email.Render("password_changed", uEmail, map[string]string{"orgId": actor.OrgID, "actionUrl": s.cfg.AppURL + "/settings/security"}))
	}
	s.logAuthEvent(ctx, actor.UserID, actor.OrgID, "password.changed", "success", "password", clientIP(r), r.UserAgent(), "", nil)
	return nil
}

// --- TOTP Multi-Factor Authentication ---

func (s *Service) BeginMFAEnroll(ctx context.Context, actor authorization.Actor, friendlyName string) (map[string]any, error) {
	if !actor.IsFreshAuth(15 * time.Minute) {
		return nil, apperr.Forbidden("Please confirm your password or sign in again before enrolling MFA.")
	}
	var uEmail string
	if err := s.pool.QueryRow(ctx, `SELECT email FROM users WHERE id=$1`, actor.UserID).Scan(&uEmail); err != nil {
		return nil, apperr.NotFound("User not found.")
	}
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      s.cfg.AppName,
		AccountName: uEmail,
		Period:      30,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		return nil, apperr.Internal(err)
	}
	encSecret, err := security.EncryptSecret(s.encKey, key.Secret())
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if strings.TrimSpace(friendlyName) == "" {
		friendlyName = "Authenticator App"
	}
	// Supersede any incomplete enrollment factors
	_, _ = s.pool.Exec(ctx, `DELETE FROM mfa_factors WHERE user_id=$1 AND is_active=FALSE`, actor.UserID)
	var factorID string
	err = s.pool.QueryRow(ctx, `
		INSERT INTO mfa_factors (user_id, factor_type, friendly_name, encrypted_secret, is_active)
		VALUES ($1,'totp',$2,$3,FALSE) RETURNING id
	`, actor.UserID, friendlyName, encSecret).Scan(&factorID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	// Returned ONLY during active enrollment step; never logged or returned afterwards!
	return map[string]any{
		"factorId":    factorID,
		"otpauthUrl":  key.URL(),
		"manualKey":   key.Secret(),
		"accountName": uEmail,
		"issuer":      s.cfg.AppName,
	}, nil
}

func (s *Service) ConfirmMFAEnroll(ctx context.Context, actor authorization.Actor, factorID, code string, r *http.Request) ([]string, error) {
	var encSecret string
	err := s.pool.QueryRow(ctx, `
		SELECT encrypted_secret FROM mfa_factors WHERE id=$1 AND user_id=$2 AND is_active=FALSE AND disabled_at IS NULL
	`, factorID, actor.UserID).Scan(&encSecret)
	if err != nil {
		return nil, apperr.BadRequest("Pending MFA enrollment not found.")
	}
	secret, err := security.DecryptSecret(s.encKey, encSecret)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	valid, err := totp.ValidateCustom(strings.TrimSpace(code), secret, time.Now().UTC(), totp.ValidateOpts{Period: 30, Skew: 1, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
	if err != nil || !valid {
		return nil, apperr.BadRequest("Invalid 6-digit authenticator code.")
	}
	step := time.Now().UTC().Unix() / 30
	plainCodes, digests, err := security.GenerateRecoveryCodes(10)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `UPDATE mfa_factors SET is_active=TRUE, verified_at=NOW(), last_used_timestep=$2 WHERE id=$1`, factorID, step); err != nil {
		return nil, apperr.Internal(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET mfa_enabled=TRUE WHERE id=$1`, actor.UserID); err != nil {
		return nil, apperr.Internal(err)
	}
	if actor.SessionID != "" {
		if _, err := tx.Exec(ctx, `UPDATE authentication_sessions SET mfa_verified_at=NOW(), fresh_auth_at=NOW() WHERE id=$1`, actor.SessionID); err != nil {
			return nil, apperr.Internal(err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM recovery_codes WHERE user_id=$1`, actor.UserID); err != nil {
		return nil, apperr.Internal(err)
	}
	for _, d := range digests {
		if _, err := tx.Exec(ctx, `INSERT INTO recovery_codes (user_id, code_hash) VALUES ($1,$2)`, actor.UserID, d); err != nil {
			return nil, apperr.Internal(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}
	var uEmail string
	if s.pool.QueryRow(ctx, `SELECT email FROM users WHERE id=$1`, actor.UserID).Scan(&uEmail) == nil {
		_ = s.mailer.Send(ctx, email.Render("mfa_enabled", uEmail, map[string]string{"orgId": actor.OrgID, "actionUrl": s.cfg.AppURL + "/settings/security"}))
	}
	s.logAuthEvent(ctx, actor.UserID, actor.OrgID, "mfa.enabled", "success", "totp", clientIP(r), r.UserAgent(), "", nil)
	return plainCodes, nil
}

func (s *Service) VerifyMFAChallenge(ctx context.Context, rawChallenge, code string, isRecovery bool, w http.ResponseWriter, r *http.Request) (*LoginResult, error) {
	chHash := security.HashToken(strings.TrimSpace(rawChallenge))
	var chID, userID string
	var rememberMe bool
	var attempts, maxAttempts int
	var expiresAt time.Time
	var consumedAt *time.Time

	err := s.pool.QueryRow(ctx, `
		SELECT id, user_id, remember_me, attempts, max_attempts, expires_at, consumed_at
		FROM mfa_challenges WHERE token_hash=$1
	`, chHash).Scan(&chID, &userID, &rememberMe, &attempts, &maxAttempts, &expiresAt, &consumedAt)
	if err != nil || consumedAt != nil || time.Now().UTC().After(expiresAt) {
		return nil, apperr.Unauthorized("MFA challenge is invalid or expired. Please sign in again.")
	}
	if attempts >= maxAttempts {
		return nil, &apperr.AppError{HTTPStatus: http.StatusTooManyRequests, Code: "MFA_ATTEMPTS_EXCEEDED", Message: "Too many invalid MFA codes. Please sign in again."}
	}

	method := "password"
	if isRecovery {
		clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
		digest := security.HashToken(clean)
		tag, err := s.pool.Exec(ctx, `UPDATE recovery_codes SET used_at=NOW() WHERE user_id=$1 AND code_hash=$2 AND used_at IS NULL`, userID, digest)
		if err != nil || tag.RowsAffected() == 0 {
			_, _ = s.pool.Exec(ctx, `UPDATE mfa_challenges SET attempts=attempts+1 WHERE id=$1`, chID)
			s.logAuthEvent(ctx, userID, "", "mfa.recovery_failed", "failure", "recovery_code", clientIP(r), r.UserAgent(), "", nil)
			return nil, apperr.Unauthorized("Invalid or already-used recovery code.")
		}
		method = "recovery_code"
	} else {
		rows, err := s.pool.Query(ctx, `SELECT id, encrypted_secret, COALESCE(last_used_timestep,0) FROM mfa_factors WHERE user_id=$1 AND is_active=TRUE AND disabled_at IS NULL`, userID)
		if err != nil {
			return nil, apperr.Internal(err)
		}
		defer rows.Close()
		curStep := time.Now().UTC().Unix() / 30
		matched := false
		var matchedFactorID string
		for rows.Next() {
			var fid, enc string
			var lastStep int64
			if rows.Scan(&fid, &enc, &lastStep) != nil {
				continue
			}
			sec, derr := security.DecryptSecret(s.encKey, enc)
			if derr != nil {
				continue
			}
			ok, _ := totp.ValidateCustom(strings.TrimSpace(code), sec, time.Now().UTC(), totp.ValidateOpts{Period: 30, Skew: 1, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
			if ok && curStep > lastStep {
				matched = true
				matchedFactorID = fid
				break
			}
		}
		if !matched {
			_, _ = s.pool.Exec(ctx, `UPDATE mfa_challenges SET attempts=attempts+1 WHERE id=$1`, chID)
			s.logAuthEvent(ctx, userID, "", "mfa.verify_failed", "failure", "totp", clientIP(r), r.UserAgent(), "", nil)
			return nil, apperr.Unauthorized("Invalid or replayed authenticator code.")
		}
		_, _ = s.pool.Exec(ctx, `UPDATE mfa_factors SET last_used_timestep=$2 WHERE id=$1`, matchedFactorID, curStep)
	}

	_, _ = s.pool.Exec(ctx, `UPDATE mfa_challenges SET consumed_at=NOW() WHERE id=$1`, chID)
	_, rawSess, rawCSRF, maxAge, err := s.createSession(ctx, userID, "", method, true, rememberMe, r)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	s.setSessionCookies(w, rawSess, rawCSRF, maxAge)
	var activeOrg string
	_ = s.pool.QueryRow(ctx, `SELECT active_organization_id::text FROM authentication_sessions WHERE token_hash=$1`, security.HashToken(rawSess)).Scan(&activeOrg)
	return &LoginResult{UserID: userID, ActiveOrgID: activeOrg, CSRFToken: rawCSRF, EmailVerified: true}, nil
}

func (s *Service) DisableMFA(ctx context.Context, actor authorization.Actor, r *http.Request) error {
	if !actor.IsFreshAuth(10 * time.Minute) {
		return apperr.Forbidden("Fresh authentication is required to disable MFA.")
	}
	_, _ = s.pool.Exec(ctx, `UPDATE mfa_factors SET is_active=FALSE, disabled_at=NOW() WHERE user_id=$1 AND is_active=TRUE`, actor.UserID)
	_, _ = s.pool.Exec(ctx, `DELETE FROM recovery_codes WHERE user_id=$1`, actor.UserID)
	_, _ = s.pool.Exec(ctx, `UPDATE users SET mfa_enabled=FALSE WHERE id=$1`, actor.UserID)
	var uEmail string
	if s.pool.QueryRow(ctx, `SELECT email FROM users WHERE id=$1`, actor.UserID).Scan(&uEmail) == nil {
		_ = s.mailer.Send(ctx, email.Render("mfa_disabled", uEmail, map[string]string{"orgId": actor.OrgID, "actionUrl": s.cfg.AppURL + "/settings/security"}))
	}
	s.logAuthEvent(ctx, actor.UserID, actor.OrgID, "mfa.disabled", "success", "totp", clientIP(r), r.UserAgent(), "", nil)
	return nil
}

func (s *Service) RegenerateRecoveryCodes(ctx context.Context, actor authorization.Actor, r *http.Request) ([]string, error) {
	if !actor.IsFreshAuth(10 * time.Minute) {
		return nil, apperr.Forbidden("Fresh authentication is required to regenerate recovery codes.")
	}
	plain, digests, err := security.GenerateRecoveryCodes(10)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, _ = tx.Exec(ctx, `DELETE FROM recovery_codes WHERE user_id=$1`, actor.UserID)
	for _, d := range digests {
		_, _ = tx.Exec(ctx, `INSERT INTO recovery_codes (user_id, code_hash) VALUES ($1,$2)`, actor.UserID, d)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}
	var uEmail string
	if s.pool.QueryRow(ctx, `SELECT email FROM users WHERE id=$1`, actor.UserID).Scan(&uEmail) == nil {
		_ = s.mailer.Send(ctx, email.Render("recovery_codes_regenerated", uEmail, map[string]string{"orgId": actor.OrgID, "actionUrl": s.cfg.AppURL + "/settings/security"}))
	}
	s.logAuthEvent(ctx, actor.UserID, actor.OrgID, "mfa.recovery_codes_regenerated", "success", "totp", clientIP(r), r.UserAgent(), "", nil)
	return plain, nil
}

// --- WebAuthn Passkeys ---

type waUser struct {
	id          []byte
	name        string
	displayName string
	creds       []webauthn.Credential
}

func (u *waUser) WebAuthnID() []byte                         { return u.id }
func (u *waUser) WebAuthnName() string                       { return u.name }
func (u *waUser) WebAuthnDisplayName() string                { return u.displayName }
func (u *waUser) WebAuthnCredentials() []webauthn.Credential { return u.creds }

func (s *Service) loadWAUser(ctx context.Context, userID string) (*waUser, error) {
	var emailAddr, display string
	if err := s.pool.QueryRow(ctx, `SELECT email, display_name FROM users WHERE id=$1`, userID).Scan(&emailAddr, &display); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `SELECT credential_id, public_key_b64, COALESCE(attestation_type,'none'), sign_count, transports FROM webauthn_credentials WHERE user_id=$1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var creds []webauthn.Credential
	for rows.Next() {
		var cid, pkB64, att string
		var sc int64
		var tr []string
		if rows.Scan(&cid, &pkB64, &att, &sc, &tr) != nil {
			continue
		}
		rawID, _ := base64.RawURLEncoding.DecodeString(cid)
		rawPK, _ := base64.RawStdEncoding.DecodeString(pkB64)
		var pt []protocol.AuthenticatorTransport
		for _, t := range tr {
			pt = append(pt, protocol.AuthenticatorTransport(t))
		}
		creds = append(creds, webauthn.Credential{
			ID:              rawID,
			PublicKey:       rawPK,
			AttestationType: att,
			Transport:       pt,
			Authenticator:   webauthn.Authenticator{SignCount: uint32(sc)},
		})
	}
	return &waUser{id: []byte(userID), name: emailAddr, displayName: display, creds: creds}, nil
}

func (s *Service) BeginPasskeyRegister(ctx context.Context, actor authorization.Actor) (string, *protocol.CredentialCreation, error) {
	if s.webauthn == nil {
		return "", nil, apperr.BadRequest("WebAuthn is not configured on this server.")
	}
	if !actor.IsFreshAuth(15 * time.Minute) {
		return "", nil, apperr.Forbidden("Fresh authentication is required to register a passkey.")
	}
	u, err := s.loadWAUser(ctx, actor.UserID)
	if err != nil {
		return "", nil, apperr.NotFound("User not found.")
	}
	opts, sess, err := s.webauthn.BeginRegistration(u)
	if err != nil {
		return "", nil, apperr.Internal(err)
	}
	sb, _ := json.Marshal(sess)
	var chID string
	err = s.pool.QueryRow(ctx, `
		INSERT INTO webauthn_challenges (user_id, purpose, session_data_json, expires_at)
		VALUES ($1,'register',$2,$3) RETURNING id
	`, actor.UserID, sb, time.Now().UTC().Add(5*time.Minute)).Scan(&chID)
	if err != nil {
		return "", nil, apperr.Internal(err)
	}
	return chID, opts, nil
}

func (s *Service) FinishPasskeyRegister(ctx context.Context, actor authorization.Actor, challengeID, friendlyName string, r *http.Request) (map[string]any, error) {
	if s.webauthn == nil {
		return nil, apperr.BadRequest("WebAuthn is not configured.")
	}
	var sessBytes []byte
	var expiresAt time.Time
	var consumedAt *time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT session_data_json, expires_at, consumed_at FROM webauthn_challenges WHERE id=$1 AND user_id=$2 AND purpose='register'
	`, challengeID, actor.UserID).Scan(&sessBytes, &expiresAt, &consumedAt)
	if err != nil || consumedAt != nil || time.Now().UTC().After(expiresAt) {
		return nil, apperr.BadRequest("Passkey registration challenge expired or invalid.")
	}
	var sess webauthn.SessionData
	if err := json.Unmarshal(sessBytes, &sess); err != nil {
		return nil, apperr.Internal(err)
	}
	u, err := s.loadWAUser(ctx, actor.UserID)
	if err != nil {
		return nil, apperr.NotFound("User not found.")
	}
	cred, err := s.webauthn.FinishRegistration(u, sess, r)
	if err != nil {
		return nil, apperr.BadRequest("Passkey verification failed: " + err.Error())
	}
	cid := base64.RawURLEncoding.EncodeToString(cred.ID)
	pkB64 := base64.RawStdEncoding.EncodeToString(cred.PublicKey)
	if strings.TrimSpace(friendlyName) == "" {
		friendlyName = "Passkey"
	}
	transports := []string{}
	for _, t := range cred.Transport {
		transports = append(transports, string(t))
	}
	_, _ = s.pool.Exec(ctx, `UPDATE webauthn_challenges SET consumed_at=NOW() WHERE id=$1`, challengeID)
	var dbID string
	err = s.pool.QueryRow(ctx, `
		INSERT INTO webauthn_credentials (user_id, credential_id, friendly_name, public_key_b64, attestation_type, sign_count, transports, backup_eligible, backup_state)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id
	`, actor.UserID, cid, friendlyName, pkB64, cred.AttestationType, cred.Authenticator.SignCount, transports, cred.Flags.BackupEligible, cred.Flags.BackupState).Scan(&dbID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, apperr.Conflict("PASSKEY_EXISTS", "This passkey is already registered.", nil)
		}
		return nil, apperr.Internal(err)
	}
	var uEmail string
	if s.pool.QueryRow(ctx, `SELECT email FROM users WHERE id=$1`, actor.UserID).Scan(&uEmail) == nil {
		_ = s.mailer.Send(ctx, email.Render("passkey_added", uEmail, map[string]string{"orgId": actor.OrgID, "detail": fmt.Sprintf("Passkey: %s", friendlyName), "actionUrl": s.cfg.AppURL + "/settings/security"}))
	}
	s.logAuthEvent(ctx, actor.UserID, actor.OrgID, "passkey.registered", "success", "passkey", clientIP(r), r.UserAgent(), "", map[string]any{"name": friendlyName})
	return map[string]any{"id": dbID, "friendlyName": friendlyName, "credentialId": cid}, nil
}

func (s *Service) DeletePasskey(ctx context.Context, actor authorization.Actor, passkeyID string, r *http.Request) error {
	count, err := s.countAuthMethods(ctx, actor.UserID)
	if err != nil {
		return apperr.Internal(err)
	}
	if count <= 1 {
		return apperr.BadRequest("Cannot remove your last working sign-in method. Add another passkey or password first.")
	}
	tag, err := s.pool.Exec(ctx, `DELETE FROM webauthn_credentials WHERE id=$1 AND user_id=$2`, passkeyID, actor.UserID)
	if err != nil || tag.RowsAffected() == 0 {
		return apperr.NotFound("Passkey not found.")
	}
	s.logAuthEvent(ctx, actor.UserID, actor.OrgID, "passkey.removed", "success", "passkey", clientIP(r), r.UserAgent(), "", nil)
	return nil
}

func (s *Service) RenamePasskey(ctx context.Context, actor authorization.Actor, passkeyID, name string) error {
	name = strings.TrimSpace(name)
	if len(name) < 1 || len(name) > 80 {
		return apperr.Validation("Passkey name must be 1–80 characters.", nil)
	}
	tag, err := s.pool.Exec(ctx, `UPDATE webauthn_credentials SET friendly_name=$3 WHERE id=$1 AND user_id=$2`, passkeyID, actor.UserID, name)
	if err != nil || tag.RowsAffected() == 0 {
		return apperr.NotFound("Passkey not found.")
	}
	return nil
}

func (s *Service) countAuthMethods(ctx context.Context, userID string) (int, error) {
	var pw, oauth, pk int
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM password_credentials WHERE user_id=$1`, userID).Scan(&pw)
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM oauth_connections WHERE user_id=$1`, userID).Scan(&oauth)
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM webauthn_credentials WHERE user_id=$1`, userID).Scan(&pk)
	return pw + oauth + pk, nil
}

// --- Sessions, Devices & Login History ---

func (s *Service) ListSessions(ctx context.Context, userID, currentSessionID string) ([]map[string]any, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT s.id, COALESCE(d.device_label,'Browser'), COALESCE(d.device_type,'desktop'), COALESCE(host(s.ip_address),''),
		       s.auth_method, s.mfa_verified_at IS NOT NULL, s.last_activity_at, s.created_at, s.expires_at,
		       COALESCE(o.name,''), s.active_organization_id::text
		FROM authentication_sessions s
		LEFT JOIN user_devices d ON d.id = s.device_id
		LEFT JOIN organizations o ON o.id = s.active_organization_id
		WHERE s.user_id=$1 AND s.revoked_at IS NULL AND s.expires_at > NOW()
		ORDER BY s.last_activity_at DESC
	`, userID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, label, devType, ip, method, orgName string
		var orgID *string
		var mfa bool
		var lastAct, created, expires time.Time
		if rows.Scan(&id, &label, &devType, &ip, &method, &mfa, &lastAct, &created, &expires, &orgName, &orgID) == nil {
			out = append(out, map[string]any{
				"id": id, "deviceLabel": label, "deviceType": devType, "ipAddress": ip,
				"authMethod": method, "mfaVerified": mfa, "lastActivityAt": lastAct,
				"createdAt": created, "expiresAt": expires, "isCurrent": id == currentSessionID,
				"activeOrgName": orgName, "activeOrgId": orgID,
			})
		}
	}
	return out, nil
}

func (s *Service) RevokeSession(ctx context.Context, userID, targetSessionID string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE authentication_sessions SET revoked_at=NOW(), revoked_reason='user_revoked_device' WHERE id=$1 AND user_id=$2 AND revoked_at IS NULL`, targetSessionID, userID)
	if err != nil || errors.Is(err, pgx.ErrNoRows) || tag.RowsAffected() == 0 {
		return apperr.NotFound("Active session not found.")
	}
	if s.hub != nil {
		s.hub.RevokeSession(targetSessionID)
	}
	return nil
}

func (s *Service) ListLoginHistory(ctx context.Context, userID string, limit int) ([]map[string]any, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, event_type, outcome, COALESCE(auth_method,''), COALESCE(host(ip_address),''), COALESCE(user_agent,''), details, created_at
		FROM authentication_events WHERE user_id=$1 ORDER BY created_at DESC LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, ev, outc, m, ip, ua string
		var details map[string]any
		var ts time.Time
		if rows.Scan(&id, &ev, &outc, &m, &ip, &ua, &details, &ts) == nil {
			out = append(out, map[string]any{
				"id": id, "eventType": ev, "outcome": outc, "authMethod": m,
				"ipAddress": ip, "userAgent": ua, "details": details, "createdAt": ts,
			})
		}
	}
	return out, nil
}

func (s *Service) GetSecuritySummary(ctx context.Context, actor authorization.Actor) (map[string]any, error) {
	var mfaEnabled bool
	var pwChanged *time.Time
	var recoveryCount, activeSessions int
	_ = s.pool.QueryRow(ctx, `SELECT mfa_enabled FROM users WHERE id=$1`, actor.UserID).Scan(&mfaEnabled)
	_ = s.pool.QueryRow(ctx, `SELECT password_changed_at FROM password_credentials WHERE user_id=$1`, actor.UserID).Scan(&pwChanged)
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM recovery_codes WHERE user_id=$1 AND used_at IS NULL`, actor.UserID).Scan(&recoveryCount)
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM authentication_sessions WHERE user_id=$1 AND revoked_at IS NULL AND expires_at > NOW()`, actor.UserID).Scan(&activeSessions)

	pkRows, _ := s.pool.Query(ctx, `SELECT id, friendly_name, last_used_at, created_at FROM webauthn_credentials WHERE user_id=$1 ORDER BY created_at DESC`, actor.UserID)
	passkeys := []map[string]any{}
	if pkRows != nil {
		defer pkRows.Close()
		for pkRows.Next() {
			var id, name string
			var lu *time.Time
			var ca time.Time
			if pkRows.Scan(&id, &name, &lu, &ca) == nil {
				passkeys = append(passkeys, map[string]any{"id": id, "friendlyName": name, "lastUsedAt": lu, "createdAt": ca})
			}
		}
	}

	ocRows, _ := s.pool.Query(ctx, `SELECT id, provider, provider_email, linked_at, last_authenticated_at FROM oauth_connections WHERE user_id=$1`, actor.UserID)
	connections := []map[string]any{}
	if ocRows != nil {
		defer ocRows.Close()
		for ocRows.Next() {
			var id, prov string
			var pe *string
			var la time.Time
			var last *time.Time
			if ocRows.Scan(&id, &prov, &pe, &la, &last) == nil {
				connections = append(connections, map[string]any{"id": id, "provider": prov, "providerEmail": pe, "linkedAt": la, "lastAuthenticatedAt": last})
			}
		}
	}
	return map[string]any{
		"mfaEnabled":            mfaEnabled,
		"recoveryCodesRemaining": recoveryCount,
		"passwordChangedAt":     pwChanged,
		"activeSessions":        activeSessions,
		"passkeys":              passkeys,
		"connectedAccounts":     connections,
		"oauthProviders":        s.ProviderStatus(),
	}, nil
}
