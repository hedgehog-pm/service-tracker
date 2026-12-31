-- InsertTaskAttachment
WITH task AS (
  SELECT id FROM tasks
  WHERE project_id = $1/* project_id */ AND id = $2/* task_id */
  FOR KEY SHARE
), pending AS (
  DELETE FROM object_deletions
  WHERE object_key = $3/* id */ AND available_at > statement_timestamp()
    AND retry_at = '-infinity'
    AND EXISTS (SELECT 1 FROM task)
  RETURNING object_key
), saved AS (
  INSERT INTO task_attachments (id, task_id, author_id, name, size, created_at)
  SELECT pending.object_key, task.id, $4/* author_id */, $5/* name */, $6/* size */, $7/* created_at */
  FROM task CROSS JOIN pending
  RETURNING id
)
SELECT EXISTS(SELECT 1 FROM saved) AS inserted FROM task;

-- GetTaskAttachment
SELECT a.id, a.task_id, a.author_id, a.name, a.size, a.created_at
FROM task_attachments AS a
JOIN tasks AS t ON t.id = a.task_id
WHERE t.project_id = $1 AND a.task_id = $2 AND a.id = $3;

-- ListTaskAttachments
WITH task AS (
  SELECT id FROM tasks WHERE project_id = $1/* project_id */ AND id = $2/* task_id */
)
SELECT t.id AS task_id,
  a.id/* ::null */,
  a.author_id/* ::null */,
  a.name/* ::null */,
  a.size/* ::null */,
  a.created_at/* ::null */
FROM task AS t
LEFT JOIN LATERAL (
  SELECT id, author_id, name, size, created_at
  FROM task_attachments
  WHERE task_id = t.id
  ORDER BY created_at DESC, id DESC
  OFFSET $3/* offset */ LIMIT $4/* limit */
) AS a ON TRUE
ORDER BY a.created_at DESC, a.id DESC;

-- DeleteTaskAttachment
WITH removed AS (
  DELETE FROM task_attachments
  WHERE EXISTS (SELECT 1 FROM tasks WHERE project_id = $1/* project_id */ AND id = task_attachments.task_id)
    AND task_id = $2/* task_id */ AND id = $3/* id */
  RETURNING id
)
INSERT INTO object_deletions (object_key)
SELECT id FROM removed;

-- DeleteTaskAttachments
WITH removed AS (
  DELETE FROM task_attachments WHERE task_id = $1/* task_id */
  RETURNING id
)
INSERT INTO object_deletions (object_key)
SELECT id FROM removed;

-- DeleteProjectAttachments
WITH removed AS (
  DELETE FROM task_attachments
  WHERE task_id IN (SELECT id FROM tasks WHERE project_id = $1/* project_id */)
  RETURNING id
)
INSERT INTO object_deletions (object_key)
SELECT id FROM removed;

-- QueueObjectDeletion
INSERT INTO object_deletions (object_key, available_at)
SELECT $1/* object_key */, $2/* available_at */
ON CONFLICT (object_key) DO UPDATE
SET available_at = LEAST(object_deletions.available_at, EXCLUDED.available_at);

-- PendingObjectDeletions
WITH due AS (
  SELECT object_key FROM object_deletions
  WHERE available_at <= statement_timestamp() AND retry_at <= statement_timestamp()
  ORDER BY GREATEST(available_at, retry_at), object_key
  LIMIT $1/* limit */
  FOR UPDATE SKIP LOCKED
)
UPDATE object_deletions
SET retry_at = statement_timestamp() + INTERVAL '1 minute'
WHERE object_key IN (SELECT object_key FROM due)
RETURNING object_key;

-- FinishObjectDeletion
DELETE FROM object_deletions WHERE object_key = $1;
