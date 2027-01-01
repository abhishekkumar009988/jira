-- 000013_add_perf_indexes.up.sql
-- Composite partial indexes driven by 10,000-row EXPLAIN ANALYZE benchmarks:
-- eliminates Seq Scan + top-N sort for active org work-item listings and priority counts.

CREATE INDEX idx_work_items_org_updated_active
    ON work_items (organization_id, updated_at DESC)
    WHERE deleted_at IS NULL;

CREATE INDEX idx_work_items_org_priority_active
    ON work_items (organization_id, priority)
    WHERE deleted_at IS NULL;
