package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound     = errors.New("строка не найдена")
	ErrDuplicate    = errors.New("нарушено ограничение уникальности")
	ErrReference    = errors.New("нарушена ссылочная целостность")
	ErrInvalidValue = errors.New("значение не удовлетворяет ограничениям")
)

type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type Scanner interface {
	Scan(dest ...any) error
}

type Entity[T any] struct {
	Table      string
	SelectCols []string
	InsertCols []string
	UpdateCols []string
	ScanRow    func(Scanner) (T, error)
}

func Classify(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return fmt.Errorf("%w: %s", ErrDuplicate, pgErr.ConstraintName)
		case "23503":
			return fmt.Errorf("%w: %s", ErrReference, pgErr.ConstraintName)
		case "23502", "23514", "22001", "22003", "22007", "22008", "22P02":
			return fmt.Errorf("%w: %s", ErrInvalidValue, pgErr.Message)
		default:
			return err
		}
	}
	return err
}

func (e Entity[T]) selectList() string { return strings.Join(e.SelectCols, ", ") }

func (e Entity[T]) scanOne(row pgx.Row) (T, error) {
	item, err := e.ScanRow(row)
	if err != nil {
		var zero T
		return zero, Classify(err)
	}
	return item, nil
}

func (e Entity[T]) GetAll(ctx context.Context, db Querier) ([]T, error) {
	query := "SELECT " + e.selectList() + " FROM " + e.Table + " ORDER BY 1"
	rows, err := db.Query(ctx, query)
	if err != nil {
		return nil, Classify(err)
	}
	defer rows.Close()

	items := make([]T, 0, 16)
	for rows.Next() {
		item, err := e.ScanRow(rows)
		if err != nil {
			return nil, Classify(err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, Classify(err)
	}
	return items, nil
}

func (e Entity[T]) GetByID(ctx context.Context, db Querier, id int64) (T, error) {
	return e.GetWhere(ctx, db, "id = $1", id)
}

func (e Entity[T]) GetWhere(ctx context.Context, db Querier, condition string, args ...any) (T, error) {
	query := "SELECT " + e.selectList() + " FROM " + e.Table + " WHERE " + condition
	return e.scanOne(db.QueryRow(ctx, query, args...))
}

func (e Entity[T]) Insert(ctx context.Context, db Querier, values map[string]any) (T, error) {
	var zero T

	cols := make([]string, 0, len(e.InsertCols))
	args := make([]any, 0, len(e.InsertCols))
	placeholders := make([]string, 0, len(e.InsertCols))

	for _, col := range e.InsertCols {
		val, ok := values[col]
		if !ok {
			continue
		}
		cols = append(cols, col)
		args = append(args, val)
		placeholders = append(placeholders, fmt.Sprintf("$%d", len(args)))
	}
	if len(cols) == 0 {
		return zero, fmt.Errorf("%w: не передано ни одного поля", ErrInvalidValue)
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) RETURNING %s",
		e.Table, strings.Join(cols, ", "), strings.Join(placeholders, ", "), e.selectList())
	return e.scanOne(db.QueryRow(ctx, query, args...))
}

func (e Entity[T]) Update(ctx context.Context, db Querier, id int64, values map[string]any) (T, error) {
	return e.UpdateWhere(ctx, db, "id = $1", []any{id}, values)
}

func (e Entity[T]) UpdateWhere(ctx context.Context, db Querier, condition string, condArgs []any, values map[string]any) (T, error) {
	allowed := make(map[string]struct{}, len(e.UpdateCols))
	for _, col := range e.UpdateCols {
		allowed[col] = struct{}{}
	}

	cols := make([]string, 0, len(values))
	for col := range values {
		if _, ok := allowed[col]; ok {
			cols = append(cols, col)
		}
	}
	sort.Strings(cols)
	if len(cols) == 0 {
		return e.GetWhere(ctx, db, condition, condArgs...)
	}

	args := make([]any, 0, len(condArgs)+len(cols))
	args = append(args, condArgs...)

	sets := make([]string, 0, len(cols))
	for _, col := range cols {
		args = append(args, values[col])
		sets = append(sets, fmt.Sprintf("%s = $%d", col, len(args)))
	}

	query := fmt.Sprintf("UPDATE %s SET %s WHERE %s RETURNING %s",
		e.Table, strings.Join(sets, ", "), condition, e.selectList())
	return e.scanOne(db.QueryRow(ctx, query, args...))
}

func (e Entity[T]) Delete(ctx context.Context, db Querier, id int64) error {
	return e.DeleteWhere(ctx, db, "id = $1", id)
}

func (e Entity[T]) DeleteWhere(ctx context.Context, db Querier, condition string, args ...any) error {
	tag, err := db.Exec(ctx, "DELETE FROM "+e.Table+" WHERE "+condition, args...)
	if err != nil {
		return Classify(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
