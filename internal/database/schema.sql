CREATE TABLE IF NOT EXISTS workspaces (
    id       TEXT PRIMARY KEY,
    name     TEXT NOT NULL,
    color    TEXT NOT NULL,
    position INT  NOT NULL
);

CREATE TABLE IF NOT EXISTS columns (
    id           TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    title        TEXT NOT NULL,
    position     INT  NOT NULL
);

CREATE TABLE IF NOT EXISTS cards (
    id          TEXT PRIMARY KEY,
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at  BIGINT NOT NULL
);

CREATE TABLE IF NOT EXISTS inbox_cards (
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    position     INT  NOT NULL,
    card_id      TEXT NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    PRIMARY KEY (workspace_id, position)
);

CREATE TABLE IF NOT EXISTS column_cards (
    column_id TEXT NOT NULL REFERENCES columns(id) ON DELETE CASCADE,
    position  INT  NOT NULL,
    card_id   TEXT NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    PRIMARY KEY (column_id, position)
);

CREATE TABLE IF NOT EXISTS prefs (
    id                  INT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    active_workspace_id TEXT REFERENCES workspaces(id) ON DELETE SET NULL,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS metadata (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
