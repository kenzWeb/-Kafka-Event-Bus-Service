package kafka

import (
	"context"
	"errors"

	"kafka-event-bus/internal/ports"

	"github.com/twmb/franz-go/pkg/kgo"
)

func (b *Bus) Publish(ctx context.Context, topic string, key, value []byte) error {
	rec := &kgo.Record{Topic: topic, Key: key, Value: value}
	return b.client.ProduceSync(ctx, rec).FirstErr()
}

func (b *Bus) ReadBatch(ctx context.Context) ([]ports.Message, error) {
	fetches := b.client.PollRecords(ctx, int(b.max))
	if err := firstFetchErr(fetches.Errors()); err != nil {
		return nil, err
	}
	msgs := make([]ports.Message, 0, fetches.NumRecords())
	fetches.EachRecord(func(r *kgo.Record) {
		msgs = append(msgs, ports.Message{Topic: r.Topic, Key: r.Key, Value: r.Value})
	})
	return msgs, nil
}

func firstFetchErr(errs []kgo.FetchError) error {
	if len(errs) == 0 {
		return nil
	}
	if errs[0].Err != nil {
		return errs[0].Err
	}
	return errors.New("kafka fetch failed")
}
