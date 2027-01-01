package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/projectos/api/internal/cache"
	"github.com/projectos/api/internal/configuration"
	"github.com/projectos/api/internal/email"
	apperr "github.com/projectos/api/internal/errors"
	"github.com/projectos/api/internal/middleware"
	"github.com/projectos/api/internal/realtime"
	"github.com/projectos/api/internal/security"
)

// Service implements ProjectOS Phase 3 authentication, sessions, MFA, WebAuthn passkeys, and OAuth/OIDC.
type Service struct {
	pool     *pgxpool.Pool
	cfg      *configuration.Config
	cache    *cache.Cache
	hub      *realtime.Hub
	mailer   email.Sender
	encKey   []byte
	logger   *slog.Logger
	webauthn *webauthn.WebAuthn
}

func NewService(pool *pgxpool.Pool, cfg *configuration.Config, c *cache.Cache, hub *realtime.Hub, mailer email.Sender, logger *slog.Logger) *Service {
	waCfg := &webauthn.Config{
		RPDisplayName: cfg.AppName,
		RPID:          cfg.WebAuthnRPID,
		RPOrigins:     cfg.WebAuthnRPOrigins,
	}
	wa, err := webauthn.New(waCfg)
	if err != nil {
		logger.Warn("webauthn init skipped", slog.String("error", err.Error()))
	}
	return &Service{
		pool:     pool,
		cfg:      cfg,
		cache:    c,
		hub:      hub,
		mailer:   mailer,
		encKey:   security.DeriveKey32(cfg.DataEncryptionKey, "secrets-gcm"),
		logger:   logger,
		webauthn: wa,
	}
}

func clientIP(r *http.Request) *netip.Addr {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	addr, err := netip.ParseAddr(strings.TrimSpace(host))
	if err != nil {
		return nil
	}
	return &addr
}

func parseDeviceLabel(ua string) (label, browser, osName, devType string) {
	low := strings.ToLower(ua)
	browser = "Browser"
	switch {
	case strings.Contains(low, "edg/"):
		browser = "Edge"
	case strings.Contains(low, "chrome/"):
		browser = "Chrome"
	case strings.Contains(low, "firefox/"):
		browser = "Firefox"
	case strings.Contains(low, "safari/"):
		browser = "Safari"
	}
	osName = "Unknown OS"
	switch {
	case strings.Contains(low, "windows"):
		osName = "Windows"
	case strings.Contains(low, "mac os"):
		osName = "macOS"
	case strings.Contains(low, "android"):
		osName = "Android"
	case strings.Contains(low, "iphone"), strings.Contains(low, "ipad"):
		osName = "iOS"
	case strings.Contains(low, "linux"):
		osName = "Linux"
	}
	devType = "desktop"
	if strings.Contains(low, "mobile") || strings.Contains(low, "android") || strings.Contains(low, "iphone") {
		devType = "mobile"
	}
	return browser + " on " + osName, browser, osName, devType
}

