package store

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// testDatabaseURL берёт строку подключения из окружения.
// Если её нет, интеграционные тесты пропускаются: `go test ./...`
// должен работать и на машине без PostgreSQL.
func testDatabaseURL(t *testing.T) string {
	t.Helper()

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL не задан: тесты с настоящей базой пропущены")
	}

	return databaseURL
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func newTestStore(t *testing.T) *Store {
	t.Helper()

	databaseURL := testDatabaseURL(t)
	ctx := context.Background()

	if err := Migrate(databaseURL, discardLogger()); err != nil {
		t.Fatalf("миграции: %v", err)
	}

	database, err := Open(ctx, databaseURL)
	if err != nil {
		t.Fatalf("подключение к базе: %v", err)
	}
	t.Cleanup(database.Close)

	// Таблицы не чистим: пакеты тестов идут параллельно, и общий TRUNCATE
	// ломал бы соседние тесты. Вместо этого каждый тест работает со своими данными.
	return database
}

// uniqueEmail — своя почта на каждый тест, чтобы тесты не мешали друг другу.
func uniqueEmail(prefix string) string {
	return prefix + "-" + strconv.FormatInt(time.Now().UnixNano(), 10) + "@example.com"
}

func TestMigrateCreatesSchemaAndIsIdempotent(t *testing.T) {
	databaseURL := testDatabaseURL(t)
	logger := discardLogger()

	if err := Migrate(databaseURL, logger); err != nil {
		t.Fatalf("первый запуск миграций: %v", err)
	}

	// Повторный запуск не должен падать: на сервере миграции идут при каждом старте.
	if err := Migrate(databaseURL, logger); err != nil {
		t.Fatalf("повторный запуск миграций: %v", err)
	}

	database := newTestStore(t)
	expectedTables := []string{"users", "workspaces", "todo_lists", "tasks", "workspace_layouts"}

	for _, table := range expectedTables {
		var exists bool
		err := database.pool.QueryRow(context.Background(),
			`SELECT EXISTS (
				SELECT 1 FROM information_schema.tables
				WHERE table_schema = 'public' AND table_name = $1
			)`, table).Scan(&exists)
		if err != nil {
			t.Fatalf("проверка таблицы %s: %v", table, err)
		}

		if !exists {
			t.Errorf("таблица %s не создана", table)
		}
	}
}

func TestEmailIsUniqueRegardlessOfCase(t *testing.T) {
	database := newTestStore(t)
	ctx := context.Background()

	email := uniqueEmail("dup")
	_, err := database.pool.Exec(ctx,
		`INSERT INTO users (name, email, password_hash) VALUES ($1, $2, $3)`,
		"Ксения", email, "hash")
	if err != nil {
		t.Fatalf("первая вставка: %v", err)
	}

	_, err = database.pool.Exec(ctx,
		`INSERT INTO users (name, email, password_hash) VALUES ($1, $2, $3)`,
		"Другой", strings.ToUpper(email), "hash")

	var postgresError *pgconn.PgError
	if err == nil {
		t.Fatal("ожидали ошибку уникальности, а вставка прошла")
	}
	if !errors.As(err, &postgresError) || postgresError.Code != "23505" {
		t.Fatalf("ожидали нарушение уникальности (23505), получили: %v", err)
	}
}

func TestDeletingUserRemovesWorkspaceData(t *testing.T) {
	database := newTestStore(t)
	ctx := context.Background()

	var userID, workspaceID, listID string
	mustScan(t, database.pool.QueryRow(ctx,
		`INSERT INTO users (name, email, password_hash) VALUES ('Ксения', $1, 'hash') RETURNING id`,
		uniqueEmail("cascade")), &userID)
	mustScan(t, database.pool.QueryRow(ctx,
		`INSERT INTO workspaces (user_id, name) VALUES ($1, 'Личное') RETURNING id`, userID), &workspaceID)
	mustScan(t, database.pool.QueryRow(ctx,
		`INSERT INTO todo_lists (workspace_id, title, position) VALUES ($1, 'Личные задачи', 0) RETURNING id`,
		workspaceID), &listID)

	if _, err := database.pool.Exec(ctx,
		`INSERT INTO tasks (todo_list_id, title) VALUES ($1, 'Задача')`, listID); err != nil {
		t.Fatalf("вставка задачи: %v", err)
	}
	if _, err := database.pool.Exec(ctx,
		`INSERT INTO workspace_layouts (workspace_id, widgets) VALUES ($1, '[]'::jsonb)`, workspaceID); err != nil {
		t.Fatalf("вставка раскладки: %v", err)
	}

	if _, err := database.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID); err != nil {
		t.Fatalf("удаление пользователя: %v", err)
	}

	// Проверяем именно свои строки: в базе могут быть данные соседних тестов.
	checks := map[string]struct {
		query string
		value any
	}{
		"workspaces":        {`SELECT count(*) FROM workspaces WHERE id = $1`, workspaceID},
		"todo_lists":        {`SELECT count(*) FROM todo_lists WHERE id = $1`, listID},
		"tasks":             {`SELECT count(*) FROM tasks WHERE todo_list_id = $1`, listID},
		"workspace_layouts": {`SELECT count(*) FROM workspace_layouts WHERE workspace_id = $1`, workspaceID},
	}

	for table, check := range checks {
		var remaining int
		mustScan(t, database.pool.QueryRow(ctx, check.query, check.value), &remaining)

		if remaining != 0 {
			t.Errorf("в таблице %s осталось строк: %d", table, remaining)
		}
	}
}

func TestPriorityRejectsUnknownValue(t *testing.T) {
	database := newTestStore(t)
	ctx := context.Background()

	var userID, workspaceID, listID string
	mustScan(t, database.pool.QueryRow(ctx,
		`INSERT INTO users (name, email, password_hash) VALUES ('Ксения', $1, 'hash') RETURNING id`,
		uniqueEmail("priority")), &userID)
	mustScan(t, database.pool.QueryRow(ctx,
		`INSERT INTO workspaces (user_id, name) VALUES ($1, 'Личное') RETURNING id`, userID), &workspaceID)
	mustScan(t, database.pool.QueryRow(ctx,
		`INSERT INTO todo_lists (workspace_id, title) VALUES ($1, 'Список') RETURNING id`, workspaceID), &listID)

	_, err := database.pool.Exec(ctx,
		`INSERT INTO tasks (todo_list_id, title, priority) VALUES ($1, 'Задача', 'срочно')`, listID)
	if err == nil {
		t.Fatal("ожидали нарушение CHECK-ограничения, а вставка прошла")
	}
}

func TestToMigrateURL(t *testing.T) {
	tests := map[string]string{
		"postgres://user:pass@localhost:5432/db":   "pgx5://user:pass@localhost:5432/db",
		"postgresql://user:pass@localhost:5432/db": "pgx5://user:pass@localhost:5432/db",
		"pgx5://already/driver":                    "pgx5://already/driver",
	}

	for input, expected := range tests {
		if actual := toMigrateURL(input); actual != expected {
			t.Errorf("toMigrateURL(%q) = %q, хотим %q", input, actual, expected)
		}
	}
}

func mustScan(t *testing.T, row pgx.Row, destinations ...any) {
	t.Helper()

	if err := row.Scan(destinations...); err != nil {
		t.Fatalf("чтение строки из базы: %v", err)
	}
}
