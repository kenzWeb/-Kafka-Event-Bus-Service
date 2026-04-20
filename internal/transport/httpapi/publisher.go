package httpapi

import (
	"context"

	"kafka-event-bus/internal/domain"
)

type Publisher interface {
	Publish(ctx context.Context, e domain.Event) error
}
