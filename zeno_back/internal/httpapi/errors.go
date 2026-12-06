package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/xenes-gh/zeno-back/internal/store"
)

// Ограничения на тело запроса: защита от случайных гигантских JSON.
const (
	maxRequestBodyBytes = 128 << 10 // 128 КиБ
	maxFieldLength      = 500
)

type errorDTO struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// writeError отдаёт ошибку в одном формате на весь API:
// клиенту проще обрабатывать `code`, чем разбирать тексты.
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorDTO{Code: code, Message: message})
}

// writeStoreError переводит ошибки домена в HTTP-коды.
// Одна таблица соответствий вместо if-ов в каждом обработчике.
func writeStoreError(logger *slog.Logger, w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "объект не найден")
	case errors.Is(err, store.ErrEmailTaken):
		writeError(w, http.StatusConflict, "email_taken", "эта почта уже используется")
	case errors.Is(err, store.ErrVersionConflict):
		writeError(w, http.StatusConflict, "layout_version_conflict", "раскладка изменена в другой вкладке")
	default:
		logger.Error("ошибка обработки запроса", "error", err)
		writeError(w, http.StatusInternalServerError, "internal", "внутренняя ошибка")
	}
}

// decodeJSON читает тело запроса с ограничением размера.
// Пустое тело — это ошибка: молча принимать пустые объекты хуже, чем отказать.
func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	body := http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("пустое тело запроса")
		}
		return errors.New("некорректный JSON")
	}

	return nil
}
