package config

import (
	"strings"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	AppEnv   string `env:"APP_ENV" env-default:"dev"`
	HTTPAddr string `env:"HTTP_ADDR" env-default:":8080"`
	Routes   string `env:"ROUTES"`
	Kafka    Kafka
	Redis    Redis
	Publish  Publish
}

func Load() (Config, error) {
	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return Config{}, err
	}
	if cfg.Kafka.MaxPollRecords < 1 {
		cfg.Kafka.MaxPollRecords = 100
	}
	if cfg.Kafka.ConsumerWorkers < 1 {
		cfg.Kafka.ConsumerWorkers = 1
	}
	if cfg.Publish.Retries < 1 {
		cfg.Publish.Retries = 1
	}
	return cfg, nil
}

func (c Config) RouteMap() map[string]string {
	out := map[string]string{}
	for _, item := range strings.Split(c.Routes, ",") {
		parts := strings.SplitN(strings.TrimSpace(item), "=", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			continue
		}
		out[parts[0]] = parts[1]
	}
	return out
}
