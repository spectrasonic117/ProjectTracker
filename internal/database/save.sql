WITH snapshot AS (
    SELECT $1::jsonb AS data
), workspace_items AS (
    SELECT id, position - 1 AS position, data->'workspaces'->id AS item
    FROM snapshot, jsonb_array_elements_text(data->'workspaceIds') WITH ORDINALITY AS ws(id, position)
), column_items AS (
    SELECT col.id, ws.id AS workspace_id, col.position - 1 AS position, data->'columns'->col.id AS item
    FROM snapshot, workspace_items ws
    CROSS JOIN LATERAL jsonb_array_elements_text(ws.item->'columnIds') WITH ORDINALITY AS col(id, position)
), saved_cards AS (
    INSERT INTO cards (id, title, description, created_at)
    SELECT id, item->>'title', COALESCE(item->>'description', ''), COALESCE((item->>'createdAt')::bigint, 0)
    FROM snapshot, jsonb_each(data->'cards') AS card(id, item)
), saved_workspaces AS (
    INSERT INTO workspaces (id, name, color, position)
    SELECT id, item->>'name', COALESCE(item->>'color', '#0a84ff'), position FROM workspace_items
), saved_columns AS (
    INSERT INTO columns (id, workspace_id, title, position)
    SELECT id, workspace_id, CASE WHEN item IS NOT NULL THEN COALESCE(item->>'title', '') END, position FROM column_items
), saved_inbox AS (
    INSERT INTO inbox_cards (workspace_id, card_id, position)
    SELECT ws.id, card.id, card.position - 1 FROM workspace_items ws
    CROSS JOIN LATERAL jsonb_array_elements_text(ws.item->'inboxCardIds') WITH ORDINALITY AS card(id, position)
), saved_memberships AS (
    INSERT INTO column_cards (column_id, card_id, position)
    SELECT col.id, card.id, card.position - 1 FROM column_items col
    CROSS JOIN LATERAL jsonb_array_elements_text(col.item->'cardIds') WITH ORDINALITY AS card(id, position)
)
INSERT INTO prefs (id, active_workspace_id, updated_at)
SELECT 1, data->>'activeWorkspaceId', NOW() FROM snapshot
ON CONFLICT (id) DO UPDATE SET active_workspace_id = EXCLUDED.active_workspace_id, updated_at = NOW();
