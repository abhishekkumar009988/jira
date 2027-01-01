-- 000016_phase3_rls_and_tenant_isolation.up.sql
-- Creates non-superuser application role projectos_app (NOBYPASSRLS) and enables FORCE ROW LEVEL SECURITY
-- on all tenant-scoped tables using transaction-local app.current_org_id.

CREATE OR REPLACE FUNCTION app_current_org_id()
RETURNS UUID AS $$
BEGIN
    RETURN NULLIF(current_setting('app.current_org_id', true), '')::uuid;
EXCEPTION WHEN invalid_text_representation THEN
    RETURN NULL;
END;
$$ LANGUAGE plpgsql STABLE;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'projectos_app') THEN
        CREATE ROLE projectos_app NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS NOLOGIN;
    END IF;
END
$$;

GRANT USAGE ON SCHEMA public TO projectos_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO projectos_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO projectos_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO projectos_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO projectos_app;

-- Enable & FORCE RLS on tenant-scoped business, collaboration, RBAC, and org tables.
DO $$
DECLARE
    tbl TEXT;
    tenant_tables TEXT[] := ARRAY[
        'projects', 'work_items', 'boards', 'board_columns', 'column_statuses',
        'labels', 'work_item_labels', 'comments', 'work_item_links',
        'status_history', 'work_item_revisions', 'activity_logs', 'audit_logs',
        'notifications', 'notification_preferences', 'teams', 'team_members',
        'departments', 'employee_profiles', 'organization_invitations',
        'organization_settings', 'organization_security_policies',
        'project_roles', 'field_permissions', 'guest_access',
        'client_memberships', 'ownership_transfer_requests', 'onboarding_progress'
    ];
BEGIN
    FOREACH tbl IN ARRAY tenant_tables LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', tbl);
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation_%I ON %I', tbl, tbl);
        EXECUTE format(
            'CREATE POLICY tenant_isolation_%I ON %I USING (organization_id = app_current_org_id()) WITH CHECK (organization_id = app_current_org_id())',
            tbl, tbl
        );
    END LOOP;
END
$$;
