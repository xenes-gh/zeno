// Package store отвечает за PostgreSQL: пул соединений и миграции.
// Здесь нет бизнес-правил — только доступ к данным.
package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// maxConnections ограничивает пул: сервер и база на одном VPS,
// и десятка соединений с запасом хватает одному пользователю.
const maxConnections = 10

// Store — обёртка над пулом соединений.
// Наружу отдаём методы, а не сам пул: так проще менять драйвер и подменять
// реализацию в тестах.
type Store struct {
	pool *pgxpool.Pool
}

// Open создаёт пул и проверяет, что база действительно отвечает.
// Ошибка подключения должна ронять сервис при старте, а не при первом запросе.
func Open(ctx context.Context, databaseURL string) (*Store, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("разбор DATABASE_URL: %w", err)
	}

	config.MaxConns = maxConnections

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("создание пула соединений: %w", err)
	}

	store := &Store{pool: pool}
	if err := store.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("проверка соединения с базой: %w", err)
	}

	return store, nil
}

// Ping проверяет, что база отвечает. Используется ручкой готовности.
func (store *Store) Ping(ctx context.Context) error {
	if err := store.pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping базы: %w", err)
	}

	return nil
}

func (store *Store) Close() {
	store.pool.Close()
}
