package httpapi

import (
	"time"

	"github.com/xenes-gh/zeno-back/internal/store"
)

// DTO — форма данных для клиента. Отдельные типы, а не структуры store:
// так изменение схемы базы не ломает контракт API.
// Имена полей в camelCase — ровно то, что ждёт фронтенд.

type userDTO struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type workspaceDTO struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	AccentColor string `json:"accentColor"`
}

type listDTO struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Position int    `json:"position"`
}

type taskDTO struct {
	ID        string       `json:"id"`
	ListID    string       `json:"listId"`
	Title     string       `json:"title"`
	Notes     string       `json:"notes"`
	Priority  string       `json:"priority"`
	DueDate   *string      `json:"dueDate"`
	IsDone    bool         `json:"isDone"`
	CreatedAt string       `json:"createdAt"`
	Subtasks  []subtaskDTO `json:"subtasks"`
}

// Подзадачи пока вне ядра: поле есть, чтобы контракт не менялся,
// когда они появятся.
type subtaskDTO struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	IsDone bool   `json:"isDone"`
}

type stateDTO struct {
	Workspace     workspaceDTO   `json:"workspace"`
	Lists         []listDTO      `json:"lists"`
	Tasks         []taskDTO      `json:"tasks"`
	Widgets       []store.Widget `json:"widgets"`
	LayoutVersion int            `json:"layoutVersion"`
	ZIndexSeed    int            `json:"zIndexSeed"`
}

func toUserDTO(user store.User) userDTO {
	return userDTO{ID: user.ID, Name: user.Name, Email: user.Email}
}

func toStateDTO(snapshot store.Snapshot) stateDTO {
	lists := make([]listDTO, 0, len(snapshot.Lists))
	for _, list := range snapshot.Lists {
		lists = append(lists, listDTO{ID: list.ID, Title: list.Title, Position: list.Position})
	}

	tasks := make([]taskDTO, 0, len(snapshot.Tasks))
	for _, task := range snapshot.Tasks {
		tasks = append(tasks, toTaskDTO(task))
	}

	widgets := snapshot.Widgets
	if widgets == nil {
		widgets = []store.Widget{}
	}

	return stateDTO{
		Workspace: workspaceDTO{
			ID:          snapshot.Workspace.ID,
			Name:        snapshot.Workspace.Name,
			Description: snapshot.Workspace.Description,
			AccentColor: snapshot.Workspace.AccentColor,
		},
		Lists:         lists,
		Tasks:         tasks,
		Widgets:       widgets,
		LayoutVersion: snapshot.LayoutVersion,
		ZIndexSeed:    snapshot.ZIndexSeed,
	}
}

func toTaskDTO(task store.Task) taskDTO {
	var dueDate *string
	if task.DueDate != nil {
		formatted := task.DueDate.Format(dateLayout)
		dueDate = &formatted
	}

	return taskDTO{
		ID:        task.ID,
		ListID:    task.ListID,
		Title:     task.Title,
		Notes:     task.Notes,
		Priority:  task.Priority,
		DueDate:   dueDate,
		IsDone:    task.IsDone,
		CreatedAt: task.CreatedAt.UTC().Format(time.RFC3339),
		Subtasks:  []subtaskDTO{},
	}
}

// dateLayout — формат даты из <input type="date"> без часового пояса.
const dateLayout = "2006-01-02"
