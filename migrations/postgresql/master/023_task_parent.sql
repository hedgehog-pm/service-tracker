-- +goose Up
-- Родитель и подзадача должны принадлежать одному проекту.
ALTER TABLE tasks
    ADD COLUMN parent_id INT,
    ADD FOREIGN KEY (parent_id, project_id) REFERENCES tasks(id, project_id);
