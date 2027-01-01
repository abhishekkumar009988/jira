package auth_test

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/projectos/api/internal/authorization"
	"github.com/projectos/api/internal/cache"
	"github.com/projectos/api/internal/configuration"
	"github.com/projectos/api/internal/email"
	"github.com/projectos/api/internal/events"
	"github.com/projectos/api/internal/org"
	"github.com/projectos/api/internal/realtime"
	"github.com/projectos/api/internal/workers"
)

// startLocalSMTPServer spins up a lightweight loopback-only SMTP capture server (zero external mail).
func startLocalSMTPServer(t *testing.T) (host string, port int, received *[]string, closeFn func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen smtp: %v", err)
	}
	var mu sync.Mutex
	msgs := []string{}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				rd := bufio.NewReader(c)
				_, _ = io.WriteString(c, "220 projectos.local SMTP ready\r\n")
				inData := false
				var buf strings.Builder
				for {
					line, err := rd.ReadString('\n')
					if err != nil {
						return
					}
					if inData {
						if strings.TrimRight(line, "\r\n") == "." {
							mu.Lock()
							msgs = append(msgs, buf.String())
							mu.Unlock()
							buf.Reset()
							inData = false
							_, _ = io.WriteString(c, "250 OK queued locally\r\n")
						} else {
							buf.WriteString(line)
						}
						continue
					}
					up := strings.ToUpper(strings.TrimSpace(line))
					switch {
					case strings.HasPrefix(up, "EHLO"), strings.HasPrefix(up, "HELO"):
						_, _ = io.WriteString(c, "250-projectos.local\r\n250 OK\r\n")
					case strings.HasPrefix(up, "MAIL FROM"), strings.HasPrefix(up, "RCPT TO"):
						_, _ = io.WriteString(c, "250 OK\r\n")
					case strings.HasPrefix(up, "DATA"):
						inData = true
						_, _ = io.WriteString(c, "354 Start mail input\r\n")
					case strings.HasPrefix(up, "QUIT"):
						_, _ = io.WriteString(c, "221 Bye\r\n")
						return
					default:
						_, _ = io.WriteString(c, "250 OK\r\n")
					}
				}
			}(conn)
		}
	}()
	addr := ln.Addr().(*net.TCPAddr)
	return "127.0.0.1", addr.Port, &msgs, func() { _ = ln.Close() }
}

