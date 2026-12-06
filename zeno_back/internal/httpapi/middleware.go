package httpapi

import (
	"log/slog"
	"net/http"
	"time"
)

// statusRecorder запоминает код ответа: стандартный ResponseWriter его
// не отдаёт, а без кода в логах непонятно, чем закончился запрос.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (recorder *statusRecorder) WriteHeader(status int) {
	recorder.status = status
	recorder.ResponseWriter.WriteHeader(status)
}

// withRequestLogging пишет строку на каждый запрос: метод, путь, статус, время.
// Одна строка на запрос проще читается в логах, чем начало и конец отдельно.
func withRequestLogging(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startedAt := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(recorder, r)

		logger.Info("запрос",
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.status,
			"duration_ms", time.Since(startedAt).Milliseconds(),
		)
	})
}

// withPanicRecovery не даёт одному упавшему обработчику уронить весь процесс:
// Go в этом случае завершает программу целиком.
func withPanicRecovery(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}

			logger.Error("паника в обработчике",
				"panic", recovered,
				"method", r.Method,
				"path", r.URL.Path,
			)
			http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
		}()

		next.ServeHTTP(w, r)
	})
}
