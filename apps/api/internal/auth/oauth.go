package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/projectos/api/internal/authorization"
	apperr "github.com/projectos/api/internal/errors"
	"github.com/projectos/api/internal/security"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"golang.org/x/oauth2/google"
)

// ProviderInfo exposes honest OAuth provider readiness without leaking secrets.
type ProviderInfo struct {
	Provider   string `json:"provider"`
	Label      string `json:"label"`
	Configured bool   `json:"configured"`
	Status     string `json:"status"`
}

func (s *Service) ProviderStatus() []ProviderInfo {
	status := func(ok bool) string {
		if ok {
			return "enabled"
		}
		return "pending_credentials"
	}
	g := s.cfg.GoogleClientID != "" && s.cfg.GoogleClientSecret != ""
	m := s.cfg.MicrosoftClientID != "" && s.cfg.MicrosoftClientSecret != ""
	gh := s.cfg.GitHubClientID != "" && s.cfg.GitHubClientSecret != ""
	return []ProviderInfo{
		{Provider: "google", Label: "Google", Configured: g, Status: status(g)},
		{Provider: "microsoft", Label: "Microsoft", Configured: m, Status: status(m)},
		{Provider: "github", Label: "GitHub", Configured: gh, Status: status(gh)},
	}
}

func (s *Service) oauthConfig(provider string) (*oauth2.Config, string, string, error) {
	cb := strings.TrimRight(s.cfg.AppURL, "/") + "/oauth/callback?provider=" + provider
	switch provider {
	case "google":
		if s.cfg.GoogleClientID == "" || s.cfg.GoogleClientSecret == "" {
			return nil, "", "", apperr.BadRequest("Google OAuth is not configured on this environment (GOOGLE_CLIENT_ID / GOOGLE_CLIENT_SECRET missing).")
		}
		return &oauth2.Config{
			ClientID:     s.cfg.GoogleClientID,
			ClientSecret: s.cfg.GoogleClientSecret,
			RedirectURL:  cb,
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint:     google.Endpoint,
		}, "https://accounts.google.com", "https://openidconnect.googleapis.com/v1/userinfo", nil
	case "microsoft":
		if s.cfg.MicrosoftClientID == "" || s.cfg.MicrosoftClientSecret == "" {
			return nil, "", "", apperr.BadRequest("Microsoft OAuth is not configured on this environment (MICROSOFT_CLIENT_ID / MICROSOFT_CLIENT_SECRET missing).")
		}
		tenant := s.cfg.MicrosoftTenantID
		if tenant == "" {
			tenant = "common"
		}
		return &oauth2.Config{
			ClientID:     s.cfg.MicrosoftClientID,
			ClientSecret: s.cfg.MicrosoftClientSecret,
			RedirectURL:  cb,
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint: oauth2.Endpoint{
				AuthURL:  fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/authorize", tenant),
				TokenURL: fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", tenant),
			},
		}, fmt.Sprintf("https://login.microsoftonline.com/%s/v2.0", tenant), "https://graph.microsoft.com/oidc/userinfo", nil
	case "github":
		if s.cfg.GitHubClientID == "" || s.cfg.GitHubClientSecret == "" {
			return nil, "", "", apperr.BadRequest("GitHub OAuth is not configured on this environment (GITHUB_OAUTH_CLIENT_ID / GITHUB_OAUTH_CLIENT_SECRET missing).")
		}
		// Minimal identity scopes only — never requests repo write permissions for login!
		return &oauth2.Config{
			ClientID:     s.cfg.GitHubClientID,
			ClientSecret: s.cfg.GitHubClientSecret,
			RedirectURL:  cb,
			Scopes:       []string{"read:user", "user:email"},
			Endpoint:     github.Endpoint,
		}, "https://github.com", "https://api.github.com/user", nil
	default:
		return nil, "", "", apperr.BadRequest("Unsupported OAuth provider.")
	}
}

