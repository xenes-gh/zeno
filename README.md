# Zeno Life Planner

Личное рабочее пространство: канвас с виджетами, списки задач, заметки.
Переписано с Blazor Server (C#) на Go + Vue 3 + TypeScript + PostgreSQL.

## Что уже работает

- Регистрация и вход: пароль хешируется Argon2id, сессия — JWT в httpOnly-cookie.
- Канвас: перетаскивание и изменение размера виджетов, сетка 20 px, сохранение раскладки на сервере.
- Списки задач: каждый виджет «Список дел» показывает свой список; создание, отметка, удаление задач.
- Заметки и трекер привычек (пока локально в браузере).
- PostgreSQL с миграциями, проверки живости и готовности, Docker Compose для деплоя.

## Стек

| Слой | Технологии |
|---|---|
| Frontend | Vue 3, TypeScript, Pinia, Vite |
| Backend | Go 1.26, стандартная библиотека, `pgx`, `golang-migrate` |
| База | PostgreSQL 16 |
| Деплой | Docker Compose, Caddy (статика + HTTPS + прокси) |

## Как запустить целиком

```bash
cp .env.example .env        # заполнить POSTGRES_PASSWORD и JWT_SECRET
docker compose --profile full up -d --build
```

Открыть `http://localhost` — приложение сразу с API и базой.

## Как запустить для разработки

Всё через один скрипт — он читает `.env` и собирает `DATABASE_URL` сам:

```bash
scripts/dev.sh db      # PostgreSQL в Docker (в фоне)
scripts/dev.sh api     # Go-сервис на :8080, миграции применяются сами
scripts/dev.sh web     # фронтенд на :5173, /api проксируется на :8080
scripts/dev.sh test    # тесты бэкенда, включая сценарии с базой
```

То же самое из редактора Zed: палитра команд → `task: spawn` → выбрать
`dev: база данных`, `dev: API (Go)`, `dev: фронтенд (Vue)` или `dev: тесты бэкенда`.
Описан��е задач лежит в [.zed/tasks.json](.zed/tasks.json), поэтому у любого,
кто откроет проект, они появятся сами.

Вручную, если нужен контроль над переменными:

```bash
cd zeno_back
export DATABASE_URL="postgres://zeno:ПАРОЛЬ@127.0.0.1:5432/zeno?sslmode=disable"
export JWT_SECRET="$(openssl rand -hex 32)"
go run ./cmd/api

cd zeno_front && npm install && npm run dev
```

Подробности: [zeno_back/README.md](zeno_back/README.md), [zeno_front/README.md](zeno_front/README.md),
[deploy/README.md](deploy/README.md), план работ — [docs/roadmap.md](docs/roadmap.md).

## Структура

```
zeno_back/            Go: cmd/api, internal/{auth,config,httpapi,store}
zeno_front/           Vue: src/{api,entities,features,shared}
deploy/               инструкции по серверу
docs/                 план работ, демо-сценарий
legacy-blazor/        клон исходного приложения (в git не входит)
```

## Тесты

```bash
cd zeno_back && go test ./...                     # HTTP-слой и валидация
TEST_DATABASE_URL="..." go test ./... -count=1    # плюс сквозные сценарии с базой
cd zeno_front && npm run typecheck                # типы
```
