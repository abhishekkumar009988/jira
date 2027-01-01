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

func TestPhase3Completion_AllGapFixesAndOAuthFixtures(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := database.Connect(ctx, dsn, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	cfg := &configuration.Config{
		AppEnv:             "testing",
		AppName:            "ProjectOS Test",
		AppURL:             "http://127.0.0.1:4173",
		SessionSecret:      "test-session-secret-that-is-over-32-chars",
		DataEncryptionKey:  "test-data-enc-key-that-is-over-32-chars",
		GoogleClientID:     "test-google-id",
		GoogleClientSecret: "test-google-secret",
		WebAuthnRPID:       "localhost",
		WebAuthnRPOrigins:  []string{"http://localhost:4173"},
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	c := cache.New("", logger, nil)
	hub := realtime.NewHub(logger, nil)
	mailer := email.NewLocalCaptureSender(pool)
	authSvc := auth.NewService(pool, cfg, c, hub, mailer, logger)
	orgSvc := org.NewService(pool, cfg, c, hub, mailer, logger)

	s := uuid.NewString()[:8]
	pass := "Completion-Strong-Pass-" + s
	ownerEmail := fmt.Sprintf("comp.owner.%s@example.com", s)
	newEmail := fmt.Sprintf("comp.owner.new.%s@example.com", s)
	empEmail := fmt.Sprintf("comp.emp.%s@example.com", s)
	req := httptest.NewRequest(http.MethodPost, "/", nil)

	// 1. Register + verify + login + create TWO orgs (Alpha & Beta)
	_, err = authSvc.Register(ctx, auth.RegisterInput{FullName: "Comp Owner", Email: ownerEmail, Password: pass, ConfirmPassword: pass, TermsAccepted: true}, req)
	if err != nil {
		t.Fatal(err)
	}
	var vURL string
	_ = pool.QueryRow(ctx, `SELECT action_url FROM email_delivery_events WHERE recipient_email=$1 ORDER BY created_at DESC LIMIT 1`, ownerEmail).Scan(&vURL)
	if _, err := authSvc.VerifyEmailConfirm(ctx, vURL[strings.Index(vURL, "token=")+6:], "", "", req); err != nil {
		t.Fatal(err)
	}
	rw := httptest.NewRecorder()
	lr, err := authSvc.LoginPassword(ctx, ownerEmail, pass, false, rw, req)
	if err != nil {
		t.Fatal(err)
	}
	ownerActor := authorization.Actor{UserID: lr.UserID, RoleKey: "owner", RoleRank: 1000, Capabilities: []string{"*"}, FreshAuthAt: time.Now().UTC()}

	alphaOrg, err := orgSvc.CreateOrganization(ctx, ownerActor, org.CreateOrgInput{Name: "Comp Alpha " + s, Slug: "comp-alpha-" + s})
	if err != nil {
		t.Fatal(err)
	}
	alphaID := alphaOrg["id"].(string)
	betaOrg, err := orgSvc.CreateOrganization(ctx, ownerActor, org.CreateOrgInput{Name: "Comp Beta " + s, Slug: "comp-beta-" + s})
	if err != nil {
		t.Fatal(err)
	}
	betaID := betaOrg["id"].(string)
	ownerActor.OrgID = alphaID

	// 2. Last owner protection: cannot demote or suspend the last active owner!
	if err := orgSvc.ChangeMemberRole(ctx, ownerActor, ownerActor.UserID, "admin"); err == nil {
		t.Fatal("last owner protection FAILED on ChangeMemberRole")
	}
	if err := orgSvc.SuspendOrOffboard(ctx, ownerActor, ownerActor.UserID, "suspend", "test"); err == nil {
		t.Fatal("last owner protection FAILED on SuspendOrOffboard")
	}

	// 3. Change email flow (request -> old email still intact -> POST verify switches primary email)
	if _, err := authSvc.RequestEmailChange(ctx, ownerActor, newEmail, pass, req); err != nil {
		t.Fatalf("request email change: %v", err)
	}
	var ceURL string
	_ = pool.QueryRow(ctx, `SELECT action_url FROM email_delivery_events WHERE recipient_email=$1 ORDER BY created_at DESC LIMIT 1`, newEmail).Scan(&ceURL)
	if _, err := authSvc.VerifyEmailConfirm(ctx, ceURL[strings.Index(ceURL, "token=")+6:], "", "", req); err != nil {
		t.Fatalf("confirm email change: %v", err)
	}
	var curEmail string
	_ = pool.QueryRow(ctx, `SELECT email FROM users WHERE id=$1`, ownerActor.UserID).Scan(&curEmail)
	if curEmail != newEmail {
		t.Fatalf("email did not update: got %s want %s", curEmail, newEmail)
	}

	// 4. Duplicate invite guard, Resend invite, Bulk CSV commit
	inv, err := orgSvc.CreateInvitation(ctx, ownerActor, org.InviteInput{Email: empEmail, FullName: "Emp One", RoleKey: "developer", AccessType: "employee"})
	if err != nil {
		t.Fatalf("create invite: %v", err)
	}
	if _, err := orgSvc.CreateInvitation(ctx, ownerActor, org.InviteInput{Email: empEmail, FullName: "Emp Dup", RoleKey: "developer", AccessType: "employee"}); err == nil {
		t.Fatal("duplicate pending invite guard FAILED")
	}
	if _, err := orgSvc.ResendInvitation(ctx, ownerActor, inv["id"].(string)); err != nil {
		t.Fatalf("resend invite: %v", err)
	}
	csvBody := fmt.Sprintf("email,fullName,roleKey\nbulk1.%s@example.com,Bulk One,developer\nbulk2.%s@example.com,Bulk Two,qa_engineer\nbad,Bad,developer\n%s,Dup,developer", s, s, empEmail)
	commitRes, err := orgSvc.CommitBulkCSV(ctx, ownerActor, csvBody)
	if err != nil || commitRes["createdCount"].(int) != 2 || commitRes["skippedCount"].(int) != 1 || commitRes["invalidCount"].(int) != 1 {
		t.Fatalf("bulk commit unexpected: %v %v", commitRes, err)
	}

	// 5. Independent multi-org membership safety: add emp to Alpha AND Beta, suspend in Alpha -> Beta stays active!
	_, _ = authSvc.Register(ctx, auth.RegisterInput{FullName: "Emp One", Email: empEmail, Password: pass, ConfirmPassword: pass, TermsAccepted: true}, req)
	var eVerURL string
	_ = pool.QueryRow(ctx, `SELECT action_url FROM email_delivery_events WHERE recipient_email=$1 AND template_key='verify_email' ORDER BY created_at DESC LIMIT 1`, empEmail).Scan(&eVerURL)
	_, _ = authSvc.VerifyEmailConfirm(ctx, eVerURL[strings.Index(eVerURL, "token=")+6:], "", "", req)
	var empID string
	_ = pool.QueryRow(ctx, `SELECT id FROM users WHERE email=$1`, empEmail).Scan(&empID)
	var empInvURL string
	_ = pool.QueryRow(ctx, `SELECT action_url FROM email_delivery_events WHERE recipient_email=$1 AND template_key='org_invitation' ORDER BY created_at DESC LIMIT 1`, empEmail).Scan(&empInvURL)
	if _, err := orgSvc.AcceptInvitation(ctx, authorization.Actor{UserID: empID, RoleKey: "developer"}, empInvURL[strings.Index(empInvURL, "token=")+6:]); err != nil {
		t.Fatalf("accept alpha invite: %v", err)
	}
	// Invite emp to Beta too
	ownerBeta := ownerActor
	ownerBeta.OrgID = betaID
	_, _ = orgSvc.CreateInvitation(ctx, ownerBeta, org.InviteInput{Email: empEmail, FullName: "Emp One", RoleKey: "developer", AccessType: "employee"})
	var bInvURL string
	_ = pool.QueryRow(ctx, `SELECT action_url FROM email_delivery_events WHERE recipient_email=$1 AND organization_id=$2 ORDER BY created_at DESC LIMIT 1`, empEmail, betaID).Scan(&bInvURL)
	if _, err := orgSvc.AcceptInvitation(ctx, authorization.Actor{UserID: empID, RoleKey: "developer"}, bInvURL[strings.Index(bInvURL, "token=")+6:]); err != nil {
		t.Fatalf("accept beta invite: %v", err)
	}
	// Suspend emp in Alpha ONLY
	if err := orgSvc.SuspendOrOffboard(ctx, ownerActor, empID, "suspend", "alpha-only pause"); err != nil {
		t.Fatal(err)
	}
	var alphaSt, betaSt string
	_ = pool.QueryRow(ctx, `SELECT status FROM memberships WHERE organization_id=$1 AND user_id=$2`, alphaID, empID).Scan(&alphaSt)
	_ = pool.QueryRow(ctx, `SELECT status FROM memberships WHERE organization_id=$1 AND user_id=$2`, betaID, empID).Scan(&betaSt)
	if alphaSt != "suspended" || betaSt != "active" {
		t.Fatalf("multi-org isolation FAILED: alpha=%s beta=%s", alphaSt, betaSt)
	}

	// 6. Dept/Team edit + membership + field permissions + project roles
	dept, err := orgSvc.CreateDepartment(ctx, ownerActor, "Platform", "PLAT", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := orgSvc.UpdateDepartment(ctx, ownerActor, dept["id"].(string), "Platform Core", "Updated"); err != nil {
		t.Fatal(err)
	}
	tm, err := orgSvc.CreateTeam(ctx, ownerActor, "CORE", "Core Team", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := orgSvc.UpdateTeam(ctx, ownerActor, tm["id"].(string), "Core Engineering", "Updated"); err != nil {
		t.Fatal(err)
	}
	if err := orgSvc.AddTeamMember(ctx, ownerActor, tm["id"].(string), ownerActor.UserID, "lead"); err != nil {
		t.Fatal(err)
	}
	if err := orgSvc.UpsertFieldPermission(ctx, ownerActor, "client", "work_item", "estimated_hours", "hidden"); err != nil {
		t.Fatal(err)
	}
	fps, err := orgSvc.ListFieldPermissions(ctx, ownerActor)
	if err != nil || len(fps) == 0 {
		t.Fatalf("field permissions empty: %v %v", fps, err)
	}

	// 7. Identical project key ('DUPKEY') allowed independently in Alpha and Beta + RLS pool reuse test!
	var aWfID, bWfID, aProjID, bProjID string
	if err := pool.QueryRow(ctx, `INSERT INTO workflows (organization_id, key, name, is_default) VALUES ($1,'alpha_wf','Alpha WF',TRUE) RETURNING id`, alphaID).Scan(&aWfID); err != nil {
		t.Fatalf("insert alpha wf: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO workflows (organization_id, key, name, is_default) VALUES ($1,'beta_wf','Beta WF',TRUE) RETURNING id`, betaID).Scan(&bWfID); err != nil {
		t.Fatalf("insert beta wf: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO projects (organization_id, workflow_id, key, name, lead_id) VALUES ($1,$2,'DUPKEY','Alpha Dup',$3) RETURNING id`, alphaID, aWfID, ownerActor.UserID).Scan(&aProjID); err != nil {
		t.Fatalf("insert alpha dup project: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO projects (organization_id, workflow_id, key, name, lead_id) VALUES ($1,$2,'DUPKEY','Beta Dup',$3) RETURNING id`, betaID, bWfID, ownerActor.UserID).Scan(&bProjID); err != nil {
		t.Fatalf("insert beta dup project: %v", err)
	}
	if aProjID == "" || bProjID == "" || aProjID == bProjID {
		t.Fatal("same project key must work independently across orgs")
	}
	// Reuse small 2-conn pool across Alpha -> Beta -> empty context verifying SET LOCAL resets!
	for i := 0; i < 4; i++ {
		var seenName string
		orgTarget := alphaID
		want := "Alpha Dup"
		if i%2 == 1 {
			orgTarget = betaID
			want = "Beta Dup"
		}
		err = database.WithTenantTx(ctx, pool, orgTarget, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT name FROM projects`).Scan(&seenName)
		})
		if err != nil || seenName != want {
			t.Fatalf("RLS pool-reuse leak at iter %d: got %q want %q err=%v", i, seenName, want, err)
		}
	}
	// No tenant context set on pooled connection MUST return 0 rows under projectos_app!
	var leaked int
	if err := database.WithTenantTx(ctx, pool, "", func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM projects`).Scan(&leaked)
	}); err != nil || leaked != 0 {
		t.Fatalf("RLS leaked rows with empty context: %d err=%v", leaked, err)
	}

	// 8. Check migration 000018 extended FORCE RLS to 40+ tables (incl. roles, workflows, statuses, saved_views)
	var rlsCount int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='public' AND c.relrowsecurity AND c.relforcerowsecurity`).Scan(&rlsCount)
	if rlsCount < 40 {
		t.Fatalf("expected >=40 FORCE RLS tables after 000018, got %d", rlsCount)
	}

	// 9. OAuth controlled test fixtures: PKCE state, silent-merge refusal, explicit linking, last-method disconnect refusal
	authURL, err := authSvc.BeginOAuth(ctx, "google", "", "/")
	if err != nil || !strings.Contains(authURL, "code_challenge_method=S256") {
		t.Fatalf("oauth begin missing PKCE S256: %s %v", authURL, err)
	}
	stIdx := strings.Index(authURL, "state=") + 6
	state := authURL[stIdx:]
	if amp := strings.Index(state, "&"); amp >= 0 {
		state = state[:amp]
	}
	// Unlinked OAuth matching existing password email MUST be refused (no silent merge!)
	rwO := httptest.NewRecorder()
	if _, err := authSvc.CompleteOAuthIdentity(ctx, "google", state, "https://accounts.google.com", "g-sub-"+s, newEmail, "Comp Owner", true, rwO, req); err == nil {
		t.Fatal("OAuth silent email merge MUST be blocked")
	}
	// Invalid/replayed state MUST fail
	if _, err := authSvc.CompleteOAuthIdentity(ctx, "google", state, "https://accounts.google.com", "g-sub-new-"+s, "fresh."+s+"@example.com", "Fresh", true, rwO, req); err == nil {
		t.Fatal("replayed OAuth state MUST fail")
	}
	// Explicit link succeeds via authenticated actor
	linkURL, _ := authSvc.BeginOAuth(ctx, "google", ownerActor.UserID, "/")
	li := strings.Index(linkURL, "state=") + 6
	linkState := linkURL[li:]
	if amp := strings.Index(linkState, "&"); amp >= 0 {
		linkState = linkState[:amp]
	}
	linkRes, err := authSvc.CompleteOAuthIdentity(ctx, "google", linkState, "https://accounts.google.com", "g-sub-linked-"+s, newEmail, "Comp Owner", true, rwO, req)
	if err != nil || linkRes["status"] != "linked" {
		t.Fatalf("explicit oauth link failed: %v %v", linkRes, err)
	}
	// Now disconnect succeeds because password remains; deleting last method fails for OAuth-only user
	if err := authSvc.DisconnectOAuth(ctx, ownerActor, "google", req); err != nil {
		t.Fatalf("disconnect oauth with password backup failed: %v", err)
	}
	oauthOnlyURL, _ := authSvc.BeginOAuth(ctx, "google", "", "/")
	oi := strings.Index(oauthOnlyURL, "state=") + 6
	oState := oauthOnlyURL[oi:]
	if amp := strings.Index(oState, "&"); amp >= 0 {
		oState = oState[:amp]
	}
	oRes, err := authSvc.CompleteOAuthIdentity(ctx, "google", oState, "https://accounts.google.com", "g-sub-only-"+s, fmt.Sprintf("oauth.only.%s@example.com", s), "OAuth Only", true, rwO, req)
	if err != nil {
		t.Fatalf("oauth signup failed: %v", err)
	}
	if err := authSvc.DisconnectOAuth(ctx, authorization.Actor{UserID: oRes["userId"].(string)}, "google", req); err == nil {
		t.Fatal("disconnecting last auth method MUST fail")
	}
	// Verify state token generator sanity
	if _, h, _ := security.GenerateToken(32); len(h) != 64 {
		t.Fatal("token hash length mismatch")
	}

	// 10. Local dev mail capture MUST return 403 Forbidden in production config!
	prodCfg := *cfg
	prodCfg.AppEnv = "production"
	prodOrgSvc := org.NewService(pool, &prodCfg, c, hub, mailer, logger)
	if _, err := prodOrgSvc.ListCapturedEmails(ctx, ownerActor); err == nil {
		t.Fatal("dev mail capture MUST be locked down in production!")
	}
}
