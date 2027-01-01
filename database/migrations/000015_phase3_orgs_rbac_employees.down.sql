-- 000015_phase3_orgs_rbac_employees.down.sql
DROP TABLE IF EXISTS onboarding_progress;
DROP TABLE IF EXISTS email_delivery_events;
DROP TABLE IF EXISTS security_notifications;
DROP TABLE IF EXISTS ownership_transfer_requests;
DROP TABLE IF EXISTS client_memberships;
DROP TABLE IF EXISTS guest_access;
DROP TABLE IF EXISTS field_permissions;
DROP TABLE IF EXISTS project_role_permissions;
DROP TABLE IF EXISTS project_roles;
DROP TABLE IF EXISTS invitation_attempts;
DROP TABLE IF EXISTS organization_invitations;
DROP TABLE IF EXISTS membership_roles;
DROP TABLE IF EXISTS employee_profiles;
DROP TABLE IF EXISTS departments;
DROP TABLE IF EXISTS organization_security_policies;
DROP TABLE IF EXISTS organization_settings;

ALTER TABLE organizations
    DROP COLUMN IF EXISTS company_size,
    DROP COLUMN IF EXISTS industry,
    DROP COLUMN IF EXISTS website_url,
    DROP COLUMN IF EXISTS logo_url,
    DROP COLUMN IF EXISTS status,
    DROP COLUMN IF EXISTS owner_user_id;

ALTER TABLE roles
    DROP COLUMN IF EXISTS rank,
    DROP COLUMN IF EXISTS is_custom;
