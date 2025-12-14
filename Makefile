.PHONY: build run test docker-build docker-up docker-down clean help

# Переменные
APP_NAME=go-microservice
DOCKER_IMAGE=$(APP_NAME):latest

help: ## Показать эту справку
	@echo "Доступные команды:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Собрать приложение
	go build -o bin/$(APP_NAME) .

run: ## Запустить приложение локально
	go run main.go

test: ## Запустить тесты
	go test -v ./...

benchmark: ## Запустить бенчмарки
	go test -bench=. -benchmem ./...

deps: ## Установить зависимости
	go mod download
	go mod tidy

docker-build: ## Собрать Docker образ
	docker build -t $(DOCKER_IMAGE) .

docker-up: ## Запустить все сервисы через Docker Compose
	docker-compose up -d --build

docker-down: ## Остановить все сервисы
	docker-compose down

docker-logs: ## Показать логи приложения
	docker-compose logs -f app

docker-clean: ## Остановить и удалить volumes
	docker-compose down -v

load-test: ## Запустить нагрузочное тестирование (требует wrk)
	@echo "Запуск нагрузочного теста на 60 секунд..."
	wrk -t12 -c500 -d60s http://localhost:8080/api/users

metrics: ## Показать текущие метрики
	curl http://localhost:8080/metrics

health: ## Проверить health check
	curl http://localhost:8080/health

clean: ## Очистить сгенерированные файлы
	rm -rf bin/
	go clean

fmt: ## Форматировать код
	go fmt ./...

lint: ## Запустить линтер (требует golangci-lint)
	golangci-lint run

create-user: ## Создать тестового пользователя
	curl -X POST http://localhost:8080/api/users \
		-H "Content-Type: application/json" \
		-d '{"name":"Test User","email":"test@example.com"}'

list-users: ## Показать всех пользователей
	curl http://localhost:8080/api/users

all: deps build ## Установить зависимости и собрать проект
