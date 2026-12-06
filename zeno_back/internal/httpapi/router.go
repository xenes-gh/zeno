// Package httpapi содержит HTTP-слой: маршруты, обработчики и middleware.
// Пакет отвечает только за транспорт — бизнес-правила живут в store и auth.
package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/xenes-gh/zeno-back/internal/auth"
	"github.com/xenes-gh/zeno-back/internal/store"
)

// readinessTimeout ограничивает проверку базы: ручка готовности должна
// отвечать быстро, даже если база начала тормозить.
const readinessTimeout = 2 * time.Second

// Readiness — минимальный интерфейс к тому, что умеет проверять базу.
// Благодаря нему HTTP-слой не зависит от PostgreSQL напрямую,
// а тесты обходятся заглушкой вместо настоящей базы.
type Readiness interface {
	Ping(ctx context.Context) error
}

// Deps — зависимости HTTP-слоя. Отдельная структура вместо длинного
// списка аргументов: добавлять новое поле дешевле, чем менять сигнатуру.
type Deps struct {
	Logger       *slog.Logger
	Store        *store.Store
	Tokens       *auth.TokenIssuer
	CookieSecure bool
	// Ready можно подменить в тестах; по умолчанию используется Store.
	Ready Readiness
}

// Server держит зависимости обработчиков.
type Server struct {
	logger       *slog.Logger
	store        *store.Store
	tokens       *auth.TokenIssuer
	cookieSecure bool
	ready        Readiness
}

func NewServer(deps Deps) *Server {
	ready := deps.Ready
	if ready == nil && deps.Store != nil {
		ready = deps.Store
	}

	return &Server{
		logger:       deps.Logger,
		store:        deps.Store,
		tokens:       deps.Tokens,
		cookieSecure: deps.CookieSecure,
		ready:        ready,
	}
}

// Routes собирает все маршруты сервиса в один обработчик.
//
// Порядок обёрток важен: recovery стоит снаружи, чтобы поймать панику
// и в самих обработчиках, и в логирующем middleware.
func (server *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handleHealth)
	mux.HandleFunc("GET /readyz", handleReady(server.logger, server.ready))

	mux.HandleFunc("POST /api/v1/auth/register", server.handleRegister)
	mux.HandleFunc("POST /api/v1/auth/login", server.handleLogin)
	mux.HandleFunc("POST /api/v1/auth/logout", server.handleLogout)
	mux.HandleFunc("GET /api/v1/auth/me", server.withAuth(server.handleMe))

	mux.HandleFunc("GET /api/v1/workspace", server.withAuth(server.handleGetWorkspace))
	mux.HandleFunc("PUT /api/v1/workspace/layout", server.withAuth(server.handleSaveLayout))
	mux.HandleFunc("POST /api/v1/workspace/lists", server.withAuth(server.handleCreateList))
	mux.HandleFunc("DELETE /api/v1/lists/{listID}", server.withAuth(server.handleDeleteList))
	mux.HandleFunc("POST /api/v1/lists/{listID}/tasks", server.withAuth(server.handleCreateTask))
	mux.HandleFunc("PATCH /api/v1/tasks/{taskID}", server.withAuth(server.handleUpdateTask))
	mux.HandleFunc("DELETE /api/v1/tasks/{taskID}", server.withAuth(server.handleDeleteTask))

	return withPanicRecovery(server.logger, withRequestLogging(server.logger, mux))
}

// handleHealth отвечает на проверку живости.
// Намеренно не ходит в базу: это ответ на вопрос «процесс работает?».
func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleReady отвечает на вопрос «можно ли обслуживать запросы?».
// Если база недоступна, сервис бесполезен, и об этом должен узнать балансировщик.
func handleReady(logger *slog.Logger, readiness Readiness) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if readiness == nil {
			writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
		defer cancel()

		if err := readiness.Ping(ctx); err != nil {
			logger.Warn("база недоступна", "error", err)
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

// writeJSON — единственное место, где ответы становятся JSON,
// чтобы Content-Type не расходился по обработчикам.
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		// Заголовки уже отправлены, поменять ответ нельзя — только зафиксировать.
		slog.Error("не удалось записать JSON-ответ", "error", err)
	}
}
