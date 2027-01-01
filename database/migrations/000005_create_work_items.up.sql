-- 000005_create_work_items.up.sql
-- Work types, work items (with cycle prevention & FTS vector), and multi-contributor assignments.

CREATE TABLE work_types (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID REFERENCES organizations(id) ON DELETE CASCADE,
    key TEXT NOT NULL CHECK (key ~ '^[a-z][a-z0-9_]{1,32}$'),
    name TEXT NOT NULL,
    color TEXT NOT NULL DEFAULT '#3157D5',
    icon TEXT NOT NULL DEFAULT 'check-square',
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE NULLS NOT DISTINCT (organization_id, key)
);

CREATE TABLE work_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    project_id UUID NOT NULL,
    item_number INTEGER NOT NULL CHECK (item_number >= 1),
    item_key TEXT NOT NULL,
    work_type_id UUID NOT NULL REFERENCES work_types(id) ON DELETE RESTRICT,
    status_id UUID NOT NULL,
    parent_id UUID,
    summary TEXT NOT NULL CHECK (char_length(trim(summary)) BETWEEN 2 AND 240),
    description TEXT NOT NULL DEFAULT '',
    acceptance_criteria TEXT NOT NULL DEFAULT '',
    priority TEXT NOT NULL DEFAULT 'medium' CHECK (priority IN ('low', 'medium', 'high', 'critical')),
    severity TEXT NOT NULL DEFAULT 'major' CHECK (severity IN ('minor', 'major', 'critical', 'blocker')),
    is_blocked BOOLEAN NOT NULL DEFAULT FALSE,
    blocked_reason TEXT,
    primary_owner_id UUID REFERENCES users(id) ON DELETE SET NULL,
    reporter_id UUID REFERENCES users(id) ON DELETE SET NULL,
    reviewer_id UUID REFERENCES users(id) ON DELETE SET NULL,
    qa_owner_id UUID REFERENCES users(id) ON DELETE SET NULL,
    component TEXT,
    sprint_name TEXT,
    release_version TEXT,
    start_date DATE,
    due_date DATE,
    story_points NUMERIC(6,2) CHECK (story_points IS NULL OR story_points >= 0),
    original_estimate_minutes INTEGER CHECK (original_estimate_minutes IS NULL OR original_estimate_minutes >= 0),
    remaining_estimate_minutes INTEGER CHECK (remaining_estimate_minutes IS NULL OR remaining_estimate_minutes >= 0),
    time_spent_minutes INTEGER CHECK (time_spent_minutes IS NULL OR time_spent_minutes >= 0),
    board_position DOUBLE PRECISION NOT NULL DEFAULT 1000,
    custom_fields JSONB NOT NULL DEFAULT '{}'::jsonb,
    search_vector TSVECTOR GENERATED ALWAYS AS (
        setweight(to_tsvector('english', coalesce(item_key, '')), 'A') ||
        setweight(to_tsvector('english', coalesce(summary, '')), 'A') ||
        setweight(to_tsvector('english', coalesce(description, '')), 'B') ||
        setweight(to_tsvector('english', coalesce(acceptance_criteria, '')), 'C')
    ) STORED,
    version INTEGER NOT NULL DEFAULT 1 CHECK (version >= 1),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    deleted_by UUID REFERENCES users(id) ON DELETE SET NULL,
    CHECK (due_date IS NULL OR start_date IS NULL OR due_date >= start_date),
    CHECK (parent_id IS NULL OR parent_id <> id),
    FOREIGN KEY (organization_id, project_id) REFERENCES projects(organization_id, id) ON DELETE CASCADE,
    FOREIGN KEY (organization_id, status_id) REFERENCES statuses(organization_id, id) ON DELETE RESTRICT,
    UNIQUE (organization_id, project_id, item_number),
    UNIQUE (organization_id, item_key),
    UNIQUE (organization_id, id)
);

ALTER TABLE work_items
    ADD CONSTRAINT fk_work_items_parent
    FOREIGN KEY (organization_id, parent_id)
    REFERENCES work_items(organization_id, id)
    ON DELETE SET NULL;

CREATE TRIGGER trg_work_items_updated_at
    BEFORE UPDATE ON work_items
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Prevent parent-child cycles in work_items hierarchy.
CREATE OR REPLACE FUNCTION prevent_work_item_cycle()
RETURNS TRIGGER AS $$
DECLARE
    found_cycle BOOLEAN;
BEGIN
    IF NEW.parent_id IS NULL THEN
        RETURN NEW;
    END IF;
    IF NEW.parent_id = NEW.id THEN
        RAISE EXCEPTION 'Work item cannot be its own parent' USING ERRCODE = '23514';
    END IF;

    WITH RECURSIVE ancestors AS (
        SELECT id, parent_id, 1 AS depth
        FROM work_items
        WHERE id = NEW.parent_id AND organization_id = NEW.organization_id
        UNION ALL
        SELECT wi.id, wi.parent_id, a.depth + 1
        FROM work_items wi
        INNER JOIN ancestors a ON wi.id = a.parent_id
        WHERE wi.organization_id = NEW.organization_id AND a.depth < 32
    )
    SELECT EXISTS (SELECT 1 FROM ancestors WHERE id = NEW.id) INTO found_cycle;

    IF found_cycle THEN
        RAISE EXCEPTION 'Cyclic parent-child relationship detected for work item %', NEW.id USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_work_items_prevent_cycle
    BEFORE INSERT OR UPDATE OF parent_id ON work_items
    FOR EACH ROW EXECUTE FUNCTION prevent_work_item_cycle();

CREATE TABLE work_item_assignments (
    organization_id UUID NOT NULL,
    work_item_id UUID NOT NULL,
    user_id UUID NOT NULL,
    assignment_role TEXT NOT NULL DEFAULT 'contributor' CHECK (
        assignment_role IN ('primary_owner', 'contributor', 'reviewer', 'qa_owner', 'approver', 'watcher')
    ),
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    assigned_by UUID REFERENCES users(id) ON DELETE SET NULL,
    PRIMARY KEY (work_item_id, user_id, assignment_role),
    FOREIGN KEY (organization_id, work_item_id) REFERENCES work_items(organization_id, id) ON DELETE CASCADE,
    FOREIGN KEY (organization_id, user_id) REFERENCES memberships(organization_id, user_id) ON DELETE CASCADE
);
