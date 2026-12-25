-- +goose Up
-- У существующих задач и записей трудозатрат автор неизвестен.
ALTER TABLE tasks ADD COLUMN created_by INT CHECK (created_by > 0);
ALTER TABLE task_worklogs ADD COLUMN user_id INT CHECK (user_id > 0);
