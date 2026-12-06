-- Начальная схема: пользователи, пространства, списки задач, задачи, раскладка канваса.
-- Источник правды — нормализованные таблицы; JSONB остаётся только для раскладки,
-- потому что расположение виджетов не имеет смысла по отдельности.

CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name          text NOT NULL,
    email         text NOT NULL,
    password_hash text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

-- Почта сравнивается без учёта регистра, поэтому уникальность — по lower(email).
CREATE UNIQUE INDEX users_email_unique ON users (lower(email));

CREATE TABLE workspaces (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name         text NOT NULL,
    description  text NOT NULL DEFAULT '',
    accent_color text NOT NULL DEFAULT '#3d8cff',
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX workspaces_user_id_idx ON workspaces (user_id);

CREATE TABLE todo_lists (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
    title        text NOT NULL,
    position     integer NOT NULL DEFAULT 0,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX todo_lists_workspace_id_idx ON todo_lists (workspace_id, position);

CREATE TABLE tasks (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    todo_list_id uuid NOT NULL REFERENCES todo_lists (id) ON DELETE CASCADE,
    title        text NOT NULL,
    notes        text NOT NULL DEFAULT '',
    priority     text NOT NULL DEFAULT 'medium'
                 CHECK (priority IN ('high', 'medium', 'low')),
    due_date     date,
    is_done      boolean NOT NULL DEFAULT false,
    position     integer NOT NULL DEFAULT 0,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX tasks_todo_list_id_idx ON tasks (todo_list_id, position);

CREATE TABLE workspace_layouts (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL UNIQUE REFERENCES workspaces (id) ON DELETE CASCADE,
    widgets      jsonb NOT NULL DEFAULT '[]'::jsonb,
    -- Номер версии нужен, чтобы не потерять правки при двух открытых вкладках.
    version      integer NOT NULL DEFAULT 1,
    updated_at   timestamptz NOT NULL DEFAULT now()
);
