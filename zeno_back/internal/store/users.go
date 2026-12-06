package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	defaultWorkspaceName        = "Личное"
	defaultWorkspaceDescription = "Задачи, привычки и события на одном полотне"
	defaultWorkspaceAccent      = "#3d8cff"
	defaultListTitle            = "Личные задачи"
)

// CreateUser создаёт пользователя вместе с пространством, списком задач
// и пустой раскладкой — одной транзакцией. Иначе возможен пользователь
// без пространства, и фронтенду нечего показывать.
func (store *Store) CreateUser(ctx context.Context, name, email, passwordHash string) (User, error) {
	tx, err := store.pool.Begin(ctx)
	if err != nil {
		return User{}, fmt.Errorf("начало транзакции: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	user := User{Name: name, Email: email, PasswordHash: passwordHash}
	err = tx.QueryRow(ctx,
		`INSERT INTO users (name, email, password_hash) VALUES ($1, $2, $3) RETURNING id`,
		name, email, passwordHash).Scan(&user.ID)
	if err != nil {
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) && postgresError.Code == "23505" {
			return User{}, ErrEmailTaken
		}
		return User{}, fmt.Errorf("создание пользователя: %w", err)
	}

	var workspaceID string
	err = tx.QueryRow(ctx,
		`INSERT INTO workspaces (user_id, name, description, accent_color)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		user.ID, defaultWorkspaceName, defaultWorkspaceDescription, defaultWorkspaceAccent).Scan(&workspaceID)
	if err != nil {
		return User{}, fmt.Errorf("создание пространства: %w", err)
	}

	var listID string
	err = tx.QueryRow(ctx,
		`INSERT INTO todo_lists (workspace_id, title, position) VALUES ($1, $2, 0) RETURNING id`,
		workspaceID, defaultListTitle).Scan(&listID)
	if err != nil {
		return User{}, fmt.Errorf("создание списка задач: %w", err)
	}

	// Первый экран не должен быть пустым: кладём те виджеты, которые
	// уже умеют работать, чтобы новому пользователю было что увидеть.
	initialWidgets := fmt.Sprintf(
		`[{"id":"w-todo","type":"todo","rect":{"x":60,"y":60,"width":360,"height":360},"zIndex":1,"listId":%q},`+
			`{"id":"w-habits","type":"habits","rect":{"x":460,"y":60,"width":380,"height":320},"zIndex":2,"listId":null},`+
			`{"id":"w-calendar","type":"calendar","rect":{"x":880,"y":60,"width":360,"height":280},"zIndex":3,"listId":null},`+
			`{"id":"w-notes","type":"notes","rect":{"x":60,"y":460,"width":360,"height":340},"zIndex":4,"listId":null}]`,
		listID)

	if _, err = tx.Exec(ctx,
		`INSERT INTO workspace_layouts (workspace_id, widgets, z_index_seed) VALUES ($1, $2::jsonb, 10)`,
		workspaceID, initialWidgets); err != nil {
		return User{}, fmt.Errorf("создание раскладки: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return User{}, fmt.Errorf("фиксация регистрации: %w", err)
	}

	return user, nil
}

// UserByEmail ищет пользователя по почте без учёта регистра.
func (store *Store) UserByEmail(ctx context.Context, email string) (User, error) {
	return store.scanUser(ctx,
		`SELECT id, name, email, password_hash FROM users WHERE lower(email) = lower($1)`, email)
}

func (store *Store) UserByID(ctx context.Context, userID string) (User, error) {
	return store.scanUser(ctx,
		`SELECT id, name, email, password_hash FROM users WHERE id = $1`, userID)
}

func (store *Store) scanUser(ctx context.Context, query string, argument any) (User, error) {
	var user User
	err := store.pool.QueryRow(ctx, query, argument).Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("чтение пользователя: %w", err)
	}

	return user, nil
}
