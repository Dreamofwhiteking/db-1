package repository

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repo - доступ к данным: generic CRUD по таблицам и сложные запросы.
type Repo struct {
	pool *pgxpool.Pool
}

// New создаёт репозиторий поверх пула соединений.
func New(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

// Pool возвращает пул соединений (нужен для health-check).
func (r *Repo) Pool() *pgxpool.Pool {
	return r.pool
}
