## DSN локальной базы. Переопределяется так: make migrate DATABASE="postgres://..."
DATABASE ?= postgres://postgres:postgres@localhost:5432/hotel_booking?sslmode=disable

.PHONY: help deps build run migrate migrate-down db-create

help: ## Список команд
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-14s %s\n", $$1, $$2}'

deps: ## Скачать зависимости
	go mod download

build: ## Собрать бинарник в bin/api
	go build -o bin/api ./cmd/api

run: ## Запустить http-сервер
	DB_DSN="$(DATABASE)" go run ./cmd/api

migrate: ## Применить миграции и выйти
	DB_DSN="$(DATABASE)" go run ./cmd/api -migrate-only

migrate-down: ## Откатить последнюю миграцию
	DB_DSN="$(DATABASE)" go run ./cmd/api -migrate-down

db-create: ## Создать локальную БД (нужен psql в PATH)
	psql "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable" -c "CREATE DATABASE hotel_booking"
