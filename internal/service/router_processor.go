package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"kafka-event-bus/internal/domain"
	"kafka-event-bus/internal/ports"
)

type RouterProcessor struct {
	dedup    ports.Deduplicator
	producer ports.Producer
	routes   map[string]string
	fallback string
	ttl      time.Duration
	retry    Retry
	logger   *slog.Logger
}

func NewRouterProcessor(d ports.Deduplicator, p ports.Producer, routes map[string]string, fallback string, ttl time.Duration, r Retry, l *slog.Logger) *RouterProcessor {
	return &RouterProcessor{dedup: d, producer: p, routes: routes, fallback: fallback, ttl: ttl, retry: r, logger: l}
}

func (s *RouterProcessor) Process(ctx context.Context, e domain.Event) error {
	if !e.Valid() {
		return errors.New("invalid event")
	}
	ok, err := s.dedup.Acquire(ctx, e.ID, s.ttl)
	if err != nil {
		return err
	}
	if !ok {
		s.logger.Info("duplicate event skipped", "event_id", e.ID)
		return nil
	}
	topic := s.fallback
	if t, found := s.routes[e.Type]; found {
		topic = t
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	return s.retry.Do(ctx, func(ctx context.Context) error {
		err := s.producer.Publish(ctx, topic, []byte(e.Key), b)
		if err != nil {
			s.logger.Warn("kafka egress publish failed", "event_id", e.ID, "error", err)
		}
		return err
	})
}
