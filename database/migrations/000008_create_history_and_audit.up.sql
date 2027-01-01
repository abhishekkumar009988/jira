-- 000008_create_history_and_audit.up.sql
-- Status history, versioned work item revisions, activity stream, and immutable audit logs.

CREATE TABLE status_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    work_item_id UUID NOT NULL,
    from_status_id UUID REFERENCES statuses(id) ON DELETE SET NULL,
    to_status_id UUID NOT NULL REFERENCES statuses(id) ON DELETE RESTRICT,
    changed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    comment TEXT,
    duration_seconds BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (organization_id, work_item_id) REFERENCES work_items(organization_id, id) ON DELETE CASCADE
);

CREATE TABLE work_item_revisions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    work_item_id UUID NOT NULL,
    version INTEGER NOT NULL CHECK (version >= 1),
    changed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    changed_fields JSONB NOT NULL,
    snapshot JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (organization_id, work_item_id) REFERENCES work_items(organization_id, id) ON DELETE CASCADE,
    UNIQUE (work_item_id, version)
);

CREATE TABLE activity_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    project_id UUID,
    entity_type TEXT NOT NULL,
    entity_id UUID NOT NULL,
    entity_key TEXT,
    action TEXT NOT NULL,
    actor_id UUID REFERENCES users(id) ON DELETE SET NULL,
    summary TEXT NOT NULL,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (organization_id, project_id) REFERENCES projects(organization_id, id) ON DELETE SET NULL
);

CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    actor_id UUID REFERENCES users(id) ON DELETE SET NULL,
    request_id TEXT,
    action TEXT NOT NULL,
    resource_type TEXT NOT NULL,
    resource_id UUID,
    outcome TEXT NOT NULL CHECK (outcome IN ('allowed', 'denied', 'failed')),
    ip_address INET,
    user_agent TEXT,
    details JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
