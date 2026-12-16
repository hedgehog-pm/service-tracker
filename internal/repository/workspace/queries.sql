-- InsertWorkspace
INSERT INTO workspaces (name)
VALUES ($1)/* rows */
RETURNING id, name;

-- GetWorkspace
SELECT id, name
FROM workspaces
WHERE id = $1;

-- ListWorkspaces
SELECT id, name
FROM workspaces
ORDER BY id
OFFSET $1/* offset */
LIMIT $2/* limit */;

-- UpdateWorkspace
UPDATE workspaces
SET name = $1
WHERE id = $2
RETURNING id, name;

-- DeleteWorkspace
DELETE FROM workspaces
WHERE id = $1;

-- ListWorkspaceMembers
SELECT user_id FROM workspace_members
WHERE workspace_id = $1
ORDER BY user_id
OFFSET $2/* offset */ LIMIT $3/* limit */;

-- AddWorkspaceMember
INSERT INTO workspace_members (workspace_id, user_id)
SELECT w.id, $2/* user_id */::INT FROM workspaces AS w WHERE w.id = $1/* workspace_id */
ON CONFLICT (workspace_id, user_id) DO NOTHING;

-- DeleteWorkspaceMember
DELETE FROM workspace_members WHERE workspace_id = $1 AND user_id = $2;
