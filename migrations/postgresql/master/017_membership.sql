-- +goose Up
CREATE TABLE workspace_members (
    workspace_id INT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    user_id      INT NOT NULL CHECK (user_id > 0),
    PRIMARY KEY (workspace_id, user_id)
);

-- Составные FK связывают участника проекта с тем же workspace.
-- Для ссылки на пару полей PostgreSQL требует UNIQUE на оба поля.
ALTER TABLE projects ADD UNIQUE (id, workspace_id);

CREATE TABLE project_members (
    project_id   INT NOT NULL,
    workspace_id INT NOT NULL,
    user_id      INT NOT NULL CHECK (user_id > 0),
    PRIMARY KEY (project_id, user_id),
    FOREIGN KEY (project_id, workspace_id) REFERENCES projects(id, workspace_id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_members(workspace_id, user_id) ON DELETE CASCADE
);

-- Оба FK используют project_id, чтобы назначать задачи только участникам проекта.
ALTER TABLE tasks ADD UNIQUE (id, project_id);

CREATE TABLE task_assignees (
    task_id    INT NOT NULL,
    project_id INT NOT NULL,
    user_id    INT NOT NULL CHECK (user_id > 0),
    PRIMARY KEY (task_id, user_id),
    FOREIGN KEY (task_id, project_id) REFERENCES tasks(id, project_id) ON DELETE CASCADE,
    FOREIGN KEY (project_id, user_id) REFERENCES project_members(project_id, user_id) ON DELETE CASCADE
);