func (s *Service) logAuthEvent(ctx context.Context, userID, orgID, eventType, outcome, method string, ip *netip.Addr, ua, deviceID string, details map[string]any) {
	var uid, oid, did any
	if userID != "" && uuid.Validate(userID) == nil {
		uid = userID
	}
	if orgID != "" && uuid.Validate(orgID) == nil {
		oid = orgID
	}
	if deviceID != "" && uuid.Validate(deviceID) == nil {
		did = deviceID
	}
	if details == nil {
		details = map[string]any{}
	}
	b, _ := json.Marshal(details)
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO authentication_events (user_id, organization_id, event_type, outcome, auth_method, ip_address, user_agent, device_id, details)
		VALUES ($1, $2, $3, $4, NULLIF($5,''), $6, $7, $8, $9)
	`, uid, oid, eventType, outcome, method, ip, ua, did, b)
}

func (s *Service) setSessionCookies(w http.ResponseWriter, rawSession, rawCSRF string, maxAgeSec int) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    rawSession,
		Path:     "/",
		MaxAge:   maxAgeSec,
		HttpOnly: true,
		Secure:   s.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		Domain:   s.cfg.CookieDomain,
	})
	// Non-HttpOnly CSRF cookie readable by SPA to mirror in X-CSRF-Token header
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.CSRFCookieName,
		Value:    rawCSRF,
		Path:     "/",
		MaxAge:   maxAgeSec,
		HttpOnly: false,
		Secure:   s.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		Domain:   s.cfg.CookieDomain,
	})
}

func (s *Service) clearSessionCookies(w http.ResponseWriter) {
	for _, name := range []string{middleware.SessionCookieName, middleware.CSRFCookieName} {
		http.SetCookie(w, &http.Cookie{
			Name:     name,
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: name == middleware.SessionCookieName,
			Secure:   s.cfg.CookieSecure,
			SameSite: http.SameSiteLaxMode,
			Domain:   s.cfg.CookieDomain,
		})
	}
}

func (s *Service) createSession(ctx context.Context, userID, orgID, authMethod string, mfaVerified, rememberMe bool, r *http.Request) (sessionID, rawToken, rawCSRF string, maxAgeSec int, err error) {
	ip := clientIP(r)
	ua := r.UserAgent()
	label, browser, osName, devType := parseDeviceLabel(ua)

	var deviceID string
	var isNewDevice bool
	err = s.pool.QueryRow(ctx, `
		SELECT id FROM user_devices WHERE user_id=$1 AND device_label=$2 AND revoked_at IS NULL LIMIT 1
	`, userID, label).Scan(&deviceID)
	if errors.Is(err, pgx.ErrNoRows) {
		isNewDevice = true
		err = s.pool.QueryRow(ctx, `
			INSERT INTO user_devices (user_id, device_label, browser, os_name, device_type, last_ip)
			VALUES ($1, $2, $3, $4, $5, $6) RETURNING id
		`, userID, label, browser, osName, devType, ip).Scan(&deviceID)
	} else if err == nil {
		_, _ = s.pool.Exec(ctx, `UPDATE user_devices SET last_ip=$2, last_seen_at=NOW() WHERE id=$1`, deviceID, ip)
	}
	if err != nil {
		return "", "", "", 0, err
	}

	// Pick default active org membership if orgID not provided
	if orgID == "" {
		_ = s.pool.QueryRow(ctx, `
			SELECT organization_id::text FROM memberships WHERE user_id=$1 AND status='active' AND deleted_at IS NULL ORDER BY joined_at ASC LIMIT 1
		`, userID).Scan(&orgID)
	}

	rawToken, tokenHash, err := security.GenerateToken(32)
	if err != nil {
		return "", "", "", 0, err
	}
	rawCSRF, csrfHash, err := security.GenerateToken(24)
	if err != nil {
		return "", "", "", 0, err
	}

	dur := 24 * time.Hour
	if rememberMe {
		dur = 14 * 24 * time.Hour
	}
	idleDur := 2 * time.Hour
	now := time.Now().UTC()
	var mfaPtr *time.Time
	if mfaVerified {
		mfaPtr = &now
	}
	var oid any
	if orgID != "" {
		oid = orgID
	}

	err = s.pool.QueryRow(ctx, `
		INSERT INTO authentication_sessions (token_hash, csrf_token_hash, user_id, active_organization_id, device_id, auth_method, mfa_verified_at, fresh_auth_at, remember_me, ip_address, user_agent, idle_expires_at, expires_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) RETURNING id
	`, tokenHash, csrfHash, userID, oid, deviceID, authMethod, mfaPtr, now, rememberMe, ip, ua, now.Add(idleDur), now.Add(dur)).Scan(&sessionID)
	if err != nil {
		return "", "", "", 0, err
	}

	_, _ = s.pool.Exec(ctx, `UPDATE users SET last_login_at=NOW(), failed_login_count=0, locked_until=NULL WHERE id=$1`, userID)
	s.logAuthEvent(ctx, userID, orgID, "login.success", "success", authMethod, ip, ua, deviceID, map[string]any{"rememberMe": rememberMe, "mfaVerified": mfaVerified})

	if isNewDevice {
		var uEmail string
		if s.pool.QueryRow(ctx, `SELECT email FROM users WHERE id=$1`, userID).Scan(&uEmail) == nil {
			_ = s.mailer.Send(ctx, email.Render("new_device_login", uEmail, map[string]string{
				"orgId":     orgID,
				"detail":    fmt.Sprintf("Device: %s", label),
				"actionUrl": s.cfg.AppURL + "/settings/devices",
			}))
		}
	}
	return sessionID, rawToken, rawCSRF, int(dur.Seconds()), nil
}

// --- Registration & Email Verification ---

type RegisterInput struct {
	FullName          string `json:"fullName"`
	Email             string `json:"email"`
	Password          string `json:"password"`
	ConfirmPassword   string `json:"confirmPassword"`
	TermsAccepted     bool   `json:"termsAccepted"`
	Phone             string `json:"phone"`
	PreferredLanguage string `json:"preferredLanguage"`
	Timezone          string `json:"timezone"`
	Country           string `json:"country"`
}

func (s *Service) Register(ctx context.Context, in RegisterInput, r *http.Request) (map[string]any, error) {
	fullName := strings.TrimSpace(in.FullName)
	normEmail := security.NormalizeEmail(in.Email)
	fields := map[string]string{}
	if len([]rune(fullName)) < 2 || len([]rune(fullName)) > 160 {
		fields["fullName"] = "Full name must be between 2 and 160 characters."
	}
	if !strings.Contains(normEmail, "@") || len(normEmail) < 5 {
		fields["email"] = "Enter a valid email address."
	}
	if !in.TermsAccepted {
		fields["termsAccepted"] = "You must accept the Terms of Service."
	}
	if in.Password != in.ConfirmPassword {
		fields["confirmPassword"] = "Passwords do not match."
	}
	if err := security.ValidatePassword(in.Password, security.MinPasswordLen); err != nil {
		fields["password"] = err.Error()
	}
	if len(fields) > 0 {
		return nil, apperr.Validation("Please correct the highlighted fields.", fields)
	}
	lang := in.PreferredLanguage
	if lang != "hi" && lang != "pa" && lang != "hinglish" {
		lang = "en"
	}
	tz := strings.TrimSpace(in.Timezone)
	if tz == "" {
		tz = "UTC"
	}

	// Anti-enumeration: if email already exists, return identical generic response without disclosing!
	var existingID string
	if err := s.pool.QueryRow(ctx, `SELECT id FROM users WHERE email=$1`, normEmail).Scan(&existingID); err == nil {
		s.logAuthEvent(ctx, existingID, "", "register.duplicate_attempt", "blocked", "password", clientIP(r), r.UserAgent(), "", nil)
		return map[string]any{
			"status":               "verification_pending",
			"message":              "If this email is eligible, a verification link and 6-digit code have been sent.",
			"email":                normEmail,
			"verificationRequired": true,
		}, nil
	}

	hash, err := security.HashPassword(in.Password)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	displayName := fullName
	if len([]rune(displayName)) > 100 {
		displayName = string([]rune(displayName)[:100])
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID string
	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, full_name, display_name, phone, preferred_language, timezone, country, account_status, terms_accepted_at)
		VALUES ($1,$2,$3,NULLIF($4,''),$5,$6,NULLIF($7,''),'pending_verification',NOW())
		RETURNING id
	`, normEmail, fullName, displayName, strings.TrimSpace(in.Phone), lang, tz, strings.TrimSpace(in.Country)).Scan(&userID)
	if err != nil {
		return nil, apperr.Conflict("ACCOUNT_UNAVAILABLE", "Unable to register with that email address.", nil)
	}
	_, err = tx.Exec(ctx, `INSERT INTO email_addresses (user_id, email, is_primary, is_verified) VALUES ($1,$2,TRUE,FALSE)`, userID, normEmail)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO password_credentials (user_id, password_hash, algorithm) VALUES ($1,$2,'argon2id')`, userID, hash)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO user_identities (user_id, provider, issuer, subject_id, provider_email, provider_email_verified) VALUES ($1,'password','projectos',$2,$3,FALSE)`, userID, userID, normEmail)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	rawTok, tokHash, err := security.GenerateToken(32)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	code, err := security.GenerateNumericCode()
	if err != nil {
		return nil, apperr.Internal(err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO email_verifications (user_id, email, token_hash, code_hash, expires_at)
		VALUES ($1,$2,$3,$4,$5)
	`, userID, normEmail, tokHash, security.HashToken(code), time.Now().UTC().Add(24*time.Hour))
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}

	verifyURL := fmt.Sprintf("%s/verify-email?token=%s", strings.TrimRight(s.cfg.AppURL, "/"), rawTok)
	_ = s.mailer.Send(ctx, email.Render("verify_email", normEmail, map[string]string{
		"actionUrl": verifyURL,
		"code":      code,
		"detail":    "For your security, email preview scanners cannot consume this link; you will confirm on the verification page.",
	}))
	s.logAuthEvent(ctx, userID, "", "register.created", "success", "password", clientIP(r), r.UserAgent(), "", nil)

	return map[string]any{
		"status":               "verification_pending",
		"message":              "If this email is eligible, a verification link and 6-digit code have been sent.",
		"email":                normEmail,
		"verificationRequired": true,
	}, nil
}

// VerifyEmailConfirm strictly requires POST confirmation so email link scanners cannot consume tokens.
func (s *Service) VerifyEmailConfirm(ctx context.Context, rawToken, emailAddr, code string, r *http.Request) (map[string]any, error) {
	now := time.Now().UTC()
	var verID, userID, verEmail, codeHash string
	var attempts, maxAttempts int
	var expiresAt time.Time
	var consumedAt, supersededAt *time.Time

	if strings.TrimSpace(rawToken) != "" {
		err := s.pool.QueryRow(ctx, `
			SELECT id, user_id, email, code_hash, attempts, max_attempts, expires_at, consumed_at, superseded_at
			FROM email_verifications WHERE token_hash=$1
		`, security.HashToken(strings.TrimSpace(rawToken))).Scan(&verID, &userID, &verEmail, &codeHash, &attempts, &maxAttempts, &expiresAt, &consumedAt, &supersededAt)
		if err != nil {
			return nil, apperr.BadRequest("Verification link is invalid or expired.")
		}
	} else {
		norm := security.NormalizeEmail(emailAddr)
		if norm == "" || len(strings.TrimSpace(code)) != 6 {
			return nil, apperr.Validation("Provide a verification token or email with 6-digit code.", nil)
		}
		err := s.pool.QueryRow(ctx, `
			SELECT id, user_id, email, code_hash, attempts, max_attempts, expires_at, consumed_at, superseded_at
			FROM email_verifications
			WHERE email=$1 AND consumed_at IS NULL AND superseded_at IS NULL
			ORDER BY created_at DESC LIMIT 1
		`, norm).Scan(&verID, &userID, &verEmail, &codeHash, &attempts, &maxAttempts, &expiresAt, &consumedAt, &supersededAt)
		if err != nil {
			return nil, apperr.BadRequest("No active verification challenge found for this email.")
		}
		if attempts >= maxAttempts {
			return nil, apperr.BadRequest("Too many incorrect verification attempts. Please request a new code.")
		}
		if !security.ConstantTimeEqualHex(security.HashToken(strings.TrimSpace(code)), codeHash) {
			_, _ = s.pool.Exec(ctx, `UPDATE email_verifications SET attempts = attempts + 1 WHERE id=$1`, verID)
			return nil, apperr.BadRequest("Incorrect verification code.")
		}
	}

	if consumedAt != nil {
		return map[string]any{"status": "already_verified", "message": "This email address has already been verified."}, nil
	}
	if supersededAt != nil || now.After(expiresAt) {
		return nil, apperr.BadRequest("Verification challenge has expired. Please request a new verification email.")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `UPDATE email_verifications SET consumed_at=NOW() WHERE id=$1 AND consumed_at IS NULL`, verID)
	if err != nil || tag.RowsAffected() == 0 {
		return nil, apperr.BadRequest("Verification token was already used.")
	}
	_, _ = tx.Exec(ctx, `UPDATE email_addresses SET is_primary=FALSE WHERE user_id=$1 AND email<>$2`, userID, verEmail)
	_, _ = tx.Exec(ctx, `
		INSERT INTO email_addresses (user_id, email, is_primary, is_verified, verified_at)
		VALUES ($1,$2,TRUE,TRUE,NOW())
		ON CONFLICT (email) DO UPDATE SET is_primary=TRUE, is_verified=TRUE, verified_at=NOW()
	`, userID, verEmail)
	_, _ = tx.Exec(ctx, `UPDATE users SET email=$2, email_verified_at=NOW(), account_status=CASE WHEN account_status='pending_verification' THEN 'active' ELSE account_status END WHERE id=$1`, userID, verEmail)
	_, _ = tx.Exec(ctx, `UPDATE user_identities SET provider_email=$2, provider_email_verified=TRUE WHERE user_id=$1 AND provider='password'`, userID, verEmail)
	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}

	_ = s.mailer.Send(ctx, email.Render("welcome", verEmail, map[string]string{"actionUrl": s.cfg.AppURL + "/login"}))
	s.logAuthEvent(ctx, userID, "", "email.verified", "success", "email_token", clientIP(r), r.UserAgent(), "", nil)
	return map[string]any{"status": "verified", "email": verEmail, "message": "Your email address is verified. You can now sign in."}, nil
}

func (s *Service) ResendVerification(ctx context.Context, rawEmail string) (map[string]any, error) {
	norm := security.NormalizeEmail(rawEmail)
	generic := map[string]any{"message": "If an unverified account exists for that email, a fresh verification email has been sent."}
	var userID, status string
	if err := s.pool.QueryRow(ctx, `SELECT id, account_status FROM users WHERE email=$1`, norm).Scan(&userID, &status); err != nil || status != "pending_verification" {
		return generic, nil
	}
	// 60-second resend cooldown
	var lastCreated time.Time
	if err := s.pool.QueryRow(ctx, `SELECT created_at FROM email_verifications WHERE user_id=$1 ORDER BY created_at DESC LIMIT 1`, userID).Scan(&lastCreated); err == nil {
		if time.Since(lastCreated) < 60*time.Second {
			return nil, &apperr.AppError{HTTPStatus: http.StatusTooManyRequests, Code: "RESEND_COOLDOWN", Message: "Please wait 60 seconds before requesting another verification email."}
		}
	}
	_, _ = s.pool.Exec(ctx, `UPDATE email_verifications SET superseded_at=NOW() WHERE user_id=$1 AND consumed_at IS NULL AND superseded_at IS NULL`, userID)
	rawTok, tokHash, _ := security.GenerateToken(32)
	code, _ := security.GenerateNumericCode()
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO email_verifications (user_id, email, token_hash, code_hash, expires_at)
		VALUES ($1,$2,$3,$4,$5)
	`, userID, norm, tokHash, security.HashToken(code), time.Now().UTC().Add(24*time.Hour))
	verifyURL := fmt.Sprintf("%s/verify-email?token=%s", strings.TrimRight(s.cfg.AppURL, "/"), rawTok)
	_ = s.mailer.Send(ctx, email.Render("resend_verification", norm, map[string]string{"actionUrl": verifyURL, "code": code}))
	return generic, nil
}

