-- 000006_create_boards.up.sql
-- Kanban/Scrum boards, columns, and column-to-status mappings.

CREATE TABLE boards (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    project_id UUID,
    name TEXT NOT NULL CHECK (char_length(trim(name)) BETWEEN 2 AND 120),
    description TEXT,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    FOREIGN KEY (organization_id, project_id) REFERENCES projects(organization_id, id) ON DELETE CASCADE,
    UNIQUE (organization_id, id)
);

CREATE TRIGGER trg_boards_updated_at
    BEFORE UPDATE ON boards
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE board_columns (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL,
    board_id UUID NOT NULL,
    key TEXT NOT NULL CHECK (key ~ '^[a-z][a-z0-9_]{1,40}$'),
    name TEXT NOT NULL,
    position INTEGER NOT NULL CHECK (position >= 0),
    wip_limit INTEGER CHECK (wip_limit IS NULL OR wip_limit >= 1),
    is_collapsed BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (organization_id, board_id) REFERENCES boards(organization_id, id) ON DELETE CASCADE,
    UNIQUE (board_id, key),
    UNIQUE (organization_id, id)
);

CREATE TABLE column_statuses (
    organization_id UUID NOT NULL,
    column_id UUID NOT NULL,
    status_id UUID NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (column_id, status_id),
    FOREIGN KEY (organization_id, column_id) REFERENCES board_columns(organization_id, id) ON DELETE CASCADE,
    FOREIGN KEY (organization_id, status_id) REFERENCES statuses(organization_id, id) ON DELETE CASCADE
);
