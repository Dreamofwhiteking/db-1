// Package handlers содержит http-слой: разбор запросов, валидацию,
// вызовы репозитория и формирование ответов с нужными кодами 400/404/500.
package handlers

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Dreamofwhiteking/db-1/internal/repository"
)

// API - общий контекст http-слоя.
type API struct {
	pool   *pgxpool.Pool
	repo   *repository.Repo
	logger *slog.Logger
}

// NewAPI создаёт http-слой.
func NewAPI(pool *pgxpool.Pool, repo *repository.Repo, logger *slog.Logger) *API {
	return &API{pool: pool, repo: repo, logger: logger}
}

// DB возвращает пул соединений.
func (a *API) DB() *pgxpool.Pool { return a.pool }

// Repo возвращает репозиторий.
func (a *API) Repo() *repository.Repo { return a.repo }

// Logger возвращает логгер.
func (a *API) Logger() *slog.Logger { return a.logger }

// HealthCheck проверяет доступность БД.
func (a *API) HealthCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := a.pool.Ping(ctx); err != nil {
		WriteError(w, a.logger, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
