package auth

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// SessionCookieName — имя cookie с токеном.
	SessionCookieName = "zeno_session"
	// SessionTTL — сколько живёт вход. Неделя: приложение личное,
	// заставлять входить каждый день смысла нет.
	SessionTTL = 7 * 24 * time.Hour
)

// ErrInvalidToken — токен не разобрался, просрочен или подписан чужим ключом.
var ErrInvalidToken = errors.New("недействительный токен")

// TokenIssuer выпускает и проверяет токены.
type TokenIssuer struct {
	secret []byte
	ttl    time.Duration
}

func NewTokenIssuer(secret string) *TokenIssuer {
	return &TokenIssuer{secret: []byte(secret), ttl: SessionTTL}
}

// Issue выпускает токен с идентификатором пользователя в subject.
func (issuer *TokenIssuer) Issue(userID string) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(issuer.ttl)),
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(issuer.secret)
	if err != nil {
		return "", fmt.Errorf("подпись токена: %w", err)
	}

	return token, nil
}

// Verify возвращает идентификатор пользователя из токена.
func (issuer *TokenIssuer) Verify(rawToken string) (string, error) {
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(rawToken, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("%w: неожиданный алгоритм %v", ErrInvalidToken, token.Header["alg"])
		}
		return issuer.secret, nil
	})
	if err != nil || !token.Valid {
		return "", ErrInvalidToken
	}

	if claims.Subject == "" {
		return "", ErrInvalidToken
	}

	return claims.Subject, nil
}

// SetSessionCookie кладёт токен в httpOnly-cookie.
// httpOnly означает «недоступно из JavaScript»: XSS не сможет украсть токен.
// Secure включаем только на HTTPS — иначе браузер не сохранит cookie.
func SetSessionCookie(w http.ResponseWriter, token string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		// Lax пропускает переходы по ссылкам, но блокирует чужие POST-формы.
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(SessionTTL.Seconds()),
	})
}

func ClearSessionCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func ReadSessionCookie(r *http.Request) (string, bool) {
	cookie, err := r.Cookie(SessionCookieName)
	if err != nil || cookie.Value == "" {
		return "", false
	}

	return cookie.Value, true
}
