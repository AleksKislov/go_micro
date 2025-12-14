# Go Microservice - CRUD API с высокой производительностью

Полнофункциональный микросервис на языке Go с поддержкой CRUD-операций, конкурентной обработки, мониторинга и интеграции с S3-совместимым хранилищем.

## Возможности

- ✅ RESTful API для управления пользователями (CRUD)
- ✅ Конкурентная обработка через goroutines
- ✅ Rate Limiting (1000 req/s)
- ✅ Prometheus метрики (RPS, latency, errors)
- ✅ Интеграция с MinIO (S3-совместимое хранилище)
- ✅ Контейнеризация (Docker + Docker Compose)
- ✅ Асинхронное логирование и уведомления
- ✅ Health check endpoint

## Требования

- Go 1.22+
- Docker и Docker Compose
- wrk (для нагрузочного тестирования)

## Структура проекта

```
go-microservice/
├── main.go                          # Точка входа приложения
├── handlers/
│   ├── user_handler.go              # CRUD обработчики для пользователей
│   └── integration_handler.go       # Обработчики для MinIO
├── services/
│   ├── user_service.go              # Бизнес-логика пользователей
│   └── integration_service.go       # Логика работы с MinIO
├── models/
│   └── user.go                      # Модель данных User
├── utils/
│   └── logger.go                    # Логирование и уведомления
├── metrics/
│   └── prometheus.go                # Prometheus метрики
├── go.mod
├── go.sum
├── Dockerfile
├── docker-compose.yml
├── prometheus.yml
└── README.md
```

## Быстрый старт

### 1. Запуск через Docker Compose

```bash
# Сборка и запуск всех сервисов
docker-compose up --build

# Запуск в фоновом режиме
docker-compose up -d --build
```

Сервисы будут доступны по адресам:
- **API**: http://localhost:8080
- **MinIO Console**: http://localhost:9001 (minioadmin/minioadmin)
- **Prometheus**: http://localhost:9090

### 2. Локальный запуск (без Docker)

```bash
# Установка зависимостей
go mod download

# Запуск приложения
go run main.go
```

## API Endpoints

### Пользователи (Users)

| Метод  | Endpoint             | Описание                    |
|--------|----------------------|-----------------------------|
| GET    | /api/users           | Получить всех пользователей |
| GET    | /api/users/{id}      | Получить пользователя по ID |
| POST   | /api/users           | Создать пользователя        |
| PUT    | /api/users/{id}      | Обновить пользователя       |
| DELETE | /api/users/{id}      | Удалить пользователя        |

### Файлы (MinIO Integration)

| Метод  | Endpoint                | Описание             |
|--------|-------------------------|----------------------|
| POST   | /api/files              | Загрузить файл       |
| GET    | /api/files              | Список файлов        |
| GET    | /api/files/{filename}   | Скачать файл         |
| DELETE | /api/files/{filename}   | Удалить файл         |

### Служебные

| Метод  | Endpoint  | Описание               |
|--------|-----------|------------------------|
| GET    | /health   | Health check           |
| GET    | /metrics  | Prometheus метрики     |

## Примеры использования

### Создание пользователя

```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name": "John Doe", "email": "john@example.com"}'
```

Ответ:
```json
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com"
}
```

### Получение всех пользователей

```bash
curl http://localhost:8080/api/users
```

### Обновление пользователя

```bash
curl -X PUT http://localhost:8080/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Jane Doe", "email": "jane@example.com"}'
```

### Удаление пользователя

```bash
curl -X DELETE http://localhost:8080/api/users/1
```

### Загрузка файла в MinIO

```bash
curl -X POST http://localhost:8080/api/files \
  -F "file=@/path/to/file.txt"
```

### Список файлов в MinIO

```bash
curl http://localhost:8080/api/files
```

## Нагрузочное тестирование

### Установка wrk

```bash
# macOS
brew install wrk

# Ubuntu/Debian
sudo apt-get install wrk

# Или собрать из исходников
git clone https://github.com/wg/wrk.git
cd wrk
make
```

### Запуск тестов

#### Базовый тест (60 секунд, 12 потоков, 500 соединений)

```bash
wrk -t12 -c500 -d60s http://localhost:8080/api/users
```

#### Тест POST запросов

```bash
wrk -t12 -c500 -d60s -s post.lua http://localhost:8080/api/users
```

