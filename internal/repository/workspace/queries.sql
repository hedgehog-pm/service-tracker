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
