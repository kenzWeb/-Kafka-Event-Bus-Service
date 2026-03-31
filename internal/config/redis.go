package config

import "time"

type Redis struct {
	Addr     string        `env:"REDIS_ADDR" env-default:"localhost:6379"`
	Password string        `env:"REDIS_PASSWORD"`
	DB       int           `env:"REDIS_DB" env-default:"0"`
	DedupTTL time.Duration `env:"REDIS_DEDUP_TTL" env-default:"24h"`
}

type Publish struct {
	Retries int           `env:"PUBLISH_RETRIES" env-default:"5"`
	Backoff time.Duration `env:"PUBLISH_RETRY_BACKOFF" env-default:"300ms"`
}
