// Package config собирает конфигурацию из флагов командной строки
// и переменных окружения.
//
// Требование ДЗ: путь и credentials локальной БД должны подставляться
// при запуске либо флагом, либо переменной окружения. Приоритет у флага.
package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config - конфигурация сервиса.
type Config struct {
	// HTTPAddr - адрес, на котором поднимается http-сервер (например ":8080").
	HTTPAddr string
	// DatabaseURL - DSN подключения к PostgreSQL.
	DatabaseURL string
	// DBMaxConns - размер пула соединений.
	DBMaxConns int32
	// Migrate - применить миграции перед запуском сервера.
	Migrate bool
	// MigrateOnly - применить миграции и выйти, не поднимая сервер.
	MigrateOnly bool
	// MigrateDown - откатить последнюю применённую миграцию.
	MigrateDown bool

	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// Load разбирает аргументы командной строки с подстановкой значений
// из переменных окружения в качестве значений по умолчанию.
func Load(args []string) (Config, error) {
	var cfg Config

	fs := flag.NewFlagSet("api", flag.ContinueOnError)
	maxConns := fs.Int("db-max-conns", envInt("DB_MAX_CONNS", 10), "максимальное число соединений в пуле")

	fs.StringVar(&cfg.HTTPAddr, "addr", env("HTTP_ADDR", ":8080"), "адрес http-сервера, например :8080")
	fs.StringVar(&cfg.DatabaseURL, "db-dsn", env("DB_DSN", env("DATABASE_URL", "")),
		"DSN подключения к PostgreSQL, например postgres://user:pass@localhost:5432/db?sslmode=disable")
	fs.BoolVar(&cfg.Migrate, "migrate", envBool("MIGRATE", false), "применить миграции перед стартом сервера")
	fs.BoolVar(&cfg.MigrateOnly, "migrate-only", envBool("MIGRATE_ONLY", false), "применить миграции и завершиться")
	fs.BoolVar(&cfg.MigrateDown, "migrate-down", envBool("MIGRATE_DOWN", false), "откатить последнюю миграцию")

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("не задан DSN БД: используйте флаг -db-dsn или переменную окружения DB_DSN")
	}

	cfg.DBMaxConns = int32(*maxConns)
	cfg.ReadTimeout = 10 * time.Second
	cfg.WriteTimeout = 30 * time.Second
	cfg.IdleTimeout = time.Minute
	return cfg, nil
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}
