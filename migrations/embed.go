// Package migrations содержит SQL-миграции проекта.
//
// Файлы встроены в бинарник, поэтому `go run ./cmd/api -migrate-only`
// работает без установленного CLI golang-migrate.
// Именование файлов совместимо с golang-migrate (NNNNNN_name.(up|down).sql),
// поэтому при желании можно пользоваться и этим CLI.
package migrations

import "embed"

// FS - встроенный набор файлов миграций.
//
//go:embed *.sql
var FS embed.FS
