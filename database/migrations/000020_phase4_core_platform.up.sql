-- 000020_phase4_core_platform.up.sql
-- Additive Phase 4 schema: templates, favorites, settings, sprints, milestones,
-- custom fields, time tracking, saved views, attachments, reactions, reminders,
-- bulk jobs, workflow drafts, trash ledger, and additive columns on work_items/comments.

-- 1. Project Templates (12 system templates + org-scoped custom templates)
CREATE TABLE project_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID REFERENCES organizations(id) ON DELETE CASCADE,
    key TEXT NOT NULL CHECK (key ~ '^[a-z][a-z0-9_]{1,48}$'),
    name TEXT NOT NULL CHECK (char_length(trim(name)) BETWEEN 2 AND 120),
    description TEXT NOT NULL DEFAULT '',
    category TEXT NOT NULL DEFAULT 'Software Engineering',
    method TEXT NOT NULL DEFAULT 'kanban' CHECK (method IN ('kanban', 'scrum', 'list', 'custom')),
    icon TEXT NOT NULL DEFAULT 'folder-kanban',
    color TEXT NOT NULL DEFAULT '#3157D5',
    version INTEGER NOT NULL DEFAULT 1 CHECK (version >= 1),
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    config JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    archived_at TIMESTAMPTZ,
    UNIQUE NULLS NOT DISTINCT (organization_id, key)
);

CREATE TRIGGER trg_project_templates_updated_at
    BEFORE UPDATE ON project_templates
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

INSERT INTO project_templates (key, name, description, category, method, icon, color, is_system, config) VALUES
    ('software_development', 'Software Development', 'Full-cycle software delivery with Backlog, Code Review, QA, and Release columns.', 'Software', 'kanban', 'code-2', '#3157D5', TRUE, '{"workTypes":["epic","story","task","bug","subtask"],"columns":["Backlog","To Do","In Progress","Blocked","Code Review","Ready for QA","Testing","Ready for Release","Done"],"priorities":["critical","high","medium","low"]}'),
    ('bug_tracking', 'Bug Tracking', 'Focused issue triage with severity, environment, reproduction steps, and QA verification.', 'Quality', 'kanban', 'bug', '#B42318', TRUE, '{"workTypes":["bug","improvement","task"],"columns":["Backlog","To Do","In Progress","Blocked","Code Review","Ready for QA","Testing","Done"],"priorities":["critical","high","medium","low"]}'),
    ('kanban', 'Kanban Project', 'Continuous flow board with WIP limits and clear status lanes.', 'Delivery', 'kanban', 'kanban', '#175CD3', TRUE, '{"workTypes":["task","bug","story"],"columns":["Backlog","To Do","In Progress","Blocked","Code Review","Ready for QA","Testing","Ready for Release","Done"],"priorities":["critical","high","medium","low"]}'),
    ('scrum', 'Scrum Project', 'Iterative sprint planning, product backlog ranking, burndown, and velocity tracking.', 'Agile', 'scrum', 'repeat', '#15803D', TRUE, '{"workTypes":["epic","story","task","bug","subtask"],"columns":["Backlog","To Do","In Progress","Blocked","Code Review","Ready for QA","Testing","Ready for Release","Done"],"sprintDays":14}'),
    ('product_development', 'Product Development', 'Initiatives, epics, roadmap milestones, and customer feedback discovery.', 'Product', 'scrum', 'layers', '#6D28D9', TRUE, '{"workTypes":["initiative","epic","feature","story","task"],"columns":["Backlog","To Do","In Progress","Review","Done"]}'),
    ('customer_support', 'Customer Support', 'Ticket intake, triage, SLA deadlines, and resolution tracking.', 'Support', 'kanban', 'life-buoy', '#0284C7', TRUE, '{"workTypes":["task","bug","change_request"],"columns":["Backlog","To Do","In Progress","Blocked","Testing","Done"]}'),
    ('insurance_investigation', 'Insurance Investigation', 'Privacy-first claim investigation workflows with local-only document references.', 'Investigation', 'kanban', 'shield-check', '#B45309', TRUE, '{"workTypes":["task","research","bug"],"localOnlyAttachments":true,"columns":["Backlog","To Do","In Progress","Blocked","Review","Done"]}'),
    ('marketing_campaign', 'Marketing Campaign', 'Campaign launches, content milestones, reviews, and publishing schedule.', 'Marketing', 'kanban', 'megaphone', '#DB2777', TRUE, '{"workTypes":["epic","task","subtask"],"columns":["Backlog","To Do","In Progress","Review","Done"]}'),
    ('hr_recruitment', 'HR Recruitment', 'Structured candidate pipeline and onboarding task tracking.', 'HR', 'kanban', 'users', '#0D9488', TRUE, '{"workTypes":["task","subtask"],"columns":["Backlog","To Do","In Progress","Review","Done"]}'),
    ('operations_management', 'Operations Management', 'Cross-team operational checklists, SOP tasks, and recurring milestones.', 'Operations', 'list', 'workflow', '#475467', TRUE, '{"workTypes":["task","improvement","change_request"],"columns":["Backlog","To Do","In Progress","Blocked","Done"]}'),
    ('personal_productivity', 'Personal Productivity', 'Lightweight personal task list, priorities, and focus timers.', 'Personal', 'list', 'check-square', '#2563EB', TRUE, '{"workTypes":["task","subtask"],"columns":["To Do","In Progress","Done"]}'),
    ('blank', 'Blank Project', 'Minimal starter workspace with default statuses and clean board.', 'General', 'kanban', 'file', '#64748B', TRUE, '{"workTypes":["task"],"columns":["To Do","In Progress","Done"]}')
