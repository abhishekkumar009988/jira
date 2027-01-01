-- 000003_create_workflows.up.sql
-- Tenant-scoped workflows, statuses, and validated transitions.

CREATE TABLE workflows (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    key TEXT NOT NULL CHECK (key ~ '^[a-z0-9][a-z0-9_-]{1,50}$'),
    name TEXT NOT NULL,
    description TEXT,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (organization_id, key),
    UNIQUE (organization_id, id)
);

CREATE TRIGGER trg_workflows_updated_at
    BEFORE UPDATE ON workflows
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE statuses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL,
    workflow_id UUID NOT NULL,
    key TEXT NOT NULL CHECK (key ~ '^[A-Z][A-Z0-9_]{1,40}$'),
    name TEXT NOT NULL,
    category TEXT NOT NULL CHECK (category IN ('todo', 'in_progress', 'review', 'done')),
    color TEXT NOT NULL DEFAULT '#667085',
    position INTEGER NOT NULL CHECK (position >= 0),
    is_initial BOOLEAN NOT NULL DEFAULT FALSE,
    is_terminal BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (organization_id, workflow_id) REFERENCES workflows(organization_id, id) ON DELETE CASCADE,
    UNIQUE (workflow_id, key),
    UNIQUE (organization_id, id),
    UNIQUE (organization_id, workflow_id, id)
);

CREATE TABLE transitions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL,
    workflow_id UUID NOT NULL,
    from_status_id UUID, -- NULL means from any status (global transition)
    to_status_id UUID NOT NULL,
    name TEXT NOT NULL,
    requires_comment BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (organization_id, workflow_id) REFERENCES workflows(organization_id, id) ON DELETE CASCADE,
    FOREIGN KEY (organization_id, workflow_id, from_status_id) REFERENCES statuses(organization_id, workflow_id, id) ON DELETE CASCADE,
    FOREIGN KEY (organization_id, workflow_id, to_status_id) REFERENCES statuses(organization_id, workflow_id, id) ON DELETE CASCADE,
    UNIQUE NULLS NOT DISTINCT (workflow_id, from_status_id, to_status_id)
);
