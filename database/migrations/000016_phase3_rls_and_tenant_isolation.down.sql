-- 000016_phase3_rls_and_tenant_isolation.down.sql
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
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation_%I ON %I', tbl, tbl);
        EXECUTE format('ALTER TABLE %I NO FORCE ROW LEVEL SECURITY', tbl);
        EXECUTE format('ALTER TABLE %I DISABLE ROW LEVEL SECURITY', tbl);
    END LOOP;
END
$$;

DROP FUNCTION IF EXISTS app_current_org_id();
