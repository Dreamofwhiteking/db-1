package handlers

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Dreamofwhiteking/db-1/internal/repository"
)

type API struct {
	pool   *pgxpool.Pool
	repo   *repository.Repo
	logger *slog.Logger
}

func NewAPI(pool *pgxpool.Pool, repo *repository.Repo, logger *slog.Logger) *API {
	return &API{pool: pool, repo: repo, logger: logger}
}

func (a *API) DB() *pgxpool.Pool { return a.pool }

func (a *API) Repo() *repository.Repo { return a.repo }

func (a *API) Logger() *slog.Logger { return a.logger }

func (a *API) HealthCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := a.pool.Ping(ctx); err != nil {
		WriteError(w, a.logger, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