ON CONFLICT (organization_id, key) DO NOTHING;

-- 2. Project Favorites
CREATE TABLE project_favorites (
    organization_id UUID NOT NULL,
    project_id UUID NOT NULL,
    user_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (project_id, user_id),
    FOREIGN KEY (organization_id, project_id) REFERENCES projects(organization_id, id) ON DELETE CASCADE,
    FOREIGN KEY (organization_id, user_id) REFERENCES memberships(organization_id, user_id) ON DELETE CASCADE
);

-- 3. Project Settings (automatic progress engine policy, timezone, working days)
CREATE TABLE project_settings (
    organization_id UUID NOT NULL,
    project_id UUID PRIMARY KEY,
    progress_method TEXT NOT NULL DEFAULT 'stage_weight' CHECK (progress_method IN ('count', 'weighted_estimate', 'stage_weight')),
    blocked_policy TEXT NOT NULL DEFAULT 'preserve_previous' CHECK (blocked_policy IN ('preserve_previous', 'zero', 'half')),
    include_archived_done BOOLEAN NOT NULL DEFAULT FALSE,
    timezone TEXT NOT NULL DEFAULT 'Asia/Kolkata',
    working_days INTEGER[] NOT NULL DEFAULT '{1,2,3,4,5}',
    method_tag TEXT NOT NULL DEFAULT 'kanban' CHECK (method_tag IN ('kanban', 'scrum', 'list', 'custom')),
    icon TEXT NOT NULL DEFAULT 'folder-kanban',
    color TEXT NOT NULL DEFAULT '#3157D5',
    stage_weights JSONB NOT NULL DEFAULT '{"Backlog":0,"To Do":0,"In Progress":40,"Blocked":40,"Code Review":70,"Ready for QA":75,"Testing":85,"Ready for Release":95,"Done":100}'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (organization_id, project_id) REFERENCES projects(organization_id, id) ON DELETE CASCADE
);

CREATE TRIGGER trg_project_settings_updated_at
    BEFORE UPDATE ON project_settings
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- 4. Sprints, Sprint Items & Scope History
CREATE TABLE sprints (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    project_id UUID NOT NULL,
    board_id UUID,
    name TEXT NOT NULL CHECK (char_length(trim(name)) BETWEEN 2 AND 120),
    goal TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'planned' CHECK (status IN ('planned', 'active', 'completed', 'cancelled')),
    start_date DATE,
    end_date DATE,
    capacity_hours NUMERIC(7,2) CHECK (capacity_hours IS NULL OR capacity_hours >= 0),
    planned_points NUMERIC(7,2) NOT NULL DEFAULT 0 CHECK (planned_points >= 0),
    completed_points NUMERIC(7,2) NOT NULL DEFAULT 0 CHECK (completed_points >= 0),
    owner_id UUID REFERENCES users(id) ON DELETE SET NULL,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    version INTEGER NOT NULL DEFAULT 1 CHECK (version >= 1),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (end_date IS NULL OR start_date IS NULL OR end_date >= start_date),
    FOREIGN KEY (organization_id, project_id) REFERENCES projects(organization_id, id) ON DELETE CASCADE,
    UNIQUE (organization_id, id)
);

