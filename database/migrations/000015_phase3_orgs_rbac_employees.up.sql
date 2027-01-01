-- 000015_phase3_orgs_rbac_employees.up.sql
-- Additive Phase 3 organization settings, security policies, departments, employees, invitations,
-- RBAC templates (21 roles), custom role hierarchy, project/field permissions, client/guest access,
-- ownership transfers, onboarding checklist, security notifications, and local email capture.

ALTER TABLE roles
    ADD COLUMN IF NOT EXISTS is_custom BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS rank INTEGER NOT NULL DEFAULT 50 CHECK (rank BETWEEN 1 AND 1000);

ALTER TABLE organizations
    ADD COLUMN IF NOT EXISTS owner_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'archived')),
    ADD COLUMN IF NOT EXISTS logo_url TEXT,
    ADD COLUMN IF NOT EXISTS website_url TEXT,
    ADD COLUMN IF NOT EXISTS industry TEXT,
    ADD COLUMN IF NOT EXISTS company_size TEXT;

CREATE TABLE organization_settings (
    organization_id UUID PRIMARY KEY REFERENCES organizations(id) ON DELETE CASCADE,
    default_timezone TEXT NOT NULL DEFAULT 'UTC',
    default_language TEXT NOT NULL DEFAULT 'en',
    working_days TEXT[] NOT NULL DEFAULT ARRAY['mon','tue','wed','thu','fri'],
    allowed_email_domains TEXT[] NOT NULL DEFAULT '{}'::text[],
    domain_suggestion_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    branding_primary_color TEXT,
    updated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE organization_security_policies (
    organization_id UUID PRIMARY KEY REFERENCES organizations(id) ON DELETE CASCADE,
    mfa_policy TEXT NOT NULL DEFAULT 'optional' CHECK (mfa_policy IN ('optional', 'admins', 'all')),
    mfa_grace_days INTEGER NOT NULL DEFAULT 7 CHECK (mfa_grace_days BETWEEN 0 AND 90),
    allowed_auth_providers TEXT[] NOT NULL DEFAULT ARRAY['password','google','microsoft','github','passkey'],
    password_min_length INTEGER NOT NULL DEFAULT 15 CHECK (password_min_length BETWEEN 12 AND 64),
    session_max_hours INTEGER NOT NULL DEFAULT 168 CHECK (session_max_hours BETWEEN 1 AND 720),
    session_idle_minutes INTEGER NOT NULL DEFAULT 120 CHECK (session_idle_minutes BETWEEN 15 AND 1440),
    require_fresh_auth_for_sensitive BOOLEAN NOT NULL DEFAULT TRUE,
    ip_allowlist TEXT[] NOT NULL DEFAULT '{}'::text[],
    updated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE departments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name TEXT NOT NULL CHECK (char_length(trim(name)) BETWEEN 2 AND 120),
    code TEXT NOT NULL CHECK (code ~ '^[A-Z0-9][A-Z0-9_-]{1,20}$'),
    description TEXT,
    parent_department_id UUID,
    manager_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    UNIQUE (organization_id, code),
    UNIQUE (organization_id, id),
    FOREIGN KEY (organization_id, parent_department_id) REFERENCES departments(organization_id, id) ON DELETE SET NULL
);

CREATE TRIGGER trg_departments_updated_at
    BEFORE UPDATE ON departments
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE employee_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    employee_code TEXT,
    job_title TEXT,
    department_id UUID,
    manager_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    employment_type TEXT NOT NULL DEFAULT 'full_time' CHECK (employment_type IN ('full_time', 'part_time', 'contractor', 'intern', 'client', 'guest')),
    phone TEXT,
    location TEXT,
    timezone TEXT NOT NULL DEFAULT 'UTC',
    skills TEXT[] NOT NULL DEFAULT '{}'::text[],
    joined_on DATE,
    suspended_at TIMESTAMPTZ,
    suspended_reason TEXT,
    offboarded_at TIMESTAMPTZ,
    offboarding_notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (organization_id, user_id),
    FOREIGN KEY (organization_id, department_id) REFERENCES departments(organization_id, id) ON DELETE SET NULL
);

CREATE TRIGGER trg_employee_profiles_updated_at
    BEFORE UPDATE ON employee_profiles
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE membership_roles (
    organization_id UUID NOT NULL,
    membership_id UUID NOT NULL,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    assigned_by UUID REFERENCES users(id) ON DELETE SET NULL,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (membership_id, role_id),
    FOREIGN KEY (organization_id, membership_id) REFERENCES memberships(organization_id, id) ON DELETE CASCADE
);

