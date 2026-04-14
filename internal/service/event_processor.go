package service

import (
	"context"

	"kafka-event-bus/internal/domain"
)

type EventProcessor interface {
	Process(ctx context.Context, e domain.Event) error
}
