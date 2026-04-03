package ports

import "context"

type Message struct {
	Topic string
	Key   []byte
	Value []byte
}

type Producer interface {
	Publish(ctx context.Context, topic string, key, value []byte) error
	Close()
}

type Consumer interface {
	ReadBatch(ctx context.Context) ([]Message, error)
	Close()
}
