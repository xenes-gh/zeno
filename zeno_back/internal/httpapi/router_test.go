package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/xenes-gh/zeno-back/internal/auth"
	"github.com/xenes-gh/zeno-back/internal/httpapi"
)

// stubReadiness — заглушка базы: тест проверяет HTTP-слой, а не PostgreSQL.
type stubReadiness struct {
	err error
}

func (stub stubReadiness) Ping(context.Context) error {
	return stub.err
}

func newTestServer(readiness httpapi.Readiness) *httpapi.Server {
	return httpapi.NewServer(httpapi.Deps{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Tokens: auth.NewTokenIssuer("test-secret-test-secret-test-secret"),
		Ready:  readiness,
	})
}

func TestHealthzReturnsOK(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)

	newTestServer(stubReadiness{}).Routes().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("код ответа = %d, хотим %d", response.Code, http.StatusOK)
	}

	var payload map[string]string
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("ответ не разобрался как JSON: %v", err)
	}

	if payload["status"] != "ok" {
		t.Fatalf("status = %q, хотим \"ok\"", payload["status"])
	}
}

func TestHealthzReportsOKEvenWhenDatabaseIsDown(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)

	// Живость процесса не зависит от базы — иначе оркестратор начнёт
	// перезапускать работающий сервис из-за проблем с базой.
	newTestServer(stubReadiness{err: errors.New("база недоступна")}).Routes().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("код ответа = %d, хотим %d", response.Code, http.StatusOK)
	}
}

func TestReadyzReturnsOKWhenDatabaseResponds(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/readyz", nil)

	newTestServer(stubReadiness{}).Routes().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("код ответа = %d, хотим %d", response.Code, http.StatusOK)
	}
}

func TestReadyzReturnsUnavailableWhenDatabaseIsDown(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/readyz", nil)

	newTestServer(stubReadiness{err: errors.New("база недоступна")}).Routes().ServeHTTP(response, request)

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("код ответа = %d, хотим %d", response.Code, http.StatusServiceUnavailable)
	}
}

func TestRegisterRejectsShortPassword(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register",
		strings.NewReader(`{"name":"Ксения","email":"user@example.com","password":"123"}`))

	newTestServer(stubReadiness{}).Routes().ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("код ответа = %d, хотим %d", response.Code, http.StatusBadRequest)
	}

	if !strings.Contains(response.Body.String(), "weak_password") {
		t.Fatalf("ожидали код weak_password, получили: %s", response.Body.String())
	}
}

func TestRegisterRejectsInvalidEmail(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register",
		strings.NewReader(`{"name":"Ксения","email":"не-почта","password":"пароль-12345"}`))

	newTestServer(stubReadiness{}).Routes().ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("код ответа = %d, хотим %d", response.Code, http.StatusBadRequest)
	}
}

func TestLoginRejectsBrokenJSON(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{`))

	newTestServer(stubReadiness{}).Routes().ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("код ответа = %d, хотим %d", response.Code, http.StatusBadRequest)
	}
}

func TestWorkspaceRequiresAuthentication(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/workspace", nil)

	newTestServer(stubReadiness{}).Routes().ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("код ответа = %d, хотим %d", response.Code, http.StatusUnauthorized)
	}
}

func TestWorkspaceRejectsForgedToken(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/workspace", nil)
	request.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "подделка"})

	newTestServer(stubReadiness{}).Routes().ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("код ответа = %d, хотим %d", response.Code, http.StatusUnauthorized)
	}
}

func TestHealthzRejectsWrongMethod(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/healthz", nil)

	newTestServer(stubReadiness{}).Routes().ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("код ответа = %d, хотим %d", response.Code, http.StatusMethodNotAllowed)
	}
}

func TestUnknownPathReturnsNotFound(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/ничего", nil)

	newTestServer(stubReadiness{}).Routes().ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("код ответа = %d, хотим %d", response.Code, http.StatusNotFound)
	}
}
