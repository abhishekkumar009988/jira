-- 000018_phase3_complete_rls.down.sql
DROP POLICY IF EXISTS tenant_isolation_roles_write ON roles;
DROP POLICY IF EXISTS tenant_isolation_roles_select ON roles;
ALTER TABLE roles NO FORCE ROW LEVEL SECURITY;
ALTER TABLE roles DISABLE ROW LEVEL SECURITY;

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
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation_%I ON %I', tbl, tbl);
        EXECUTE format('ALTER TABLE %I NO FORCE ROW LEVEL SECURITY', tbl);
        EXECUTE format('ALTER TABLE %I DISABLE ROW LEVEL SECURITY', tbl);
    END LOOP;
END
$$;
