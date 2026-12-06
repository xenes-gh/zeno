package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/xenes-gh/zeno-back/internal/auth"
	"github.com/xenes-gh/zeno-back/internal/store"
)

const (
	minPasswordLength = 8
	minNameLength     = 2
)

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (server *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var request registerRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	name := normalizeName(request.Name)
	email := normalizeEmail(request.Email)

	switch {
	case len(name) < minNameLength:
		writeError(w, http.StatusBadRequest, "invalid_name", "имя должно быть не короче двух символов")
		return
	case !isValidEmail(email):
		writeError(w, http.StatusBadRequest, "invalid_email", "почта выглядит некорректно")
		return
	case len(request.Password) < minPasswordLength:
		writeError(w, http.StatusBadRequest, "weak_password", "пароль должен быть не короче восьми символов")
		return
	}

	passwordHash, err := auth.HashPassword(request.Password)
	if err != nil {
		writeStoreError(server.logger, w, err)
		return
	}

	user, err := server.store.CreateUser(r.Context(), name, email, passwordHash)
	if err != nil {
		writeStoreError(server.logger, w, err)
		return
	}

	if err := server.startSession(w, user.ID); err != nil {
		writeStoreError(server.logger, w, err)
		return
	}

	writeJSON(w, http.StatusCreated, toUserDTO(user))
}

func (server *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var request loginRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	email := normalizeEmail(request.Email)

	user, err := server.store.UserByEmail(r.Context(), email)
	if errors.Is(err, store.ErrNotFound) {
		// Одинаковый ответ на «нет пользователя» и «неверный пароль»:
		// иначе API превращается в проверялку зарегистрированных почт.
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "неверная почта или пароль")
		return
	}
	if err != nil {
		writeStoreError(server.logger, w, err)
		return
	}

	if !auth.VerifyPassword(request.Password, user.PasswordHash) {
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "неверная почта или пароль")
		return
	}

	if err := server.startSession(w, user.ID); err != nil {
		writeStoreError(server.logger, w, err)
		return
	}

	writeJSON(w, http.StatusOK, toUserDTO(user))
}

func (server *Server) handleLogout(w http.ResponseWriter, _ *http.Request) {
	auth.ClearSessionCookie(w, server.cookieSecure)
	w.WriteHeader(http.StatusNoContent)
}

func (server *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "требуется вход")
		return
	}

	writeJSON(w, http.StatusOK, toUserDTO(user))
}

func (server *Server) startSession(w http.ResponseWriter, userID string) error {
	token, err := server.tokens.Issue(userID)
	if err != nil {
		return err
	}

	auth.SetSessionCookie(w, token, server.cookieSecure)

	return nil
}

// withAuth пропускает запрос только с действующей cookie.
// Пользователь читается из базы, чтобы удалённый пользователь
// не мог пользоваться ещё не истёкшим токеном.
func (server *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rawToken, ok := auth.ReadSessionCookie(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthorized", "требуется вход")
			return
		}

		userID, err := server.tokens.Verify(rawToken)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized", "требуется вход")
			return
		}

		user, err := server.store.UserByID(r.Context(), userID)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "unauthorized", "требуется вход")
			return
		}
		if err != nil {
			writeStoreError(server.logger, w, err)
			return
		}

		next(w, r.WithContext(context.WithValue(r.Context(), userContextKey{}, user)))
	}
}

type userContextKey struct{}

func userFromContext(ctx context.Context) (store.User, bool) {
	user, ok := ctx.Value(userContextKey{}).(store.User)

	return user, ok
}

func normalizeEmail(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func normalizeName(raw string) string {
	return strings.Join(strings.Fields(raw), " ")
}

func isValidEmail(email string) bool {
	if len(email) > 180 || strings.ContainsAny(email, " \t") {
		return false
	}

	atIndex := strings.LastIndex(email, "@")
	if atIndex <= 0 || atIndex == len(email)-1 {
		return false
	}

	return strings.Contains(email[atIndex+1:], ".")
}
