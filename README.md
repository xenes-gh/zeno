# Zeno Life Planner

Личное рабочее пространство: канвас с виджетами, списки задач, заметки.
Переписано с Blazor Server (C#) на Go + Vue 3 + TypeScript + PostgreSQL.

## Что уже работает

- Регистрация и вход: пароль хешируется Argon2id, сессия — JWT в httpOnly-cookie.
- Канвас: перетаскивание и изменение размера виджетов, сетка 20 px, сохранение раскладки на сервере.
- Списки задач: каждый виджет «Список дел» показывает свой список; создание, отметка, удаление задач.
- Календарь на месяц с добавлением событий, трекер привычек с созданием новых привычек.
- Фокус-таймер (сессии и перерывы) и статистика: задачи, привычки, минуты фокуса по дням.
- Заметки и всё перечисленное выше, кроме задач и канваса, пока хранится в браузере.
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

Всё через Docker Compose, без локальных скриптов:

```bash
cp .env.example .env                              # один раз: пароль БД и JWT_SECRET
docker compose --profile full up -d --build       # статика + API + PostgreSQL
```

Открыть `http://localhost`. После правок в коде нужна пересборка:

```bash
docker compose --profile full up -d --build
```

Полезное:

```bash
docker compose ps                     # что запущено
docker compose logs -f api            # логи API
docker compose logs -f web            # логи Caddy
docker compose down                   # остановить (данные в томе сохраняются)
```

Проверка, что всё живо: `http://localhost/healthz` (контейнер `web`)
и `http://localhost/api/readyz` (API и база).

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
