-- 000019_phase3_rc_admin_polish.down.sql
ALTER TABLE onboarding_progress
    DROP COLUMN IF EXISTS completed_at;

ALTER TABLE teams
    DROP CONSTRAINT IF EXISTS teams_organization_id_department_id_fkey;

ALTER TABLE teams
    DROP COLUMN IF EXISTS department_id;

DROP INDEX IF EXISTS idx_departments_org_name_active;

ALTER TABLE departments
    DROP COLUMN IF EXISTS deleted_by;
