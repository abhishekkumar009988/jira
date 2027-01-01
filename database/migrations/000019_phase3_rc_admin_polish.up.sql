-- 000019_phase3_rc_admin_polish.up.sql
-- Additive Phase 3 Release Candidate polish:
-- 1. Team -> Department org-scoped link
-- 2. Case-insensitive unique active department name per org
-- 3. Department deleted_by parity + onboarding completed_at timestamp

ALTER TABLE departments
    ADD COLUMN IF NOT EXISTS deleted_by UUID REFERENCES users(id) ON DELETE SET NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_departments_org_name_active
    ON departments (organization_id, lower(trim(name)))
    WHERE deleted_at IS NULL;

ALTER TABLE teams
    ADD COLUMN IF NOT EXISTS department_id UUID;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'teams_organization_id_department_id_fkey'
    ) THEN
        ALTER TABLE teams
            ADD CONSTRAINT teams_organization_id_department_id_fkey
            FOREIGN KEY (organization_id, department_id)
            REFERENCES departments(organization_id, id)
            ON DELETE SET NULL;
    END IF;
END $$;

ALTER TABLE onboarding_progress
    ADD COLUMN IF NOT EXISTS completed_at TIMESTAMPTZ;
