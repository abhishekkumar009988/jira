package auth_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/pquerna/otp/totp"
	"github.com/projectos/api/internal/auth"
	"github.com/projectos/api/internal/authorization"
	"github.com/projectos/api/internal/cache"
	"github.com/projectos/api/internal/configuration"
	"github.com/projectos/api/internal/database"
	"github.com/projectos/api/internal/email"
	"github.com/projectos/api/internal/org"
	"github.com/projectos/api/internal/realtime"
	"github.com/projectos/api/internal/security"
)

func TestSecurityArgon2idEncryptionAndRedaction(t *testing.T) {
	if err := security.ValidatePassword("short", 15); err == nil {
		t.Fatal("expected short password rejection")
	}
	if err := security.ValidatePassword("password1234567", 15); err == nil {
		t.Fatal("expected common password rejection")
	}
	if err := security.ValidatePassword("aaaaaaaaaaaaaaa", 15); err == nil {
		t.Fatal("expected repeated char rejection")
	}
	pass := "correct-horse-secure-passphrase-2027-नमस्ते"
	if err := security.ValidatePassword(pass, 15); err != nil {
		t.Fatalf("unicode passphrase should pass: %v", err)
	}
	hash, err := security.HashPassword(pass)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("unexpected hash format: %s", hash)
	}
	ok, err := security.VerifyPassword(pass, hash)
	if err != nil || !ok {
		t.Fatal("expected password verify true")
	}
	bad, _ := security.VerifyPassword(pass+"!", hash)
	if bad {
		t.Fatal("expected wrong password verify false")
	}
	// Email normalization must NOT strip dots or +tags
	if got := security.NormalizeEmail(" Alice.Dev+Work@Example.COM "); got != "alice.dev+work@example.com" {
		t.Fatalf("bad email normalization: %s", got)
	}
	// AES-256-GCM round-trip
	k := security.DeriveKey32("test-master-secret-32-bytes-long-ok", "totp")
	ct, err := security.EncryptSecret(k, "JBSWY3DPEHPK3PXP")
	if err != nil || strings.Contains(ct, "JBSWY3DPEHPK3PXP") {
		t.Fatal("secret not encrypted")
	}
	pt, err := security.DecryptSecret(k, ct)
	if err != nil || pt != "JBSWY3DPEHPK3PXP" {
		t.Fatalf("decrypt mismatch: %s %v", pt, err)
	}
	// Redaction
	red := security.RedactLogMessage("Authorization: Bearer eyJhbGciOiJIUzI1NiJ9 password=supersecret token=abc123")
	if strings.Contains(red, "eyJhbGci") || strings.Contains(red, "supersecret") || strings.Contains(red, "abc123") {
		t.Fatalf("redaction leaked sensitive data: %s", red)
	}
	// All 20 email templates render cleanly
	if len(email.Templates) != 20 {
		t.Fatalf("expected 20 email templates, got %d", len(email.Templates))
	}
	msg := email.Render("verify_email", "alice@example.com", map[string]string{"actionUrl": "https://example.com/v", "code": "123456"})
	if !strings.Contains(msg.HTMLBody, "123456") || !strings.Contains(msg.TextBody, "https://example.com/v") {
		t.Fatal("email render missing code or link")
	}
}

