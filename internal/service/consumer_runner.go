package service

import (
	"context"
	"log/slog"
	"sync"

	"kafka-event-bus/internal/ports"
)

type ConsumerRunner struct {
	consumer  ports.Consumer
	processor EventProcessor
	workers   int
	logger    *slog.Logger
}

func NewConsumerRunner(c ports.Consumer, p EventProcessor, workers int, l *slog.Logger) *ConsumerRunner {
	return &ConsumerRunner{consumer: c, processor: p, workers: workers, logger: l}
}

func (r *ConsumerRunner) Run(ctx context.Context) error {
	if r.workers < 1 {
		r.workers = 1
	}
	sem := make(chan struct{}, r.workers)
	var wg sync.WaitGroup
	for ctx.Err() == nil {
		batch, err := r.consumer.ReadBatch(ctx)
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			r.logger.Error("kafka poll failed", "error", err)
			continue
		}
		for _, msg := range batch {
			sem <- struct{}{}
			wg.Add(1)
			go func(m ports.Message) {
				defer wg.Done()
				defer func() { <-sem }()
				if err := r.processOne(ctx, m); err != nil && ctx.Err() == nil {
					r.logger.Error("message processing failed", "error", err)
				}
			}(msg)
		}
	}
	wg.Wait()
	return nil
}
