package redis

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"kafka-event-bus/internal/config"
)

type Store struct {
	client *goredis.Client
}

func NewStore(cfg config.Redis) *Store {
	cl := goredis.NewClient(&goredis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	return &Store{client: cl}
}

func (s *Store) Acquire(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return s.client.SetNX(ctx, "eventbus:dedup:"+key, "1", ttl).Result()
}

func (s *Store) Close() error {
	return s.client.Close()
}
