-- +goose Up
-- Если на удалённый комментарий ответили, сохраняем ссылку и очищаем body.
CREATE TABLE task_comments (
    id          INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    task_id     INT NOT NULL REFERENCES tasks(id),
    author_id   INT NOT NULL CHECK (author_id > 0),
    reply_to_id INT REFERENCES task_comments(id),
    body        TEXT,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL
);
