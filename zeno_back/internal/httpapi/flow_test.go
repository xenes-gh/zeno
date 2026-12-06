package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xenes-gh/zeno-back/internal/auth"
	"github.com/xenes-gh/zeno-back/internal/httpapi"
	"github.com/xenes-gh/zeno-back/internal/store"
)

// Сквозной сценарий: регистрация → пространство → задача → раскладка.
// Требует настоящую базу, поэтому включается переменной TEST_DATABASE_URL.
func newFlowServer(t *testing.T) http.Handler {
	t.Helper()

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL не задан: сквозной тест с базой пропущен")
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := store.Migrate(databaseURL, logger); err != nil {
		t.Fatalf("миграции: %v", err)
	}

	database, err := store.Open(context.Background(), databaseURL)
	if err != nil {
		t.Fatalf("подключение к базе: %v", err)
	}
	t.Cleanup(database.Close)

	server := httpapi.NewServer(httpapi.Deps{
		Logger: logger,
		Store:  database,
		Tokens: auth.NewTokenIssuer("test-secret-test-secret-test-secret"),
	})

	return server.Routes()
}

// uniqueEmail позволяет не чистить таблицы между тестами:
// каждый тест работает со своей почтой.
func uniqueEmail(prefix string) string {
	return prefix + "-" + strconv.FormatInt(time.Now().UnixNano(), 10) + "@example.com"
}

func performRequest(handler http.Handler, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	request := httptest.NewRequest(method, path, reader)
	request.Header.Set("Content-Type", "application/json")
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	return response
}

func sessionCookie(response *httptest.ResponseRecorder) *http.Cookie {
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == auth.SessionCookieName && cookie.Value != "" {
			return cookie
		}
	}

	return nil
}

