# Go Kafka Event Bus Service

Асинхронный event bus сервис на Go с Kafka и Redis.

## Возможности

- Принимает события по HTTP (`POST /v1/events`)
- Публикует входящие события в Kafka с retry
- Потребляет сообщения из Kafka конкурентно
- Делает дедупликацию через Redis (`SET NX` + TTL)
- Роутит события в целевые Kafka-топики по типу события
- Корректно завершается по сигналам ОС

## Технологии

- Go 1.25
- `net/http` (`http.ServeMux`)
- `github.com/twmb/franz-go`
- `github.com/redis/go-redis/v9`
- `github.com/ilyakaznacheev/cleanenv`
- `log/slog` (JSON)

## Быстрый старт через Docker Compose

1. Скопируйте `.env.example` в `.env`
2. Запустите сервисы

```bash
docker compose up --build
```

3. Проверьте health endpoint

```bash
curl http://localhost:8080/healthz
```

## Запуск локально без контейнера приложения

1. Поднимите Kafka и Redis

```bash
docker compose up -d kafka redis
```

2. Для запуска приложения на хосте задайте в `.env`:

- `KAFKA_BROKERS=localhost:9092`
- `REDIS_ADDR=localhost:6379`

3. Запустите приложение

```bash
go run ./cmd/eventbus
```

## API

### POST /v1/events

Request body:

```json
{
	"id": "evt-1",
	"type": "user.created",
	"source": "api-gateway",
	"key": "user-42",
	"payload": { "user_id": 42 },
	"occurred_at": "2026-04-25T12:00:00Z"
}
```

`occurred_at` опционален. Если не передан, будет проставлен сервером.

Responses:

- `202 Accepted`

```json
{
	"status": "accepted",
	"id": "evt-1"
}
```

- `400 Bad Request` при невалидном JSON
- `500 Internal Server Error` при ошибке публикации

Пример запроса:

```bash
curl -X POST http://localhost:8080/v1/events \
	-H "Content-Type: application/json" \
	-d '{
		"id":"evt-1",
		"type":"user.created",
		"source":"api-gateway",
		"key":"user-42",
		"payload":{"user_id":42}
	}'
```

## Конфигурация

Основные переменные окружения:

- `APP_ENV` окружение (`dev`, `prod`)
- `HTTP_ADDR` адрес HTTP сервера
- `KAFKA_BROKERS` список брокеров через запятую
- `KAFKA_INGRESS_TOPIC` входной топик
- `KAFKA_EGRESS_TOPIC` топик по умолчанию для роутинга
- `KAFKA_CONSUMER_WORKERS` параллелизм обработки
- `REDIS_ADDR` адрес Redis
- `REDIS_DEDUP_TTL` TTL ключа дедупликации
- `PUBLISH_RETRIES` количество попыток публикации
- `PUBLISH_RETRY_BACKOFF` пауза между попытками
- `ROUTES` карта роутинга в формате `event.type=topic`

Полный шаблон: `.env.example`.

## Архитектура

- `cmd/eventbus` entrypoint приложения
- `internal/config` загрузка конфигурации
- `internal/adapters/kafka` producer/consumer адаптер
- `internal/adapters/redis` дедупликация
- `internal/service` бизнес-логика publish/process/consume
- `internal/transport/httpapi` HTTP API
- `internal/di` ручная сборка зависимостей

## Разработка

```bash
go test ./...
go build ./cmd/eventbus
```

Остановка инфраструктуры:

```bash
docker compose down -v
```
