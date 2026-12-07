SELECT CASE WHEN NOT EXISTS (SELECT FROM workspaces) AND NOT EXISTS (SELECT FROM prefs WHERE id = 1)
THEN NULL ELSE jsonb_build_object(
    'workspaceIds', COALESCE((SELECT jsonb_agg(id ORDER BY position, id) FROM workspaces), '[]'),
    'activeWorkspaceId', (SELECT active_workspace_id FROM prefs WHERE id = 1),
    'workspaces', COALESCE((SELECT jsonb_object_agg(w.id, jsonb_build_object(
        'id', w.id, 'name', w.name, 'color', w.color,
        'columnIds', COALESCE((SELECT jsonb_agg(c.id ORDER BY c.position, c.id) FROM columns c WHERE c.workspace_id = w.id), '[]'),
        'inboxCardIds', COALESCE((SELECT jsonb_agg(i.card_id ORDER BY i.position) FROM inbox_cards i WHERE i.workspace_id = w.id), '[]')
    )) FROM workspaces w), '{}'),
    'columns', COALESCE((SELECT jsonb_object_agg(c.id, jsonb_build_object(
        'id', c.id, 'title', c.title,
        'cardIds', COALESCE((SELECT jsonb_agg(m.card_id ORDER BY m.position) FROM column_cards m WHERE m.column_id = c.id), '[]')
    )) FROM columns c), '{}'),
    'cards', COALESCE((SELECT jsonb_object_agg(id, jsonb_build_object(
        'id', id, 'title', title, 'description', COALESCE(description, ''), 'createdAt', COALESCE(created_at, 0)
    )) FROM cards), '{}')
)::text END;
