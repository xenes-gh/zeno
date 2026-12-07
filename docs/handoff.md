# Zeno Life Planner — технический handoff

Документ для передачи проекта: что сделано, как устроено, что осталось.
Писался по факту, для разбора с другим специалистом или ИИ.

Дата: 7 декабря 2026. Репозиторий: `github.com/xenes-gh/zeno`, ветка `main`,
последний коммит `b03c6e6`. Развёрнуто: `https://zenolifeplanner.ru` (VPS TimeWeb,
Ubuntu 26.04, Amsterdam).

---

## 1. Контекст

Исходное приложение — **Blazor Server (C#/.NET 8)**, ~22 000 строк (из них ~12 000 CSS),
15 типов виджетов на «канвасе», всё состояние хранилось одним JSON на пользователя
в SQLite (`workspace_snapshots.payload_json`), бизнес-логика — внутри Razor-компонентов.

Задача — перенести **ядро** на новый стек: Go + PostgreSQL + REST + Vue 3 + TypeScript,
переосмыслив архитектуру (нормализованные таблицы вместо одного JSON, stateless-сервер).
Blazor-версия остаётся эталоном поведения.

«Ядро» по договорённости: вход, пространства, списки задач, задачи, канвас.

---

## 2. Архитектура

```
браузер (Vue 3 + TS + Pinia)
        │ HTTPS
        ▼
Caddy (контейнер web) ── статика SPA из dist
        └── /api/*  ──►  Go-сервис (контейнер api, :8080)
                              │
                        PostgreSQL 16 (контейнер postgres)
```

- Фронт и API на одном домене → нет CORS, cookie работает как first-party.
- Сервер stateless: состояние только в PostgreSQL, JWT проверяется по подписи.
- Всё поднимается одним `docker compose --profile full up -d --build`.

---

## 3. Бэкенд (Go 1.26)

### 3.1. Структура

```
zeno_back/
  cmd/api/main.go              точка входа: конфиг, миграции, пул, сервер, graceful shutdown
  internal/auth/
    password.go                Argon2id (m=64MB, t=2, p=2, соль 16 байт)
    token.go                   JWT HS256, срок 7 дней, httpOnly-cookie
  internal/config/config.go    конфиг из env, валидация (DATABASE_URL, JWT_SECRET ≥32)
  internal/httpapi/
    router.go                  маршруты, Server, Deps, /healthz, /readyz
    auth.go                    register/login/logout/me, middleware withAuth
    tasks.go                   списки и задачи
    dto.go                     JSON-типы ответов (camelCase) + конвертеры
    errors.go                  единый формат ошибок, маппинг доменных ошибок в HTTP
    middleware.go              логирование запросов (slog), recovery от паники
    router_test.go             10 тестов HTTP-слоя (валидация, авторизация, health)
    flow_test.go               3 сквозных теста с настоящей базой (skip без TEST_DATABASE_URL)
  internal/store/
    store.go                   pgxpool, Ping, Open
    migrate.go                 миграции через golang-migrate + embed.FS
    migrations/000001_init.*   схема
    migrations/000002_layout_seed.*  z_index_seed
    domain.go                  типы User/Workspace/List/Task/Widget/Snapshot + ошибки
    users.go                   создание пользователя (транзакция: user+workspace+list+layout)
    workspace.go               SnapshotForUser, SaveLayout (оптимистичная блокировка)
    tasks.go                   CreateList/CreateTask/UpdateTask/DeleteTask/DeleteList
    store_test.go              5 тестов схемы (каскады, уникальность, CHECK, миграции)
```

Зависимости: `github.com/jackc/pgx/v5`, `github.com/golang-migrate/migrate/v4`,
`github.com/golang-jwt/jwt/v5`, `golang.org/x/crypto`. Всё остальное — стандартная библиотека.

### 3.2. API (базовый путь `/api/v1`)

| Метод | Путь | Назначение | Ответ |
|---|---|---|---|
| POST | `/auth/register` | регистрация; транзакционно создаёт пространство, список, раскладку | 201 + cookie |
| POST | `/auth/login` | вход | 200 + cookie |
| POST | `/auth/logout` | выход, cookie удаляется | 204 |
| GET | `/auth/me` | текущий пользователь | 200 |
| GET | `/workspace` | пространство целиком: `workspace`, `lists[]`, `tasks[]`, `widgets[]`, `layoutVersion`, `zIndexSeed` | 200 |
| PUT | `/workspace/layout` | сохранить раскладку; тело `{widgets, zIndexSeed, layoutVersion}`; при устаревшей версии — 409 | 200 `{layoutVersion}` |
| POST | `/workspace/lists` | создать список | 201 |
| DELETE | `/lists/{listID}` | удалить список с задачами | 204 |
| POST | `/lists/{listID}/tasks` | создать задачу | 201 |
| PATCH | `/tasks/{taskID}` | частичное обновление (title/notes/priority/isDone/dueDate) | 200 |
| DELETE | `/tasks/{taskID}` | удалить задачу | 204 |
| GET | `/healthz` | живость процесса (не трогает базу) | 200 |
| GET | `/readyz` | готовность: ping базы, таймаут 2 с | 200 / 503 |

Формат ошибки: `{"code": "...", "message": "..."}`.
Коды: 400 (валидация), 401 (нет/истекла сессия), 404 (нет объекта или чужой — намеренно
не различаем), 409 (дубликат почты, конфликт версии раскладки), 500.

### 3.3. Схема БД

| Таблица | Ключевое |
|---|---|
| `users` | `id uuid pk`, `name`, `email`, `password_hash`; уникальный индекс `lower(email)` |
| `workspaces` | `user_id → users ON DELETE CASCADE`, `name`, `description`, `accent_color` |
| `todo_lists` | `workspace_id → workspaces CASCADE`, `title`, `position` |
| `tasks` | `todo_list_id → todo_lists CASCADE`, `title`, `notes`, `priority` (CHECK high/medium/low), `due_date`, `is_done`, `position` |
| `workspace_layouts` | `workspace_id UNIQUE`, `widgets jsonb`, `z_index_seed`, `version` |

Решения: каскады по всей цепочке; `position` с шагом 1024 (вставка без перенумерации);
JSONB только для раскладки; `version` — оптимистичная блокировка.

### 3.4. Безопасность

- Argon2id, параметры зашиты в строку хеша (можно менять, не ломая старые пароли).
- JWT в cookie `zeno_session`: `HttpOnly`, `SameSite=Lax`, `Secure` (env `COOKIE_SECURE`).
- Токен недоступен из JavaScript; пользователь перечитывается из БД на каждом запросе.
- Доступ к данным проверяется в SQL (`AND w.user_id = $1`).
- Ограничение тела запроса 128 КБ, `DisallowUnknownFields` для JSON.
- **Не сделано:** CSRF-токен (компенсация — `SameSite=Lax` + один домен).

### 3.5. Конфигурация (env)

| Переменная | Обязательна | Значение |
|---|---|---|
| `DATABASE_URL` | да | `postgres://user:pass@host:5432/db?sslmode=disable` |
| `JWT_SECRET` | да, ≥32 символов | `openssl rand -hex 32` |
| `HTTP_ADDR` | нет | `:8080` |
| `LOG_LEVEL` | нет | `info` |
| `RUN_MIGRATIONS` | нет | `true` |
| `COOKIE_SECURE` | нет | `true` на HTTPS |

### 3.6. Тесты

19 тестов: 10 в `httpapi` (валидация, 401, health/readyz с заглушкой `Readiness`),
3 сквозных (`TestFullUserFlow`: регистрация → пространство → задача → PATCH → layout → 409 →
logout; дубликат почты в разном регистре; чужой доступ → 404), 5 в `store`
(миграции идемпотентны, каскадное удаление, уникальность почты, CHECK приоритета, toMigrateURL).

```bash
cd zeno_back && go vet ./... && go test ./...
TEST_DATABASE_URL="..." go test ./... -count=1     # плюс сквозные
```

---

## 4. Фронтенд (Vue 3.5 + TypeScript + Pinia + Vite)

### 4.1. Структура

```
zeno_front/src/
  api/client.ts                fetch-обёртка: base URL, credentials: include, ApiError
  api/workspace.ts             типы ответов сервера (WorkspaceResponse, AccountUser)
  entities/                    task.ts, taskList.ts, habit.ts, calendar.ts, note.ts, focus.ts, workspace.ts
  features/auth/               sessionStore.ts (вход/выход/me), AuthView.vue
  features/workspace/
    workspaceStore.ts          состояние: workspace, lists, tasks, widgets, layoutVersion + локальные extras
    WorkspaceView.vue          раскладка: сайдбар + канвас
    components/WidgetFrame.vue рамка виджета: drag, resize, z-index
    components/WorkspaceCanvas.vue  сетка 20px, автоскролл к новому виджету
    components/WidgetLibrary.vue    библиотека виджетов
    components/WorkspaceToolbar.vue имя пространства, счётчик, пользователь, выход
  features/widgets/            TodoWidget, HabitsWidget, CalendarWidget, NotesWidget,
                               FocusTimerWidget, StatisticsWidget, WidgetGlyph,
                               widgetCatalog.ts (метаданные), widgetRegistry.ts (тип → компонент)
  shared/lib/                  grid.ts (снап), date.ts, id.ts, text.ts
  shared/storage/localExtras.ts  localStorage для привычек, событий, заметок, фокус-сессий, таймера
  styles/tokens.css, base.css   дизайн-токены (перенесены из design-system.css Blazor-версии)
```

### 4.2. Ключевые решения фронта

| Решение | Почему |
|---|---|
| Реестр виджетов вместо `@switch` | в Blazor был `switch` на 15 ветвей; здесь новый виджет = файл + строка |
| z-index через CSS, без сортировки массива | перестановка DOM-узлов ломала клики (mousedown/mouseup в разных местах) |
| Каждый виджет «Список дел» привязан к своему `listId` | иначе все виджеты показывали один набор задач |
| Поиск свободного места на канвасе (сетка 40px, зазор 20, ограничение ширины 960) | раньше виджет появлялся за краем экрана |
| Debounce 600 мс на сохранение раскладки + `layoutVersion` | канвас не ждёт сервера, но две вкладки не затирают друг друга (409 → перезагрузка) |
| Оптимистичные обновления + индикатор «не сохранено» | отзывчивость UI |
| `normalizeStoredState`/`normalizeTimer` на границе | старые localStorage не ломают новую схему |

### 4.3. Где хранятся данные

| Данные | Где |
|---|---|
| Пользователь, сессия | PostgreSQL + httpOnly-cookie |
| Списки, задачи, раскладка канваса | PostgreSQL |
| Привычки, события, заметки, фокус-сессии, таймер | `localStorage` (`zeno.extras.v1`) |

### 4.4. Виджеты (6)

1. **Список дел** — CRUD задач, приоритет, срок, счётчики; свой список у каждого виджета.
2. **Календарь** — сетка месяца, точки событий, панель дня, добавление/удаление события.
3. **Привычки** — отметки по дням недели, цель в неделю, добавление/удаление привычки.
4. **Заметки** — список, правка заголовка и текста на месте.
5. **Фокус-таймер** — фокус/перерыв, длительности, старт/пауза/сброс, история сессий;
   остаток считается от `endsAt`, поэтому перезагрузка не сбивает счёт.
6. **Статистика** — 4 карточки, «индекс ритма» (задачи 40% + привычки 30% + фокус 30%),
   столбики фокуса по дням, лучший день, прогресс привычек.

---

## 5. Деплой

- `docker-compose.yml` (корень): сервисы `web` (Caddy, порты 80/443/443-udp),
  `api` и `postgres` под профилем `full`; тома `caddy_data`, `caddy_config`, `pg_data`;
  `postgres` проброшен только на `127.0.0.1:5432`.
- `zeno_front/Dockerfile` — multi-stage: `node:22-alpine` (npm ci + build) → `caddy:2-alpine`.
- `zeno_back/Dockerfile` — `golang:1.26-alpine` (static build) → `alpine:3.21`,
  непривилегированный пользователь, healthcheck на `/healthz`.
- `zeno_front/Caddyfile` — статика, SPA-fallback, прокси `/api/*`, отдельные `rewrite`
  для `/api/healthz` и `/api/readyz`, кеш ассетов, security-заголовки.
- `.env.example` — шаблон (секреты помечены `:?`, при пустом значении Compose падает).
- `deploy/README.md` — пошагово про VPS, домен, HTTPS, бэкапы.

Проверки после запуска: `http://IP/healthz` (Caddy), `https://домен/api/healthz` (Go),
`https://домен/api/readyz` (Go + база).

---

## 6. Хронология работы

**6 декабря, вечер.**
1. Разбор Blazor-репозитория: домен, хранение, логика, «где живёт» таймер и сохранение.
2. Архитектурная сессия: выбрано «нормализованные таблицы + JSONB только для раскладки»,
   канвас остаётся лицом продукта, JWT в httpOnly-cookie, VPS + Postgres в контейнере.
3. Фронтенд-каркас Vue: канвас с drag/resize, три виджета, стор на Pinia.
4. Найден и исправлен баг с «пропадающими» кликами (перестановка DOM при z-index).
5. Виджет заметок; затем переход от плоского списка задач к спискам у виджетов
   (`TaskList`, `listId` у задач и виджетов), миграция старых localStorage.
6. Бэкенд: каркас (конфиг, логи, роутер, /healthz, graceful shutdown), затем PostgreSQL
   и миграции, затем аутентификация и CRUD задач, затем раскладка с версией.
7. Docker-обвязка: compose, два Dockerfile, Caddy, `.env.example`.
8. Проверки: 19 тестов на настоящем PostgreSQL (временная база), сквозной прогон в браузере.

**7 декабря.**
9. Развёртывание на VPS TimeWeb, серия проблем (см. раздел 11 отчёта `docs/report.md`).
10. Домен `zenolifeplanner.ru`, HTTPS через Caddy, смена IPv4 из-за блокировки нидерландских
    адресов у части российских провайдеров.
11. Добавлены виджеты: календарь на месяц, добавление привычек, фокус-таймер, статистика.

---

## 7. Текущее состояние

**Работает:** регистрация/вход, пространство, списки и задачи, сохранение раскладки,
6 виджетов, HTTPS по домену. С внешней сети `https://zenolifeplanner.ru` отдаёт 200
(проверено `curl --resolve`), `/api/readyz` — `{"status":"ok"}`.

**Проблема:** с домашней сети заказчика и с мобильного оператора доступ нестабилен —
российские провайдеры фильтруют IP этого дата-центра (объяснение поддержки TimeWeb).
Администрирование идёт через веб-консоль провайдера.

---

## 8. Что осталось (приоритет сверху вниз)

1. **Стабильный доступ из России** — переезд на российскую локацию или подбор IP,
   который не фильтруется. Проверять с целевой сети, не с сервера.
2. **CSRF-токен** для изменяющих запросов (сейчас только `SameSite=Lax`).
3. **Перенести привычки, события, заметки, фокус-сессии на сервер** — таблицы и ручки
   по образцу задач; сейчас они в `localStorage` и теряются при смене устройства.
4. **Подтверждение почты и восстановление пароля** — нужен `Mailer` (интерфейс +
   LogMailer для разработки, SMTP для прода) и таблицы `email_verifications`,
   `password_resets`.
5. **Подзадачи** — поле `subtasks` в контракте есть, значений нет.
6. **Удаление списка из UI** — ручка `DELETE /lists/{id}` реализована, кнопки нет.
7. **CI (GitHub Actions)** — typecheck фронта, `go vet`/`go test`, сборка образов.
8. **Бэкап БД в cron** + выгрузка с сервера.
9. **Мобильная адаптация канваса.**

---

## 9. Документы в репозитории

| Файл | Что внутри |
|---|---|
| `README.md` | обзор, запуск, структура |
| `docs/report.md` | отчёт по заданию, включая журнал проблем деплоя (раздел 11) |
| `docs/demo.md` | сценарий демо на 5 минут, ответы на вопросы, чек-лист |
| `docs/roadmap.md` | план этапов, решения, что не делаем |
| `zeno_back/README.md` | порядок чтения кода, словарик Go-понятий |
| `zeno_front/README.md` | структура, где что хранится, ограничения |
| `deploy/README.md` | VPS, домен, HTTPS, бэкапы, типовые ошибки |
