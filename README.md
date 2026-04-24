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

Базовый URL: `http://localhost:8080`

### Полный список HTTP endpoints

Этот список исчерпывающий для текущей версии сервиса.

| Method | Path       | Success | Назначение                                 |
| ------ | ---------- | ------- | ------------------------------------------ |
| GET    | /healthz   | 200     | Проверка доступности HTTP-сервиса          |
| POST   | /v1/events | 202     | Прием события в асинхронный event pipeline |

Других публичных HTTP endpoint в сервисе нет.

### Быстрые команды

Проверка health:

```bash
curl http://localhost:8080/healthz
```

Отправка события:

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

### GET /healthz

Проверка доступности HTTP-сервиса.

Response:

- `200 OK`
- Body: `ok`

Пример:

```bash
curl http://localhost:8080/healthz
```

### POST /v1/events

Принимает событие и ставит его в асинхронный пайплайн публикации/маршрутизации.

Headers:

- `Content-Type: application/json`

Request body schema:

| Поле          | Тип                | Обязательное | Описание                                                      |
| ------------- | ------------------ | ------------ | ------------------------------------------------------------- |
| `id`          | `string`           | да           | Уникальный идентификатор события                              |
| `type`        | `string`           | да           | Тип события для роутинга (`user.created`, `payment.captured`) |
| `source`      | `string`           | да           | Источник события (сервис-эмиттер)                             |
| `key`         | `string`           | нет          | Kafka key для partitioning                                    |
| `payload`     | `object`           | нет          | Произвольные данные события                                   |
| `occurred_at` | `string (RFC3339)` | нет          | Время события; если не передано, заполняется сервером         |

Пример request body:

```json
{
	"id": "evt-1",
	"type": "user.created",
	"source": "api-gateway",
	"key": "user-42",
	"payload": {
		"user_id": 42
	},
	"occurred_at": "2026-04-25T12:00:00Z"
}
```

Успешный ответ:

- `202 Accepted`

```json
{
	"status": "accepted",
	"id": "evt-1"
}
```

Ошибки:

- `400 Bad Request`:
  - невалидный JSON
  - неизвестные поля в JSON (strict decode)
- `500 Internal Server Error`:
  - ошибка публикации в Kafka
  - ошибка сериализации
  - ошибка внутренней валидации события

Формат error body:

```json
{
	"error": "text message"
}
```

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

Пример ответа 400 (unknown field):

```json
{
	"error": "json: unknown field \"unexpected\""
}
```

### Поведение асинхронной обработки

- Ответ `202` означает, что событие принято сервисом, а не что downstream-обработка завершена.
- Входящее событие публикуется в ingress topic (`KAFKA_INGRESS_TOPIC`).
- Consumer читает ingress topic, проверяет дедупликацию в Redis по `id` и роутит событие в целевой topic.
- Целевой topic выбирается из `ROUTES` по `type`; если соответствия нет, используется `KAFKA_EGRESS_TOPIC`.
- При повторном событии с тем же `id` в пределах `REDIS_DEDUP_TTL` обработка downstream пропускается.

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

## Troubleshooting

### POST /v1/events отвечает очень долго и клиент получает timeout

Симптом:

- В Insomnia или другом клиенте запрос к `POST /v1/events` зависает на 30-40+ секунд

Причина:

- Kafka topic для ingress/egress/route отсутствует
- Producer делает retry и только потом возвращает ошибку

Решение:

- В compose уже добавлен `kafka-init`, который создает topic-и автоматически
- После изменений достаточно перезапустить стек:

```bash
docker compose down -v
docker compose up --build -d
```

Быстрая проверка логов:

```bash
docker compose logs --tail 100 eventbus
```

Если видите `UNKNOWN_TOPIC_OR_PARTITION`, проверьте наличие topic-ов:

```bash
docker compose exec kafka /opt/kafka/bin/kafka-topics.sh --bootstrap-server localhost:9092 --list
```