CREATE TRIGGER trg_sprints_updated_at
    BEFORE UPDATE ON sprints
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE sprint_items (
    organization_id UUID NOT NULL,
    sprint_id UUID NOT NULL,
    work_item_id UUID NOT NULL,
    rank DOUBLE PRECISION NOT NULL DEFAULT 1000,
    added_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    added_by UUID REFERENCES users(id) ON DELETE SET NULL,
    initial_points NUMERIC(6,2),
    PRIMARY KEY (sprint_id, work_item_id),
    FOREIGN KEY (organization_id, sprint_id) REFERENCES sprints(organization_id, id) ON DELETE CASCADE,
    FOREIGN KEY (organization_id, work_item_id) REFERENCES work_items(organization_id, id) ON DELETE CASCADE
);

CREATE TABLE sprint_scope_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    sprint_id UUID NOT NULL,
    work_item_id UUID NOT NULL,
    event_type TEXT NOT NULL CHECK (event_type IN ('added', 'removed', 'completed', 'rolled_over', 'estimate_changed')),
    points_delta NUMERIC(6,2) NOT NULL DEFAULT 0,
    actor_id UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (organization_id, sprint_id) REFERENCES sprints(organization_id, id) ON DELETE CASCADE
);

-- 5. Milestones & Milestone Items
CREATE TABLE milestones (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    project_id UUID NOT NULL,
    name TEXT NOT NULL CHECK (char_length(trim(name)) BETWEEN 2 AND 140),
    description TEXT NOT NULL DEFAULT '',
    owner_id UUID REFERENCES users(id) ON DELETE SET NULL,
    target_date DATE,
    status TEXT NOT NULL DEFAULT 'planned' CHECK (status IN ('planned', 'in_progress', 'at_risk', 'achieved', 'missed', 'cancelled')),
    completion_criteria TEXT NOT NULL DEFAULT '',
    version INTEGER NOT NULL DEFAULT 1 CHECK (version >= 1),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (organization_id, project_id) REFERENCES projects(organization_id, id) ON DELETE CASCADE,
    UNIQUE (organization_id, id)
);

CREATE TRIGGER trg_milestones_updated_at
    BEFORE UPDATE ON milestones
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- 6. Additive columns on work_items and comments
ALTER TABLE work_items
    ADD COLUMN IF NOT EXISTS milestone_id UUID,
    ADD COLUMN IF NOT EXISTS resolution TEXT,
    ADD COLUMN IF NOT EXISTS resolved_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS progress_pct NUMERIC(5,2) NOT NULL DEFAULT 0 CHECK (progress_pct BETWEEN 0 AND 100),
    ADD COLUMN IF NOT EXISTS backlog_rank DOUBLE PRECISION NOT NULL DEFAULT 1000,
    ADD COLUMN IF NOT EXISTS bug_meta JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE comments
    ADD COLUMN IF NOT EXISTS parent_comment_id UUID,
    ADD COLUMN IF NOT EXISTS is_pinned BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS is_resolved BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS edited_at TIMESTAMPTZ;

CREATE TABLE comment_reactions (
    organization_id UUID NOT NULL,
    comment_id UUID NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    emoji TEXT NOT NULL CHECK (char_length(trim(emoji)) BETWEEN 1 AND 16),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (comment_id, user_id, emoji)
);

-- 7. Custom Field Engine
CREATE TABLE custom_field_definitions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    project_id UUID,
    field_key TEXT NOT NULL CHECK (field_key ~ '^[a-z][a-z0-9_]{1,48}$'),
    name TEXT NOT NULL CHECK (char_length(trim(name)) BETWEEN 1 AND 80),
    field_type TEXT NOT NULL CHECK (field_type IN (
        'short_text','long_text','number','decimal','currency','date','datetime',
        'checkbox','dropdown','multi_select','radio','user','team','url','email',
        'percentage','duration','formula'
    )),
    description TEXT NOT NULL DEFAULT '',
    placeholder TEXT NOT NULL DEFAULT '',
    default_value JSONB,
    options JSONB NOT NULL DEFAULT '[]'::jsonb,
    formula_expr TEXT,
    is_required BOOLEAN NOT NULL DEFAULT FALSE,
    is_searchable BOOLEAN NOT NULL DEFAULT TRUE,
    display_order INTEGER NOT NULL DEFAULT 0,
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    archived_at TIMESTAMPTZ,
    UNIQUE NULLS NOT DISTINCT (organization_id, project_id, field_key)
);