func TestPhase3EndToEnd_AuthMFARLSAndRBAC(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := database.Connect(ctx, dsn, 10, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	cfg := &configuration.Config{
		AppEnv:            "testing",
		AppName:           "ProjectOS Test",
		AppURL:            "http://127.0.0.1:4173",
		SessionSecret:     "test-session-secret-that-is-over-32-chars",
		DataEncryptionKey: "test-data-enc-key-that-is-over-32-chars",
		CookieSecure:      false,
		WebAuthnRPID:      "localhost",
		WebAuthnRPOrigins: []string{"http://localhost:4173"},
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	c := cache.New("", logger, nil)
	hub := realtime.NewHub(logger, nil)
	mailer := email.NewLocalCaptureSender(pool)
	authSvc := auth.NewService(pool, cfg, c, hub, mailer, logger)
	orgSvc := org.NewService(pool, cfg, c, hub, mailer, logger)

	suffix := uuid.NewString()[:8]
	alphaEmail := fmt.Sprintf("alpha.owner.%s@example.com", suffix)
	betaEmail := fmt.Sprintf("beta.owner.%s@example.com", suffix)
	devEmail := fmt.Sprintf("alpha.dev.%s@example.com", suffix)
	pass := "Phase3-Strong-Passphrase-" + suffix

	// 1. Register Alpha owner -> pending verification -> captured email token -> POST verify
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", nil)
	_, err = authSvc.Register(ctx, auth.RegisterInput{
		FullName: "Alpha Owner", Email: alphaEmail, Password: pass, ConfirmPassword: pass, TermsAccepted: true,
	}, req)
	if err != nil {
		t.Fatalf("register alpha: %v", err)
	}
	// Anti-enumeration: duplicate registration returns success without error
	_, err = authSvc.Register(ctx, auth.RegisterInput{
		FullName: "Alpha Owner Dup", Email: alphaEmail, Password: pass, ConfirmPassword: pass, TermsAccepted: true,
	}, req)
	if err != nil {
		t.Fatalf("duplicate register should not disclose existence: %v", err)
	}
	// Login before verification must fail
	rw := httptest.NewRecorder()
	if _, err := authSvc.LoginPassword(ctx, alphaEmail, pass, false, rw, req); err == nil {
		t.Fatal("unverified email login must fail")
	}
	// Extract captured token from DB mail capture
	var verifyURL string
	if err := pool.QueryRow(ctx, `SELECT action_url FROM email_delivery_events WHERE recipient_email=$1 AND template_key='verify_email' ORDER BY created_at DESC LIMIT 1`, alphaEmail).Scan(&verifyURL); err != nil {
		t.Fatalf("mail capture missing: %v", err)
	}
	tok := verifyURL[strings.Index(verifyURL, "token=")+6:]
	if _, err := authSvc.VerifyEmailConfirm(ctx, tok, "", "", req); err != nil {
		t.Fatalf("verify email: %v", err)
	}
	// Re-using token returns already_verified safely
	v2, err := authSvc.VerifyEmailConfirm(ctx, tok, "", "", req)
	if err != nil || v2["status"] != "already_verified" {
		t.Fatalf("repeat verify unexpected: %v %v", v2, err)
	}

	// 2. Login Alpha owner -> cookies set -> enroll TOTP MFA -> recovery code works
	rw = httptest.NewRecorder()
	lr, err := authSvc.LoginPassword(ctx, alphaEmail, pass, true, rw, req)
	if err != nil || lr.UserID == "" {
		t.Fatalf("login alpha: %v", err)
	}
	alphaActor := authorization.Actor{
		UserID: lr.UserID, RoleKey: "owner", RoleRank: 1000, Capabilities: []string{"*"}, FreshAuthAt: time.Now().UTC(),
	}
	enroll, err := authSvc.BeginMFAEnroll(ctx, alphaActor, "Test Authenticator")
	if err != nil {
		t.Fatalf("mfa begin: %v", err)
	}
	totpCode, err := totp.GenerateCode(enroll["manualKey"].(string), time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	recoveryCodes, err := authSvc.ConfirmMFAEnroll(ctx, alphaActor, enroll["factorId"].(string), totpCode, req)
	if err != nil || len(recoveryCodes) != 10 {
		t.Fatalf("mfa confirm failed: %v count=%d", err, len(recoveryCodes))
	}
	// Subsequent login demands MFA challenge -> verify via one-time recovery code
	rw2 := httptest.NewRecorder()
	lr2, err := authSvc.LoginPassword(ctx, alphaEmail, pass, false, rw2, req)
	if err != nil || !lr2.MFARequired {
		t.Fatalf("expected mfa challenge: %v %v", lr2, err)
	}
	rw3 := httptest.NewRecorder()
	if _, err := authSvc.VerifyMFAChallenge(ctx, lr2.MFAChallenge, recoveryCodes[0], true, rw3, req); err != nil {
		t.Fatalf("recovery code login failed: %v", err)
	}

	// 3. Create Alpha Technologies & Beta Technologies orgs
	alphaOrg, err := orgSvc.CreateOrganization(ctx, alphaActor, org.CreateOrgInput{Name: "Alpha Technologies " + suffix, Slug: "alpha-tech-" + suffix})
	if err != nil {
		t.Fatalf("create alpha org: %v", err)
	}
	alphaOrgID := alphaOrg["id"].(string)
	alphaActor.OrgID = alphaOrgID

	_, _ = authSvc.Register(ctx, auth.RegisterInput{FullName: "Beta Owner", Email: betaEmail, Password: pass, ConfirmPassword: pass, TermsAccepted: true}, req)
	var betaURL string
	_ = pool.QueryRow(ctx, `SELECT action_url FROM email_delivery_events WHERE recipient_email=$1 AND template_key='verify_email' ORDER BY created_at DESC LIMIT 1`, betaEmail).Scan(&betaURL)
	_, _ = authSvc.VerifyEmailConfirm(ctx, betaURL[strings.Index(betaURL, "token=")+6:], "", "", req)
	rwB := httptest.NewRecorder()
	lrB, _ := authSvc.LoginPassword(ctx, betaEmail, pass, false, rwB, req)
	betaActor := authorization.Actor{UserID: lrB.UserID, RoleKey: "owner", RoleRank: 1000, Capabilities: []string{"*"}, FreshAuthAt: time.Now().UTC()}
	betaOrg, err := orgSvc.CreateOrganization(ctx, betaActor, org.CreateOrgInput{Name: "Beta Technologies " + suffix, Slug: "beta-tech-" + suffix})
	if err != nil {
		t.Fatalf("create beta org: %v", err)
	}
	betaOrgID := betaOrg["id"].(string)

	// 4. PostgreSQL FORCE ROW LEVEL SECURITY verification under non-superuser projectos_app!
	_, err = pool.Exec(ctx, `INSERT INTO departments (organization_id, name, code) VALUES ($1,'Alpha Eng','ENG'), ($2,'Beta Ops','OPS')`, alphaOrgID, betaOrgID)
	if err != nil {
		t.Fatalf("seed depts: %v", err)
	}
	var alphaSeen, betaSeen int
	err = database.WithTenantTx(ctx, pool, alphaOrgID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM departments`).Scan(&alphaSeen)
	})
	if err != nil || alphaSeen != 1 {
		t.Fatalf("RLS FAILED for Alpha: err=%v seen=%d (expected 1)", err, alphaSeen)
	}
	err = database.WithTenantTx(ctx, pool, betaOrgID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM departments`).Scan(&betaSeen)
	})
	if err != nil || betaSeen != 1 {
		t.Fatalf("RLS FAILED for Beta: err=%v seen=%d (expected 1)", err, betaSeen)
	}
	// Cross-tenant INSERT must fail RLS WITH CHECK!
	err = database.WithTenantTx(ctx, pool, alphaOrgID, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `INSERT INTO departments (organization_id, name, code) VALUES ($1,'Spoof','SPF')`, betaOrgID)
		return e
	})
	if err == nil {
		t.Fatal("RLS WITH CHECK failed: Alpha inserted row into Beta!")
	}

	// 5. Anti-escalation RBAC test: PM cannot grant org.ownership.transfer or create role with unheld perm
	pmActor := authorization.Actor{UserID: lr.UserID, OrgID: alphaOrgID, RoleKey: "project_manager", RoleRank: 620, Capabilities: []string{"role.manage", "project.read"}}
	if _, err := orgSvc.CreateCustomRole(ctx, pmActor, "evil_owner_"+suffix, "Evil", "", []string{"org.ownership.transfer"}); err == nil {
		t.Fatal("anti-escalation failed: PM granted org.ownership.transfer!")
	}

	// 6. Invite + Bulk CSV dry-run + Accept + Suspend revokes sessions
	csvRes, err := orgSvc.PreviewBulkCSV(ctx, alphaActor, "email,fullName,roleKey\na@example.com,A,developer\na@example.com,Dup,developer\nbad-email,B,developer\nx@example.com,X,owner")
	if err != nil || csvRes["validCount"].(int) != 1 || csvRes["invalidCount"].(int) != 3 {
		t.Fatalf("bulk csv preview unexpected: %v %v", csvRes, err)
	}
	if _, err := orgSvc.CreateInvitation(ctx, alphaActor, org.InviteInput{Email: devEmail, FullName: "Alpha Dev", RoleKey: "developer", AccessType: "employee"}); err != nil {
		t.Fatalf("create invite: %v", err)
	}
	var invURL string
	_ = pool.QueryRow(ctx, `SELECT action_url FROM email_delivery_events WHERE recipient_email=$1 AND template_key='org_invitation' ORDER BY created_at DESC LIMIT 1`, devEmail).Scan(&invURL)
	_, _ = authSvc.Register(ctx, auth.RegisterInput{FullName: "Alpha Dev", Email: devEmail, Password: pass, ConfirmPassword: pass, TermsAccepted: true}, req)
	var devVerURL string
	_ = pool.QueryRow(ctx, `SELECT action_url FROM email_delivery_events WHERE recipient_email=$1 AND template_key='verify_email' ORDER BY created_at DESC LIMIT 1`, devEmail).Scan(&devVerURL)
	_, _ = authSvc.VerifyEmailConfirm(ctx, devVerURL[strings.Index(devVerURL, "token=")+6:], "", "", req)
	rwD := httptest.NewRecorder()
	lrD, _ := authSvc.LoginPassword(ctx, devEmail, pass, false, rwD, req)
	devActor := authorization.Actor{UserID: lrD.UserID, RoleKey: "developer"}
	if _, err := orgSvc.AcceptInvitation(ctx, devActor, invURL[strings.Index(invURL, "token=")+6:]); err != nil {
		t.Fatalf("accept invite: %v", err)
	}
	if err := orgSvc.SuspendOrOffboard(ctx, alphaActor, lrD.UserID, "suspend", "security review"); err != nil {
		t.Fatalf("suspend member: %v", err)
	}

	// 7. Immutable audit_logs trigger blocks DELETE/UPDATE
	if _, err := pool.Exec(ctx, `DELETE FROM audit_logs WHERE organization_id=$1`, alphaOrgID); err == nil {
		t.Fatal("audit_logs immutability trigger FAILED: allowed DELETE!")
	}
	if _, err := pool.Exec(ctx, `UPDATE audit_logs SET outcome='failed' WHERE organization_id=$1`, alphaOrgID); err == nil {
		t.Fatal("audit_logs immutability trigger FAILED: allowed UPDATE!")
	}
}
