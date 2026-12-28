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
WHERE id = ANY($1/* ids:[]int:notnull */::INT[])
ORDER BY id
OFFSET $2/* offset */
LIMIT $3/* limit */;

-- UpdateWorkspace
UPDATE workspaces
SET name = $1
WHERE id = $2
RETURNING id, name;

-- DeleteWorkspace
DELETE FROM workspaces
WHERE id = $1;

-- ListWorkspaceMembers
SELECT ARRAY(
  SELECT user_id FROM workspace_members
  WHERE workspace_id = p.id
  ORDER BY user_id
  OFFSET $1/* offset */ LIMIT $2/* limit */
) AS members/* :[]int:notnull */
FROM workspaces AS p
WHERE p.id = $3/* workspace_id */;

-- AddWorkspaceMember
WITH parent AS (
  SELECT id FROM workspaces WHERE id = $1/* workspace_id */
), added AS (
  INSERT INTO workspace_members (workspace_id, user_id)
  SELECT p.id, $2/* user_id */::INT FROM parent AS p
  ON CONFLICT (workspace_id, user_id) DO NOTHING
)
SELECT id FROM parent;

-- DeleteWorkspaceMember
WITH removed AS (
  DELETE FROM workspace_members WHERE workspace_id = $1 AND user_id = $2
)
SELECT id FROM workspaces WHERE id = $1;

-- LockWorkspaceMember
SELECT user_id FROM workspace_members
WHERE workspace_id = $1 AND user_id = $2
FOR UPDATE;
