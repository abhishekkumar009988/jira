-- 000004_create_projects.up.sql
-- Tenant-scoped projects, members, and concurrency-safe item number counters.

CREATE TABLE projects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    workflow_id UUID NOT NULL,
    key TEXT NOT NULL CHECK (key ~ '^[A-Z][A-Z0-9]{1,9}$'),
    name TEXT NOT NULL CHECK (char_length(trim(name)) BETWEEN 2 AND 160),
    description TEXT NOT NULL DEFAULT '',
    category TEXT NOT NULL DEFAULT 'Software Engineering',
    template TEXT NOT NULL DEFAULT 'kanban' CHECK (
        template IN ('software_development', 'kanban', 'scrum', 'bug_tracking', 'customer_support', 'business_operations', 'blank')
    ),
    status TEXT NOT NULL DEFAULT 'active' CHECK (
        status IN ('planned', 'active', 'at_risk', 'delayed', 'completed', 'archived')
    ),
    priority TEXT NOT NULL DEFAULT 'medium' CHECK (priority IN ('low', 'medium', 'high', 'critical')),
    visibility TEXT NOT NULL DEFAULT 'internal' CHECK (visibility IN ('private', 'internal', 'client_visible')),
    lead_id UUID REFERENCES users(id) ON DELETE SET NULL,
    client_name TEXT,
    start_date DATE,
    target_date DATE,
    planned_progress_pct NUMERIC(5,2) NOT NULL DEFAULT 0 CHECK (planned_progress_pct BETWEEN 0 AND 100),
    version INTEGER NOT NULL DEFAULT 1 CHECK (version >= 1),
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    archived_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    deleted_by UUID REFERENCES users(id) ON DELETE SET NULL,
    CHECK (target_date IS NULL OR start_date IS NULL OR target_date >= start_date),
    FOREIGN KEY (organization_id, workflow_id) REFERENCES workflows(organization_id, id) ON DELETE RESTRICT,
    UNIQUE (organization_id, key),
    UNIQUE (organization_id, id)
);

CREATE TRIGGER trg_projects_updated_at
    BEFORE UPDATE ON projects
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE project_members (
    organization_id UUID NOT NULL,
    project_id UUID NOT NULL,
    user_id UUID NOT NULL,
    project_role TEXT NOT NULL DEFAULT 'contributor' CHECK (project_role IN ('lead', 'manager', 'contributor', 'qa', 'reviewer', 'viewer', 'client')),
    added_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (project_id, user_id),
    FOREIGN KEY (organization_id, project_id) REFERENCES projects(organization_id, id) ON DELETE CASCADE,
    FOREIGN KEY (organization_id, user_id) REFERENCES memberships(organization_id, user_id) ON DELETE CASCADE
);

-- Concurrency-safe per-project work item counter (never uses MAX(number)+1).
CREATE TABLE project_counters (
    organization_id UUID NOT NULL,
    project_id UUID PRIMARY KEY,
    last_number INTEGER NOT NULL DEFAULT 0 CHECK (last_number >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (organization_id, project_id) REFERENCES projects(organization_id, id) ON DELETE CASCADE
);