func TestFullUserFlow(t *testing.T) {
	handler := newFlowServer(t)

	// --- регистрация ---
	email := uniqueEmail("user")
	register := performRequest(handler, http.MethodPost, "/api/v1/auth/register",
		`{"name":"Ксения","email":"`+email+`","password":"пароль-12345"}`)
	if register.Code != http.StatusCreated {
		t.Fatalf("регистрация: код %d, тело %s", register.Code, register.Body.String())
	}

	cookie := sessionCookie(register)
	if cookie == nil {
		t.Fatal("регистрация не выставила cookie сессии")
	}
	if !cookie.HttpOnly {
		t.Error("cookie должна быть HttpOnly")
	}

	// --- пространство создано вместе с пользователем ---
	workspace := performRequest(handler, http.MethodGet, "/api/v1/workspace", "", cookie)
	if workspace.Code != http.StatusOK {
		t.Fatalf("чтение пространства: код %d, тело %s", workspace.Code, workspace.Body.String())
	}

	var state struct {
		Workspace struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"workspace"`
		Lists []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"lists"`
		Tasks []struct {
			ID     string `json:"id"`
			ListID string `json:"listId"`
			Title  string `json:"title"`
			IsDone bool   `json:"isDone"`
		} `json:"tasks"`
		Widgets       []map[string]any `json:"widgets"`
		LayoutVersion int              `json:"layoutVersion"`
	}
	if err := json.Unmarshal(workspace.Body.Bytes(), &state); err != nil {
		t.Fatalf("разбор пространства: %v", err)
	}

	if state.Workspace.Name == "" || len(state.Lists) != 1 || len(state.Widgets) == 0 {
		t.Fatalf("после регистрации ожидали пространство, список и виджеты: %+v", state)
	}

	// --- создание задачи ---
	listID := state.Lists[0].ID
	created := performRequest(handler, http.MethodPost, "/api/v1/lists/"+listID+"/tasks",
		`{"title":"Первая задача","priority":"high","dueDate":"2026-12-10"}`, cookie)
	if created.Code != http.StatusCreated {
		t.Fatalf("создание задачи: код %d, тело %s", created.Code, created.Body.String())
	}

	var task struct {
		ID     string `json:"id"`
		ListID string `json:"listId"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &task); err != nil {
		t.Fatalf("разбор задачи: %v", err)
	}

	// --- отметка выполнения ---
	updated := performRequest(handler, http.MethodPatch, "/api/v1/tasks/"+task.ID, `{"isDone":true}`, cookie)
	if updated.Code != http.StatusOK {
		t.Fatalf("обновление задачи: код %d, тело %s", updated.Code, updated.Body.String())
	}

	var updatedTask struct {
		IsDone bool `json:"isDone"`
	}
	if err := json.Unmarshal(updated.Body.Bytes(), &updatedTask); err != nil {
		t.Fatalf("разбор обновлённой задачи: %v", err)
	}
	if !updatedTask.IsDone {
		t.Fatal("задача не отметилась выполненной")
	}

	// --- сохранение раскладки с версией ---
	layout := performRequest(handler, http.MethodPut, "/api/v1/workspace/layout",
		`{"widgets":[{"id":"w1","type":"todo","rect":{"x":40,"y":40,"width":300,"height":300},"zIndex":1,"listId":"`+listID+`"}],"zIndexSeed":5,"layoutVersion":`+itoa(state.LayoutVersion)+`}`,
		cookie)
	if layout.Code != http.StatusOK {
		t.Fatalf("сохранение раскладки: код %d, тело %s", layout.Code, layout.Body.String())
	}

	// --- повторная отправка с той же версией даёт конфликт ---
	stale := performRequest(handler, http.MethodPut, "/api/v1/workspace/layout",
		`{"widgets":[],"zIndexSeed":5,"layoutVersion":`+itoa(state.LayoutVersion)+`}`, cookie)
	if stale.Code != http.StatusConflict {
		t.Fatalf("устаревшая версия: код %d, хотим %d", stale.Code, http.StatusConflict)
	}

	// --- выход закрывает доступ ---
	logout := performRequest(handler, http.MethodPost, "/api/v1/auth/logout", "", cookie)
	if logout.Code != http.StatusNoContent {
		t.Fatalf("выход: код %d", logout.Code)
	}

	afterLogout := performRequest(handler, http.MethodGet, "/api/v1/workspace", "")
	if afterLogout.Code != http.StatusUnauthorized {
		t.Fatalf("после выхода: код %d, хотим %d", afterLogout.Code, http.StatusUnauthorized)
	}
}

func TestRegistrationRejectsDuplicateEmail(t *testing.T) {
	handler := newFlowServer(t)

	email := uniqueEmail("dup")
	body := `{"name":"Ксения","email":"` + email + `","password":"пароль-12345"}`
	first := performRequest(handler, http.MethodPost, "/api/v1/auth/register", body)
	if first.Code != http.StatusCreated {
		t.Fatalf("первая регистрация: код %d", first.Code)
	}

	// Регистр почты не важен: проверяем уникальность без учёта регистра.
	second := performRequest(handler, http.MethodPost, "/api/v1/auth/register",
		`{"name":"Другая","email":"`+strings.ToUpper(email)+`","password":"пароль-12345"}`)
	if second.Code != http.StatusConflict {
		t.Fatalf("повторная регистрация: код %d, хотим %d", second.Code, http.StatusConflict)
	}
}

func TestForeignTaskIsInvisible(t *testing.T) {
	handler := newFlowServer(t)

	first := performRequest(handler, http.MethodPost, "/api/v1/auth/register",
		`{"name":"Первый","email":"`+uniqueEmail("first")+`","password":"пароль-12345"}`)
	firstCookie := sessionCookie(first)

	second := performRequest(handler, http.MethodPost, "/api/v1/auth/register",
		`{"name":"Второй","email":"`+uniqueEmail("second")+`","password":"пароль-12345"}`)
	secondCookie := sessionCookie(second)

	var state struct {
		Lists []struct {
			ID string `json:"id"`
		} `json:"lists"`
	}
	workspace := performRequest(handler, http.MethodGet, "/api/v1/workspace", "", firstCookie)
	if err := json.Unmarshal(workspace.Body.Bytes(), &state); err != nil {
		t.Fatalf("разбор пространства: %v", err)
	}

	created := performRequest(handler, http.MethodPost, "/api/v1/lists/"+state.Lists[0].ID+"/tasks",
		`{"title":"Чужая задача"}`, firstCookie)
	var task struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &task); err != nil {
		t.Fatalf("разбор задачи: %v", err)
	}

	foreign := performRequest(handler, http.MethodPatch, "/api/v1/tasks/"+task.ID, `{"isDone":true}`, secondCookie)
	if foreign.Code != http.StatusNotFound {
		t.Fatalf("чужой доступ: код %d, хотим %d", foreign.Code, http.StatusNotFound)
	}
}

func itoa(value int) string {
	return strconv.Itoa(value)
}
