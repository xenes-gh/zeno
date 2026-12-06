package store

import (
	"errors"
	"time"
)

// Ошибки домена. HTTP-слой переводит их в коды ответов, а сами сообщения
// не содержат деталей реализации — их можно отдавать наружу.
var (
	ErrNotFound        = errors.New("не найдено")
	ErrEmailTaken      = errors.New("почта уже используется")
	ErrVersionConflict = errors.New("раскладка изменена в другой вкладке")
)

type User struct {
	ID           string
	Name         string
	Email        string
	PasswordHash string
}

type Workspace struct {
	ID          string
	Name        string
	Description string
	AccentColor string
}

type List struct {
	ID       string
	Title    string
	Position int
}

type Task struct {
	ID        string
	ListID    string
	Title     string
	Notes     string
	Priority  string
	DueDate   *time.Time
	IsDone    bool
	CreatedAt time.Time
	Position  int
}

// Widget — один виджет на канвасе. Хранится в JSONB, потому что
// раскладка не имеет смысла по частям: канвас сохраняется целиком.
type Widget struct {
	ID     string  `json:"id"`
	Type   string  `json:"type"`
	Rect   Rect    `json:"rect"`
	ZIndex int     `json:"zIndex"`
	ListID *string `json:"listId"`
}

type Rect struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Snapshot — всё рабочее пространство пользователя одним объектом.
// Форма совпадает с WorkspaceState во фронтенде.
type Snapshot struct {
	Workspace     Workspace
	Lists         []List
	Tasks         []Task
	Widgets       []Widget
	LayoutVersion int
	ZIndexSeed    int
}

// TaskPatch — частичное обновление задачи: nil означает «не менять».
type TaskPatch struct {
	Title    *string
	Notes    *string
	Priority *string
	IsDone   *bool
	DueDate  *time.Time
}
