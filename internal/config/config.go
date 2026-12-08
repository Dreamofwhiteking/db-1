package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddr    string
	DatabaseURL string
	DBMaxConns  int32

	Migrate     bool
	MigrateOnly bool
	MigrateDown bool

	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

func Load(args []string) (Config, error) {
	var cfg Config

	fs := flag.NewFlagSet("api", flag.ContinueOnError)
	maxConns := fs.Int("db-max-conns", envInt("DB_MAX_CONNS", 10), "максимальное число соединений в пуле")

	fs.StringVar(&cfg.HTTPAddr, "addr", env("HTTP_ADDR", ":8080"), "адрес http-сервера, например :8080")
	fs.StringVar(&cfg.DatabaseURL, "db-dsn", env("DB_DSN", env("DATABASE_URL", "")),
		"DSN подключения к PostgreSQL")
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