func TestPhase3RC_LocalSMTPAll20Templates(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pg connect: %v", err)
	}
	defer pool.Close()

	host, port, received, closeFn := startLocalSMTPServer(t)
	defer closeFn()

	sender := email.NewSMTPSender(pool, host, port, "", "", "noreply@projectos.local")
	if len(email.Templates) != 20 {
		t.Fatalf("expected 20 email templates, got %d", len(email.Templates))
	}
	for key := range email.Templates {
		msg := email.Render(key, "rc-smtp-test@projectos.local", map[string]string{
			"orgName":   "RC Test Org",
			"actionUrl": "http://localhost:4173/verify-email?token=test123",
			"code":      "123456",
			"detail":    "Local SMTP verification",
		})
		if err := sender.Send(ctx, msg); err != nil {
			t.Fatalf("SMTP send failed for template %s: %v", key, err)
		}
	}
	if len(*received) != 20 {
		t.Fatalf("expected local SMTP server to receive 20 messages, got %d", len(*received))
	}
	var sentCount int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM email_delivery_events WHERE recipient_email='rc-smtp-test@projectos.local' AND provider='smtp' AND status='sent'`).Scan(&sentCount)
	if sentCount < 20 {
		t.Fatalf("expected >=20 sent smtp rows in DB, got %d", sentCount)
	}
	_, _ = pool.Exec(ctx, `DELETE FROM email_delivery_events WHERE recipient_email='rc-smtp-test@projectos.local'`)
	t.Logf("LOCAL_SMTP_VERIFIED templates=20 port=%d received=%d", port, len(*received))
}

func TestPhase3RC_AdminLifecycleReassignDeptTeamFieldPermsAndMatrix(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pg connect: %v", err)
	}
	defer pool.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := &configuration.Config{
		AppEnv:            "testing",
		AppName:           "ProjectOS",
		AppURL:            "http://localhost:4173",
		DataEncryptionKey: "rc-test-encryption-key-must-be-long-enough-2027",
		SessionSecret:     "rc-test-session-secret-must-be-long-enough-2027",
		WebAuthnRPID:      "localhost",
		WebAuthnRPOrigins: []string{"http://localhost:4173"},
	}
	c := cache.New("", logger, nil)
	hub := realtime.NewHub(logger, nil)
	mailer := email.NewLocalCaptureSender(pool)
	orgSvc := org.NewService(pool, cfg, c, hub, mailer, logger)

	tag := uuid.NewString()[:8]
	mkUser := func(label string) string {
		var uid string
		em := fmt.Sprintf("rc.%s.%s@example.com", label, tag)
		err := pool.QueryRow(ctx, `
			INSERT INTO users (email, full_name, display_name, account_status, email_verified_at)
			VALUES ($1,$2,$2,'active',NOW()) RETURNING id
		`, em, "RC "+label+" "+tag).Scan(&uid)
		if err != nil {
			t.Fatalf("create user %s: %v", label, err)
		}
		return uid
	}
	ownerID := mkUser("owner")
	dev1ID := mkUser("dev1")
	dev2ID := mkUser("dev2")
	betaUserID := mkUser("betauser")

	ownerBase := authorization.Actor{UserID: ownerID, RoleKey: "owner", RoleRank: 1000, Capabilities: []string{"*"}}
	alphaOrg, err := orgSvc.CreateOrganization(ctx, ownerBase, org.CreateOrgInput{Name: "RC Alpha " + tag, Slug: "rc-alpha-" + tag})
	if err != nil {
		t.Fatalf("create alpha org: %v", err)
	}
	alphaID := alphaOrg["id"].(string)
	betaOrg, err := orgSvc.CreateOrganization(ctx, authorization.Actor{UserID: betaUserID, RoleKey: "owner", RoleRank: 1000, Capabilities: []string{"*"}}, org.CreateOrgInput{Name: "RC Beta " + tag, Slug: "rc-beta-" + tag})
	if err != nil {
		t.Fatalf("create beta org: %v", err)
	}
	betaID := betaOrg["id"].(string)
	_ = betaID

	var devRoleID string
	_ = pool.QueryRow(ctx, `SELECT id FROM roles WHERE organization_id IS NULL AND key='developer'`).Scan(&devRoleID)
	_, _ = pool.Exec(ctx, `INSERT INTO memberships (organization_id, user_id, role_id, status) VALUES ($1,$2,$3,'active'), ($1,$4,$3,'active')`, alphaID, dev1ID, devRoleID, dev2ID)
	_, _ = pool.Exec(ctx, `INSERT INTO employee_profiles (organization_id, user_id, phone, location) VALUES ($1,$2,'+91-9999900001','Pune') ON CONFLICT (organization_id, user_id) DO UPDATE SET phone=EXCLUDED.phone, location=EXCLUDED.location`, alphaID, dev1ID)

	owner := authorization.Actor{UserID: ownerID, OrgID: alphaID, RoleKey: "owner", RoleRank: 1000, Capabilities: []string{"*"}}
	devViewer := authorization.Actor{UserID: dev2ID, OrgID: alphaID, RoleKey: "developer", RoleRank: 400, Capabilities: authorization.CapabilitiesForRole("developer")}
	devViewer.Capabilities = append(devViewer.Capabilities, "member.read")

	// 1. Departments: duplicate active name 409 + archive impact + atomic reassign + restore
	d1, err := orgSvc.CreateDepartment(ctx, owner, "Platform Engineering", "PLAT", "Core")
	if err != nil {
		t.Fatalf("create dept1: %v", err)
	}
	d2, err := orgSvc.CreateDepartment(ctx, owner, "Product Quality", "QUAL", "QA")
	if err != nil {
		t.Fatalf("create dept2: %v", err)
	}
	d1ID, d2ID := d1["id"].(string), d2["id"].(string)
	if _, err := orgSvc.CreateDepartment(ctx, owner, "platform engineering", "PLAT2", "Dup"); err == nil {
		t.Fatalf("expected duplicate active department name to fail")
	}
	if err := orgSvc.AssignDeptMember(ctx, owner, d1ID, dev1ID); err != nil {
		t.Fatalf("assign dept member: %v", err)
	}

	// Team + dept link + archive/restore
	tm, err := orgSvc.CreateTeam(ctx, owner, "API", "API Team", "Backend")
	if err != nil {
		t.Fatalf("create team: %v", err)
	}
	tmID := tm["id"].(string)
	_, _ = pool.Exec(ctx, `UPDATE teams SET department_id=$2, lead_user_id=$3 WHERE id=$1`, tmID, d1ID, dev1ID)
	_ = orgSvc.AddTeamMember(ctx, owner, tmID, dev1ID, "lead")

	imp, err := orgSvc.DeptArchiveImpact(ctx, owner, d1ID)
	if err != nil || imp["affectedCount"].(int) != 1 {
		t.Fatalf("expected archive impact count=1, got %v err=%v", imp, err)
	}
	if err := orgSvc.ArchiveDepartment(ctx, owner, d1ID, d2ID); err != nil {
		t.Fatalf("archive dept with reassign: %v", err)
	}
	det2, _ := orgSvc.GetDepartmentDetail(ctx, owner, d2ID)
	if det2["memberCount"].(int) != 1 {
		t.Fatalf("expected dev1 moved to dept2, got %v", det2)
	}
	if err := orgSvc.RestoreDepartment(ctx, owner, d1ID); err != nil {
		t.Fatalf("restore dept: %v", err)
	}
	if err := orgSvc.ArchiveTeam(ctx, owner, tmID); err != nil {
		t.Fatalf("archive team: %v", err)
	}
	if err := orgSvc.RestoreTeam(ctx, owner, tmID); err != nil {
		t.Fatalf("restore team: %v", err)
	}

	// 2. Employee Details: self-manager blocked + field permissions hidden omits JSON keys!
	if err := orgSvc.UpdateEmployeeDetails(ctx, owner, dev1ID, map[string]any{"managerUserId": dev1ID}); err == nil {
		t.Fatalf("expected self-manager cycle to be blocked")
	}
	if err := orgSvc.UpdateEmployeeDetails(ctx, owner, dev1ID, map[string]any{"jobTitle": "Staff Engineer", "employeeCode": "EMP-42", "managerUserId": ownerID}); err != nil {
		t.Fatalf("update employee details: %v", err)
	}
	if err := orgSvc.UpsertFieldPermission(ctx, owner, "developer", "employee", "phone", "hidden"); err != nil {
		t.Fatalf("hide phone field: %v", err)
	}
	hiddenView, err := orgSvc.GetEmployeeDetails(ctx, devViewer, dev1ID)
	if err != nil {
		t.Fatalf("dev get employee details: %v", err)
	}
	if _, leaked := hiddenView["profile"].(map[string]any)["phone"]; leaked {
		t.Fatalf("SECURITY FAILURE: hidden field 'phone' leaked in API response!")
	}
	_ = orgSvc.ResetFieldPermission(ctx, owner, "developer", "employee", "phone")

	// Secondary role assign + remove
	if err := orgSvc.AssignSecondaryRole(ctx, owner, dev1ID, "qa_engineer"); err != nil {
		t.Fatalf("assign secondary role: %v", err)
	}
	if err := orgSvc.RemoveSecondaryRole(ctx, owner, dev1ID, "qa_engineer"); err != nil {
		t.Fatalf("remove secondary role: %v", err)
	}

	// 3. Batch task reassignment: cross-org block, stale concurrency 409, reporter_id preserved!
	var wfID, stID, wtID, projID, wiID string
	if err := pool.QueryRow(ctx, `INSERT INTO workflows (organization_id, key, name) VALUES ($1,'rcwf','RC WF') RETURNING id`, alphaID).Scan(&wfID); err != nil {
		t.Fatalf("insert workflow: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO statuses (organization_id, workflow_id, key, name, category, position) VALUES ($1,$2,'OPEN','Open','in_progress',1) RETURNING id`, alphaID, wfID).Scan(&stID); err != nil {
		t.Fatalf("insert status: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO work_types (organization_id, key, name) VALUES ($1,'bug','Bug') ON CONFLICT (organization_id, key) DO UPDATE SET name=EXCLUDED.name RETURNING id`, alphaID).Scan(&wtID); err != nil {
		t.Fatalf("insert work_type: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO projects (organization_id, workflow_id, key, name, lead_id) VALUES ($1,$2,'RCP','RC Proj',$3) RETURNING id`, alphaID, wfID, dev1ID).Scan(&projID); err != nil {
		t.Fatalf("insert project: %v", err)
	}
	var curUpd time.Time
	err = pool.QueryRow(ctx, `
		INSERT INTO work_items (organization_id, project_id, item_number, item_key, work_type_id, status_id, summary, primary_owner_id, reporter_id, is_blocked, due_date)
		VALUES ($1,$2,1,'RCP-1',$3,$4,'Critical bug',$5,$6,TRUE,CURRENT_DATE - 3)
		RETURNING id, updated_at
	`, alphaID, projID, wtID, stID, dev1ID, ownerID).Scan(&wiID, &curUpd)
	if err != nil {
		t.Fatalf("insert work item: %v", err)
	}

	asn, err := orgSvc.GetEmployeeAssignments(ctx, owner, dev1ID)
	if err != nil {
		t.Fatalf("get assignments: %v", err)
	}
	sm := asn["summary"].(map[string]int)
	if sm["total"] != 1 || sm["bugs"] != 1 || sm["overdue"] != 1 || sm["blocked"] != 1 || sm["projectOwnershipCount"] != 1 {
		t.Fatalf("unexpected assignment summary: %+v", sm)
	}
	// Cross-org target blocked!
	if _, err := orgSvc.BatchReassignTasks(ctx, owner, dev1ID, []org.BatchReassignItem{{WorkItemID: wiID, ToUserID: &betaUserID}}, nil); err == nil {
		t.Fatalf("SECURITY FAILURE: cross-org task reassignment must be blocked!")
	}
	// Stale expectedUpdatedAt blocked!
	stale := curUpd.Add(-1 * time.Hour).UTC().Format(time.RFC3339Nano)
	if _, err := orgSvc.BatchReassignTasks(ctx, owner, dev1ID, []org.BatchReassignItem{{WorkItemID: wiID, ToUserID: &dev2ID, ExpectedUpdatedAt: &stale}}, nil); err == nil {
		t.Fatalf("expected concurrent modification conflict on stale timestamp")
	}
	// Valid batch reassign + project lead transfer
	fresh := curUpd.UTC().Format(time.RFC3339Nano)
	res, err := orgSvc.BatchReassignTasks(ctx, owner, dev1ID, []org.BatchReassignItem{{WorkItemID: wiID, ToUserID: &dev2ID, ExpectedUpdatedAt: &fresh}}, []org.ProjectLeadTransfer{{ProjectID: projID, ToUserID: &dev2ID}})
	if err != nil || res["reassignedCount"].(int) != 1 || res["projectsTransferred"].(int) != 1 {
		t.Fatalf("valid batch reassign failed: %v %v", res, err)
	}
	var gotReporter, gotOwner string
	_ = pool.QueryRow(ctx, `SELECT reporter_id::text, primary_owner_id::text FROM work_items WHERE id=$1`, wiID).Scan(&gotReporter, &gotOwner)
	if gotReporter != ownerID || gotOwner != dev2ID {
		t.Fatalf("authorship mismatch: reporter=%s (want %s) owner=%s (want %s)", gotReporter, ownerID, gotOwner, dev2ID)
	}

	// 4. Project roles + Custom role matrix update (anti-escalation!)
	if err := orgSvc.UpsertProjectRole(ctx, owner, projID, dev2ID, "qa"); err != nil {
		t.Fatalf("upsert project role: %v", err)
	}
	prList, _ := orgSvc.ListProjectRoles(ctx, owner, projID)
	if len(prList) != 1 {
		t.Fatalf("expected 1 project role, got %d", len(prList))
	}
	if err := orgSvc.DeleteProjectRole(ctx, owner, projID, dev2ID); err != nil {
		t.Fatalf("delete project role: %v", err)
	}
	if _, err := orgSvc.CreateCustomRole(ctx, owner, "rc_custom_"+tag, "RC Custom", "Test", []string{"org.read"}); err != nil {
		t.Fatalf("create custom role: %v", err)
	}
	if err := orgSvc.UpdateCustomRolePermissions(ctx, owner, "rc_custom_"+tag, []string{"org.read", "project.read"}); err != nil {
		t.Fatalf("update custom role matrix: %v", err)
	}
	if err := orgSvc.UpdateCustomRolePermissions(ctx, owner, "developer", []string{"org.read"}); err == nil {
		t.Fatalf("expected system role template edit to be blocked")
	}
	if err := orgSvc.RemoveEmployee(ctx, owner, dev1ID, "End of contract"); err != nil {
		t.Fatalf("remove employee: %v", err)
	}
	// Historical authorship/audit rows still intact!
	var auditCnt int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE organization_id=$1`, alphaID).Scan(&auditCnt)
	if auditCnt < 6 {
		t.Fatalf("expected >=6 immutable audit logs preserved, got %d", auditCnt)
	}
}

func TestPhase3RC_RealtimeOutboxWakeLatency20Samples(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pg connect: %v", err)
	}
	defer pool.Close()

	var orgID string
	_ = pool.QueryRow(ctx, `SELECT id FROM organizations LIMIT 1`).Scan(&orgID)
	if orgID == "" {
		t.Skip("no org seeded")
	}

	var mu sync.Mutex
	sentAt := map[string]time.Time{}
	samples := make([]float64, 0, 20)
	doneCh := make(chan struct{}, 20)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	w := workers.NewOutboxWorker(pool, logger, nil, func(ev events.DomainEvent) {
		mu.Lock()
		if st, ok := sentAt[ev.ID]; ok {
			samples = append(samples, float64(time.Since(st).Microseconds())/1000.0)
			doneCh <- struct{}{}
		}
		mu.Unlock()
	})
	go w.Run(ctx)

	const N = 20
	for i := 0; i < N; i++ {
		evID := uuid.NewString()
		mu.Lock()
		sentAt[evID] = time.Now()
		mu.Unlock()
		_, err := pool.Exec(ctx, `
			INSERT INTO outbox_events (id, organization_id, event_type, aggregate_type, aggregate_id, payload)
			VALUES ($1,$2,'rc.bench','work_item',$1,'{"sample":true}'::jsonb)
		`, evID, orgID)
		if err != nil {
			t.Fatalf("insert outbox sample: %v", err)
		}
		w.Notify()
		select {
		case <-doneCh:
		case <-time.After(3 * time.Second):
			t.Fatalf("sample %d timed out waiting for outbox dispatch", i)
		}
	}
	sort.Float64s(samples)
	var sum float64
	for _, v := range samples {
		sum += v
	}
	pct := func(p float64) float64 {
		idx := int(p*float64(len(samples)-1) + 0.5)
		return samples[idx]
	}
	t.Logf("OUTBOX_WAKE_BENCH samples=%d min=%.2fms avg=%.2fms median=%.2fms p95=%.2fms p99=%.2fms max=%.2fms",
		len(samples), samples[0], sum/float64(len(samples)), pct(0.50), pct(0.95), pct(0.99), samples[len(samples)-1])
	// Clean synthetic bench rows
	for id := range sentAt {
		_, _ = pool.Exec(ctx, `DELETE FROM outbox_events WHERE id=$1`, id)
	}
	_ = strconv.Itoa(N)
}
