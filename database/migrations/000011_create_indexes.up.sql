-- 000011_create_indexes.up.sql
-- Justified query indexes including partial indexes for active rows, FTS, and pg_trgm.

CREATE INDEX idx_memberships_org_active ON memberships (organization_id, user_id) WHERE deleted_at IS NULL AND status = 'active';
CREATE INDEX idx_projects_org_active ON projects (organization_id, status, updated_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_projects_name_trgm ON projects USING gin (name gin_trgm_ops) WHERE deleted_at IS NULL;

CREATE INDEX idx_work_items_org_project_active ON work_items (organization_id, project_id, updated_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_work_items_org_status_pos ON work_items (organization_id, status_id, board_position ASC) WHERE deleted_at IS NULL;
CREATE INDEX idx_work_items_org_owner ON work_items (organization_id, primary_owner_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_work_items_org_due_date ON work_items (organization_id, due_date) WHERE deleted_at IS NULL AND due_date IS NOT NULL;
CREATE INDEX idx_work_items_parent ON work_items (organization_id, parent_id) WHERE deleted_at IS NULL AND parent_id IS NOT NULL;
CREATE INDEX idx_work_items_search_vector ON work_items USING gin (search_vector) WHERE deleted_at IS NULL;
CREATE INDEX idx_work_items_summary_trgm ON work_items USING gin (summary gin_trgm_ops) WHERE deleted_at IS NULL;
CREATE INDEX idx_work_items_key_trgm ON work_items USING gin (item_key gin_trgm_ops) WHERE deleted_at IS NULL;

CREATE INDEX idx_comments_work_item ON comments (organization_id, work_item_id, created_at ASC) WHERE deleted_at IS NULL;
CREATE INDEX idx_status_history_work_item ON status_history (organization_id, work_item_id, created_at DESC);
CREATE INDEX idx_revisions_work_item ON work_item_revisions (organization_id, work_item_id, version DESC);
CREATE INDEX idx_activity_logs_org_recent ON activity_logs (organization_id, created_at DESC);
CREATE INDEX idx_activity_logs_entity ON activity_logs (organization_id, entity_type, entity_id, created_at DESC);
CREATE INDEX idx_audit_logs_org_recent ON audit_logs (organization_id, created_at DESC);

CREATE INDEX idx_notifications_unread ON notifications (organization_id, recipient_id, created_at DESC) WHERE is_read = FALSE;
CREATE INDEX idx_outbox_pending ON outbox_events (available_at ASC) WHERE status = 'pending';
CREATE INDEX idx_idempotency_expires ON idempotency_keys (expires_at);
