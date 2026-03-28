# Go Kafka Event Bus Service

## Run locally

1. Copy `.env.example` to `.env`
2. Start stack

```bash
docker compose up --build
```

## API

`POST /v1/events`

```json
{
	"id": "evt-1",
	"type": "user.created",
	"source": "api-gateway",
	"key": "user-42",
	"payload": { "user_id": 42 }
}
```
