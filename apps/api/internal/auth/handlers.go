package auth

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
	dec.DisallowUnknownFields()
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

func (s *Service) RegisterRoutes(public chi.Router, authed chi.Router) {
	public.Get("/auth/providers", s.handleProviders)
	public.Post("/auth/register", s.handleRegister)
	public.Post("/auth/verify-email", s.handleVerifyEmail)
	public.Post("/auth/resend-verification", s.handleResendVerification)
	public.Post("/auth/login", s.handleLogin)
	public.Post("/auth/mfa/verify", s.handleMFAVerify)
	public.Post("/auth/forgot-password", s.handleForgotPassword)
	public.Post("/auth/reset-password", s.handleResetPassword)
	public.Post("/auth/passkeys/login/begin", s.handlePasskeyLoginBegin)
	public.Post("/auth/passkeys/login/finish", s.handlePasskeyLoginFinish)
	public.Get("/auth/oauth/{provider}/start", s.handleOAuthStart)
	public.Post("/auth/oauth/{provider}/callback", s.handleOAuthCallback)

	authed.Post("/auth/logout", s.handleLogout)
	authed.Post("/auth/logout-all", s.handleLogoutAll)
	authed.Post("/auth/password/change", s.handlePasswordChange)
	authed.Post("/auth/email/change", s.handleEmailChange)
	authed.Get("/auth/security", s.handleSecuritySummary)
	authed.Get("/auth/sessions", s.handleListSessions)
	authed.Delete("/auth/sessions/{sessionId}", s.handleRevokeSession)
	authed.Get("/auth/login-history", s.handleLoginHistory)
	authed.Post("/auth/mfa/enroll/begin", s.handleMFAEnrollBegin)
	authed.Post("/auth/mfa/enroll/confirm", s.handleMFAEnrollConfirm)
	authed.Post("/auth/mfa/disable", s.handleMFADisable)
	authed.Post("/auth/mfa/recovery-codes/regenerate", s.handleRegenerateCodes)
	authed.Get("/auth/passkeys", s.handlePasskeyList)
	authed.Post("/auth/passkeys/register/begin", s.handlePasskeyBegin)
	authed.Post("/auth/passkeys/register/finish", s.handlePasskeyFinish)
	authed.Patch("/auth/passkeys/{passkeyId}", s.handlePasskeyRename)
	authed.Delete("/auth/passkeys/{passkeyId}", s.handlePasskeyDelete)
	authed.Delete("/auth/oauth/{provider}", s.handleOAuthDisconnect)
}

func (s *Service) handleProviders(w http.ResponseWriter, r *http.Request) {
	writeOK(w, r, http.StatusOK, s.ProviderStatus())
}

func (s *Service) handleRegister(w http.ResponseWriter, r *http.Request) {
	var in RegisterInput
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.Register(r.Context(), in, r)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusCreated, res)
}

