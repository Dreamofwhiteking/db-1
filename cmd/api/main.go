// Command api запускает http-сервер сервиса поиска и бронирования номеров.
//
// Примеры запуска:
//
//	# применить миграции и запустить сервер (DSN из переменной окружения)
//	DB_DSN="postgres://postgres:postgres@localhost:5432/hotel_booking?sslmode=disable" \
//	    go run ./cmd/api -migrate
//
//	# только миграции, без запуска сервера
//	go run ./cmd/api -migrate-only -db-dsn="postgres://postgres:postgres@localhost:5432/hotel_booking?sslmode=disable"
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Dreamofwhiteking/db-1/api"
	"github.com/Dreamofwhiteking/db-1/internal/config"
	"github.com/Dreamofwhiteking/db-1/internal/handlers"
	"github.com/Dreamofwhiteking/db-1/internal/migrator"
	"github.com/Dreamofwhiteking/db-1/internal/repository"
	"github.com/Dreamofwhiteking/db-1/migrations"
	"github.com/Dreamofwhiteking/db-1/pkg/postgres"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("сервис остановлен с ошибкой", slog.Any("error", err))
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load(os.Args[1:])
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg.Migrate || cfg.MigrateOnly || cfg.MigrateDown {
		if err := runMigrations(ctx, logger, cfg); err != nil {
			return err
		}
		if cfg.MigrateOnly || cfg.MigrateDown {
			return nil
		}
	}

	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		return err
	}
	defer pool.Close()

	repo := repository.New(pool)
	apiLayer := handlers.NewAPI(pool, repo, logger)
	application := api.NewApplication(apiLayer, logger)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           application.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("http-сервер запущен", slog.String("addr", cfg.HTTPAddr))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
			return
		}
		serverErrors <- nil
	}()

	select {
	case err := <-serverErrors:
		return err
	case <-ctx.Done():
		logger.Info("получен сигнал остановки, завершаем работу")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}

// runMigrations применяет (или откатывает) миграции из встроенных SQL-файлов.
func runMigrations(ctx context.Context, logger *slog.Logger, cfg config.Config) error {
	conn, err := pgx.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("подключение к БД для миграций: %w", err)
	}
	defer func() { _ = conn.Close(ctx) }()

	available, err := migrator.Load(migrations.FS)
	if err != nil {
		return err
	}

	if cfg.MigrateDown {
		version, err := migrator.Down(ctx, conn, available)
		if err != nil {
			return err
		}
		if version == 0 {
			logger.Info("откатывать нечего: применённых миграций нет")
			return nil
		}
		logger.Info("миграция откачена", slog.Int64("version", version))
		return nil
	}

	applied, err := migrator.Up(ctx, conn, available)
	if err != nil {
		return err
	}
	if len(applied) == 0 {
		logger.Info("схема БД уже актуальна")
		return nil
	}
	logger.Info("миграции применены", slog.Any("versions", applied))
	return nil
}
