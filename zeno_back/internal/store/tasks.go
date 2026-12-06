package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// positionStep — шаг между соседними элементами порядка.
// Большой шаг позволяет вставлять задачу между двумя, не перенумеровывая весь список.
const positionStep = 1024

// CreateList добавляет список в пространство пользователя.
func (store *Store) CreateList(ctx context.Context, userID, title string) (List, error) {
	var list List
	err := store.pool.QueryRow(ctx, `
		INSERT INTO todo_lists (workspace_id, title, position)
		SELECT w.id, $2, coalesce((SELECT max(position) FROM todo_lists WHERE workspace_id = w.id), 0) + $3
		FROM workspaces w
		WHERE w.user_id = $1
		RETURNING id, title, position`,
		userID, title, positionStep).Scan(&list.ID, &list.Title, &list.Position)

	if errors.Is(err, pgx.ErrNoRows) {
		return List{}, ErrNotFound
	}
	if err != nil {
		return List{}, fmt.Errorf("создание списка: %w", err)
	}

	return list, nil
}

// CreateTask добавляет задачу в список, проверяя, что список принадлежит пользователю.
func (store *Store) CreateTask(
	ctx context.Context,
	userID, listID, title, notes, priority string,
	dueDate *string,
) (Task, error) {
	row := store.pool.QueryRow(ctx, `
		INSERT INTO tasks (todo_list_id, title, notes, priority, due_date, position)
		SELECT l.id, $3, $4, $5, $6::date,
		       coalesce((SELECT max(position) FROM tasks WHERE todo_list_id = l.id), 0) + $7
		FROM todo_lists l
		JOIN workspaces w ON w.id = l.workspace_id
		WHERE l.id = $1 AND w.user_id = $2
		RETURNING id, todo_list_id, title, notes, priority, due_date, is_done, created_at, position`,
		listID, userID, title, notes, priority, dueDate, positionStep)

	task, err := scanTask(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Task{}, ErrNotFound
	}
	if err != nil {
		return Task{}, err
	}

	return task, nil
}

// UpdateTask меняет только переданные поля.
func (store *Store) UpdateTask(ctx context.Context, userID, taskID string, patch TaskPatch) (Task, error) {
	row := store.pool.QueryRow(ctx, `
		UPDATE tasks t
		SET title = coalesce($3, t.title),
		    notes = coalesce($4, t.notes),
		    priority = coalesce($5, t.priority),
		    is_done = coalesce($6, t.is_done),
		    due_date = coalesce($7::date, t.due_date),
		    updated_at = now()
		FROM todo_lists l
		JOIN workspaces w ON w.id = l.workspace_id
		WHERE t.id = $1
		  AND t.todo_list_id = l.id
		  AND w.user_id = $2
		RETURNING t.id, t.todo_list_id, t.title, t.notes, t.priority,
		          t.due_date, t.is_done, t.created_at, t.position`,
		taskID, userID, patch.Title, patch.Notes, patch.Priority, patch.IsDone, patch.DueDate)

	task, err := scanTask(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Task{}, ErrNotFound
	}
	if err != nil {
		return Task{}, err
	}

	return task, nil
}

// DeleteTask удаляет задачу, только если она принадлежит пользователю.
func (store *Store) DeleteTask(ctx context.Context, userID, taskID string) error {
	tag, err := store.pool.Exec(ctx, `
		DELETE FROM tasks t
		USING todo_lists l, workspaces w
		WHERE t.id = $1
		  AND t.todo_list_id = l.id
		  AND l.workspace_id = w.id
		  AND w.user_id = $2`,
		taskID, userID)
	if err != nil {
		return fmt.Errorf("удаление задачи: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// DeleteList удаляет список вместе с задачами (каскад в схеме).
func (store *Store) DeleteList(ctx context.Context, userID, listID string) error {
	tag, err := store.pool.Exec(ctx, `
		DELETE FROM todo_lists l
		USING workspaces w
		WHERE l.id = $1
		  AND l.workspace_id = w.id
		  AND w.user_id = $2`,
		listID, userID)
	if err != nil {
		return fmt.Errorf("удаление списка: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
