-- +goose Up
-- При исключении участника назначения и членство в проектах снимает сервис.
-- Внешние ключи не позволяют пропустить зависимые записи.
ALTER TABLE task_assignees
    DROP CONSTRAINT task_assignees_project_id_user_id_fkey,
    ADD FOREIGN KEY (project_id, user_id) REFERENCES project_members(project_id, user_id);

ALTER TABLE project_members
    DROP CONSTRAINT project_members_workspace_id_user_id_fkey,
    ADD FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_members(workspace_id, user_id);