// --- Login, Logout & Password Recovery ---

type LoginResult struct {
	MFARequired   bool   `json:"mfaRequired"`
	MFAChallenge  string `json:"mfaChallenge,omitempty"`
	UserID        string `json:"userId,omitempty"`
	ActiveOrgID   string `json:"activeOrgId,omitempty"`
	CSRFToken     string `json:"csrfToken,omitempty"`
	EmailVerified bool   `json:"emailVerified"`
}

func (s *Service) LoginPassword(ctx context.Context, rawEmail, password string, rememberMe bool, w http.ResponseWriter, r *http.Request) (*LoginResult, error) {
	norm := security.NormalizeEmail(rawEmail)
	ip := clientIP(r)
	ua := r.UserAgent()

	var userID, accountStatus, pwHash string
	var failedCount int
	var lockedUntil, emailVerifiedAt *time.Time
	var mfaEnabled bool

	err := s.pool.QueryRow(ctx, `
		SELECT u.id, u.account_status, u.failed_login_count, u.locked_until, u.email_verified_at, u.mfa_enabled, pc.password_hash
		FROM users u
		INNER JOIN password_credentials pc ON pc.user_id = u.id
		WHERE u.email=$1 AND u.deleted_at IS NULL
	`, norm).Scan(&userID, &accountStatus, &failedCount, &lockedUntil, &emailVerifiedAt, &mfaEnabled, &pwHash)
	if err != nil {
		s.logAuthEvent(ctx, "", "", "login.failed", "failure", "password", ip, ua, "", map[string]any{"reason": "unknown_or_no_password"})
		return nil, apperr.Unauthorized("Invalid email or password.")
	}
	if lockedUntil != nil && time.Now().UTC().Before(*lockedUntil) {
		return nil, &apperr.AppError{HTTPStatus: http.StatusTooManyRequests, Code: "ACCOUNT_THROTTLED", Message: "Too many failed sign-in attempts. Please wait a few minutes and try again."}
	}
	ok, verr := security.VerifyPassword(password, pwHash)
	if verr != nil || !ok {
		newCount := failedCount + 1
		var lockExpr *time.Time
		if newCount >= 5 {
			t := time.Now().UTC().Add(5 * time.Minute)
			lockExpr = &t
			_ = s.mailer.Send(ctx, email.Render("suspicious_login", norm, map[string]string{
				"detail":    "Multiple failed password attempts triggered a 5-minute temporary throttle.",
				"actionUrl": s.cfg.AppURL + "/forgot-password",
			}))
		}
		_, _ = s.pool.Exec(ctx, `UPDATE users SET failed_login_count=$2, locked_until=$3 WHERE id=$1`, userID, newCount, lockExpr)
		s.logAuthEvent(ctx, userID, "", "login.failed", "failure", "password", ip, ua, "", map[string]any{"attempt": newCount})
		return nil, apperr.Unauthorized("Invalid email or password.")
	}
	if accountStatus == "pending_verification" || emailVerifiedAt == nil {
		return nil, &apperr.AppError{HTTPStatus: http.StatusForbidden, Code: "EMAIL_NOT_VERIFIED", Message: "Please verify your email address before signing in."}
	}
	if accountStatus == "suspended" || accountStatus == "deactivated" {
		return nil, &apperr.AppError{HTTPStatus: http.StatusForbidden, Code: "ACCOUNT_SUSPENDED", Message: "Your account is currently suspended."}
	}

	if mfaEnabled {
		rawCh, chHash, _ := security.GenerateToken(32)
		_, err = s.pool.Exec(ctx, `
			INSERT INTO mfa_challenges (token_hash, user_id, purpose, remember_me, ip_address, user_agent, expires_at)
			VALUES ($1,$2,'login',$3,$4,$5,$6)
		`, chHash, userID, rememberMe, ip, ua, time.Now().UTC().Add(10*time.Minute))
		if err != nil {
			return nil, apperr.Internal(err)
		}
		return &LoginResult{MFARequired: true, MFAChallenge: rawCh, EmailVerified: true}, nil
	}

	_, rawSess, rawCSRF, maxAge, err := s.createSession(ctx, userID, "", "password", false, rememberMe, r)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	s.setSessionCookies(w, rawSess, rawCSRF, maxAge)

	var activeOrg string
	_ = s.pool.QueryRow(ctx, `SELECT active_organization_id::text FROM authentication_sessions WHERE token_hash=$1`, security.HashToken(rawSess)).Scan(&activeOrg)
	return &LoginResult{UserID: userID, ActiveOrgID: activeOrg, CSRFToken: rawCSRF, EmailVerified: true}, nil
}

