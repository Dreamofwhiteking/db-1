// Package migrator - минималистичный мигратор поверх SQL-файлов из embed.FS.
//
// Он намеренно не тянет внешних зависимостей: применяет *.up.sql по порядку
// версий и хранит историю в таблице schema_migrations.
package migrator

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

const createMigrationsTable = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version    bigint PRIMARY KEY,
    name       text NOT NULL,
    applied_at timestamptz NOT NULL DEFAULT now()
)`

// Migration - одна миграция с версией.
type Migration struct {
	Version int64
	Name    string
	Up      string
	Down    string
}

// Load читает все пары *.up.sql / *.down.sql из файловой системы.
func Load(fsys fs.FS) ([]Migration, error) {
	entries, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		return nil, err
	}

	byVersion := make(map[int64]*Migration)
	for _, entry := range entries {
		var direction string
		var stem string
		switch {
		case strings.HasSuffix(entry, ".up.sql"):
			direction = "up"
			stem = strings.TrimSuffix(entry, ".up.sql")
		case strings.HasSuffix(entry, ".down.sql"):
			direction = "down"
			stem = strings.TrimSuffix(entry, ".down.sql")
		default:
			continue
		}

		sep := strings.Index(stem, "_")
		if sep <= 0 {
			return nil, fmt.Errorf("некорректное имя миграции %q: ожидается NNNNNN_name.(up|down).sql", entry)
		}
		version, err := strconv.ParseInt(stem[:sep], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("некорректная версия в имени миграции %q: %w", entry, err)
		}

		body, err := fs.ReadFile(fsys, entry)
		if err != nil {
			return nil, err
		}

		m, ok := byVersion[version]
		if !ok {
			m = &Migration{Version: version, Name: stem[sep+1:]}
			byVersion[version] = m
		}
		if direction == "up" {
			m.Up = string(body)
		} else {
			m.Down = string(body)
		}
	}

	migrations := make([]Migration, 0, len(byVersion))
	for _, m := range byVersion {
		migrations = append(migrations, *m)
	}
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})
	return migrations, nil
}

// Up применяет все миграции, которых ещё нет в schema_migrations.
// Возвращает список применённых версий.
func Up(ctx context.Context, conn *pgx.Conn, migrations []Migration) ([]int64, error) {
	if _, err := conn.Exec(ctx, createMigrationsTable); err != nil {
		return nil, fmt.Errorf("создание таблицы schema_migrations: %w", err)
	}

	var current int64
	if err := conn.QueryRow(ctx, `SELECT COALESCE(max(version), 0) FROM schema_migrations`).Scan(&current); err != nil {
		return nil, fmt.Errorf("чтение текущей версии схемы: %w", err)
	}

	applied := make([]int64, 0, len(migrations))
	for _, m := range migrations {
		if m.Version <= current {
			continue
		}
		if m.Up == "" {
			return nil, fmt.Errorf("для миграции %d нет файла .up.sql", m.Version)
		}
		version := m.Version
		name := m.Name
		bookkeeping := func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version, name) VALUES ($1, $2)`, version, name)
			return err
		}
		if err := apply(ctx, conn, m, m.Up, bookkeeping); err != nil {
			return applied, err
		}
		applied = append(applied, m.Version)
	}
	return applied, nil
}

// Down откатывает последнюю применённую миграцию.
// Возвращает версию откаченной миграции (0 - откатывать нечего).
func Down(ctx context.Context, conn *pgx.Conn, migrations []Migration) (int64, error) {
	if _, err := conn.Exec(ctx, createMigrationsTable); err != nil {
		return 0, fmt.Errorf("создание таблицы schema_migrations: %w", err)
	}

	var current int64
	if err := conn.QueryRow(ctx, `SELECT COALESCE(max(version), 0) FROM schema_migrations`).Scan(&current); err != nil {
		return 0, fmt.Errorf("чтение текущей версии схемы: %w", err)
	}
	if current == 0 {
		return 0, nil
	}

	var target *Migration
	for i := range migrations {
		if migrations[i].Version == current {
			target = &migrations[i]
			break
		}
	}
	if target == nil {
		return 0, fmt.Errorf("не найден файл отката для версии %d", current)
	}
	if target.Down == "" {
		return 0, fmt.Errorf("для миграции %d нет файла .down.sql", target.Version)
	}
	version := target.Version
	bookkeeping := func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM schema_migrations WHERE version = $1`, version)
		return err
	}
	if err := apply(ctx, conn, *target, target.Down, bookkeeping); err != nil {
		return 0, err
	}
	return current, nil
}

// apply выполняет скрипт миграции и фиксирует её версию в одной транзакции.
func apply(ctx context.Context, conn *pgx.Conn, m Migration, script string, bookkeeping func(context.Context, pgx.Tx) error) error {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("начало транзакции для миграции %d: %w", m.Version, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Simple protocol позволяет выполнить несколько SQL-инструкций за один вызов.
	if _, err := tx.Exec(ctx, script, pgx.QueryExecModeSimpleProtocol); err != nil {
		return fmt.Errorf("применение миграции %d (%s): %w", m.Version, m.Name, err)
	}
	if err := bookkeeping(ctx, tx); err != nil {
		return fmt.Errorf("запись версии миграции %d: %w", m.Version, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("коммит миграции %d: %w", m.Version, err)
	}
	return nil
}
