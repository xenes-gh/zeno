package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// SnapshotForUser отдаёт пространство целиком: списки, задачи и раскладку.
// Один запрос на каждую сущность вместо N+1 по спискам.
func (store *Store) SnapshotForUser(ctx context.Context, userID string) (Snapshot, error) {
	var snapshot Snapshot
	var widgetsJSON []byte

	err := store.pool.QueryRow(ctx, `
		SELECT w.id, w.name, w.description, w.accent_color,
		       l.widgets, l.version, l.z_index_seed
		FROM workspaces w
		JOIN workspace_layouts l ON l.workspace_id = w.id
		WHERE w.user_id = $1
		ORDER BY w.created_at
		LIMIT 1`, userID).Scan(
		&snapshot.Workspace.ID,
		&snapshot.Workspace.Name,
		&snapshot.Workspace.Description,
		&snapshot.Workspace.AccentColor,
		&widgetsJSON,
		&snapshot.LayoutVersion,
		&snapshot.ZIndexSeed,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Snapshot{}, ErrNotFound
	}
	if err != nil {
		return Snapshot{}, fmt.Errorf("чтение пространства: %w", err)
	}

	if err = json.Unmarshal(widgetsJSON, &snapshot.Widgets); err != nil {
		return Snapshot{}, fmt.Errorf("разбор раскладки: %w", err)
	}

	snapshot.Lists, err = store.listsForWorkspace(ctx, snapshot.Workspace.ID)
	if err != nil {
		return Snapshot{}, err
	}

	snapshot.Tasks, err = store.tasksForWorkspace(ctx, snapshot.Workspace.ID)
	if err != nil {
		return Snapshot{}, err
	}

	return snapshot, nil
}

func (store *Store) listsForWorkspace(ctx context.Context, workspaceID string) ([]List, error) {
	rows, err := store.pool.Query(ctx,
		`SELECT id, title, position FROM todo_lists
		 WHERE workspace_id = $1
		 ORDER BY position, created_at`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("чтение списков: %w", err)
	}
	defer rows.Close()

	lists := make([]List, 0, 4)
	for rows.Next() {
		var list List
		if err := rows.Scan(&list.ID, &list.Title, &list.Position); err != nil {
			return nil, fmt.Errorf("разбор списка: %w", err)
		}
		lists = append(lists, list)
	}

	return lists, rows.Err()
}

func (store *Store) tasksForWorkspace(ctx context.Context, workspaceID string) ([]Task, error) {
	rows, err := store.pool.Query(ctx, `
		SELECT t.id, t.todo_list_id, t.title, t.notes, t.priority,
		       t.due_date, t.is_done, t.created_at, t.position
		FROM tasks t
		JOIN todo_lists l ON l.id = t.todo_list_id
		WHERE l.workspace_id = $1
		ORDER BY t.position, t.created_at`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("чтение задач: %w", err)
	}
	defer rows.Close()

	tasks := make([]Task, 0, 8)
	for rows.Next() {
		task, scanErr := scanTask(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		tasks = append(tasks, task)
	}

	return tasks, rows.Err()
}

func scanTask(row pgx.Row) (Task, error) {
	var task Task
	err := row.Scan(
		&task.ID, &task.ListID, &task.Title, &task.Notes, &task.Priority,
		&task.DueDate, &task.IsDone, &task.CreatedAt, &task.Position,
	)
	if err != nil {
		return Task{}, fmt.Errorf("разбор задачи: %w", err)
	}

	return task, nil
}

// SaveLayout сохраняет раскладку целиком, но только если клиент видел
// актуальную версию. Иначе две вкладки молча затирают правки друг друга.
func (store *Store) SaveLayout(
	ctx context.Context,
	userID string,
	widgets []Widget,
	zIndexSeed int,
	expectedVersion int,
) (int, error) {
	payload, err := json.Marshal(widgets)
	if err != nil {
		return 0, fmt.Errorf("сериализация раскладки: %w", err)
	}

	var newVersion int
	err = store.pool.QueryRow(ctx, `
		UPDATE workspace_layouts l
		SET widgets = $1::jsonb,
		    z_index_seed = $2,
		    version = l.version + 1,
		    updated_at = now()
		FROM workspaces w
		WHERE l.workspace_id = w.id
		  AND w.user_id = $3
		  AND l.version = $4
		RETURNING l.version`,
		string(payload), zIndexSeed, userID, expectedVersion).Scan(&newVersion)

	if errors.Is(err, pgx.ErrNoRows) {
		// Либо версия не совпала, либо у пользователя нет пространства.
		exists := false
		_ = store.pool.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM workspaces WHERE user_id = $1)`, userID).Scan(&exists)
		if !exists {
			return 0, ErrNotFound
		}
		return 0, ErrVersionConflict
	}
	if err != nil {
		return 0, fmt.Errorf("сохранение раскладки: %w", err)
	}

	return newVersion, nil
}