func (s *Service) Logout(ctx context.Context, sessionID, userID, orgID string, w http.ResponseWriter, r *http.Request) {
	if sessionID != "" {
		_, _ = s.pool.Exec(ctx, `UPDATE authentication_sessions SET revoked_at=NOW(), revoked_reason='user_logout' WHERE id=$1`, sessionID)
		if s.hub != nil {
			s.hub.RevokeSession(sessionID)
		}
		s.logAuthEvent(ctx, userID, orgID, "logout", "success", "", clientIP(r), r.UserAgent(), "", nil)
	}
	s.clearSessionCookies(w)
}

func (s *Service) LogoutAll(ctx context.Context, userID, orgID string, w http.ResponseWriter, r *http.Request) error {
	rows, err := s.pool.Query(ctx, `UPDATE authentication_sessions SET revoked_at=NOW(), revoked_reason='logout_all_devices' WHERE user_id=$1 AND revoked_at IS NULL RETURNING id`, userID)
	if err != nil {
		return apperr.Internal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var sid string
		if rows.Scan(&sid) == nil && s.hub != nil {
			s.hub.RevokeSession(sid)
		}
	}
	s.logAuthEvent(ctx, userID, orgID, "logout.all_devices", "success", "", clientIP(r), r.UserAgent(), "", nil)
	s.clearSessionCookies(w)
	return nil
}