func (s *Service) handleVerifyEmail(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.VerifyEmailConfirm(r.Context(), in.Token, in.Email, in.Code, r)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleResendVerification(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email string `json:"email"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.ResendVerification(r.Context(), in.Email)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email      string `json:"email"`
		Password   string `json:"password"`
		RememberMe bool   `json:"rememberMe"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.LoginPassword(r.Context(), in.Email, in.Password, in.RememberMe, w, r)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleMFAVerify(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Challenge  string `json:"challenge"`
		Code       string `json:"code"`
		IsRecovery bool   `json:"isRecovery"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.VerifyMFAChallenge(r.Context(), in.Challenge, in.Code, in.IsRecovery, w, r)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleForgotPassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email string `json:"email"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.ForgotPassword(r.Context(), in.Email, r)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleResetPassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token           string `json:"token"`
		Password        string `json:"password"`
		ConfirmPassword string `json:"confirmPassword"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.ResetPassword(r.Context(), in.Token, in.Password, in.ConfirmPassword, r)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleOAuthStart(w http.ResponseWriter, r *http.Request) {
	prov := chi.URLParam(r, "provider")
	redirect := r.URL.Query().Get("redirectTo")
	url, err := s.BeginOAuth(r.Context(), prov, "", redirect)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"authorizationUrl": url})
}

func (s *Service) handleOAuthCallback(w http.ResponseWriter, r *http.Request) {
	prov := chi.URLParam(r, "provider")
	var in struct {
		State string `json:"state"`
		Code  string `json:"code"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.HandleOAuthCallback(r.Context(), prov, in.State, in.Code, w, r)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleLogout(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	s.Logout(r.Context(), actor.SessionID, actor.UserID, actor.OrgID, w, r)
	writeOK(w, r, http.StatusOK, map[string]string{"status": "signed_out"})
}

func (s *Service) handleLogoutAll(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	if err := s.LogoutAll(r.Context(), actor.UserID, actor.OrgID, w, r); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "all_sessions_revoked"})
}

func (s *Service) handlePasswordChange(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
		ConfirmPassword string `json:"confirmPassword"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	if err := s.ChangePassword(r.Context(), actor, in.CurrentPassword, in.NewPassword, in.ConfirmPassword, r); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "password_updated"})
}

func (s *Service) handleSecuritySummary(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.GetSecuritySummary(r.Context(), actor)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleListSessions(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.ListSessions(r.Context(), actor.UserID, actor.SessionID)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleRevokeSession(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	if err := s.RevokeSession(r.Context(), actor.UserID, chi.URLParam(r, "sessionId")); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "revoked"})
}

func (s *Service) handleLoginHistory(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.ListLoginHistory(r.Context(), actor.UserID, 50)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleMFAEnrollBegin(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		FriendlyName string `json:"friendlyName"`
	}
	_ = decode(r, &in)
	res, err := s.BeginMFAEnroll(r.Context(), actor, in.FriendlyName)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handleMFAEnrollConfirm(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		FactorID string `json:"factorId"`
		Code     string `json:"code"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	codes, err := s.ConfirmMFAEnroll(r.Context(), actor, in.FactorID, in.Code, r)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]any{"mfaEnabled": true, "recoveryCodes": codes})
}

func (s *Service) handleMFADisable(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	if err := s.DisableMFA(r.Context(), actor, r); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]any{"mfaEnabled": false})
}

func (s *Service) handleRegenerateCodes(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	codes, err := s.RegenerateRecoveryCodes(r.Context(), actor, r)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]any{"recoveryCodes": codes})
}

func (s *Service) handlePasskeyBegin(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	chID, opts, err := s.BeginPasskeyRegister(r.Context(), actor)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]any{"challengeId": chID, "options": opts})
}

func (s *Service) handlePasskeyFinish(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	chID := r.URL.Query().Get("challengeId")
	name := r.URL.Query().Get("name")
	res, err := s.FinishPasskeyRegister(r.Context(), actor, chID, name, r)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusCreated, res)
}

func (s *Service) handlePasskeyRename(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		FriendlyName string `json:"friendlyName"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	if err := s.RenamePasskey(r.Context(), actor, chi.URLParam(r, "passkeyId"), in.FriendlyName); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "renamed"})
}

func (s *Service) handlePasskeyDelete(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	if err := s.DeletePasskey(r.Context(), actor, chi.URLParam(r, "passkeyId"), r); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "deleted"})
}

func (s *Service) handleOAuthDisconnect(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	if err := s.DisconnectOAuth(r.Context(), actor, chi.URLParam(r, "provider"), r); err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]string{"status": "disconnected"})
}

func (s *Service) handleEmailChange(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	var in struct {
		NewEmail        string `json:"newEmail"`
		CurrentPassword string `json:"currentPassword"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	res, err := s.RequestEmailChange(r.Context(), actor, in.NewEmail, in.CurrentPassword, r)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handlePasskeyList(w http.ResponseWriter, r *http.Request) {
	actor, _ := authorization.ActorFromContext(r.Context())
	res, err := s.ListPasskeys(r.Context(), actor.UserID)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}

func (s *Service) handlePasskeyLoginBegin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email string `json:"email"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, r, err)
		return
	}
	chID, opts, err := s.BeginPasskeyLogin(r.Context(), in.Email)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, map[string]any{"challengeId": chID, "options": opts})
}

func (s *Service) handlePasskeyLoginFinish(w http.ResponseWriter, r *http.Request) {
	chID := r.URL.Query().Get("challengeId")
	remember := r.URL.Query().Get("rememberMe") == "true"
	res, err := s.FinishPasskeyLogin(r.Context(), chID, remember, w, r)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeOK(w, r, http.StatusOK, res)
}