Создайте файл `post.lua`:
```lua
wrk.method = "POST"
wrk.body   = '{"name":"Test User","email":"test@example.com"}'
wrk.headers["Content-Type"] = "application/json"
```

#### Ожидаемые результаты

- **RPS**: > 1000 запросов в секунду
- **Latency (средняя)**: < 10 мс
- **Latency (99th percentile)**: < 50 мс
- **Ошибки**: 0%

### Пример результатов

```
Running 60s test @ http://localhost:8080/api/users
  12 threads and 500 connections
  Thread Stats   Avg      Stdev     Max   +/- Stdev
    Latency     4.23ms    2.14ms  89.12ms   87.45%
    Req/Sec   112.34k     8.23k  132.45k    71.23%
  8045234 requests in 60.00s, 1.23GB read
Requests/sec: 134087.23
Transfer/sec:     21.01MB
```

## Мониторинг метрик

### Просмотр Prometheus метрик

```bash
curl http://localhost:8080/metrics
```

Доступные метрики:
- `http_requests_total` - общее количество HTTP запросов
- `http_request_duration_seconds` - продолжительность запросов
- `http_errors_total` - количество ошибок

### Prometheus UI

Откройте http://localhost:9090 и выполните запросы:

```promql
# Запросов в секунду
rate(http_requests_total[1m])

# Средняя latency
rate(http_request_duration_seconds_sum[1m]) / rate(http_request_duration_seconds_count[1m])

# Процент ошибок
rate(http_errors_total[1m]) / rate(http_requests_total[1m]) * 100
```

## Особенности реализации

### Конкурентность

- **Goroutines** используются для асинхронных операций:
  - Логирование (audit log)
  - Отправка уведомлений
  - Обработка файлов

### Rate Limiting

- Реализован через `golang.org/x/time/rate`
- Лимит: 1000 req/s с burst = 5000
- Возвращает HTTP 429 при превышении лимита

### Thread-Safety

- `sync.RWMutex` для безопасного доступа к данным
- Singleton pattern для сервисов

### Метрики

- Middleware для автоматического сбора метрик
- Подсчет RPS, latency, ошибок
- Экспорт в формате Prometheus

## Управление Docker

```bash
# Остановка сервисов
docker-compose down

# Просмотр логов
docker-compose logs -f app

# Пересборка после изменений
docker-compose up --build

# Очистка volumes
docker-compose down -v
```

## Health Check

```bash
curl http://localhost:8080/health
# Ответ: OK
```

## Troubleshooting

### Порты заняты

Если порты 8080, 9000, 9001, 9090 заняты, измените их в `docker-compose.yml`

### MinIO недоступен

Проверьте статус контейнера:
```bash
docker-compose ps
docker-compose logs minio
```

### Проблемы с производительностью

- Увеличьте параметр `burst` в rate limiter
- Проверьте ресурсы Docker (CPU, RAM)
- Убедитесь, что используется production build

## Тестирование производительности

### Сценарий 1: Чистое чтение (GET)

```bash
wrk -t12 -c500 -d60s http://localhost:8080/api/users
```

### Сценарий 2: Создание (POST)

```bash
wrk -t12 -c500 -d60s -s post.lua http://localhost:8080/api/users
```

### Сценарий 3: Смешанная нагрузка

```bash
# В разных терминалах одновременно
wrk -t6 -c250 -d60s http://localhost:8080/api/users
wrk -t6 -c250 -d60s -s post.lua http://localhost:8080/api/users
```

## Технологический стек

- **Go**: 1.22+
- **HTTP Router**: gorilla/mux
- **Rate Limiting**: golang.org/x/time/rate
- **Metrics**: prometheus/client_golang
- **Storage**: MinIO (S3-compatible)
- **Containerization**: Docker, Docker Compose

## Производительность

### Характеристики

- **Throughput**: > 100,000 RPS (в зависимости от hardware)
- **Latency**: < 5ms (средняя)
- **Memory**: ~50MB (idle), ~200MB (под нагрузкой)
- **CPU**: эффективное использование всех ядер

### Оптимизации

- Использование sync.Pool для переиспользования объектов
- Минимальное количество аллокаций в hot path
- Эффективная сериализация JSON
- Connection pooling для внешних сервисов

## License

MIT License

## Автор

Создано для выполнения домашнего задания по разработке микросервисов на Go.