CREATE TRIGGER trg_custom_field_definitions_updated_at
    BEFORE UPDATE ON custom_field_definitions
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- 8. Time Tracking: Work Logs & Active Timers
CREATE TABLE work_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    project_id UUID NOT NULL,
    work_item_id UUID NOT NULL,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    started_at TIMESTAMPTZ,
    ended_at TIMESTAMPTZ,
    duration_minutes INTEGER NOT NULL CHECK (duration_minutes >= 1 AND duration_minutes <= 1440),
    work_date DATE NOT NULL DEFAULT CURRENT_DATE,
    description TEXT NOT NULL DEFAULT '',
    is_billable BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    FOREIGN KEY (organization_id, work_item_id) REFERENCES work_items(organization_id, id) ON DELETE CASCADE
);

CREATE TRIGGER trg_work_logs_updated_at
    BEFORE UPDATE ON work_logs
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE active_timers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    work_item_id UUID NOT NULL,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    paused_at TIMESTAMPTZ,
    accumulated_seconds INTEGER NOT NULL DEFAULT 0 CHECK (accumulated_seconds >= 0),
    description TEXT NOT NULL DEFAULT '',
    FOREIGN KEY (organization_id, work_item_id) REFERENCES work_items(organization_id, id) ON DELETE CASCADE,
    UNIQUE (organization_id, user_id)
);

-- 9. Saved Views (extend existing Phase 2 saved_views table additively)
ALTER TABLE saved_views
    ADD COLUMN IF NOT EXISTS description TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS view_type TEXT NOT NULL DEFAULT 'table' CHECK (view_type IN ('table', 'board', 'calendar', 'timeline', 'backlog')),
    ADD COLUMN IF NOT EXISTS visibility TEXT NOT NULL DEFAULT 'personal' CHECK (visibility IN ('personal', 'project', 'organization')),
    ADD COLUMN IF NOT EXISTS is_default BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS is_favorite BOOLEAN NOT NULL DEFAULT FALSE;

-- 10. Attachments (shared or local-only metadata reference for privacy-sensitive workspaces)
CREATE TABLE attachments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    project_id UUID NOT NULL,
    work_item_id UUID NOT NULL,
    uploaded_by UUID REFERENCES users(id) ON DELETE SET NULL,
    original_name TEXT NOT NULL CHECK (char_length(trim(original_name)) BETWEEN 1 AND 255),
    storage_key TEXT NOT NULL,
    mime_type TEXT NOT NULL,
    size_bytes BIGINT NOT NULL CHECK (size_bytes >= 0),
    is_local_only BOOLEAN NOT NULL DEFAULT FALSE,
    version_number INTEGER NOT NULL DEFAULT 1 CHECK (version_number >= 1),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    FOREIGN KEY (organization_id, work_item_id) REFERENCES work_items(organization_id, id) ON DELETE CASCADE
);

-- 11. Reminders (auto-cancelled on task completion)
CREATE TABLE reminders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    work_item_id UUID NOT NULL,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    remind_at TIMESTAMPTZ NOT NULL,
    label TEXT NOT NULL DEFAULT 'Upcoming deadline',
    status TEXT NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'sent', 'cancelled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (organization_id, work_item_id) REFERENCES work_items(organization_id, id) ON DELETE CASCADE
);

-- 12. Bulk Jobs & Items
CREATE TABLE bulk_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    actor_id UUID REFERENCES users(id) ON DELETE SET NULL,
    operation TEXT NOT NULL,
    idempotency_key TEXT,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'completed', 'partial', 'failed', 'cancelled')),
    total_items INTEGER NOT NULL DEFAULT 0,
    succeeded_items INTEGER NOT NULL DEFAULT 0,
    failed_items INTEGER NOT NULL DEFAULT 0,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    summary JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    UNIQUE (organization_id, idempotency_key)
);

