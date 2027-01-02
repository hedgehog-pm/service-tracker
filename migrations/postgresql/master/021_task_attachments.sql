-- +goose Up
-- Ключ объекта в S3 совпадает с id вложения.
CREATE TABLE task_attachments (
    id         TEXT PRIMARY KEY,
    task_id    INT NOT NULL REFERENCES tasks(id),
    author_id  INT NOT NULL CHECK (author_id > 0),
    name       TEXT NOT NULL,
    size       BIGINT NOT NULL CHECK (size >= 0),
    created_at TIMESTAMPTZ NOT NULL
);

-- До загрузки ставим объект в очередь с отсрочкой на случай сбоя.
-- Сохранение вложения отменяет удаление. Удаление вложения ставит объект в очередь снова.
CREATE TABLE object_deletions (
    object_key   TEXT PRIMARY KEY,
    available_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    retry_at     TIMESTAMPTZ NOT NULL DEFAULT '-infinity'
);
