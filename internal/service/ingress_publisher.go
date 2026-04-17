package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"kafka-event-bus/internal/domain"
	"kafka-event-bus/internal/ports"
)

type IngressPublisher struct {
	producer ports.Producer
	topic    string
	retry    Retry
	logger   *slog.Logger
}

func NewIngressPublisher(p ports.Producer, topic string, r Retry, l *slog.Logger) *IngressPublisher {
	return &IngressPublisher{producer: p, topic: topic, retry: r, logger: l}
}

func (s *IngressPublisher) Publish(ctx context.Context, e domain.Event) error {
	if !e.Valid() {
		return errors.New("invalid event")
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	return s.retry.Do(ctx, func(ctx context.Context) error {
		err := s.producer.Publish(ctx, s.topic, []byte(e.Key), b)
		if err != nil {
			s.logger.Warn("kafka ingress publish failed", "event_id", e.ID, "error", err)
		}
		return err
	})
}
