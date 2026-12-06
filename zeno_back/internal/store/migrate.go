package store

import (
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5" // регистрирует схему pgx5://
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

// migrationsFS вшивает SQL-файлы в бинарник: миграции едут вместе с кодом,
// и на сервер не нужно копировать отдельную папку.
//
//go:embed migrations/*.sql
var migrationsFS embed.FS

// migrateDriverScheme — драйвер golang-migrate для pgx v5.
const migrateDriverScheme = "pgx5://"

// Migrate применяет все неприменённые миграции.
// Функция идемпотентна: повторный вызов при актуальной схеме ничего не делает.
func Migrate(databaseURL string, logger *slog.Logger) error {
	source, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("чтение встроенных миграций: %w", err)
	}

	migrator, err := migrate.NewWithSourceInstance("iofs", source, toMigrateURL(databaseURL))
	if err != nil {
		return fmt.Errorf("подключение мигратора: %w", err)
	}
	defer func() {
		// Close возвращает две ошибки (источник и база), обе не критичны для работы.
		if _, closeErr := migrator.Close(); closeErr != nil {
			logger.Warn("закрытие мигратора", "error", closeErr)
		}
	}()

	if err := migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("применение миграций: %w", err)
	}

	version, isDirty, err := migrator.Version()
	if err != nil && !errors.Is(err, migrate.ErrNilVersion) {
		return fmt.Errorf("версия схемы: %w", err)
	}

	if isDirty {
		// «Грязная» схема означает, что миграция упала на середине:
		// продолжать работу на ней опасно.
		return fmt.Errorf("схема в состоянии dirty на версии %d: нужна ручная проверка", version)
	}

	logger.Info("схема базы актуальна", "version", version)

	return nil
}

// toMigrateURL переводит строку подключения в схему драйвера мигратора.
// pgx умеет postgres://, а мигратор ждёт pgx5://.
func toMigrateURL(databaseURL string) string {
	for _, prefix := range []string{"postgres://", "postgresql://"} {
		if after, found := strings.CutPrefix(databaseURL, prefix); found {
			return migrateDriverScheme + after
		}
	}

	return databaseURL
}
