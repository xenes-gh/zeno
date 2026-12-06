package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/xenes-gh/zeno-back/internal/auth"
	"github.com/xenes-gh/zeno-back/internal/config"
	"github.com/xenes-gh/zeno-back/internal/httpapi"
	"github.com/xenes-gh/zeno-back/internal/store"
)

func main() {
	// Вся логика в run: main только превращает ошибку в код возврата.
	// Так run можно вызвать в тесте, а defer-ы гарантированно сработают.
	if err := run(); err != nil {
		slog.Error("сервис остановлен с ошибкой", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), config.StartupTimeout())
	defer cancelStartup()

	if cfg.RunMigrations {
		if err := store.Migrate(cfg.DatabaseURL, logger); err != nil {
			return err
		}
	}

	database, err := store.Open(startupCtx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer database.Close()

	api := httpapi.NewServer(httpapi.Deps{
		Logger:       logger,
		Store:        database,
		Tokens:       auth.NewTokenIssuer(cfg.JWTSecret),
		CookieSecure: cfg.CookieSecure,
	})

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           api.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("HTTP-сервер запущен", "addr", cfg.HTTPAddr)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		logger.Info("получен сигнал остановки, завершаем текущие запросы")
	}

	// Отдельный контекст с таймаутом: сигнал уже получен, и второй Ctrl+C
	// не должен убить процесс до того, как он ответит на текущие запросы.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	return server.Shutdown(shutdownCtx)
}
