package httpapi

import (
	"net/http"
	"time"

	"github.com/xenes-gh/zeno-back/internal/store"
)

type createListRequest struct {
	Title string `json:"title"`
}

type createTaskRequest struct {
	Title    string  `json:"title"`
	Notes    string  `json:"notes"`
	Priority string  `json:"priority"`
	DueDate  *string `json:"dueDate"`
}

type updateTaskRequest struct {
	Title    *string `json:"title"`
	Notes    *string `json:"notes"`
	Priority *string `json:"priority"`
	IsDone   *bool   `json:"isDone"`
	DueDate  *string `json:"dueDate"`
}

type saveLayoutRequest struct {
	Widgets         []store.Widget `json:"widgets"`
	ZIndexSeed      int            `json:"zIndexSeed"`
	ExpectedVersion int            `json:"layoutVersion"`
}

var allowedPriorities = map[string]bool{"high": true, "medium": true, "low": true}

func (server *Server) handleGetWorkspace(w http.ResponseWriter, r *http.Request) {
	user := mustUser(w, r)
	if user.ID == "" {
		return
	}

	snapshot, err := server.store.SnapshotForUser(r.Context(), user.ID)
	if err != nil {
		writeStoreError(server.logger, w, err)
		return
	}

	writeJSON(w, http.StatusOK, toStateDTO(snapshot))
}

func (server *Server) handleSaveLayout(w http.ResponseWriter, r *http.Request) {
	user := mustUser(w, r)
	if user.ID == "" {
		return
	}

	var request saveLayoutRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	if len(request.Widgets) > 64 {
		writeError(w, http.StatusBadRequest, "too_many_widgets", "на канвасе слишком много виджетов")
		return
	}

	version, err := server.store.SaveLayout(
		r.Context(), user.ID, request.Widgets, request.ZIndexSeed, request.ExpectedVersion)
	if err != nil {
		writeStoreError(server.logger, w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]int{"layoutVersion": version})
}

func (server *Server) handleCreateList(w http.ResponseWriter, r *http.Request) {
	user := mustUser(w, r)
	if user.ID == "" {
		return
	}

	var request createListRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	title := normalizeName(request.Title)
	if title == "" || len(title) > maxFieldLength {
		writeError(w, http.StatusBadRequest, "invalid_title", "название списка не должно быть пустым")
		return
	}

	list, err := server.store.CreateList(r.Context(), user.ID, title)
	if err != nil {
		writeStoreError(server.logger, w, err)
		return
	}

	writeJSON(w, http.StatusCreated, listDTO{ID: list.ID, Title: list.Title, Position: list.Position})
}

func (server *Server) handleDeleteList(w http.ResponseWriter, r *http.Request) {
	user := mustUser(w, r)
	if user.ID == "" {
		return
	}

	if err := server.store.DeleteList(r.Context(), user.ID, r.PathValue("listID")); err != nil {
		writeStoreError(server.logger, w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (server *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	user := mustUser(w, r)
	if user.ID == "" {
		return
	}

	var request createTaskRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	title := normalizeName(request.Title)
	if title == "" || len(title) > maxFieldLength {
		writeError(w, http.StatusBadRequest, "invalid_title", "название задачи не должно быть пустым")
		return
	}

	priority := request.Priority
	if priority == "" {
		priority = "medium"
	}
	if !allowedPriorities[priority] {
		writeError(w, http.StatusBadRequest, "invalid_priority", "приоритет: high, medium или low")
		return
	}

	if request.DueDate != nil && !isValidDate(*request.DueDate) {
		writeError(w, http.StatusBadRequest, "invalid_due_date", "дата должна быть в формате ГГГГ-ММ-ДД")
		return
	}

	task, err := server.store.CreateTask(
		r.Context(), user.ID, r.PathValue("listID"), title, request.Notes, priority, request.DueDate)
	if err != nil {
		writeStoreError(server.logger, w, err)
		return
	}

	writeJSON(w, http.StatusCreated, toTaskDTO(task))
}

func (server *Server) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	user := mustUser(w, r)
	if user.ID == "" {
		return
	}

	var request updateTaskRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	if request.Priority != nil && !allowedPriorities[*request.Priority] {
		writeError(w, http.StatusBadRequest, "invalid_priority", "приоритет: high, medium или low")
		return
	}

	var dueDate *time.Time
	if request.DueDate != nil {
		if !isValidDate(*request.DueDate) {
			writeError(w, http.StatusBadRequest, "invalid_due_date", "дата должна быть в формате ГГГГ-ММ-ДД")
			return
		}
		parsed, parseErr := time.Parse(dateLayout, *request.DueDate)
		if parseErr != nil {
			writeError(w, http.StatusBadRequest, "invalid_due_date", "дата должна быть в формате ГГГГ-ММ-ДД")
			return
		}
		dueDate = &parsed
	}

	patch := store.TaskPatch{
		Title:    request.Title,
		Notes:    request.Notes,
		Priority: request.Priority,
		IsDone:   request.IsDone,
		DueDate:  dueDate,
	}

	task, err := server.store.UpdateTask(r.Context(), user.ID, r.PathValue("taskID"), patch)
	if err != nil {
		writeStoreError(server.logger, w, err)
		return
	}

	writeJSON(w, http.StatusOK, toTaskDTO(task))
}

func (server *Server) handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	user := mustUser(w, r)
	if user.ID == "" {
		return
	}

	if err := server.store.DeleteTask(r.Context(), user.ID, r.PathValue("taskID")); err != nil {
		writeStoreError(server.logger, w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func isValidDate(value string) bool {
	_, err := time.Parse(dateLayout, value)

	return err == nil
}

// mustUser достаёт пользователя из контекста.
// Если его нет — это ошибка программиста (забыли withAuth), а не пользователя.
func mustUser(w http.ResponseWriter, r *http.Request) store.User {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "требуется вход")
		return store.User{}
	}

	return user
}
