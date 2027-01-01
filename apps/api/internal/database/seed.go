package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Fixed deterministic UUIDs for synthetic Phase 2 development seed data.
const (
	SeedOrgID      = "11111111-1111-4111-8111-111111111111"
	SeedWorkflowID = "33333333-3333-4333-8333-333333333301"
	SeedBoardID    = "44444444-4444-4444-8444-444444444401"

	SeedOwnerID   = "22222222-2222-4222-8222-222222222201"
	SeedAdminID   = "22222222-2222-4222-8222-222222222202"
	SeedPMID      = "22222222-2222-4222-8222-222222222203"
	SeedLeadID    = "22222222-2222-4222-8222-222222222204"
	SeedDevID     = "22222222-2222-4222-8222-222222222205"
	SeedQAID      = "22222222-2222-4222-8222-222222222206"
	SeedDevOpsID  = "22222222-2222-4222-8222-222222222207"
	SeedSupportID = "22222222-2222-4222-8222-222222222208"
	SeedClientID  = "22222222-2222-4222-8222-222222222209"
)

// Seed populates deterministic synthetic development data idempotently.
func Seed(ctx context.Context, pool *pgxpool.Pool, extraCount int) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// 1. Organization
	_, err = tx.Exec(ctx, `
		INSERT INTO organizations (id, name, slug, description)
		VALUES ($1, 'ProjectOS Demo Technologies', 'projectos-demo', 'Synthetic development workspace for ProjectOS Phase 2 verification.')
		ON CONFLICT (id) DO NOTHING
	`, SeedOrgID)
	if err != nil {
		return fmt.Errorf("seed org: %w", err)
	}

	// 2. Roles (9 required roles)
	roles := []struct {
		id, key, name, desc string
	}{
		{"55555555-5555-4555-8555-555555555501", "owner", "Company Owner", "Full business, financial, and system visibility"},
		{"55555555-5555-4555-8555-555555555502", "admin", "Administrator", "Organization configuration, security, and access control"},
		{"55555555-5555-4555-8555-555555555503", "project_manager", "Project Manager", "Project planning, sprints, risks, and client delivery"},
		{"55555555-5555-4555-8555-555555555504", "team_lead", "Team Lead", "Technical delivery, reviews, and sprint execution"},
		{"55555555-5555-4555-8555-555555555505", "developer", "Developer", "Task execution, code, PRs, and bug fixing"},
		{"55555555-5555-4555-8555-555555555506", "qa_engineer", "QA Engineer", "Testing, regression suites, and release verification"},
		{"55555555-5555-4555-8555-555555555507", "devops_engineer", "DevOps Engineer", "CI/CD, infrastructure, observability, and rollbacks"},
		{"55555555-5555-4555-8555-555555555508", "support_agent", "Support Agent", "Customer tickets, SLA tracking, and escalations"},
		{"55555555-5555-4555-8555-555555555509", "client", "Client", "External customer portal access (strictly isolated)"},
	}
	roleIDs := make([]string, len(roles))
	for i, r := range roles {
		var resolvedID string
		err = tx.QueryRow(ctx, `
			INSERT INTO roles (id, organization_id, key, name, description, is_system)
			VALUES ($1, NULL, $2, $3, $4, TRUE)
			ON CONFLICT (organization_id, key) DO UPDATE
				SET name = COALESCE(roles.name, EXCLUDED.name)
			RETURNING id
		`, r.id, r.key, r.name, r.desc).Scan(&resolvedID)
		if err != nil {
			return fmt.Errorf("seed role %s: %w", r.key, err)
		}
		roleIDs[i] = resolvedID
	}

	// 3. Permissions catalog
	perms := []struct {
		key, module, desc string
	}{
		{"dashboard.read", "dashboards", "Read role dashboards"},
		{"project.read", "projects", "Read internal projects"},
		{"project.write", "projects", "Create, edit, and archive projects"},
		{"project.read_public", "client_portal", "Read client-visible project status only"},
		{"work_item.read", "work_items", "Read work items"},
		{"work_item.write", "work_items", "Create, update, and transition work items"},
		{"board.read", "boards", "Read Kanban and Scrum boards"},
		{"board.write", "boards", "Reorder and move items across boards"},
		{"search.read", "search", "Search authorized tenant records"},
		{"engineering.read", "engineering", "View engineering previews"},
		{"quality.read", "quality", "View testing and bug previews"},
		{"support.read", "support", "View customer support queues"},
		{"reports.read", "reports", "View analytics and reports"},
		{"team.read", "people", "View team capacity and members"},
		{"client_portal.read", "client_portal", "View simplified client portal"},
	}
	for _, p := range perms {
		_, err = tx.Exec(ctx, `
			INSERT INTO permissions (key, module, description)
			VALUES ($1, $2, $3)
			ON CONFLICT (key) DO NOTHING
		`, p.key, p.module, p.desc)
		if err != nil {
			return fmt.Errorf("seed perm %s: %w", p.key, err)
		}
	}

	// 4. Synthetic users & memberships
	users := []struct {
		id, email, full, display, title, dept, roleID string
	}{
		{SeedOwnerID, "arjun.mehta@demo.projectos.local", "Arjun Mehta", "Arjun Mehta", "Founder & CEO", "Executive", roleIDs[0]},
		{SeedAdminID, "neha.kapoor@demo.projectos.local", "Neha Kapoor", "Neha Kapoor", "Workspace Administrator", "Platform Ops", roleIDs[1]},
		{SeedPMID, "rohan.verma@demo.projectos.local", "Rohan Verma", "Rohan Verma", "Senior Project Manager", "Delivery", roleIDs[2]},
		{SeedLeadID, "simran.gill@demo.projectos.local", "Simran Gill", "Simran Gill", "Engineering Team Lead", "Engineering", roleIDs[3]},
		{SeedDevID, "aman.sharma@demo.projectos.local", "Aman Sharma", "Aman Sharma", "Full-Stack Developer", "Engineering", roleIDs[4]},
		{SeedQAID, "priya.nair@demo.projectos.local", "Priya Nair", "Priya Nair", "QA Engineer", "Quality", roleIDs[5]},
		{SeedDevOpsID, "kabir.singh@demo.projectos.local", "Kabir Singh", "Kabir Singh", "DevOps Engineer", "Infrastructure", roleIDs[6]},
		{SeedSupportID, "ananya.das@demo.projectos.local", "Ananya Das", "Ananya Das", "Customer Support Lead", "Support", roleIDs[7]},
		{SeedClientID, "vikram.client@demo.projectos.local", "Vikram Joshi (Sample Client)", "Vikram Joshi", "Client Stakeholder", "External", roleIDs[8]},
	}
	for _, u := range users {
		_, err = tx.Exec(ctx, `
			INSERT INTO users (id, email, full_name, display_name, job_title, department)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (id) DO NOTHING
		`, u.id, u.email, u.full, u.display, u.title, u.dept)
		if err != nil {
			return fmt.Errorf("seed user %s: %w", u.email, err)
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO memberships (organization_id, user_id, role_id, status)
			VALUES ($1, $2, $3, 'active')
			ON CONFLICT (organization_id, user_id) DO NOTHING
		`, SeedOrgID, u.id, u.roleID)
		if err != nil {
			return fmt.Errorf("seed membership %s: %w", u.email, err)
		}
	}

	// 5. Teams
	teams := []struct {
		id, key, name, desc, lead string
	}{
		{"66666666-6666-4666-8666-666666666601", "CORE", "Core Engineering", "Backend, web, and platform infrastructure", SeedLeadID},
		{"66666666-6666-4666-8666-666666666602", "QA", "Quality Assurance", "Manual & automated release validation", SeedQAID},
		{"66666666-6666-4666-8666-666666666603", "OPS", "Support & Delivery", "Customer onboarding, SLA, and escalations", SeedSupportID},
	}
	for _, t := range teams {
		_, err = tx.Exec(ctx, `
			INSERT INTO teams (id, organization_id, key, name, description, lead_user_id)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (id) DO NOTHING
		`, t.id, SeedOrgID, t.key, t.name, t.desc, t.lead)
		if err != nil {
			return fmt.Errorf("seed team %s: %w", t.key, err)
		}
	}

	// 6. Default workflow + 8 statuses + valid transitions
	_, err = tx.Exec(ctx, `
		INSERT INTO workflows (id, organization_id, key, name, description, is_default)
		VALUES ($1, $2, 'default_delivery', 'Default Delivery Workflow', '8-stage engineering delivery workflow with Blocked handled as a flag.', TRUE)
		ON CONFLICT (id) DO NOTHING
	`, SeedWorkflowID, SeedOrgID)
	if err != nil {
		return fmt.Errorf("seed workflow: %w", err)
	}

	statuses := []struct {
		id, key, name, category, color string
		pos                            int
		initial, terminal              bool
	}{
		{"77777777-7777-4777-8777-777777777701", "BACKLOG", "Backlog", "todo", "#667085", 0, true, false},
		{"77777777-7777-4777-8777-777777777702", "TODO", "To Do", "todo", "#475467", 1, false, false},
		{"77777777-7777-4777-8777-777777777703", "IN_PROGRESS", "In Progress", "in_progress", "#3157D5", 2, false, false},
		{"77777777-7777-4777-8777-777777777704", "CODE_REVIEW", "Code Review", "review", "#6941C6", 3, false, false},
		{"77777777-7777-4777-8777-777777777705", "READY_FOR_QA", "Ready for QA", "review", "#0E7490", 4, false, false},
		{"77777777-7777-4777-8777-777777777706", "TESTING", "Testing", "review", "#B45309", 5, false, false},
		{"77777777-7777-4777-8777-777777777707", "READY_FOR_RELEASE", "Ready for Release", "review", "#175CD3", 6, false, false},
		{"77777777-7777-4777-8777-777777777708", "DONE", "Done", "done", "#15803D", 7, false, true},
	}
	for _, s := range statuses {
		_, err = tx.Exec(ctx, `
			INSERT INTO statuses (id, organization_id, workflow_id, key, name, category, color, position, is_initial, is_terminal)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			ON CONFLICT (id) DO NOTHING
		`, s.id, SeedOrgID, SeedWorkflowID, s.key, s.name, s.category, s.color, s.pos, s.initial, s.terminal)
		if err != nil {
			return fmt.Errorf("seed status %s: %w", s.key, err)
		}
	}

	// Global transitions (from_status_id NULL) allow agile board movement across workflow stages while keeping
	// every transition explicitly database-validated against the workflow definition.
	for _, s := range statuses {
		_, err = tx.Exec(ctx, `
			INSERT INTO transitions (organization_id, workflow_id, from_status_id, to_status_id, name)
			VALUES ($1, $2, NULL, $3, $4)
			ON CONFLICT DO NOTHING
		`, SeedOrgID, SeedWorkflowID, s.id, "Move to "+s.name)
		if err != nil {
			return fmt.Errorf("seed transition to %s: %w", s.key, err)
		}
	}

	// 7. Work Types
	workTypes := []struct {
		id, key, name, color, icon string
	}{
		{"88888888-8888-4888-8888-888888888801", "epic", "Epic", "#6941C6", "layers"},
		{"88888888-8888-4888-8888-888888888802", "story", "Story", "#15803D", "bookmark"},
		{"88888888-8888-4888-8888-888888888803", "task", "Task", "#3157D5", "check-square"},
		{"88888888-8888-4888-8888-888888888804", "subtask", "Subtask", "#175CD3", "git-branch"},
		{"88888888-8888-4888-8888-888888888805", "bug", "Bug", "#B42318", "bug"},
		{"88888888-8888-4888-8888-888888888806", "improvement", "Improvement", "#0E7490", "sparkles"},
		{"88888888-8888-4888-8888-888888888807", "spike", "Spike", "#B45309", "flask-conical"},
		{"88888888-8888-4888-8888-888888888808", "incident", "Incident", "#912018", "siren"},
	}
	for _, wt := range workTypes {
		_, err = tx.Exec(ctx, `
			INSERT INTO work_types (id, organization_id, key, name, color, icon, is_system)
			VALUES ($1, NULL, $2, $3, $4, $5, TRUE)
			ON CONFLICT (id) DO NOTHING
		`, wt.id, wt.key, wt.name, wt.color, wt.icon)
		if err != nil {
			return fmt.Errorf("seed work_type %s: %w", wt.key, err)
		}
	}

	// 8. Five required synthetic projects
	now := time.Now().UTC()
	projects := []struct {
		id, key, name, desc, cat, tmpl, status, prio, vis, lead, client string
		start, target                                                   string
		planned                                                         float64
		lastCounter                                                     int
	}{
		{"99999999-9999-4999-8999-999999999901", "STAR", "Star Investigator", "Insurance verification & synthetic document OCR workflow (local-only pilot).", "InsurTech", "kanban", "at_risk", "critical", "client_visible", SeedPMID, "Star Claims (Synthetic)", "2026-10-01", "2027-02-15", 82.0, 503},
		{"99999999-9999-4999-8999-999999999902", "PLANT", "Plantit Garden", "E-commerce storefront, payments verification, and OTP delivery reliability.", "E-Commerce", "scrum", "active", "high", "client_visible", SeedPMID, "Plantit Retail (Synthetic)", "2026-11-01", "2027-03-01", 65.0, 102},
		{"99999999-9999-4999-8999-999999999903", "BILL", "Survey Billing", "Field billing application with offline synchronization and PDF invoice accuracy.", "Business Operations", "software_development", "delayed", "high", "internal", SeedLeadID, "Survey Field Ops (Synthetic)", "2026-09-15", "2027-01-20", 88.0, 102},
		{"99999999-9999-4999-8999-999999999904", "HRM", "HRM Portal", "Employee onboarding, leave calendars, and skill-capacity tracking.", "Internal Platform", "kanban", "active", "medium", "internal", SeedPMID, "Internal", "2026-11-10", "2027-04-15", 45.0, 12},
		{"99999999-9999-4999-8999-999999999905", "EXAM", "SecureExam", "Proctored assessment platform foundation and session integrity reporting.", "EdTech", "scrum", "active", "medium", "client_visible", SeedLeadID, "Apex Education (Synthetic)", "2026-12-01", "2027-05-01", 30.0, 12},
	}
	for _, p := range projects {
		_, err = tx.Exec(ctx, `
			INSERT INTO projects (
				id, organization_id, workflow_id, key, name, description, category, template,
				status, priority, visibility, lead_id, client_name, start_date, target_date,
				planned_progress_pct, created_by
			) VALUES (
				$1, $2, $3, $4, $5, $6, $7, $8,
				$9, $10, $11, $12, $13, $14::date, $15::date,
				$16, $17
			) ON CONFLICT (id) DO NOTHING
		`, p.id, SeedOrgID, SeedWorkflowID, p.key, p.name, p.desc, p.cat, p.tmpl,
			p.status, p.prio, p.vis, p.lead, p.client, p.start, p.target, p.planned, SeedOwnerID)
		if err != nil {
			return fmt.Errorf("seed project %s: %w", p.key, err)
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO project_counters (organization_id, project_id, last_number)
			VALUES ($1, $2, $3)
			ON CONFLICT (project_id) DO NOTHING
		`, SeedOrgID, p.id, p.lastCounter)
		if err != nil {
			return fmt.Errorf("seed counter %s: %w", p.key, err)
		}
	}

	// 9. Default organization-wide Kanban board (8 columns)
	_, err = tx.Exec(ctx, `
		INSERT INTO boards (id, organization_id, project_id, name, description, is_default)
		VALUES ($1, $2, NULL, 'Portfolio Delivery Board', 'Cross-project Kanban view across all 8 delivery stages.', TRUE)
		ON CONFLICT (id) DO NOTHING
	`, SeedBoardID, SeedOrgID)
	if err != nil {
		return fmt.Errorf("seed board: %w", err)
	}
	for _, s := range statuses {
		colID := fmt.Sprintf("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaa0%d", s.pos+1)
		var wip *int
		switch s.key {
		case "IN_PROGRESS":
			v := 6
			wip = &v
		case "CODE_REVIEW":
			v := 4
			wip = &v
		case "TESTING":
			v := 4
			wip = &v
		}
		colKey := map[string]string{
			"BACKLOG": "backlog", "TODO": "todo", "IN_PROGRESS": "in_progress", "CODE_REVIEW": "code_review",
			"READY_FOR_QA": "ready_for_qa", "TESTING": "testing", "READY_FOR_RELEASE": "ready_for_release", "DONE": "done",
		}[s.key]
		_, err = tx.Exec(ctx, `
			INSERT INTO board_columns (id, organization_id, board_id, key, name, position, wip_limit)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (id) DO NOTHING
		`, colID, SeedOrgID, SeedBoardID, colKey, s.name, s.pos, wip)
		if err != nil {
			return fmt.Errorf("seed column %s: %w", s.key, err)
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO column_statuses (organization_id, column_id, status_id, is_default)
			VALUES ($1, $2, $3, TRUE)
			ON CONFLICT (column_id, status_id) DO NOTHING
		`, SeedOrgID, colID, s.id)
		if err != nil {
			return fmt.Errorf("seed column_status %s: %w", s.key, err)
		}
	}

	// 10. Labels
	labels := []struct {
		id, name, color string
	}{
		{"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbb01", "ocr", "#3157D5"},
		{"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbb02", "local-only", "#912018"},
		{"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbb03", "payments", "#15803D"},
		{"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbb04", "offline-sync", "#6941C6"},
		{"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbb05", "pdf-export", "#B45309"},
		{"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbb06", "regression", "#B42318"},
		{"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbb07", "performance", "#0E7490"},
	}
	for _, l := range labels {
		_, err = tx.Exec(ctx, `
			INSERT INTO labels (id, organization_id, name, color)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (id) DO NOTHING
		`, l.id, SeedOrgID, l.name, l.color)
		if err != nil {
			return fmt.Errorf("seed label %s: %w", l.name, err)
		}
	}

	// 11. Core synthetic work items (STAR-501..BILL-102 + supporting items)
	items := []struct {
		id, projID, wtID, statusID, key, summary, desc, ac, prio, sev string
		num                                                           int
		blocked                                                       bool
		blockedReason                                                 *string
		owner, reviewer, qa, component, sprint                        string
		due                                                           string
		points                                                        float64
		pos                                                           float64
		labelIDs                                                      []string
	}{
		{
			id: "cccccccc-cccc-4ccc-8ccc-cccccccccc01", projID: projects[0].id, wtID: workTypes[4].id, statusID: statuses[2].id,
			num: 501, key: "STAR-501",
			summary: "PAN holder name extraction failure",
			desc: "When a synthetic PAN sample is uploaded, the holder name field remains empty or picks up the father's name instead. Original documents MUST stay local-only.",
			ac: "1. Clear synthetic PAN samples return the holder name.\n2. PAN number maps to the PAN field.\n3. Father name is never confused with holder name.\n4. Low-confidence results request manual review.\n5. Existing RC extraction tests pass.\n6. Sensitive documents stay local.",
			prio: "critical", sev: "blocker", blocked: false, owner: SeedDevID, reviewer: SeedLeadID, qa: SeedQAID,
			component: "ocr-engine", sprint: "Sprint 14", due: now.AddDate(0, 0, 3).Format("2006-01-02"), points: 5, pos: 1000,
			labelIDs: []string{labels[0].id, labels[1].id, labels[5].id},
		},
		{
			id: "cccccccc-cccc-4ccc-8ccc-cccccccccc02", projID: projects[0].id, wtID: workTypes[4].id, statusID: statuses[3].id,
			num: 502, key: "STAR-502",
			summary: "Vehicle registration date mapped incorrectly",
			desc: "Synthetic RC cards with DD/MM/YYYY formatting occasionally parse as MM/DD/YYYY in the date normalizer.",
			ac: "All Indian RC date formats normalize deterministically to ISO-8601 UTC date strings.",
			prio: "high", sev: "major", blocked: false, owner: SeedDevID, reviewer: SeedLeadID, qa: SeedQAID,
			component: "rc-parser", sprint: "Sprint 14", due: now.AddDate(0, 0, 5).Format("2006-01-02"), points: 3, pos: 1000,
			labelIDs: []string{labels[0].id},
		},
		{
			id: "cccccccc-cccc-4ccc-8ccc-cccccccccc03", projID: projects[0].id, wtID: workTypes[4].id, statusID: statuses[4].id,
			num: 503, key: "STAR-503",
			summary: "PDF report A4 alignment issue",
			desc: "Table headers clip slightly on the right margin when exporting multi-page synthetic investigation reports to A4 PDF.",
			ac: "Zero clipped columns across English, Hindi, and Punjabi synthetic test reports.",
			prio: "medium", sev: "major", blocked: false, owner: SeedLeadID, reviewer: SeedDevID, qa: SeedQAID,
			component: "pdf-renderer", sprint: "Sprint 14", due: now.AddDate(0, 0, 7).Format("2006-01-02"), points: 2, pos: 1000,
			labelIDs: []string{labels[4].id},
		},
		{
			id: "cccccccc-cccc-4ccc-8ccc-cccccccccc04", projID: projects[1].id, wtID: workTypes[4].id, statusID: statuses[5].id,
			num: 101, key: "PLANT-101",
			summary: "Payment confirmation mismatch",
			desc: "Webhook confirmation retries could temporarily show pending status after verified synthetic capture.",
			ac: "Idempotent webhook processing prevents duplicate orders and keeps confirmation state consistent.",
			prio: "critical", sev: "critical", blocked: true, blockedReason: ptr("Waiting on sandbox webhook replay fixture from gateway team"),
			owner: SeedDevID, reviewer: SeedLeadID, qa: SeedQAID,
			component: "checkout", sprint: "Sprint 9", due: now.AddDate(0, 0, 2).Format("2006-01-02"), points: 8, pos: 1000,
			labelIDs: []string{labels[2].id},
		},
		{
			id: "cccccccc-cccc-4ccc-8ccc-cccccccccc05", projID: projects[1].id, wtID: workTypes[4].id, statusID: statuses[1].id,
			num: 102, key: "PLANT-102",
			summary: "OTP delivery delay",
			desc: "Simulated peak traffic shows elevated p95 latency on synthetic OTP dispatch queue.",
			ac: "Dispatch p95 under 2 seconds with clean retry backoff and fallback observability.",
			prio: "high", sev: "major", blocked: false, owner: SeedDevOpsID, reviewer: SeedLeadID, qa: SeedQAID,
			component: "notifications", sprint: "Sprint 9", due: now.AddDate(0, 0, 6).Format("2006-01-02"), points: 5, pos: 1000,
			labelIDs: []string{labels[6].id},
		},
		{
			id: "cccccccc-cccc-4ccc-8ccc-cccccccccc06", projID: projects[2].id, wtID: workTypes[4].id, statusID: statuses[2].id,
			num: 101, key: "BILL-101",
			summary: "Duplicate invoice number prevention",
			desc: "Offline bill drafts must not allocate colliding invoice numbers when synced concurrently.",
			ac: "Server-authoritative sequence allocation guarantees globally unique invoice numbers per organization.",
			prio: "critical", sev: "blocker", blocked: false, owner: SeedLeadID, reviewer: SeedDevOpsID, qa: SeedQAID,
			component: "billing-core", sprint: "Sprint 11", due: now.AddDate(0, 0, 4).Format("2006-01-02"), points: 5, pos: 2000,
			labelIDs: []string{labels[3].id},
		},
		{
			id: "cccccccc-cccc-4ccc-8ccc-cccccccccc07", projID: projects[2].id, wtID: workTypes[4].id, statusID: statuses[0].id,
			num: 102, key: "BILL-102",
			summary: "Offline bill synchronization conflict",
			desc: "Conflicting edits between two field devices must surface a side-by-side resolution prompt without silent overwrites.",
			ac: "409 version conflicts preserve local drafts and record audit events.",
			prio: "high", sev: "major", blocked: true, blockedReason: ptr("Requires final UX review of conflict resolution modal"),
			owner: SeedDevID, reviewer: SeedPMID, qa: SeedQAID,
			component: "sync-engine", sprint: "Sprint 11", due: now.AddDate(0, 0, 10).Format("2006-01-02"), points: 8, pos: 1000,
			labelIDs: []string{labels[3].id},
		},
		{
			id: "cccccccc-cccc-4ccc-8ccc-cccccccccc08", projID: projects[3].id, wtID: workTypes[2].id, statusID: statuses[7].id,
			num: 11, key: "HRM-11",
			summary: "Employee offboarding ownership transfer checklist",
			desc: "Ensure projects, tasks, and open approvals are explicitly reassigned before closing a membership.",
			ac: "Offboarding blocks completion until zero active items belong solely to the departing user.",
			prio: "medium", sev: "minor", blocked: false, owner: SeedAdminID, reviewer: SeedPMID, qa: SeedQAID,
			component: "people", sprint: "Sprint 5", due: now.AddDate(0, 0, -2).Format("2006-01-02"), points: 3, pos: 1000,
			labelIDs: []string{},
		},
		{
			id: "cccccccc-cccc-4ccc-8ccc-cccccccccc09", projID: projects[3].id, wtID: workTypes[1].id, statusID: statuses[6].id,
			num: 12, key: "HRM-12",
			summary: "Leave calendar holiday import",
			desc: "Allow admins to import regional holidays so intelligent reminders respect team non-working days.",
			ac: "Holiday calendar supports CSV import with preview and duplicate detection.",
			prio: "low", sev: "minor", blocked: false, owner: SeedDevID, reviewer: SeedPMID, qa: SeedQAID,
			component: "calendar", sprint: "Sprint 6", due: now.AddDate(0, 0, 14).Format("2006-01-02"), points: 3, pos: 1000,
			labelIDs: []string{},
		},
		{
			id: "cccccccc-cccc-4ccc-8ccc-cccccccccc10", projID: projects[4].id, wtID: workTypes[2].id, statusID: statuses[1].id,
			num: 11, key: "EXAM-11",
			summary: "Session heartbeat recovery audit",
			desc: "Verify proctored session state recovers gracefully across brief network drops without losing answers.",
			ac: "Reconnect within 60s resumes exact question state and records network event.",
			prio: "high", sev: "major", blocked: false, owner: SeedDevOpsID, reviewer: SeedLeadID, qa: SeedQAID,
			component: "session-engine", sprint: "Sprint 3", due: now.AddDate(0, 0, 12).Format("2006-01-02"), points: 5, pos: 2000,
			labelIDs: []string{labels[6].id},
		},
		{
			id: "cccccccc-cccc-4ccc-8ccc-cccccccccc11", projID: projects[4].id, wtID: workTypes[5].id, statusID: statuses[7].id,
			num: 12, key: "EXAM-12",
			summary: "Multilingual Devanagari and Gurmukhi font verification",
			desc: "Validate zero clipping on Hindi and Punjabi question cards at 125% and 150% zoom levels.",
			ac: "Verified with Noto Sans Devanagari and Noto Sans Gurmukhi locally bundled.",
			prio: "medium", sev: "minor", blocked: false, owner: SeedQAID, reviewer: SeedPMID, qa: SeedQAID,
			component: "ui", sprint: "Sprint 3", due: now.AddDate(0, 0, -1).Format("2006-01-02"), points: 2, pos: 2000,
			labelIDs: []string{},
		},
		{
			id: "cccccccc-cccc-4ccc-8ccc-cccccccccc12", projID: projects[0].id, wtID: workTypes[3].id, statusID: statuses[7].id,
			num: 500, key: "STAR-500",
			summary: "Prepare synthetic PAN test fixtures",
			desc: "Generate 20 synthetic, non-real PAN card fixtures for OCR regression testing.",
			ac: "Zero real citizen identifiers; all fixtures clearly watermarked SYNTHETIC.",
			prio: "medium", sev: "minor", blocked: false, owner: SeedQAID, reviewer: SeedLeadID, qa: SeedQAID,
			component: "fixtures", sprint: "Sprint 14", due: now.AddDate(0, 0, -4).Format("2006-01-02"), points: 2, pos: 3000,
			labelIDs: []string{labels[1].id},
		},
	}

	for _, it := range items {
		_, err = tx.Exec(ctx, `
			INSERT INTO work_items (
				id, organization_id, project_id, item_number, item_key, work_type_id, status_id,
				summary, description, acceptance_criteria, priority, severity, is_blocked, blocked_reason,
				primary_owner_id, reporter_id, reviewer_id, qa_owner_id, component, sprint_name,
				due_date, story_points, original_estimate_minutes, remaining_estimate_minutes, board_position
			) VALUES (
				$1, $2, $3, $4, $5, $6, $7,
				$8, $9, $10, $11, $12, $13, $14,
				$15, $16, $17, $18, $19, $20,
				$21::date, $22, $23, $24, $25
			) ON CONFLICT (id) DO NOTHING
		`, it.id, SeedOrgID, it.projID, it.num, it.key, it.wtID, it.statusID,
			it.summary, it.desc, it.ac, it.prio, it.sev, it.blocked, it.blockedReason,
			it.owner, SeedPMID, it.reviewer, it.qa, it.component, it.sprint,
			it.due, it.points, int(it.points*120), int(it.points*60), it.pos)
		if err != nil {
			return fmt.Errorf("seed work_item %s: %w", it.key, err)
		}
		for _, lid := range it.labelIDs {
			_, err = tx.Exec(ctx, `
				INSERT INTO work_item_labels (organization_id, work_item_id, label_id)
				VALUES ($1, $2, $3)
				ON CONFLICT DO NOTHING
			`, SeedOrgID, it.id, lid)
			if err != nil {
				return fmt.Errorf("seed work_item_label %s: %w", it.key, err)
			}
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO work_item_assignments (organization_id, work_item_id, user_id, assignment_role)
			VALUES ($1, $2, $3, 'primary_owner')
			ON CONFLICT DO NOTHING
		`, SeedOrgID, it.id, it.owner)
		if err != nil {
			return fmt.Errorf("seed assignment %s: %w", it.key, err)
		}
	}

	// Comments & status history on STAR-501
	_, err = tx.Exec(ctx, `
		INSERT INTO comments (id, organization_id, work_item_id, author_id, body, is_internal)
		VALUES
			('dddddddd-dddd-4ddd-8ddd-dddddddddd01', $1, 'cccccccc-cccc-4ccc-8ccc-cccccccccc01', $2,
			 'Reproduced on 3 synthetic PAN samples. The line immediately below the card header is being matched instead of the holder name label anchor.', TRUE),
			('dddddddd-dddd-4ddd-8ddd-dddddddddd02', $1, 'cccccccc-cccc-4ccc-8ccc-cccccccccc01', $3,
			 'Confirmed local-only policy: do NOT send any raw images to external AI APIs during debugging.', TRUE)
		ON CONFLICT (id) DO NOTHING
	`, SeedOrgID, SeedDevID, SeedQAID)
	if err != nil {
		return fmt.Errorf("seed comments: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO status_history (id, organization_id, work_item_id, from_status_id, to_status_id, changed_by, comment)
		VALUES
			('eeeeeeee-eeee-4eee-8eee-eeeeeeeeee01', $1, 'cccccccc-cccc-4ccc-8ccc-cccccccccc01', $2, $3, $4, 'Prioritized for Sprint 14'),
			('eeeeeeee-eeee-4eee-8eee-eeeeeeeeee02', $1, 'cccccccc-cccc-4ccc-8ccc-cccccccccc01', $3, $5, $6, 'Started root-cause analysis')
		ON CONFLICT (id) DO NOTHING
	`, SeedOrgID, statuses[0].id, statuses[1].id, SeedPMID, statuses[2].id, SeedDevID)
	if err != nil {
		return fmt.Errorf("seed status_history: %w", err)
	}

	// Activity logs
	_, err = tx.Exec(ctx, `
		INSERT INTO activity_logs (id, organization_id, project_id, entity_type, entity_id, entity_key, action, actor_id, summary)
		VALUES
			('ffffffff-ffff-4fff-8fff-ffffffffff01', $1, $2, 'work_item', 'cccccccc-cccc-4ccc-8ccc-cccccccccc01', 'STAR-501', 'status_changed', $3, 'Moved STAR-501 to In Progress'),
			('ffffffff-ffff-4fff-8fff-ffffffffff02', $1, $4, 'work_item', 'cccccccc-cccc-4ccc-8ccc-cccccccccc04', 'PLANT-101', 'flagged_blocked', $5, 'Flagged PLANT-101 as blocked awaiting webhook fixture'),
			('ffffffff-ffff-4fff-8fff-ffffffffff03', $1, $6, 'work_item', 'cccccccc-cccc-4ccc-8ccc-cccccccccc06', 'BILL-101', 'commented', $7, 'Documented server-authoritative invoice sequence invariant')
		ON CONFLICT (id) DO NOTHING
	`, SeedOrgID, projects[0].id, SeedDevID, projects[1].id, SeedPMID, projects[2].id, SeedLeadID)
	if err != nil {
		return fmt.Errorf("seed activity: %w", err)
	}

	// Notifications
	_, err = tx.Exec(ctx, `
		INSERT INTO notifications (id, organization_id, recipient_id, kind, title, body, entity_type, entity_id, dedupe_key)
		VALUES
			('12121212-1212-4121-8121-121212121201', $1, $2, 'risk_alert', 'Star Investigator at risk', 'Planned progress is 82% while verified work items remain behind.', 'project', $3, 'seed-star-risk'),
			('12121212-1212-4121-8121-121212121202', $1, $2, 'blocked', 'PLANT-101 marked blocked', 'Waiting on sandbox webhook replay fixture from gateway team.', 'work_item', 'cccccccc-cccc-4ccc-8ccc-cccccccccc04', 'seed-plant-101-blocked'),
			('12121212-1212-4121-8121-121212121203', $1, $2, 'system', 'Development Workspace Active', 'Connected to PostgreSQL with synthetic Phase 2 data. AI provider is disabled by default.', 'organization', $1, 'seed-dev-notice')
		ON CONFLICT DO NOTHING
	`, SeedOrgID, SeedOwnerID, projects[0].id)
	if err != nil {
		return fmt.Errorf("seed notifications: %w", err)
	}

	// Default preferences for Owner
	_, err = tx.Exec(ctx, `
		INSERT INTO user_preferences (organization_id, user_id, theme, reduced_motion, sidebar_collapsed, locale, density)
		VALUES ($1, $2, 'light', 'no-preference', FALSE, 'en', 'comfortable')
		ON CONFLICT (organization_id, user_id) DO NOTHING
	`, SeedOrgID, SeedOwnerID)
	if err != nil {
		return fmt.Errorf("seed preferences: %w", err)
	}

	// Optional bulk synthetic dataset for EXPLAIN ANALYZE / performance testing
	if extraCount > 0 {
		for i := 1; i <= extraCount; i++ {
			proj := projects[i%len(projects)]
			st := statuses[i%len(statuses)]
			wt := workTypes[i%len(workTypes)]
			var num int
			err = tx.QueryRow(ctx, `
				INSERT INTO project_counters (organization_id, project_id, last_number, updated_at)
				VALUES ($1, $2, 1, NOW())
				ON CONFLICT (project_id) DO UPDATE
				SET last_number = project_counters.last_number + 1, updated_at = NOW()
				RETURNING last_number
			`, SeedOrgID, proj.id).Scan(&num)
			if err != nil {
				return fmt.Errorf("bulk counter %d: %w", i, err)
			}
			key := fmt.Sprintf("%s-%d", proj.key, num)
			_, err = tx.Exec(ctx, `
				INSERT INTO work_items (
					organization_id, project_id, item_number, item_key, work_type_id, status_id,
					summary, description, priority, severity, primary_owner_id, reporter_id, board_position
				) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'major', $10, $11, $12)
			`, SeedOrgID, proj.id, num, key, wt.id, st.id,
				fmt.Sprintf("Synthetic workload item %d for %s", i, proj.name),
				"Generated deterministically for local PostgreSQL indexing and EXPLAIN ANALYZE verification.",
				[]string{"low", "medium", "high", "critical"}[i%4],
				SeedDevID, SeedPMID, float64(num*10))
			if err != nil {
				return fmt.Errorf("bulk item %d: %w", i, err)
			}
		}
	}

	return tx.Commit(ctx)
}

func ptr(s string) *string { return &s }
