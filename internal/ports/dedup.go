package ports

import (
	"context"
	"time"
)

type Deduplicator interface {
	Acquire(ctx context.Context, key string, ttl time.Duration) (bool, error)
	Close() error
}