CREATE TABLE bulk_job_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    job_id UUID NOT NULL REFERENCES bulk_jobs(id) ON DELETE CASCADE,
    work_item_id UUID NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('pending', 'succeeded', 'failed', 'skipped')),
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 13. Workflow Designer Drafts (React Flow JSON + validation/versioning)
CREATE TABLE workflow_drafts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    workflow_id UUID,
    name TEXT NOT NULL CHECK (char_length(trim(name)) BETWEEN 2 AND 120),
    description TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    version INTEGER NOT NULL DEFAULT 1 CHECK (version >= 1),
    graph_json JSONB NOT NULL DEFAULT '{"nodes":[],"edges":[]}'::jsonb,
    validation_errors JSONB NOT NULL DEFAULT '[]'::jsonb,
    updated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    published_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER trg_workflow_drafts_updated_at
    BEFORE UPDATE ON workflow_drafts
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- 14. Trash Entries (recoverable deletion ledger, separate from archive/soft delete)
CREATE TABLE trash_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    entity_type TEXT NOT NULL CHECK (entity_type IN ('work_item', 'project', 'custom_field', 'saved_view', 'attachment')),
    entity_id UUID NOT NULL,
    entity_key TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL,
    original_location TEXT NOT NULL DEFAULT '',
    deleted_by UUID REFERENCES users(id) ON DELETE SET NULL,
    deleted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    retention_until TIMESTAMPTZ NOT NULL DEFAULT (NOW() + interval '30 days'),
    restored_at TIMESTAMPTZ,
    restored_by UUID REFERENCES users(id) ON DELETE SET NULL,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb
);

-- 15. Performance Indexes
CREATE INDEX IF NOT EXISTS idx_sprints_org_project ON sprints (organization_id, project_id, status);
CREATE INDEX IF NOT EXISTS idx_sprint_items_sprint ON sprint_items (sprint_id, rank);
CREATE INDEX IF NOT EXISTS idx_milestones_org_project ON milestones (organization_id, project_id, target_date);
CREATE INDEX IF NOT EXISTS idx_work_logs_org_item ON work_logs (organization_id, work_item_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_work_logs_org_user_date ON work_logs (organization_id, user_id, work_date) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_saved_views_org_owner ON saved_views (organization_id, owner_user_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_attachments_org_item ON attachments (organization_id, work_item_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_reminders_due ON reminders (status, remind_at) WHERE status = 'scheduled';
CREATE INDEX IF NOT EXISTS idx_trash_entries_org_active ON trash_entries (organization_id, deleted_at DESC) WHERE restored_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_work_items_backlog_rank ON work_items (organization_id, project_id, backlog_rank) WHERE deleted_at IS NULL;

-- 16. Row-Level Security (FORCE RLS) on all new tenant-scoped tables
DO $$
DECLARE
    t TEXT;
    tenant_tables TEXT[] := ARRAY[
        'project_favorites','project_settings','sprints','sprint_items','sprint_scope_history',
        'milestones','comment_reactions','custom_field_definitions','work_logs','active_timers',
        'attachments','reminders','bulk_jobs','bulk_job_items',
        'workflow_drafts','trash_entries'
    ];
BEGIN
    FOREACH t IN ARRAY tenant_tables LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %I', t);
        EXECUTE format($pol$
            CREATE POLICY tenant_isolation ON %I
            USING (organization_id = NULLIF(current_setting('app.current_org_id', true), '')::uuid)
            WITH CHECK (organization_id = NULLIF(current_setting('app.current_org_id', true), '')::uuid)
        $pol$, t);
    END LOOP;
END $$;

-- 17. Additive Phase 4 Permissions (do NOT auto-grant sensitive permissions to client/guest)
INSERT INTO permissions (key, module, description) VALUES
    ('sprint.manage', 'Phase 4 Agile', 'Create, start, edit, and complete sprints'),
    ('workflow.manage', 'Phase 4 Workflow', 'Edit and publish project workflows'),
    ('custom_field.manage', 'Phase 4 Config', 'Create and manage custom field definitions'),
    ('time_log.write', 'Phase 4 Time', 'Log work hours and run personal timers'),
    ('time_log.read_all', 'Phase 4 Time', 'View time logs for all organization members'),
    ('bulk_operation.execute', 'Phase 4 Bulk', 'Execute bulk work item updates and transitions'),
    ('trash.restore', 'Phase 4 Recovery', 'Restore soft-deleted items from trash'),
    ('attachment.manage', 'Phase 4 Collaboration', 'Upload and manage work item attachments')
ON CONFLICT (key) DO NOTHING;

-- Grant new non-sensitive operational permissions to owner/admin/project_manager only by default
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.organization_id IS NULL
  AND r.key IN ('owner', 'admin', 'project_manager')
  AND p.key IN (
      'sprint.manage','workflow.manage','custom_field.manage','time_log.write',
      'time_log.read_all','bulk_operation.execute','trash.restore','attachment.manage'
  )
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.organization_id IS NULL
  AND r.key IN ('team_lead', 'developer', 'qa_engineer')
  AND p.key IN ('time_log.write','attachment.manage')
ON CONFLICT DO NOTHING;
