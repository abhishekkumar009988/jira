-- 000020_phase4_core_platform.down.sql
-- Safe rollback of Phase 4 core platform tables & additive columns.

DELETE FROM role_permissions WHERE permission_id IN (
    SELECT id FROM permissions WHERE key IN (
        'sprint.manage','workflow.manage','custom_field.manage','time_log.write',
        'time_log.read_all','bulk_operation.execute','trash.restore','attachment.manage'
    )
);
DELETE FROM permissions WHERE key IN (
    'sprint.manage','workflow.manage','custom_field.manage','time_log.write',
    'time_log.read_all','bulk_operation.execute','trash.restore','attachment.manage'
);

DROP TABLE IF EXISTS trash_entries CASCADE;
DROP TABLE IF EXISTS workflow_drafts CASCADE;
DROP TABLE IF EXISTS bulk_job_items CASCADE;
DROP TABLE IF EXISTS bulk_jobs CASCADE;
DROP TABLE IF EXISTS reminders CASCADE;
DROP TABLE IF EXISTS attachments CASCADE;
ALTER TABLE saved_views
    DROP COLUMN IF EXISTS description,
    DROP COLUMN IF EXISTS view_type,
    DROP COLUMN IF EXISTS visibility,
    DROP COLUMN IF EXISTS is_default,
    DROP COLUMN IF EXISTS is_favorite;
DROP TABLE IF EXISTS active_timers CASCADE;
DROP TABLE IF EXISTS work_logs CASCADE;
DROP TABLE IF EXISTS custom_field_definitions CASCADE;
DROP TABLE IF EXISTS comment_reactions CASCADE;
DROP TABLE IF EXISTS milestones CASCADE;
DROP TABLE IF EXISTS sprint_scope_history CASCADE;
DROP TABLE IF EXISTS sprint_items CASCADE;
DROP TABLE IF EXISTS sprints CASCADE;
DROP TABLE IF EXISTS project_settings CASCADE;
DROP TABLE IF EXISTS project_favorites CASCADE;
DROP TABLE IF EXISTS project_templates CASCADE;

ALTER TABLE comments
    DROP COLUMN IF EXISTS parent_comment_id,
    DROP COLUMN IF EXISTS is_pinned,
    DROP COLUMN IF EXISTS is_resolved,
    DROP COLUMN IF EXISTS edited_at;

ALTER TABLE work_items
    DROP COLUMN IF EXISTS milestone_id,
    DROP COLUMN IF EXISTS resolution,
    DROP COLUMN IF EXISTS resolved_at,
    DROP COLUMN IF EXISTS progress_pct,
    DROP COLUMN IF EXISTS backlog_rank,
    DROP COLUMN IF EXISTS bug_meta;
