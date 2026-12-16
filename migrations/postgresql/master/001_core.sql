-- +goose Up
CREATE TABLE projects (
    id           INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workspace_id INT NOT NULL,
    key          TEXT NOT NULL,
    name         TEXT NOT NULL,
    next_number  INT NOT NULL,
    UNIQUE (workspace_id, key)
);

CREATE TABLE modules (
    id         INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id INT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    UNIQUE (id, project_id)
);
