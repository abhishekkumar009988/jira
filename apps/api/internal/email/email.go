package email

import (
	"context"
	"fmt"
	"html"
	"net/smtp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Message represents a provider-independent transactional email message.
type Message struct {
	OrganizationID string
	To             string
	TemplateKey    string
	Subject        string
	HTMLBody       string
	TextBody       string
	ActionURL      string
}

// Sender abstracts local capture, SMTP, or future transactional email providers.
type Sender interface {
	Send(ctx context.Context, msg Message) error
	ProviderName() string
}

// LocalCaptureSender persists emails in email_delivery_events without sending external mail.
type LocalCaptureSender struct {
	pool *pgxpool.Pool
}

func NewLocalCaptureSender(pool *pgxpool.Pool) *LocalCaptureSender {
	return &LocalCaptureSender{pool: pool}
}

func (s *LocalCaptureSender) ProviderName() string { return "local_capture" }

func (s *LocalCaptureSender) Send(ctx context.Context, msg Message) error {
	var orgID any = nil
	if msg.OrganizationID != "" {
		orgID = msg.OrganizationID
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO email_delivery_events (organization_id, recipient_email, template_key, subject, provider, status, html_body, text_body, action_url)
		VALUES ($1, $2, $3, $4, 'local_capture', 'captured', $5, $6, $7)
	`, orgID, strings.ToLower(msg.To), msg.TemplateKey, msg.Subject, msg.HTMLBody, msg.TextBody, msg.ActionURL)
	return err
}

// SMTPSender delivers emails over standard SMTP and logs delivery state in email_delivery_events.
type SMTPSender struct {
	pool *pgxpool.Pool
	host string
	port int
	user string
	pass string
	from string
}

func NewSMTPSender(pool *pgxpool.Pool, host string, port int, user, pass, from string) *SMTPSender {
	return &SMTPSender{pool: pool, host: host, port: port, user: user, pass: pass, from: from}
}

func (s *SMTPSender) ProviderName() string { return "smtp" }

func (s *SMTPSender) Send(ctx context.Context, msg Message) error {
	addr := fmt.Sprintf("%s:%d", s.host, s.port)
	var auth smtp.Auth
	if s.user != "" {
		auth = smtp.PlainAuth("", s.user, s.pass, s.host)
	}
	mime := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		s.from, msg.To, msg.Subject, msg.TextBody)
	err := smtp.SendMail(addr, auth, s.from, []string{msg.To}, []byte(mime))
	status := "sent"
	errMsg := ""
	if err != nil {
		status = "failed"
		errMsg = err.Error()
	}
	var orgID any = nil
	if msg.OrganizationID != "" {
		orgID = msg.OrganizationID
	}
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO email_delivery_events (organization_id, recipient_email, template_key, subject, provider, status, text_body, action_url, error_message)
		VALUES ($1, $2, $3, $4, 'smtp', $5, $6, $7, NULLIF($8,''))
	`, orgID, strings.ToLower(msg.To), msg.TemplateKey, msg.Subject, status, msg.TextBody, msg.ActionURL, errMsg)
	return err
}

// TemplateSpec defines one of the 20 Phase 3 transactional email templates.
type TemplateSpec struct {
	Key     string
	Subject string
	Title   string
	Body    string
	CTA     string
}

var Templates = map[string]TemplateSpec{
	"welcome":                    {Key: "welcome", Subject: "Welcome to ProjectOS", Title: "Welcome aboard", Body: "Your ProjectOS account has been created. Complete verification to access your workspaces.", CTA: "Open ProjectOS"},
	"verify_email":               {Key: "verify_email", Subject: "Verify your ProjectOS email address", Title: "Confirm your email", Body: "Click the button below to confirm your email address. For security, you will be asked to confirm on the page.", CTA: "Verify Email"},
	"verify_email_code":          {Key: "verify_email_code", Subject: "Your ProjectOS verification code", Title: "Email verification code", Body: "Use the 6-digit verification code below within 10 minutes.", CTA: "Enter Code"},
	"resend_verification":        {Key: "resend_verification", Subject: "New email verification link — ProjectOS", Title: "Verify your email", Body: "Your previous verification challenge was replaced. Use this new link to verify your account.", CTA: "Verify Email"},
	"password_reset":             {Key: "password_reset", Subject: "Reset your ProjectOS password", Title: "Password reset request", Body: "A password reset was requested for your account. This link expires in 30 minutes and can be used once.", CTA: "Reset Password"},
	"password_changed":           {Key: "password_changed", Subject: "Your ProjectOS password was changed", Title: "Password updated", Body: "Your password was successfully changed and older sessions were revoked. If this was not you, secure your account immediately.", CTA: "Review Security"},
	"mfa_enabled":                {Key: "mfa_enabled", Subject: "Two-factor authentication enabled", Title: "MFA Enabled", Body: "Authenticator-based MFA has been enabled on your ProjectOS account. Keep your recovery codes in a safe place.", CTA: "Security Settings"},
	"mfa_disabled":               {Key: "mfa_disabled", Subject: "Two-factor authentication disabled", Title: "MFA Disabled", Body: "Authenticator-based MFA was disabled on your account. If this was unauthorized, reset your password immediately.", CTA: "Security Settings"},
	"recovery_codes_regenerated": {Key: "recovery_codes_regenerated", Subject: "MFA recovery codes regenerated", Title: "Recovery codes updated", Body: "Your previous recovery codes were invalidated and replaced with a fresh set.", CTA: "Security Settings"},
	"passkey_added":              {Key: "passkey_added", Subject: "New passkey registered on ProjectOS", Title: "Passkey Added", Body: "A new WebAuthn passkey was registered on your account.", CTA: "Manage Passkeys"},
	"passkey_removed":            {Key: "passkey_removed", Subject: "Passkey removed from ProjectOS", Title: "Passkey Removed", Body: "A registered passkey was removed from your account.", CTA: "Manage Passkeys"},
	"new_device_login":           {Key: "new_device_login", Subject: "New device sign-in detected", Title: "New sign-in", Body: "A new device signed into your ProjectOS account.", CTA: "Active Devices"},
	"suspicious_login":           {Key: "suspicious_login", Subject: "Security alert: unusual sign-in activity", Title: "Unusual sign-in", Body: "Repeated failed attempts or unusual sign-in activity was detected on your account.", CTA: "Review Activity"},
	"account_suspended":          {Key: "account_suspended", Subject: "Your ProjectOS access was suspended", Title: "Account Suspended", Body: "An organization administrator suspended your membership. Active sessions were revoked.", CTA: "Contact Admin"},
	"account_reactivated":        {Key: "account_reactivated", Subject: "Your ProjectOS access was restored", Title: "Access Restored", Body: "Your organization membership has been reactivated.", CTA: "Sign In"},
	"org_invitation":             {Key: "org_invitation", Subject: "You have been invited to join an organization on ProjectOS", Title: "Organization Invitation", Body: "You have been invited to collaborate inside ProjectOS.", CTA: "Accept Invitation"},
	"invitation_accepted":        {Key: "invitation_accepted", Subject: "Invitation accepted", Title: "New member joined", Body: "An invited member accepted their invitation and joined your organization.", CTA: "Employee Directory"},
	"role_changed":               {Key: "role_changed", Subject: "Your ProjectOS role has been updated", Title: "Role Updated", Body: "Your role and effective permissions inside the organization were updated.", CTA: "View Workspace"},
	"ownership_transfer_request": {Key: "ownership_transfer_request", Subject: "Action required: Organization ownership transfer", Title: "Ownership Transfer Requested", Body: "The current owner initiated an ownership transfer to your account. Explicit acceptance is required.", CTA: "Review Transfer"},
	"ownership_transfer_done":    {Key: "ownership_transfer_done", Subject: "Organization ownership transfer completed", Title: "Ownership Transferred", Body: "Organization ownership has been successfully transferred and logged in the audit trail.", CTA: "Organization Settings"},
}

// Render builds responsive HTML and plain-text email bodies for any of the 20 registered templates.
func Render(templateKey, to string, vars map[string]string) Message {
	spec, ok := Templates[templateKey]
	if !ok {
		spec = TemplateSpec{Key: templateKey, Subject: "ProjectOS Notification", Title: "Notification", Body: vars["body"], CTA: "Open ProjectOS"}
	}
	actionURL := vars["actionUrl"]
	detail := vars["detail"]
	code := vars["code"]
	orgName := vars["orgName"]
	subject := spec.Subject
	if orgName != "" && templateKey == "org_invitation" {
		subject = fmt.Sprintf("You have been invited to join %s on ProjectOS", orgName)
	}

	escTitle := html.EscapeString(spec.Title)
	escBody := html.EscapeString(spec.Body)
	escDetail := html.EscapeString(detail)
	escCode := html.EscapeString(code)
	escURL := html.EscapeString(actionURL)

	var extraHTML, extraText string
	if detail != "" {
		extraHTML += fmt.Sprintf(`<p style="color:#475467;font-size:14px;line-height:22px;margin:12px 0;">%s</p>`, escDetail)
		extraText += "\n" + detail + "\n"
	}
	if code != "" {
		extraHTML += fmt.Sprintf(`<div style="background:#F2F4F7;border:1px solid #E4E7EC;border-radius:8px;padding:14px;text-align:center;font-family:monospace;font-size:24px;letter-spacing:6px;font-weight:700;color:#101828;margin:16px 0;">%s</div>`, escCode)
		extraText += "\nVerification code: " + code + "\n"
	}
	if actionURL != "" {
		extraHTML += fmt.Sprintf(`<p style="margin:20px 0;"><a href="%s" style="display:inline-block;background:#3157D5;color:#FFFFFF;text-decoration:none;font-weight:600;font-size:14px;padding:12px 20px;border-radius:8px;">%s</a></p><p style="color:#667085;font-size:12px;word-break:break-all;">Or copy this link: %s</p>`, escURL, html.EscapeString(spec.CTA), escURL)
		extraText += fmt.Sprintf("\n%s: %s\n", spec.CTA, actionURL)
	}

	htmlBody := fmt.Sprintf(`<!doctype html><html><body style="margin:0;padding:24px;background:#F7F8FA;font-family:Inter,Arial,sans-serif;color:#101828;">
<div style="max-width:560px;margin:0 auto;background:#FFFFFF;border:1px solid #E4E7EC;border-radius:12px;padding:28px;">
<div style="font-size:18px;font-weight:700;color:#101828;margin-bottom:16px;">ProjectOS</div>
<h1 style="font-size:20px;font-weight:600;margin:0 0 12px 0;color:#101828;">%s</h1>
<p style="color:#475467;font-size:14px;line-height:22px;margin:0;">%s</p>%s
<hr style="border:none;border-top:1px solid #E4E7EC;margin:24px 0 16px 0;"/>
<p style="color:#667085;font-size:12px;margin:0;">Sent at %s. If you did not expect this email, please ignore it or review your security settings.</p>
</div></body></html>`, escTitle, escBody, extraHTML, time.Now().UTC().Format(time.RFC3339))

	textBody := fmt.Sprintf("ProjectOS — %s\n\n%s\n%s\nIf you did not expect this email, please ignore it.\n", spec.Title, spec.Body, extraText)

	return Message{
		OrganizationID: vars["orgId"],
		To:             to,
		TemplateKey:    templateKey,
		Subject:        subject,
		HTMLBody:       htmlBody,
		TextBody:       textBody,
		ActionURL:      actionURL,
	}
}
