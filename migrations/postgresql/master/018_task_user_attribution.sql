-- +goose Up
-- У существующих задач и записей трудозатрат автор неизвестен.
ALTER TABLE tasks ADD COLUMN created_by INT CHECK (created_by > 0);
ALTER TABLE task_worklogs ADD COLUMN user_id INT CHECK (user_id > 0);

CREATE INDEX tasks_project_created_by_idx ON tasks (project_id, created_by);
CREATE INDEX task_worklogs_task_user_idx ON task_worklogs (task_id, user_id);
