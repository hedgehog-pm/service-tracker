-- +goose Up
CREATE TABLE workspaces (
    id   INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name TEXT NOT NULL
);

ALTER TABLE projects
    ADD COLUMN workspace_id INT NOT NULL REFERENCES workspaces(id),
    ADD UNIQUE (workspace_id, key);
