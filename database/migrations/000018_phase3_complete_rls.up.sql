-- 000018_phase3_complete_rls.up.sql
-- Extends FORCE ROW LEVEL SECURITY to all remaining pure tenant-scoped tables (total 40+ tables).
-- Tables intentionally left outside single-org RLS are classified in PHASE-03-SECURITY-REPORT.md
-- (global catalogs, pre-org identity/auth tables, nullable-org event logs, and worker outbox tables).

DO $$
DECLARE
    tbl TEXT;
    extra_tenant_tables TEXT[] := ARRAY[
        'idempotency_keys',
        'membership_roles',
        'project_counters',
        'project_members',
        'saved_views',
        'security_notifications',
        'statuses',
        'transitions',
        'user_preferences',
        'work_item_assignments',
        'work_types',
        'workflows'
    ];
BEGIN
    FOREACH tbl IN ARRAY extra_tenant_tables LOOP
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

-- roles allows reading global system templates (organization_id IS NULL) or the active org's custom roles,
-- while restricting writes strictly to the active organization's custom roles.
ALTER TABLE roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE roles FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation_roles_select ON roles;
DROP POLICY IF EXISTS tenant_isolation_roles_write ON roles;
CREATE POLICY tenant_isolation_roles_select ON roles FOR SELECT
    USING (organization_id IS NULL OR organization_id = app_current_org_id());
CREATE POLICY tenant_isolation_roles_write ON roles FOR ALL
    USING (organization_id = app_current_org_id())
    WITH CHECK (organization_id = app_current_org_id());