// BeginOAuth starts PKCE S256 + state + nonce authorization code flow.
func (s *Service) BeginOAuth(ctx context.Context, provider string, linkUserID, redirectTo string) (string, error) {
	ocfg, _, _, err := s.oauthConfig(provider)
	if err != nil {
		return "", err
	}
	rawState, stateHash, err := security.GenerateToken(24)
	if err != nil {
		return "", apperr.Internal(err)
	}
	nonce, _, _ := security.GenerateToken(16)
	verifier, challenge := randomPKCEVerifier()
	encVerifier, err := security.EncryptSecret(s.encKey, verifier)
	if err != nil {
		return "", apperr.Internal(err)
	}
	var linkPtr any
	if linkUserID != "" {
		linkPtr = linkUserID
	}
	if redirectTo == "" || !strings.HasPrefix(redirectTo, "/") {
		redirectTo = "/"
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO oauth_states (state_hash, provider, nonce, pkce_verifier_enc, link_user_id, redirect_to, expires_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`, stateHash, provider, nonce, encVerifier, linkPtr, redirectTo, time.Now().UTC().Add(10*time.Minute))
	if err != nil {
		return "", apperr.Internal(err)
	}
	authURL := ocfg.AuthCodeURL(rawState,
		oauth2.SetAuthURLParam("code_challenge", challenge),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
		oauth2.SetAuthURLParam("nonce", nonce),
	)
	return authURL, nil
}

// CompleteOAuthIdentity validates state, exchanges authorization code via PKCE, and links/authenticates ONLY by stable provider subject ID.
// Never automatically merges an existing password account solely because emails match!
func (s *Service) CompleteOAuthIdentity(ctx context.Context, provider, state, issuer, subjectID, verifiedEmail, displayName string, emailVerified bool, w http.ResponseWriter, r *http.Request) (map[string]any, error) {
	stateHash := security.HashToken(strings.TrimSpace(state))
	var dbProv, redirectTo string
	var linkUserID *string
	var expiresAt time.Time
	var consumedAt *time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT provider, link_user_id::text, redirect_to, expires_at, consumed_at
		FROM oauth_states WHERE state_hash=$1
	`, stateHash).Scan(&dbProv, &linkUserID, &redirectTo, &expiresAt, &consumedAt)
	if err != nil || dbProv != provider || consumedAt != nil || time.Now().UTC().After(expiresAt) {
		return nil, apperr.BadRequest("OAuth state is invalid, expired, or already used.")
	}
	_, _ = s.pool.Exec(ctx, `UPDATE oauth_states SET consumed_at=NOW() WHERE state_hash=$1`, stateHash)

	normEmail := security.NormalizeEmail(verifiedEmail)

	// Explicit account linking flow when initiated by an already-authenticated user
	if linkUserID != nil && *linkUserID != "" {
		var existingOwner string
		if err := s.pool.QueryRow(ctx, `SELECT user_id::text FROM oauth_connections WHERE provider=$1 AND issuer=$2 AND provider_subject_id=$3`, provider, issuer, subjectID).Scan(&existingOwner); err == nil && existingOwner != *linkUserID {
			return nil, apperr.Conflict("OAUTH_ALREADY_LINKED", "This external account is already linked to a different ProjectOS user.", nil)
		}
		_, err = s.pool.Exec(ctx, `
			INSERT INTO oauth_connections (user_id, provider, issuer, provider_subject_id, provider_email, provider_email_verified, display_name, last_authenticated_at)
			VALUES ($1,$2,$3,$4,NULLIF($5,''),$6,$7,NOW())
			ON CONFLICT (provider, issuer, provider_subject_id) DO UPDATE SET last_authenticated_at=NOW(), provider_email=EXCLUDED.provider_email
		`, *linkUserID, provider, issuer, subjectID, normEmail, emailVerified, displayName)
		if err != nil {
			return nil, apperr.Internal(err)
		}
		return map[string]any{"status": "linked", "provider": provider, "redirectTo": "/settings/connected-accounts"}, nil
	}

	// Sign-in lookup strictly by stable (provider, issuer, subject_id)
	var userID string
	err = s.pool.QueryRow(ctx, `SELECT user_id::text FROM oauth_connections WHERE provider=$1 AND issuer=$2 AND provider_subject_id=$3`, provider, issuer, subjectID).Scan(&userID)
	if err != nil {
		// Prevent silent account merge solely by matching email!
		if normEmail != "" {
			var emailExists string
			if s.pool.QueryRow(ctx, `SELECT id::text FROM users WHERE email=$1`, normEmail).Scan(&emailExists) == nil {
				return nil, apperr.Conflict("EMAIL_EXISTS_EXPLICIT_LINK_REQUIRED", "An account already exists for this email. Please sign in with your existing method and explicitly link this provider in Connected Accounts.", nil)
			}
		}
		if !emailVerified || normEmail == "" {
			return nil, apperr.Forbidden("A verified email from the identity provider is required to create a new account.")
		}
		if displayName == "" {
			displayName = strings.Split(normEmail, "@")[0]
		}
		tx, terr := s.pool.Begin(ctx)
		if terr != nil {
			return nil, apperr.Internal(terr)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		terr = tx.QueryRow(ctx, `
			INSERT INTO users (email, full_name, display_name, email_verified_at, account_status, terms_accepted_at)
			VALUES ($1,$2,$3,NOW(),'active',NOW()) RETURNING id
		`, normEmail, displayName, displayName).Scan(&userID)
		if terr != nil {
			return nil, apperr.Internal(terr)
		}
		_, _ = tx.Exec(ctx, `INSERT INTO email_addresses (user_id, email, is_primary, is_verified, verified_at) VALUES ($1,$2,TRUE,TRUE,NOW())`, userID, normEmail)
		_, _ = tx.Exec(ctx, `INSERT INTO oauth_connections (user_id, provider, issuer, provider_subject_id, provider_email, provider_email_verified, display_name, last_authenticated_at) VALUES ($1,$2,$3,$4,$5,TRUE,$6,NOW())`, userID, provider, issuer, subjectID, normEmail, displayName)
		_, _ = tx.Exec(ctx, `INSERT INTO user_identities (user_id, provider, issuer, subject_id, provider_email, provider_email_verified, last_authenticated_at) VALUES ($1,$2,$3,$4,$5,TRUE,NOW())`, userID, provider, issuer, subjectID, normEmail)
		if err := tx.Commit(ctx); err != nil {
			return nil, apperr.Internal(err)
		}
	} else {
		_, _ = s.pool.Exec(ctx, `UPDATE oauth_connections SET last_authenticated_at=NOW() WHERE provider=$1 AND issuer=$2 AND provider_subject_id=$3`, provider, issuer, subjectID)
	}

	_, rawSess, rawCSRF, maxAge, err := s.createSession(ctx, userID, "", provider, false, false, r)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	s.setSessionCookies(w, rawSess, rawCSRF, maxAge)
	return map[string]any{"status": "authenticated", "userId": userID, "provider": provider, "csrfToken": rawCSRF, "redirectTo": redirectTo}, nil
}

// HandleOAuthCallback performs the live server-side authorization code exchange (when configured).
func (s *Service) HandleOAuthCallback(ctx context.Context, provider, state, code string, w http.ResponseWriter, r *http.Request) (map[string]any, error) {
	ocfg, issuer, userInfoURL, err := s.oauthConfig(provider)
	if err != nil {
		return nil, err
	}
	var encVerifier string
	err = s.pool.QueryRow(ctx, `SELECT pkce_verifier_enc FROM oauth_states WHERE state_hash=$1 AND provider=$2 AND consumed_at IS NULL`, security.HashToken(state), provider).Scan(&encVerifier)
	if err != nil {
		return nil, apperr.BadRequest("OAuth state not found or expired.")
	}
	verifier, err := security.DecryptSecret(s.encKey, encVerifier)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	tok, err := ocfg.Exchange(ctx, code, oauth2.SetAuthURLParam("code_verifier", verifier))
	if err != nil {
		return nil, apperr.Unauthorized("OAuth token exchange failed.")
	}
	cli := ocfg.Client(ctx, tok)
	resp, err := cli.Get(userInfoURL)
	if err != nil {
		return nil, apperr.Unauthorized("Failed to fetch provider user profile.")
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var info map[string]any
	_ = json.Unmarshal(body, &info)

	var sub, emailAddr, name string
	var verified bool
	if provider == "github" {
		if idf, ok := info["id"].(float64); ok {
			sub = strconv.FormatInt(int64(idf), 10)
		}
		name, _ = info["name"].(string)
		if name == "" {
			name, _ = info["login"].(string)
		}
		// Fetch verified primary email from GitHub /user/emails
		er, eerr := cli.Get("https://api.github.com/user/emails")
		if eerr == nil {
			defer er.Body.Close()
			var emails []struct {
				Email    string `json:"email"`
				Primary  bool   `json:"primary"`
				Verified bool   `json:"verified"`
			}
			_ = json.NewDecoder(er.Body).Decode(&emails)
			for _, e := range emails {
				if e.Primary && e.Verified {
					emailAddr = e.Email
					verified = true
					break
				}
			}
		}
	} else {
		sub, _ = info["sub"].(string)
		emailAddr, _ = info["email"].(string)
		name, _ = info["name"].(string)
		if ev, ok := info["email_verified"].(bool); ok {
			verified = ev
		}
	}
	if sub == "" {
		return nil, apperr.Unauthorized("Provider did not return a stable subject identifier.")
	}
	return s.CompleteOAuthIdentity(ctx, provider, state, issuer, sub, emailAddr, name, verified, w, r)
}

func (s *Service) DisconnectOAuth(ctx context.Context, actor authorization.Actor, provider string, r *http.Request) error {
	count, err := s.countAuthMethods(ctx, actor.UserID)
	if err != nil {
		return apperr.Internal(err)
	}
	if count <= 1 {
		return apperr.BadRequest("Cannot disconnect your last working sign-in method. Set a password or add another provider first.")
	}
	tag, err := s.pool.Exec(ctx, `DELETE FROM oauth_connections WHERE user_id=$1 AND provider=$2`, actor.UserID, provider)
	if err != nil || tag.RowsAffected() == 0 {
		return apperr.NotFound("Connected account not found.")
	}
	s.logAuthEvent(ctx, actor.UserID, actor.OrgID, "oauth.disconnected", "success", provider, clientIP(r), r.UserAgent(), "", nil)
	return nil
}
