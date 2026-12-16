-- +goose Up
CREATE TABLE workspaces (
    id   INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name TEXT NOT NULL
);

ALTER TABLE projects
    ADD FOREIGN KEY (workspace_id) REFERENCES workspaces(id);
