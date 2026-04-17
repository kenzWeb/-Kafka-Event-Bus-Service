package service

import (
	"context"
	"encoding/json"

	"kafka-event-bus/internal/domain"
	"kafka-event-bus/internal/ports"
)

func (r *ConsumerRunner) processOne(ctx context.Context, msg ports.Message) error {
	var e domain.Event
	if err := json.Unmarshal(msg.Value, &e); err != nil {
		return err
	}
	return r.processor.Process(ctx, e)
}
