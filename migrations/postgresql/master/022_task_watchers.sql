-- +goose Up
CREATE TABLE task_watchers (
    task_id INT NOT NULL REFERENCES tasks(id),
    user_id INT NOT NULL CHECK (user_id > 0),
    PRIMARY KEY (task_id, user_id)
);
