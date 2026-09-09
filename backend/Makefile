# Бэкенд издания. Все команды запускаются из backend/.

DB_URL ?= postgres://news:news@localhost:5433/sashkovosti?sslmode=disable
TEST_DB_URL ?= postgres://news:news@localhost:5433/sashkovosti_test?sslmode=disable

.PHONY: help up down migrate rollback seed reset run build test test-db sqlc fmt vet check

help: ## Показать список команд
	@grep -hE '^[a-z-]+:.*?## ' $(MAKEFILE_LIST) | awk -F':.*?## ' '{printf "  %-12s %s\n", $$1, $$2}'

COMPOSE = docker compose -f ../docker-compose.yml

up: ## Поднять только Postgres (API и сайт — руками, для разработки)
	$(COMPOSE) up -d db

down: ## Остановить всё издание
	$(COMPOSE) down

migrate: ## Накатить миграции
	migrate -path db/migrations -database "$(DB_URL)" up

rollback: ## Откатить последнюю миграцию
	migrate -path db/migrations -database "$(DB_URL)" down 1

seed: ## Пересобрать сид из моков фронтенда и залить его в базу
	node --experimental-strip-types db/seed/generate.mjs
	$(COMPOSE) exec -T db psql -U news -d sashkovosti -v ON_ERROR_STOP=1 -q < db/seed/seed.sql

reset: migrate seed ## Схема плюс демо-данные с нуля

test-db: ## Создать базу для тестов
	$(COMPOSE) exec -T db psql -U news -d postgres -c "create database sashkovosti_test owner news;" || true

run: ## Запустить API
	go run ./cmd/api

build: ## Собрать бинарник в bin/api
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/api ./cmd/api

test: ## Прогнать тесты (интеграционные пропускаются без тестовой базы)
	TEST_DATABASE_URL="$(TEST_DB_URL)" go test ./...

sqlc: ## Перегенерировать код доступа к базе
	sqlc generate

fmt: ## Форматирование
	gofmt -w ./cmd ./internal

vet: ## Статические проверки
	go vet ./...

check: fmt vet test ## Всё разом
