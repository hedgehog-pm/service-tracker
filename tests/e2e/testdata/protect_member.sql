-- Блокируем последний шаг исключения, чтобы проверить откат членства и назначений.
CREATE TABLE protected_members (
    workspace_id INT,
    user_id INT,
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_members(workspace_id, user_id)
);
INSERT INTO protected_members SELECT workspace_id, user_id FROM workspace_members WHERE user_id = 2;
