// Package config читает настройки сервиса из окружения.
//
// Один плоский тип Config: на этом масштабе вложенные структуры
// только удлиняют пути к полям и мешают читать код.
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"
)

type Config struct {
	// HTTPAddr — адрес, который слушает сервер, например ":8080".
	HTTPAddr string

	// DatabaseURL — строка подключения к PostgreSQL.
	DatabaseURL string

	// JWTSecret — ключ подписи токенов. Обязателен: без него вход небезопасен.
	JWTSecret string

	// CookieSecure включает флаг Secure у cookie. Включать только на HTTPS.
	CookieSecure bool

	// RunMigrations — применять миграции при старте.
	// В продакшене иногда выключают, если миграции запускает отдельный шаг.
	RunMigrations bool

	// ShutdownTimeout — сколько ждём завершения текущих запросов
	// после сигнала остановки, прежде чем оборвать их.
	ShutdownTimeout time.Duration

	LogLevel slog.Level
}

const (
	defaultHTTPAddr        = ":8080"
	defaultShutdownTimeout = 10 * time.Second
	defaultLogLevel        = "info"
	startupTimeout         = 15 * time.Second
	minJWTSecretLength     = 32
)

// Load собирает конфигурацию из переменных окружения.
// Возвращает ошибку, если значение не удаётся разобрать или не задано
// обязательное: падать при старте лучше, чем через час работы с неправильной базой.
func Load() (Config, error) {
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL не задан: строка подключения к PostgreSQL обязательна")
	}

	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if len(jwtSecret) < minJWTSecretLength {
		return Config{}, fmt.Errorf("JWT_SECRET должен быть не короче %d символов (openssl rand -hex 32)", minJWTSecretLength)
	}

	logLevel, err := parseLogLevel(envOr("LOG_LEVEL", defaultLogLevel))
	if err != nil {
		return Config{}, err
	}

	runMigrations, err := parseBool(envOr("RUN_MIGRATIONS", "true"))
	if err != nil {
		return Config{}, err
	}

	cookieSecure, err := parseBool(envOr("COOKIE_SECURE", "false"))
	if err != nil {
		return Config{}, err
	}

	return Config{
		HTTPAddr:        envOr("HTTP_ADDR", defaultHTTPAddr),
		DatabaseURL:     databaseURL,
		JWTSecret:       jwtSecret,
		CookieSecure:    cookieSecure,
		RunMigrations:   runMigrations,
		ShutdownTimeout: defaultShutdownTimeout,
		LogLevel:        logLevel,
	}, nil
}

// StartupTimeout — общий потолок времени на миграции и подключение к базе.
func StartupTimeout() time.Duration {
	return startupTimeout
}

func envOr(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	return value
}

func parseLogLevel(raw string) (slog.Level, error) {
	var level slog.Level
	if err := level.UnmarshalText([]byte(raw)); err != nil {
		return 0, fmt.Errorf("LOG_LEVEL %q: %w", raw, err)
	}

	return level, nil
}

func parseBool(raw string) (bool, error) {
	switch strings.ToLower(raw) {
	case "1", "true", "yes", "on":
		return true, nil
	case "0", "false", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf("не удалось разобрать логическое значение %q", raw)
	}
}