func (s *Service) ForgotPassword(ctx context.Context, rawEmail string, r *http.Request) (map[string]any, error) {
	norm := security.NormalizeEmail(rawEmail)
	generic := map[string]any{"message": "If an account exists for that email, a password reset link has been sent (valid for 30 minutes)."}
	var userID string
	if err := s.pool.QueryRow(ctx, `SELECT id FROM users WHERE email=$1 AND deleted_at IS NULL`, norm).Scan(&userID); err != nil {
		return generic, nil
	}
	_, _ = s.pool.Exec(ctx, `UPDATE password_reset_challenges SET superseded_at=NOW() WHERE user_id=$1 AND consumed_at IS NULL AND superseded_at IS NULL`, userID)
	rawTok, tokHash, _ := security.GenerateToken(32)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO password_reset_challenges (user_id, token_hash, requested_ip, expires_at)
		VALUES ($1,$2,$3,$4)
	`, userID, tokHash, clientIP(r), time.Now().UTC().Add(30*time.Minute))
	if err != nil {
		return nil, apperr.Internal(err)
	}
	resetURL := fmt.Sprintf("%s/reset-password?token=%s", strings.TrimRight(s.cfg.AppURL, "/"), rawTok)
	_ = s.mailer.Send(ctx, email.Render("password_reset", norm, map[string]string{"actionUrl": resetURL}))
	s.logAuthEvent(ctx, userID, "", "password.reset_requested", "success", "email_token", clientIP(r), r.UserAgent(), "", nil)
	return generic, nil
}

func (s *Service) ResetPassword(ctx context.Context, rawToken, newPass, confirmPass string, r *http.Request) (map[string]any, error) {
	if newPass != confirmPass {
		return nil, apperr.Validation("Passwords do not match.", map[string]string{"confirmPassword": "Passwords must match."})
	}
	if err := security.ValidatePassword(newPass, security.MinPasswordLen); err != nil {
		return nil, apperr.Validation(err.Error(), map[string]string{"password": err.Error()})
	}
	var chID, userID string
	var expiresAt time.Time
	var consumedAt, supersededAt *time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT id, user_id, expires_at, consumed_at, superseded_at
		FROM password_reset_challenges WHERE token_hash=$1
	`, security.HashToken(strings.TrimSpace(rawToken))).Scan(&chID, &userID, &expiresAt, &consumedAt, &supersededAt)
	if err != nil || consumedAt != nil || supersededAt != nil || time.Now().UTC().After(expiresAt) {
		return nil, apperr.BadRequest("Password reset link is invalid or expired.")
	}
	newHash, err := security.HashPassword(newPass)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `UPDATE password_reset_challenges SET consumed_at=NOW() WHERE id=$1 AND consumed_at IS NULL`, chID)
	if err != nil || tag.RowsAffected() == 0 {
		return nil, apperr.BadRequest("Password reset link was already used.")
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO password_credentials (user_id, password_hash, algorithm, password_changed_at)
		VALUES ($1,$2,'argon2id',NOW())
		ON CONFLICT (user_id) DO UPDATE SET password_hash=EXCLUDED.password_hash, password_changed_at=NOW(), version=password_credentials.version+1
	`, userID, newHash)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	// Revoke all existing sessions while intentionally preserving enrolled MFA factors!
	_, _ = tx.Exec(ctx, `UPDATE authentication_sessions SET revoked_at=NOW(), revoked_reason='password_reset' WHERE user_id=$1 AND revoked_at IS NULL`, userID)
	_, _ = tx.Exec(ctx, `UPDATE users SET failed_login_count=0, locked_until=NULL WHERE id=$1`, userID)
	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal(err)
	}

	var uEmail string
	if s.pool.QueryRow(ctx, `SELECT email FROM users WHERE id=$1`, userID).Scan(&uEmail) == nil {
		_ = s.mailer.Send(ctx, email.Render("password_changed", uEmail, map[string]string{"actionUrl": s.cfg.AppURL + "/login"}))
	}
	s.logAuthEvent(ctx, userID, "", "password.reset_completed", "success", "email_token", clientIP(r), r.UserAgent(), "", nil)
	return map[string]any{"status": "reset_complete", "message": "Password updated successfully. Please sign in with your new passphrase."}, nil
}

// Helper for OAuth PKCE randomness
func randomPKCEVerifier() (verifier, challenge string) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	verifier = base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(sum[:])
	return verifier, challenge
}