CREATE TABLE organization_invitations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    email TEXT NOT NULL CHECK (email = lower(email) AND position('@' IN email) > 1),
    full_name TEXT,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
    department_id UUID,
    team_id UUID,
    project_ids UUID[] NOT NULL DEFAULT '{}'::uuid[],
    access_type TEXT NOT NULL DEFAULT 'employee' CHECK (access_type IN ('employee', 'client', 'guest')),
    access_expires_at TIMESTAMPTZ,
    token_hash TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'expired', 'revoked')),
    invited_by UUID REFERENCES users(id) ON DELETE SET NULL,
    accepted_by UUID REFERENCES users(id) ON DELETE SET NULL,
    accepted_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    resend_count INTEGER NOT NULL DEFAULT 0,
    expires_at TIMESTAMPTZ NOT NULL,
    note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (organization_id, department_id) REFERENCES departments(organization_id, id) ON DELETE SET NULL,
    FOREIGN KEY (organization_id, team_id) REFERENCES teams(organization_id, id) ON DELETE SET NULL
);

CREATE INDEX idx_org_invitations_org_status ON organization_invitations(organization_id, status, expires_at DESC);

CREATE TABLE invitation_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invitation_id UUID REFERENCES organization_invitations(id) ON DELETE CASCADE,
    attempted_by UUID REFERENCES users(id) ON DELETE SET NULL,
    outcome TEXT NOT NULL,
    ip_address INET,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE project_roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    project_id UUID NOT NULL,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    project_role TEXT NOT NULL CHECK (project_role IN ('lead', 'manager', 'developer', 'qa', 'viewer', 'client', 'guest')),
    granted_by UUID REFERENCES users(id) ON DELETE SET NULL,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (organization_id, project_id, user_id),
    FOREIGN KEY (organization_id, project_id) REFERENCES projects(organization_id, id) ON DELETE CASCADE
);

CREATE TABLE project_role_permissions (
    project_role TEXT NOT NULL,
    permission_key TEXT NOT NULL,
    PRIMARY KEY (project_role, permission_key)
);

CREATE TABLE field_permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    resource_type TEXT NOT NULL CHECK (resource_type IN ('work_item', 'project', 'comment', 'employee')),
    field_name TEXT NOT NULL,
    access_level TEXT NOT NULL CHECK (access_level IN ('read_write', 'read_only', 'hidden')),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (organization_id, role_id, resource_type, field_name)
);

CREATE TABLE guest_access (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    project_ids UUID[] NOT NULL DEFAULT '{}'::uuid[],
    granted_by UUID REFERENCES users(id) ON DELETE SET NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (organization_id, user_id)
);

CREATE TABLE client_memberships (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    client_company TEXT,
    project_ids UUID[] NOT NULL DEFAULT '{}'::uuid[],
    can_comment_external BOOLEAN NOT NULL DEFAULT TRUE,
    can_approve_milestones BOOLEAN NOT NULL DEFAULT FALSE,
    expires_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (organization_id, user_id)
);

CREATE TABLE ownership_transfer_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    from_user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    to_user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    token_hash TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'cancelled', 'expired')),
    reason TEXT,
    expires_at TIMESTAMPTZ NOT NULL,
    accepted_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (from_user_id <> to_user_id)
);

