-- GetTaskComment
SELECT c.id, c.task_id, c.author_id, c.reply_to_id, c.body, c.created_at, c.updated_at
FROM task_comments AS c
JOIN tasks AS t ON t.id = c.task_id
WHERE t.project_id = $1 AND c.task_id = $2 AND c.id = $3;

-- ListTaskComments
SELECT
  t.id AS task_id,
  c.id/* ::null */,
  c.author_id/* ::null */,
  c.reply_to_id/* ::null */,
  c.body/* ::null */,
  c.created_at/* ::null */,
  c.updated_at/* ::null */,
  parent.author_id/* ::null */ AS reply_author_id,
  LEFT(parent.body, 160)/* ::null */ AS reply_body
FROM tasks AS t
LEFT JOIN (
  SELECT id, task_id, author_id, reply_to_id, body, created_at, updated_at
  FROM task_comments
  WHERE task_id = $2/* task_id */
  ORDER BY id DESC
  OFFSET $3/* offset */
  LIMIT $4/* limit */
) AS c ON c.task_id = t.id
LEFT JOIN task_comments AS parent ON parent.id = c.reply_to_id AND parent.task_id = t.id
WHERE t.project_id = $1/* project_id */ AND t.id = $2
ORDER BY c.id DESC;

-- InsertTaskComment
INSERT INTO task_comments (task_id, author_id, reply_to_id, body, created_at, updated_at)
SELECT t.id, $1/* author_id */, $2/* reply_to_id:*int:notnull */::INT, $3/* body */, $4/* created_at */, $4
FROM tasks AS t
WHERE t.project_id = $5/* project_id */ AND t.id = $6/* task_id */
  AND ($2::INT IS NULL OR EXISTS (
    SELECT 1 FROM task_comments
    WHERE id = $2 AND task_id = t.id AND body IS NOT NULL
    FOR SHARE
  ))
RETURNING id, task_id, author_id, reply_to_id, body, created_at, updated_at;

-- UpdateTaskComment
UPDATE task_comments AS c
SET body = $1/* body */, updated_at = $2/* updated_at */
WHERE EXISTS (SELECT 1 FROM tasks WHERE project_id = $3/* project_id */ AND id = c.task_id)
  AND c.task_id = $4
  AND c.id = $5 AND c.author_id = $6 AND c.body IS NOT NULL
RETURNING c.id, c.task_id, c.author_id, c.reply_to_id, c.body, c.created_at, c.updated_at;

-- ClearTaskComment
UPDATE task_comments AS c
SET body = NULL, updated_at = CURRENT_TIMESTAMP
WHERE EXISTS (SELECT 1 FROM tasks WHERE project_id = $1/* project_id */ AND id = c.task_id)
  AND c.task_id = $2
  AND c.id = $3 AND c.body IS NOT NULL;

-- DeleteUnreferencedComment
DELETE FROM task_comments AS c
WHERE c.id = $1 AND c.body IS NULL
  AND NOT EXISTS (SELECT 1 FROM task_comments WHERE reply_to_id = c.id);

-- DeleteTaskComments
DELETE FROM task_comments WHERE task_id = $1;

-- DeleteProjectComments
DELETE FROM task_comments WHERE task_id IN (SELECT id FROM tasks WHERE project_id = $1/* project_id */);