CREATE TABLE security_notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID REFERENCES organizations(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    severity TEXT NOT NULL CHECK (severity IN ('info', 'warning', 'critical')),
    kind TEXT NOT NULL,
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    is_read BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE email_delivery_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID REFERENCES organizations(id) ON DELETE SET NULL,
    recipient_email TEXT NOT NULL,
    template_key TEXT NOT NULL,
    subject TEXT NOT NULL,
    provider TEXT NOT NULL DEFAULT 'local_capture',
    status TEXT NOT NULL CHECK (status IN ('queued', 'captured', 'sent', 'failed')),
    html_body TEXT,
    text_body TEXT,
    action_url TEXT,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_email_delivery_recipient ON email_delivery_events(recipient_email, created_at DESC);

CREATE TABLE onboarding_progress (
    organization_id UUID PRIMARY KEY REFERENCES organizations(id) ON DELETE CASCADE,
    step_profile BOOLEAN NOT NULL DEFAULT TRUE,
    step_security_policy BOOLEAN NOT NULL DEFAULT FALSE,
    step_departments BOOLEAN NOT NULL DEFAULT FALSE,
    step_teams BOOLEAN NOT NULL DEFAULT FALSE,
    step_roles_reviewed BOOLEAN NOT NULL DEFAULT FALSE,
    step_invite_members BOOLEAN NOT NULL DEFAULT FALSE,
    step_first_project BOOLEAN NOT NULL DEFAULT FALSE,
    step_complete BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Seed granular permissions catalog (idempotent)
INSERT INTO permissions (key, module, description) VALUES
    ('org.read', 'organization', 'View organization profile and settings'),
    ('org.manage', 'organization', 'Edit organization profile, branding, and settings'),
    ('org.ownership.transfer', 'organization', 'Initiate organization ownership transfer'),
    ('security.read', 'security', 'View security policies, login activity, and alerts'),
    ('security.manage', 'security', 'Manage MFA policy, allowed providers, and security controls'),
    ('audit.read', 'audit', 'View append-only organization audit history'),
    ('member.read', 'people', 'View employee directory and profiles'),
    ('member.invite', 'people', 'Invite employees, clients, and guests'),
    ('member.manage', 'people', 'Edit profiles, suspend, and offboard members'),
    ('department.read', 'people', 'View departments'),
    ('department.manage', 'people', 'Create, update, and archive departments'),
    ('team.read', 'people', 'View teams and members'),
    ('team.manage', 'people', 'Create, update, and manage team membership'),
    ('role.read', 'rbac', 'View roles and permission matrix'),
    ('role.manage', 'rbac', 'Create custom roles and edit permissions'),
    ('field.manage', 'rbac', 'Configure field-level permissions'),
    ('project.read', 'projects', 'View projects'),
    ('project.read_public', 'projects', 'View client-visible projects only'),
    ('project.write', 'projects', 'Create, edit, archive, and restore projects'),
    ('project.members.manage', 'projects', 'Manage project-level roles and visibility'),
    ('work_item.read', 'work_items', 'View internal work items'),
    ('work_item.write', 'work_items', 'Create, edit, transition, and move work items'),
    ('comment.internal.read', 'comments', 'Read internal employee comments'),
    ('comment.internal.write', 'comments', 'Write internal employee comments'),
    ('comment.external.write', 'comments', 'Write client-visible comments'),
    ('board.read', 'boards', 'View Kanban boards'),
    ('board.write', 'boards', 'Move cards and manage board columns'),
    ('dashboard.read', 'dashboard', 'View internal operational dashboards'),
    ('search.read', 'search', 'Search projects, work items, and comments'),
    ('reports.read', 'reports', 'View operational reports'),
    ('engineering.read', 'engineering', 'View engineering workspace previews'),
    ('quality.read', 'quality', 'View quality and bug center'),
    ('support.read', 'support', 'View customer support tickets'),
    ('hr.read', 'hr', 'View HR employee fields'),
    ('hr.manage', 'hr', 'Manage HR profiles and offboarding'),
    ('finance.read', 'finance', 'View financial and billing preview records'),
    ('finance.manage', 'finance', 'Manage budgets, invoices, and subscriptions'),
    ('client_portal.read', 'client', 'Access simplified client portal'),
    ('guest.access', 'guest', 'Access explicitly shared guest projects')
ON CONFLICT (key) DO NOTHING;

-- Seed 21 system RBAC role templates (reusing existing keys safely)
INSERT INTO roles (organization_id, key, name, description, is_system, rank) VALUES
    (NULL, 'owner', 'Organization Owner', 'Full organizational authority including ownership transfer', TRUE, 1000),
    (NULL, 'admin', 'Administrator', 'Full organization administration except ownership transfer', TRUE, 900),
    (NULL, 'org_security_admin', 'Security Administrator', 'Manages MFA, SSO, policies, devices, and audit logs', TRUE, 820),
    (NULL, 'billing_admin', 'Billing Administrator', 'Manages subscriptions, invoices, and financial settings', TRUE, 780),
    (NULL, 'executive', 'Executive / Founder', 'Read-across-org dashboards, reports, and approvals', TRUE, 760),
    (NULL, 'cto', 'Chief Technology Officer', 'Engineering leadership, architecture, security, and delivery oversight', TRUE, 750),
    (NULL, 'pmo_director', 'PMO Director', 'Portfolio oversight across projects, teams, and managers', TRUE, 700),
    (NULL, 'project_manager', 'Project Manager', 'Plans sprints, manages projects, work items, and members', TRUE, 620),
    (NULL, 'product_manager', 'Product Manager', 'Prioritizes backlog, milestones, and client feedback', TRUE, 600),
    (NULL, 'scrum_master', 'Scrum Master', 'Facilitates boards, sprints, and agile workflows', TRUE, 550),
    (NULL, 'team_lead', 'Team Leader', 'Leads technical delivery and task reviews for a team', TRUE, 520),
    (NULL, 'senior_developer', 'Senior Developer', 'Senior contributor with review and work-item authority', TRUE, 450),
    (NULL, 'developer', 'Software Developer', 'Executes assigned tasks, boards, and bug fixes', TRUE, 400),
    (NULL, 'qa_engineer', 'QA Engineer', 'Executes tests, logs bugs, verifies releases', TRUE, 400),
    (NULL, 'devops_engineer', 'DevOps Engineer', 'Manages CI/CD, deployments, and infrastructure tasks', TRUE, 400),
    (NULL, 'business_analyst', 'Business Analyst', 'Manages requirements, specs, and operational reports', TRUE, 380),
    (NULL, 'hr_manager', 'HR Manager', 'Manages employee directory, onboarding, departments, and offboarding', TRUE, 580),
    (NULL, 'finance_manager', 'Finance Manager', 'Reads and manages financial previews and project budgets', TRUE, 580),
    (NULL, 'support_agent', 'Customer Support Agent', 'Handles client requests and linked tickets', TRUE, 350),
    (NULL, 'client', 'Client (External)', 'Restricted portal access to approved client-visible items only', TRUE, 100),
    (NULL, 'guest', 'Guest (Time-Limited)', 'Time-limited read/comment access to explicitly shared projects', TRUE, 50)
ON CONFLICT (organization_id, key) DO UPDATE
    SET rank = EXCLUDED.rank, description = EXCLUDED.description;

-- Grant permissions to system role templates
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.organization_id IS NULL AND r.key = 'owner'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.organization_id IS NULL AND r.key = 'admin' AND p.key <> 'org.ownership.transfer'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.key IN (
    'org.read','security.read','security.manage','audit.read','member.read','role.read','field.manage','dashboard.read','search.read'
)
WHERE r.organization_id IS NULL AND r.key = 'org_security_admin'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.key IN (
    'org.read','project.read','project.write','project.members.manage','work_item.read','work_item.write',
    'comment.internal.read','comment.internal.write','comment.external.write','board.read','board.write',
    'dashboard.read','search.read','reports.read','member.read','team.read','department.read'
)
WHERE r.organization_id IS NULL AND r.key IN ('project_manager','product_manager','pmo_director')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.key IN (
    'org.read','member.read','member.invite','member.manage','department.read','department.manage','team.read','team.manage','hr.read','hr.manage','dashboard.read','search.read'
)
WHERE r.organization_id IS NULL AND r.key = 'hr_manager'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.key IN (
    'org.read','project.read','work_item.read','finance.read','finance.manage','reports.read','dashboard.read','search.read'
)
WHERE r.organization_id IS NULL AND r.key IN ('finance_manager','billing_admin')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.key IN (
    'org.read','project.read','work_item.read','work_item.write','comment.internal.read','comment.internal.write',
    'board.read','board.write','dashboard.read','search.read','engineering.read','quality.read','team.read','department.read'
)
WHERE r.organization_id IS NULL AND r.key IN ('team_lead','senior_developer','developer','qa_engineer','devops_engineer','scrum_master','business_analyst','cto','executive')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.key IN (
    'org.read','project.read','work_item.read','work_item.write','comment.internal.read','comment.internal.write','comment.external.write','support.read','dashboard.read','search.read'
)
WHERE r.organization_id IS NULL AND r.key = 'support_agent'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.key IN (
    'client_portal.read','project.read_public','comment.external.write'
)
WHERE r.organization_id IS NULL AND r.key = 'client'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.key IN (
    'guest.access','project.read_public'
)
WHERE r.organization_id IS NULL AND r.key = 'guest'
ON CONFLICT DO NOTHING;

-- Project role permission defaults
INSERT INTO project_role_permissions (project_role, permission_key) VALUES
    ('lead', 'project.write'), ('lead', 'work_item.write'), ('lead', 'comment.internal.write'),
    ('manager', 'project.write'), ('manager', 'work_item.write'), ('manager', 'comment.internal.write'),
    ('developer', 'work_item.read'), ('developer', 'work_item.write'), ('developer', 'comment.internal.write'),
    ('qa', 'work_item.read'), ('qa', 'work_item.write'), ('qa', 'comment.internal.write'),
    ('viewer', 'work_item.read'),
    ('client', 'project.read_public'), ('client', 'comment.external.write'),
    ('guest', 'project.read_public')
ON CONFLICT DO NOTHING;

-- Backfill Phase 2 demo org defaults so existing demo org works smoothly with Phase 3
INSERT INTO organization_settings (organization_id, default_timezone)
SELECT id, 'Asia/Kolkata' FROM organizations
ON CONFLICT DO NOTHING;

INSERT INTO organization_security_policies (organization_id)
SELECT id FROM organizations
ON CONFLICT DO NOTHING;

INSERT INTO onboarding_progress (organization_id, step_profile, step_complete)
SELECT id, TRUE, TRUE FROM organizations
ON CONFLICT DO NOTHING;

INSERT INTO email_addresses (user_id, email, is_primary, is_verified, verified_at)
SELECT id, email, TRUE, TRUE, NOW() FROM users
ON CONFLICT (email) DO NOTHING;

INSERT INTO employee_profiles (organization_id, user_id, job_title, timezone)
SELECT m.organization_id, m.user_id, u.job_title, 'Asia/Kolkata'
FROM memberships m
INNER JOIN users u ON u.id = m.user_id
ON CONFLICT (organization_id, user_id) DO NOTHING;
